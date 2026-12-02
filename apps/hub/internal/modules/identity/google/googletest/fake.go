// Package googletest runs a fake Google for tests: OpenID Connect discovery, JWKS with a test key, and the
// authorization, token and device-authorization endpoints. It checks what real Google checks (client credentials,
// redirect URI, PKCE) so tests prove the hub sends the right things. No test talks to real Google.
package googletest

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/coreos/go-oidc/v3/oidc/oidctest"
)

// Client credentials the fake accepts. They are obviously fake (ADR-0012).
const (
	ClientID           = "web-client.fake-google.test"
	ClientSecret       = "fake-web-client-secret"
	DeviceClientID     = "device-client.fake-google.test"
	DeviceClientSecret = "fake-device-client-secret"
)

const keyID = "fake-google-key"

// Account is a Google account a test signs in with.
type Account struct {
	Subject       string
	Email         string
	EmailVerified bool
	HostedDomain  string // the Workspace domain (`hd`), if any
	Name          string
}

// Fake is a fake Google.
type Fake struct {
	// URL is the fake's issuer and base URL.
	URL string
	// DeviceInterval is the polling interval the device endpoint asks for, in seconds.
	DeviceInterval int
	// TamperNonce makes ID tokens carry the wrong nonce, as a replayed token would.
	TamperNonce bool

	t    testing.TB
	key  *rsa.PrivateKey
	keys *oidctest.Server

	mu             sync.Mutex
	account        *Account
	deviceAccount  *Account
	authorizations []url.Values
	codes          map[string]authorization
	devices        map[string]*device // by device code
}

type authorization struct {
	account     Account
	clientID    string
	redirectURI string
	nonce       string
	challenge   string
}

type device struct {
	userCode string
	status   string // pending, approved, denied, expired
	account  Account
	slowDown bool
}

// New starts a fake Google that stops when the test ends.
func New(t testing.TB) *Fake {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	f := &Fake{
		DeviceInterval: 1, t: t, key: key,
		keys:  &oidctest.Server{PublicKeys: []oidctest.PublicKey{{PublicKey: key.Public(), KeyID: keyID, Algorithm: oidc.RS256}}},
		codes: map[string]authorization{}, devices: map[string]*device{},
	}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	f.URL = srv.URL
	f.keys.SetIssuer(srv.URL)
	return f
}

// SignInAs sets the account that approves the next authorization requests; without one, they are denied.
func (f *Fake) SignInAs(a Account) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.account = &a
}

// Authorizations returns the query of every request to the authorization endpoint so far.
func (f *Fake) Authorizations() []url.Values {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.authorizations)
}

// ApproveDevicesAs approves every device sign-in started from now on as a, as if the person had approved it
// before the first poll.
func (f *Fake) ApproveDevicesAs(a Account) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deviceAccount = &a
}

// ApproveDevice approves the device sign-in with userCode as a.
func (f *Fake) ApproveDevice(userCode string, a Account) {
	f.device(userCode, func(d *device) { d.status, d.account = "approved", a })
}

// DenyDevice declines the device sign-in with userCode.
func (f *Fake) DenyDevice(userCode string) {
	f.device(userCode, func(d *device) { d.status = "denied" })
}

// ExpireDevice lets the device sign-in with userCode expire.
func (f *Fake) ExpireDevice(userCode string) {
	f.device(userCode, func(d *device) { d.status = "expired" })
}

// SlowDownDevice answers the next poll for userCode with slow_down.
func (f *Fake) SlowDownDevice(userCode string) {
	f.device(userCode, func(d *device) { d.slowDown = true })
}

func (f *Fake) device(userCode string, change func(*device)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, d := range f.devices {
		if d.userCode == userCode {
			change(d)
			return
		}
	}
	f.t.Errorf("googletest: no device sign-in with user code %q", userCode)
}

