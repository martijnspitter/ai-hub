package app

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// LoginProvider signs people in to the web app through an external identity provider with the OpenID Connect
// authorization-code flow (ADR-0011): Google today, others later.
type LoginProvider interface {
	// ID is the provider id stored with login identities, e.g. domain.ProviderGoogle.
	ID() string
	// AuthURL is the provider's sign-in page for this attempt. The provider sends the S256 challenge of
	// codeVerifier (PKCE), state and nonce along.
	AuthURL(ctx context.Context, redirectURI, state, nonce, codeVerifier string) (string, error)
	// Exchange redeems the authorization code and returns the identity from the verified ID token, which must
	// carry nonce.
	Exchange(ctx context.Context, redirectURI, code, codeVerifier, nonce string) (domain.ProviderIdentity, error)
}

// DeviceLoginProvider signs people in on devices (the CLI) with the OAuth device flow (RFC 8628).
type DeviceLoginProvider interface {
	// ID is the provider id stored with login identities.
	ID() string
	// StartDevice asks the provider for a device code and the user code to show.
	StartDevice(ctx context.Context) (DeviceAuthorization, error)
	// PollDevice asks the provider once whether the person approved. Until then it fails with ErrDevicePending or
	// ErrDeviceSlowDown; it fails with ErrDeviceLoginDenied or ErrDeviceLoginExpired when that's final.
	PollDevice(ctx context.Context, deviceCode string) (domain.ProviderIdentity, error)
}

// DeviceAuthorization is a provider's answer to starting a device sign-in.
type DeviceAuthorization struct {
	DeviceCode      string // the provider's; it never leaves the hub
	UserCode        string
	VerificationURL string
	ExpiresIn       time.Duration
	Interval        time.Duration // zero: the RFC 8628 default
}

// Device flow answers from a provider that are not final.
var (
	ErrDevicePending  = errors.New("device login: authorization pending")
	ErrDeviceSlowDown = errors.New("device login: slow down")
)

// Errors of the sign-in flows.
var (
	ErrDeviceLoginDenied = kernel.Forbidden("device_login_denied", "the sign-in was declined",
		"Run `hub login` again and approve it, signed in with the right account.")
	ErrDeviceLoginExpired = kernel.NotFound("device_login_expired", "this device sign-in expired or was already used",
		"Run `hub login` again.")
	errLoginStateMismatch = kernel.Forbidden("login_state_mismatch",
		"this sign-in was started in another browser or tab, or was already used",
		"Start signing in again from the hub's sign-in page, in this browser.")
	errWebLoginExpired = kernel.Forbidden("login_expired", "this sign-in took too long or was already used",
		"Start signing in again.")
)

const (
	// webLoginTTL is how long a browser may take at the provider's sign-in page.
	webLoginTTL = 10 * time.Minute
	// defaultDeviceInterval is RFC 8628's default polling interval; slowDownStep is how much slow_down adds.
	defaultDeviceInterval = 5 * time.Second
	slowDownStep          = 5 * time.Second
	defaultDeviceToken    = "hub CLI"
)

// randomCode returns 32 random bytes, base64url: an unguessable state, nonce, PKCE verifier (43 characters, as RFC
// 7636 asks) or device code.
func randomCode() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// StartWebLogin begins a web sign-in with p. It returns the provider URL to send the browser to, and the state the
// browser must keep (in a cookie) to finish it: that binds the attempt to this browser.
func (s *Service) StartWebLogin(ctx context.Context, p LoginProvider, redirectURI string) (authURL, state string, err error) {
	now := s.clock.Now()
	if err := s.q.DeleteExpiredWebLogins(ctx, now); err != nil {
		return "", "", err
	}
	var nonce, verifier string
	for _, dst := range []*string{&state, &nonce, &verifier} {
		if *dst, err = randomCode(); err != nil {
			return "", "", err
		}
	}
	authURL, err = p.AuthURL(ctx, redirectURI, state, nonce, verifier)
	if err != nil {
		return "", "", err
	}
	err = s.q.InsertWebLogin(ctx, store.InsertWebLoginParams{
		State: state, Provider: p.ID(), Nonce: nonce, CodeVerifier: verifier, RedirectUri: redirectURI, ExpiresAt: now.Add(webLoginTTL),
	})
	if err != nil {
		return "", "", fmt.Errorf("store web login: %w", err)
	}
	return authURL, state, nil
}

// FinishWebLogin completes a web sign-in when the provider sends the browser back: state (from the provider's
// redirect) must equal browserState (from the browser's cookie), and each attempt works once.
func (s *Service) FinishWebLogin(ctx context.Context, p LoginProvider, state, browserState, code string) (store.User, error) {
	if state == "" || subtle.ConstantTimeCompare([]byte(state), []byte(browserState)) != 1 {
		return store.User{}, errLoginStateMismatch
	}
	flow, err := s.q.TakeWebLogin(ctx, state)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.User{}, errWebLoginExpired
	}
	if err != nil {
		return store.User{}, err
	}
	if flow.Provider != p.ID() || !s.clock.Now().Before(flow.ExpiresAt) {
		return store.User{}, errWebLoginExpired
	}
	id, err := p.Exchange(ctx, flow.RedirectUri, code, flow.CodeVerifier, flow.Nonce)
	if err != nil {
		return store.User{}, err
	}
	return s.SignIn(ctx, id)
}

