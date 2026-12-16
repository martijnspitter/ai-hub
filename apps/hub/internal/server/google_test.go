package server_test

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/google/googletest"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// startGoogleHub runs a hub whose Google sign-in talks to fake, admitting only acme.test, and returns its base URL
// (also its public URL).
func startGoogleHub(t *testing.T, dev bool, fake *googletest.Fake) string {
	t.Helper()
	return startGoogleHubAllowing(t, dev, fake, []string{"acme.test"})
}

// startGoogleHubAllowing is startGoogleHub with the environment's allowed domains (none: the database's list decides).
func startGoogleHubAllowing(t *testing.T, dev bool, fake *googletest.Fake, domains []string) string {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	base := "http://" + ln.Addr().String()
	cfg := config.Defaults()
	cfg.Dev = dev
	cfg.Database.URL = testpg.Database(t)
	cfg.DataDir = t.TempDir()
	cfg.HTTP.PublicURL = base
	cfg.Auth = config.Auth{
		Google: config.Google{
			ClientID: googletest.ClientID, ClientSecret: googletest.ClientSecret,
			DeviceClientID: googletest.DeviceClientID, DeviceClientSecret: googletest.DeviceClientSecret, Issuer: fake.URL,
		},
		AllowedDomains: domains,
	}
	s, err := server.New(ctx, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- s.Serve(ctx, ln) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
		s.Close()
	})
	return base
}

var anna = googletest.Account{Subject: "g-anna", Email: "anna@acme.test", EmailVerified: true, Name: "Anna Smith", HostedDomain: "acme.test"}

// visit is a browser following one link, sending cookies: the response, not followed further. (The hub's cookies
// are Secure outside dev mode, and Go's cookie jar keeps those off plain HTTP, so tests carry them by hand.)
func visit(t *testing.T, link string, cookies ...*http.Cookie) visited {
	t.Helper()
	c := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, link, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	return visited{StatusCode: resp.StatusCode, Header: resp.Header}
}

// visited is what a browser gets back from one request.
type visited struct {
	StatusCode int
	Header     http.Header
}

// cookieOf returns the cookie a response sets.
func cookieOf(t *testing.T, resp visited) *http.Cookie {
	t.Helper()
	c, err := http.ParseSetCookie(resp.Header.Get("Set-Cookie"))
	if err != nil {
		t.Fatalf("Set-Cookie %q: %v", resp.Header.Get("Set-Cookie"), err)
	}
	return c
}