// ServeHTTP implements http.Handler.
func (f *Fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/.well-known/openid-configuration":
		writeJSON(w, http.StatusOK, map[string]any{
			"issuer":                                f.URL,
			"authorization_endpoint":                f.URL + "/auth",
			"token_endpoint":                        f.URL + "/token",
			"device_authorization_endpoint":         f.URL + "/device/code",
			"jwks_uri":                              f.URL + "/keys",
			"response_types_supported":              []string{"code"},
			"subject_types_supported":               []string{"public"},
			"id_token_signing_alg_values_supported": []string{oidc.RS256},
		})
	case "/keys":
		f.keys.ServeHTTP(w, r)
	case "/auth":
		f.authorize(w, r)
	case "/token":
		f.token(w, r)
	case "/device/code":
		f.deviceCode(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (f *Fake) authorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f.mu.Lock()
	defer f.mu.Unlock()
	f.authorizations = append(f.authorizations, q)
	redirect, err := url.Parse(q.Get("redirect_uri"))
	if err != nil || q.Get("client_id") != ClientID || q.Get("response_type") != "code" ||
		q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" || q.Get("nonce") == "" ||
		!sameScopes(q.Get("scope"), "openid email profile") {
		http.Error(w, "googletest: bad authorization request", http.StatusBadRequest)
		return
	}
	back := url.Values{"state": {q.Get("state")}}
	if f.account == nil {
		back.Set("error", "access_denied")
	} else {
		code := randomString()
		f.codes[code] = authorization{
			account: *f.account, clientID: q.Get("client_id"), redirectURI: q.Get("redirect_uri"),
			nonce: q.Get("nonce"), challenge: q.Get("code_challenge"),
		}
		back.Set("code", code)
	}
	redirect.RawQuery = back.Encode()
	http.Redirect(w, r, redirect.String(), http.StatusFound)
}

func sameScopes(got, want string) bool {
	g, w := strings.Fields(got), strings.Fields(want)
	slices.Sort(g)
	slices.Sort(w)
	return slices.Equal(g, w)
}

// client returns the client credentials of a token request: HTTP Basic or form fields, like Google accepts.
func client(r *http.Request) (id, secret string) {
	if id, secret, ok := r.BasicAuth(); ok {
		id, _ = url.QueryUnescape(id)
		secret, _ = url.QueryUnescape(secret)
		return id, secret
	}
	return r.PostForm.Get("client_id"), r.PostForm.Get("client_secret")
}

func (f *Fake) token(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		oauthError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	id, secret := client(r)
	f.mu.Lock()
	defer f.mu.Unlock()
	switch r.PostForm.Get("grant_type") {
	case "authorization_code":
		if id != ClientID || secret != ClientSecret {
			oauthError(w, http.StatusUnauthorized, "invalid_client")
			return
		}
		code := r.PostForm.Get("code")
		a, ok := f.codes[code]
		delete(f.codes, code)
		verifier := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
		if !ok || a.clientID != id || a.redirectURI != r.PostForm.Get("redirect_uri") ||
			base64.RawURLEncoding.EncodeToString(verifier[:]) != a.challenge {
			oauthError(w, http.StatusBadRequest, "invalid_grant")
			return
		}
		f.issue(w, id, a.account, a.nonce)
	case "urn:ietf:params:oauth:grant-type:device_code":
		if id != DeviceClientID || secret != DeviceClientSecret {
			oauthError(w, http.StatusUnauthorized, "invalid_client")
			return
		}
		d, ok := f.devices[r.PostForm.Get("device_code")]
		switch {
		case !ok:
			oauthError(w, http.StatusBadRequest, "invalid_grant")
		case d.slowDown:
			d.slowDown = false
			oauthError(w, http.StatusTooManyRequests, "slow_down")
		case d.status == "pending":
			oauthError(w, http.StatusPreconditionRequired, "authorization_pending")
		case d.status == "denied":
			oauthError(w, http.StatusForbidden, "access_denied")
		case d.status == "expired":
			oauthError(w, http.StatusBadRequest, "expired_token")
		default:
			delete(f.devices, r.PostForm.Get("device_code"))
			f.issue(w, id, d.account, "")
		}
	default:
		oauthError(w, http.StatusBadRequest, "unsupported_grant_type")
	}
}

func (f *Fake) deviceCode(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil || r.PostForm.Get("client_id") != DeviceClientID ||
		!sameScopes(r.PostForm.Get("scope"), "openid email profile") {
		oauthError(w, http.StatusBadRequest, "invalid_client")
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	code, userCode := randomString(), strings.ToUpper(randomString()[:4]+"-"+randomString()[:4])
	f.devices[code] = &device{userCode: userCode, status: "pending"}
	if f.deviceAccount != nil {
		f.devices[code].status, f.devices[code].account = "approved", *f.deviceAccount
	}
	// Google says verification_url, not RFC 8628's verification_uri.
	writeJSON(w, http.StatusOK, map[string]any{
		"device_code": code, "user_code": userCode, "verification_url": f.URL + "/device",
		"expires_in": 1800, "interval": f.DeviceInterval,
	})
}

// issue answers a token request with a signed ID token for a.
func (f *Fake) issue(w http.ResponseWriter, clientID string, a Account, nonce string) {
	if f.TamperNonce {
		nonce = "not-the-nonce-the-hub-sent"
	}
	now := time.Now()
	claims := map[string]any{
		"iss": f.URL, "aud": clientID, "sub": a.Subject, "iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
		"email": a.Email, "email_verified": a.EmailVerified, "name": a.Name,
	}
	if nonce != "" {
		claims["nonce"] = nonce
	}
	if a.HostedDomain != "" {
		claims["hd"] = a.HostedDomain
	}
	raw, err := json.Marshal(claims)
	if err != nil {
		f.t.Errorf("googletest: %v", err)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"access_token": "fake-access-token", "token_type": "Bearer", "expires_in": 3600, "scope": "openid email profile",
		"id_token": oidctest.SignIDToken(f.key, keyID, oidc.RS256, string(raw)),
	})
}

func oauthError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func randomString() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