// DeviceLogin is a device sign-in in progress, as the device sees it.
type DeviceLogin struct {
	DeviceCode      string // the hub's handle for polling; only its hash is stored
	UserCode        string
	VerificationURL string
	ExpiresAt       time.Time
	Interval        time.Duration
}

// StartDeviceLogin begins a device sign-in with p. The API token issued on approval is named tokenName.
func (s *Service) StartDeviceLogin(ctx context.Context, p DeviceLoginProvider, tokenName string) (DeviceLogin, error) {
	now := s.clock.Now()
	if err := s.q.DeleteExpiredDeviceLogins(ctx, now); err != nil {
		return DeviceLogin{}, err
	}
	auth, err := p.StartDevice(ctx)
	if err != nil {
		return DeviceLogin{}, err
	}
	code, err := randomCode()
	if err != nil {
		return DeviceLogin{}, err
	}
	interval := auth.Interval
	if interval <= 0 {
		interval = defaultDeviceInterval
	}
	if strings.TrimSpace(tokenName) == "" {
		tokenName = defaultDeviceToken
	}
	ttl := auth.ExpiresIn
	if ttl <= 0 {
		ttl = webLoginTTL
	}
	expires := now.Add(ttl)
	err = s.q.InsertDeviceLogin(ctx, store.InsertDeviceLoginParams{
		CodeHash: hashToken(code), Provider: p.ID(), ProviderDeviceCode: auth.DeviceCode, TokenName: tokenName,
		PollInterval: int32(interval / time.Second), NextPollAt: now, ExpiresAt: expires,
	})
	if err != nil {
		return DeviceLogin{}, fmt.Errorf("store device login: %w", err)
	}
	return DeviceLogin{DeviceCode: code, UserCode: auth.UserCode, VerificationURL: auth.VerificationURL, ExpiresAt: expires, Interval: interval}, nil
}

// DevicePoll is the answer to polling a device sign-in: still waiting (Pending or SlowDown, poll again after
// Interval), or signed in with a new API token.
type DevicePoll struct {
	Pending   bool
	SlowDown  bool
	Interval  time.Duration
	User      store.User
	Token     string
	ExpiresAt time.Time
}

// PollDeviceLogin asks whether the device sign-in was approved. The hub enforces the polling interval itself
// (polling faster answers SlowDown without asking the provider). On approval it signs the person in and issues an
// API token, once.
func (s *Service) PollDeviceLogin(ctx context.Context, p DeviceLoginProvider, deviceCode string) (DevicePoll, error) {
	hash := hashToken(deviceCode)
	dl, err := s.q.DeviceLoginByHash(ctx, hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return DevicePoll{}, ErrDeviceLoginExpired
	}
	if err != nil {
		return DevicePoll{}, err
	}
	now := s.clock.Now()
	if dl.Provider != p.ID() || !now.Before(dl.ExpiresAt) {
		return DevicePoll{}, s.endDeviceLogin(ctx, hash, ErrDeviceLoginExpired)
	}
	interval := time.Duration(dl.PollInterval) * time.Second
	waiting := func(slowDown bool) (DevicePoll, error) {
		if slowDown {
			interval += slowDownStep
		}
		err := s.q.UpdateDeviceLoginPoll(ctx, store.UpdateDeviceLoginPollParams{
			CodeHash: hash, PollInterval: int32(interval / time.Second), NextPollAt: now.Add(interval),
		})
		return DevicePoll{Pending: !slowDown, SlowDown: slowDown, Interval: interval}, err
	}
	if now.Before(dl.NextPollAt) {
		return waiting(true)
	}
	id, err := p.PollDevice(ctx, dl.ProviderDeviceCode)
	switch {
	case errors.Is(err, ErrDevicePending):
		return waiting(false)
	case errors.Is(err, ErrDeviceSlowDown):
		return waiting(true)
	case errors.Is(err, ErrDeviceLoginDenied), errors.Is(err, ErrDeviceLoginExpired):
		return DevicePoll{}, s.endDeviceLogin(ctx, hash, err)
	case err != nil:
		return DevicePoll{}, err
	}
	// Racing polls may both see the approval; only the one that consumes the sign-in gets a token.
	if _, err := s.q.TakeDeviceLogin(ctx, hash); errors.Is(err, pgx.ErrNoRows) {
		return DevicePoll{}, ErrDeviceLoginExpired
	} else if err != nil {
		return DevicePoll{}, err
	}
	user, err := s.SignIn(ctx, id)
	if err != nil {
		return DevicePoll{}, err
	}
	token, expires, err := s.IssueToken(ctx, user.ID, dl.TokenName)
	if err != nil {
		return DevicePoll{}, err
	}
	return DevicePoll{User: user, Token: token, ExpiresAt: expires}, nil
}

// endDeviceLogin forgets a device sign-in that can't succeed any more and returns why.
func (s *Service) endDeviceLogin(ctx context.Context, hash string, reason error) error {
	if _, err := s.q.TakeDeviceLogin(ctx, hash); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	return reason
}