func TestGoogleWebLogin(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	fake := googletest.New(t)
	base := startGoogleHub(t, false, fake)

	providers, _ := api(t, base, client.Credentials{}).ListLoginProvidersWithResponse(ctx)
	if providers.JSON200 == nil || len(providers.JSON200.Data) != 1 || providers.JSON200.Data[0].Id != "google" {
		t.Fatalf("providers outside dev mode: %s", providers.Body)
	}

	// "Sign in with Google": the hub sends the browser to Google, bound to it by the state cookie.
	start := visit(t, base+"/v1/auth/google/start")
	browser := cookieOf(t, start)
	toGoogle, _ := url.Parse(start.Header.Get("Location"))
	setCookie := start.Header.Get("Set-Cookie")
	if start.StatusCode != http.StatusFound || !strings.HasPrefix(toGoogle.String(), fake.URL+"/auth?") {
		t.Fatalf("start: %d %s", start.StatusCode, toGoogle)
	}
	for _, want := range []string{"hub_login_state=" + toGoogle.Query().Get("state"), "Path=/v1/auth/google", "Max-Age=600", "HttpOnly", "SameSite=Lax", "Secure"} {
		if !strings.Contains(setCookie, want) {
			t.Fatalf("state cookie %q lacks %q", setCookie, want)
		}
	}
	if q := toGoogle.Query(); q.Get("redirect_uri") != base+"/v1/auth/google/callback" || q.Get("code_challenge_method") != "S256" || q.Get("client_id") != googletest.ClientID {
		t.Fatalf("authorization request: %v", q)
	}

	// Google sends the browser back with a code.
	fake.SignInAs(anna)
	back := visit(t, toGoogle.String())
	callback := back.Header.Get("Location")
	if !strings.HasPrefix(callback, base+"/v1/auth/google/callback?") {
		t.Fatalf("back from Google: %d %s", back.StatusCode, callback)
	}

	// Someone else's browser can't finish Anna's sign-in (login CSRF): no state cookie there.
	if r := visit(t, callback); r.Header.Get("Location") != "/?login_error=login_state_mismatch" {
		t.Fatalf("callback in another browser: %d %s", r.StatusCode, r.Header.Get("Location"))
	}

	done := visit(t, callback, browser)
	if done.StatusCode != http.StatusFound || done.Header.Get("Location") != "/" {
		t.Fatalf("callback: %d %s", done.StatusCode, done.Header.Get("Location"))
	}
	session := done.Header.Get("Set-Cookie")
	for _, want := range []string{"hub_session=hubt_", "Path=/v1", "HttpOnly", "SameSite=Lax", "Secure"} {
		if !strings.Contains(session, want) {
			t.Fatalf("session cookie %q lacks %q", session, want)
		}
	}
	cookie := cookieOf(t, done)
	web := api(t, base, client.Credentials{})
	me, _ := web.GetMeWithResponse(ctx, &client.GetMeParams{}, func(_ context.Context, req *http.Request) error {
		req.AddCookie(cookie)
		return nil
	})
	if me.JSON200 == nil || me.JSON200.User.Email != "anna@acme.test" || me.JSON200.User.Role != client.Admin || me.JSON200.Agent.Handle != "anna/agent" {
		t.Fatalf("get_me with the Google session: %d %s", me.StatusCode(), me.Body)
	}

	// The callback can't be replayed.
	if r := visit(t, callback, browser); r.Header.Get("Location") != "/?login_error=login_expired" {
		t.Fatalf("replayed callback: %s", r.Header.Get("Location"))
	}

	// Failures a person can act on come back to the web app as a problem code.
	signInAs := func(a *googletest.Account) string {
		start := visit(t, base+"/v1/auth/google/start")
		if a != nil {
			fake.SignInAs(*a)
		}
		callback := visit(t, start.Header.Get("Location")).Header.Get("Location")
		return visit(t, callback, cookieOf(t, start)).Header.Get("Location")
	}
	if got := signInAs(&googletest.Account{Subject: "g-eve", Email: "eve@evil.test", EmailVerified: true}); got != "/?login_error=sign_in_not_allowed" {
		t.Fatalf("not allowed: %s", got)
	}
	if got := signInAs(&googletest.Account{Subject: "g-bob", Email: "bob@acme.test"}); got != "/?login_error=email_not_verified" {
		t.Fatalf("unverified: %s", got)
	}
}

func TestGoogleWebLoginCancelledAtGoogle(t *testing.T) {
	t.Parallel()
	fake := googletest.New(t)
	base := startGoogleHub(t, false, fake)
	start := visit(t, base+"/v1/auth/google/start")
	callback := visit(t, start.Header.Get("Location")).Header.Get("Location") // nobody signed in at Google: access_denied
	if r := visit(t, callback, cookieOf(t, start)); r.Header.Get("Location") != "/?login_error=google_sign_in_cancelled" {
		t.Fatalf("cancelled: %s", r.Header.Get("Location"))
	}
}

func TestGoogleWebLoginInDevModeComesBackToTheHostItStartedOn(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	fake := googletest.New(t)
	base := startGoogleHub(t, true, fake)
	providers, _ := api(t, base, client.Credentials{}).ListLoginProvidersWithResponse(ctx)
	// With Google configured, dev login (email only) is off unless HUB_DEV_LOGIN=true.
	if providers.JSON200 == nil || len(providers.JSON200.Data) != 1 || providers.JSON200.Data[0].Id != "google" {
		t.Fatalf("providers in dev mode with Google: %s", providers.Body)
	}
	dev, _ := api(t, base, client.Credentials{}).CreateDevTokenWithResponse(ctx, client.DevTokenRequest{Email: "anna@acme.test"})
	if dev.StatusCode() != 404 || dev.ApplicationproblemJSONDefault.Code != "dev_login_disabled" {
		t.Fatalf("dev login must be off next to Google: %d %s", dev.StatusCode(), dev.Body)
	}
	localhost := strings.Replace(base, "127.0.0.1", "localhost", 1)
	start := visit(t, localhost+"/v1/auth/google/start")
	toGoogle, _ := url.Parse(start.Header.Get("Location"))
	if got := toGoogle.Query().Get("redirect_uri"); got != localhost+"/v1/auth/google/callback" {
		t.Fatalf("redirect_uri = %q", got)
	}
	if strings.Contains(start.Header.Get("Set-Cookie"), "Secure") {
		t.Fatalf("dev mode serves plain HTTP: %s", start.Header.Get("Set-Cookie"))
	}
}

func TestGoogleDeviceLogin(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	fake := googletest.New(t)
	base := startGoogleHub(t, false, fake)
	anon := api(t, base, client.Credentials{})

	started, err := anon.StartDeviceLoginWithResponse(ctx, client.DeviceLoginRequest{TokenName: ptr("hub CLI on anna-mbp")})
	if err != nil || started.JSON201 == nil {
		t.Fatalf("start_device_login: %v %s", err, started.Body)
	}
	dl := started.JSON201
	if dl.UserCode == "" || dl.VerificationUrl != fake.URL+"/device" || dl.Interval != 1 || !dl.ExpiresAt.After(time.Now()) {
		t.Fatalf("device login: %+v", dl)
	}
	poll := func() *client.PollDeviceLoginResponse {
		t.Helper()
		resp, err := anon.PollDeviceLoginWithResponse(ctx, client.DeviceLoginPoll{DeviceCode: dl.DeviceCode})
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}
	if p := poll(); p.JSON202 == nil || p.JSON202.Status != client.Pending {
		t.Fatalf("before approval: %d %s", p.StatusCode(), p.Body)
	}

	fake.ApproveDevice(dl.UserCode, anna)
	time.Sleep(time.Duration(dl.Interval)*time.Second + 100*time.Millisecond)
	p := poll()
	if p.JSON201 == nil || p.JSON201.Me.User.Email != "anna@acme.test" || !strings.HasPrefix(p.JSON201.Token, "hubt_") {
		t.Fatalf("approved: %d %s", p.StatusCode(), p.Body)
	}
	me, _ := api(t, base, client.Credentials{Token: p.JSON201.Token}).GetMeWithResponse(ctx, &client.GetMeParams{})
	if me.JSON200 == nil || me.JSON200.ActingAs.Handle != "anna" || me.JSON200.Via == nil || *me.JSON200.Via.Credential != client.ViaCredentialPerson {
		t.Fatalf("get_me with the device token: %s", me.Body)
	}
	if again := poll(); again.StatusCode() != http.StatusNotFound || again.ApplicationproblemJSONDefault.Code != "device_login_expired" {
		t.Fatalf("poll after approval: %d %s", again.StatusCode(), again.Body)
	}
}

func TestGoogleLoginIsOffWithoutAClient(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anon := api(t, base, client.Credentials{})
	if r, _ := anon.StartDeviceLoginWithResponse(ctx, client.DeviceLoginRequest{}); r.StatusCode() != 404 || r.ApplicationproblemJSONDefault.Code != "device_login_disabled" {
		t.Fatalf("start_device_login: %d %s", r.StatusCode(), r.Body)
	}
	if r := visit(t, base+"/v1/auth/google/start"); r.StatusCode != http.StatusNotFound {
		t.Fatalf("start_google_login: %d", r.StatusCode)
	}
}
