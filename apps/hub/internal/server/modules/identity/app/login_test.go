package app_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/google"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/google/googletest"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
)

// clock is a test clock that only moves when told to.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

type loginFixture struct {
	svc    *app.Service
	fake   *googletest.Fake
	google *google.Provider
	clock  *clock
	events func() []string
}

func setupLogin(t *testing.T, opts ...app.Option) loginFixture {
	t.Helper()
	ctx := context.Background()
	pool, err := db.Open(ctx, testpg.Database(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool, slog.New(slog.NewTextHandler(io.Discard, nil))); err != nil {
		t.Fatal(err)
	}
	c := &clock{now: time.Now().UTC()}
	fake := googletest.New(t)
	provider := google.New(google.Config{
		ClientID: googletest.ClientID, ClientSecret: googletest.ClientSecret,
		DeviceClientID: googletest.DeviceClientID, DeviceClientSecret: googletest.DeviceClientSecret, Issuer: fake.URL,
	}, nil)
	events := func() []string {
		rows, err := pool.Query(ctx, "SELECT type FROM events ORDER BY seq")
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var typ string
			if err := rows.Scan(&typ); err != nil {
				t.Fatal(err)
			}
			out = append(out, typ)
		}
		return out
	}
	svc := app.New(eventstore.New(pool, eventstore.Options{Projectors: store.Projectors()}), pool, c, opts...)
	return loginFixture{svc: svc, fake: fake, google: provider, clock: c, events: events}
}

const callback = "http://hub.test/v1/auth/google/callback"

var anna = googletest.Account{Subject: "g-anna", Email: "Anna@acme.test", EmailVerified: true, Name: "Anna Smith", HostedDomain: "acme.test"}

// browse plays the browser at Google: it follows authURL and returns the code and state Google sends back.
func browse(t *testing.T, authURL string) (code, state string) {
	t.Helper()
	noFollow := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, authURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := noFollow.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	back, err := url.Parse(resp.Header.Get("Location"))
	if resp.StatusCode != http.StatusFound || err != nil {
		t.Fatalf("authorization: %d %v", resp.StatusCode, err)
	}
	return back.Query().Get("code"), back.Query().Get("state")
}

func TestWebLoginWithGoogle(t *testing.T) {
	ctx := context.Background()
	f := setupLogin(t)
	f.fake.SignInAs(anna)

	authURL, state, err := f.svc.StartWebLogin(ctx, f.google, callback)
	if err != nil {
		t.Fatal(err)
	}
	authCode, returned := browse(t, authURL)
	sent := f.fake.Authorizations()[0]
	if returned != state || sent.Get("code_challenge_method") != "S256" || sent.Get("redirect_uri") != callback ||
		sent.Get("nonce") == "" || sent.Get("nonce") == state || len(state) < 43 {
		t.Fatalf("authorization request: %v (state %q)", sent, state)
	}

	user, err := f.svc.FinishWebLogin(ctx, f.google, returned, state, authCode)
	if err != nil {
		t.Fatal(err)
	}
	if user.Email != "anna@acme.test" || user.Handle != "anna" || user.DisplayName != "Anna Smith" || user.Role != domain.RoleAdmin {
		t.Fatalf("first Google user: %+v", user)
	}

	// Each attempt works once.
	if _, err := f.svc.FinishWebLogin(ctx, f.google, returned, state, authCode); code(err) != "login_expired" {
		t.Fatalf("replayed state: %v", err)
	}
}

func TestWebLoginChecksStateExpiryAndNonce(t *testing.T) {
	ctx := context.Background()
	f := setupLogin(t)
	f.fake.SignInAs(anna)
	start := func() (code, state string) {
		authURL, state, err := f.svc.StartWebLogin(ctx, f.google, callback)
		if err != nil {
			t.Fatal(err)
		}
		code, _ = browse(t, authURL)
		return code, state
	}

	// Finished in another browser (the cookie doesn't match) or without state: login CSRF.
	c, state := start()
	for _, browser := range []string{"", "someone-elses-state"} {
		if _, err := f.svc.FinishWebLogin(ctx, f.google, state, browser, c); code(err) != "login_state_mismatch" {
			t.Fatalf("browser state %q: %v", browser, err)
		}
	}
	if _, err := f.svc.FinishWebLogin(ctx, f.google, "", "", c); code(err) != "login_state_mismatch" {
		t.Fatalf("no state: %v", err)
	}

	// Too slow.
	c, state = start()
	f.clock.advance(11 * time.Minute)
	if _, err := f.svc.FinishWebLogin(ctx, f.google, state, state, c); code(err) != "login_expired" {
		t.Fatalf("expired: %v", err)
	}

	// An ID token with another nonce (a replayed token) is rejected.
	f.fake.TamperNonce = true
	c, state = start()
	if _, err := f.svc.FinishWebLogin(ctx, f.google, state, state, c); code(err) != "google_sign_in_failed" {
		t.Fatalf("tampered nonce: %v", err)
	}
	f.fake.TamperNonce = false

	// A code Google doesn't know (or one exchanged without the right PKCE verifier) is rejected by Google.
	_, state = start()
	if _, err := f.svc.FinishWebLogin(ctx, f.google, state, state, "forged-code"); code(err) != "google_sign_in_failed" {
		t.Fatalf("forged code: %v", err)
	}
	if got := f.events(); len(got) != 0 {
		t.Fatalf("failed sign-ins wrote events: %v", got)
	}
}

func TestUnverifiedGoogleEmailIsRejected(t *testing.T) {
	ctx := context.Background()
	f := setupLogin(t)
	f.fake.SignInAs(googletest.Account{Subject: "g-eve", Email: "eve@acme.test", EmailVerified: false})
	authURL, state, err := f.svc.StartWebLogin(ctx, f.google, callback)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := browse(t, authURL)
	if _, err := f.svc.FinishWebLogin(ctx, f.google, state, state, c); code(err) != "email_not_verified" {
		t.Fatalf("unverified email: %v", err)
	}
}

func TestGoogleLoginLinksToThePersonWithThatVerifiedEmail(t *testing.T) {
	ctx := context.Background()
	f := setupLogin(t)
	// Anna joined with dev login first (as the owner did on the dev hub).
	dev, err := f.svc.SignIn(ctx, domain.ProviderIdentity{Provider: domain.ProviderDev, Subject: "anna@acme.test", Email: "anna@acme.test", EmailVerified: true, DisplayName: "Anna"})
	if err != nil {
		t.Fatal(err)
	}

	f.fake.SignInAs(anna)
	for range 2 {
		authURL, state, err := f.svc.StartWebLogin(ctx, f.google, callback)
		if err != nil {
			t.Fatal(err)
		}
		c, _ := browse(t, authURL)
		user, err := f.svc.FinishWebLogin(ctx, f.google, state, state, c)
		if err != nil || user.ID != dev.ID || user.Handle != "anna" {
			t.Fatalf("Google sign-in: %v, %+v, want %s", err, user, dev.ID)
		}
	}
	want := []string{domain.TypeUserJoined, domain.TypeAgentRegistered, domain.TypeLoginLinked}
	if got := f.events(); len(got) != len(want) || got[2] != want[2] {
		t.Fatalf("events = %v, want %v (linked once)", got, want)
	}

	// And back: dev login with the same email is still the same person.
	again, err := f.svc.SignIn(ctx, domain.ProviderIdentity{Provider: domain.ProviderDev, Subject: "anna@acme.test", Email: "anna@acme.test", EmailVerified: true})
	if err != nil || again.ID != dev.ID {
		t.Fatalf("dev login after linking: %v %s", err, again.ID)
	}
}

func TestAllowListAndFirstGoogleUserIsAdmin(t *testing.T) {
	ctx := context.Background()
	f := setupLogin(t, app.WithAllowList(domain.AllowList{Domains: []string{"acme.test"}, Emails: []string{"bob@partner.test"}}))
	signIn := func(a googletest.Account) error {
		f.fake.SignInAs(a)
		authURL, state, err := f.svc.StartWebLogin(ctx, f.google, callback)
		if err != nil {
			t.Fatal(err)
		}
		c, _ := browse(t, authURL)
		_, err = f.svc.FinishWebLogin(ctx, f.google, state, state, c)
		return err
	}
	if err := signIn(googletest.Account{Subject: "g-eve", Email: "eve@evil.test", EmailVerified: true}); code(err) != "sign_in_not_allowed" {
		t.Fatalf("other domain: %v", err)
	}
	if err := signIn(anna); err != nil {
		t.Fatalf("allowed domain: %v", err)
	}
	if err := signIn(googletest.Account{Subject: "g-bob", Email: "bob@partner.test", EmailVerified: true}); err != nil {
		t.Fatalf("allowed email: %v", err)
	}
	users, _, err := f.svc.ListUsers(ctx, "", 10)
	if err != nil || len(users) != 2 || users[0].Role != domain.RoleAdmin || users[1].Role != domain.RoleMember {
		t.Fatalf("users: %v %+v", err, users)
	}
	// Dev login isn't restricted: it has no real authentication anyway.
	if _, err := f.svc.SignIn(ctx, domain.ProviderIdentity{Provider: domain.ProviderDev, Subject: "eve@evil.test", Email: "eve@evil.test", EmailVerified: true}); err != nil {
		t.Fatalf("dev login: %v", err)
	}
}

func TestDeviceLoginPendingSlowDownApproved(t *testing.T) {
	ctx := context.Background()
	f := setupLogin(t)
	dl, err := f.svc.StartDeviceLogin(ctx, f.google, "hub CLI on anna-mbp")
	if err != nil {
		t.Fatal(err)
	}
	if dl.UserCode == "" || dl.VerificationURL != f.fake.URL+"/device" || dl.Interval != time.Second || len(dl.DeviceCode) < 43 {
		t.Fatalf("device login: %+v", dl)
	}
	poll := func() app.DevicePoll {
		t.Helper()
		p, err := f.svc.PollDeviceLogin(ctx, f.google, dl.DeviceCode)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}

	if p := poll(); !p.Pending || p.Interval != time.Second {
		t.Fatalf("before approval: %+v", p)
	}
	// Polling before the interval has passed: the hub says slow down without asking Google.
	if p := poll(); !p.SlowDown || p.Interval != 6*time.Second {
		t.Fatalf("too fast: %+v", p)
	}
	f.clock.advance(6 * time.Second)
	// Google says slow down.
	f.fake.SlowDownDevice(dl.UserCode)
	if p := poll(); !p.SlowDown || p.Interval != 11*time.Second {
		t.Fatalf("Google's slow_down: %+v", p)
	}
	f.clock.advance(11 * time.Second)
	f.fake.ApproveDevice(dl.UserCode, anna)
	p := poll()
	if p.Token == "" || p.User.Email != "anna@acme.test" || p.User.Role != domain.RoleAdmin {
		t.Fatalf("approved: %+v", p)
	}
	if a, err := f.svc.Authenticate(ctx, p.Token, "", "", ""); err != nil || a.ID != p.User.ID || a.Credential != auth.CredentialPerson {
		t.Fatalf("issued token: %v %+v", err, a)
	}
	// The sign-in is used up.
	if _, err := f.svc.PollDeviceLogin(ctx, f.google, dl.DeviceCode); code(err) != "device_login_expired" {
		t.Fatalf("poll after approval: %v", err)
	}
}

func TestDeviceLoginDeniedExpiredUnknown(t *testing.T) {
	ctx := context.Background()
	f := setupLogin(t)
	start := func() app.DeviceLogin {
		dl, err := f.svc.StartDeviceLogin(ctx, f.google, "")
		if err != nil {
			t.Fatal(err)
		}
		return dl
	}

	denied := start()
	f.fake.DenyDevice(denied.UserCode)
	if _, err := f.svc.PollDeviceLogin(ctx, f.google, denied.DeviceCode); code(err) != "device_login_denied" {
		t.Fatalf("denied: %v", err)
	}
	if _, err := f.svc.PollDeviceLogin(ctx, f.google, denied.DeviceCode); code(err) != "device_login_expired" {
		t.Fatalf("denied, polled again: %v", err)
	}

	expired := start()
	f.fake.ExpireDevice(expired.UserCode)
	if _, err := f.svc.PollDeviceLogin(ctx, f.google, expired.DeviceCode); code(err) != "device_login_expired" {
		t.Fatalf("expired at Google: %v", err)
	}

	late := start()
	f.clock.advance(31 * time.Minute)
	if _, err := f.svc.PollDeviceLogin(ctx, f.google, late.DeviceCode); code(err) != "device_login_expired" {
		t.Fatalf("expired at the hub: %v", err)
	}

	if _, err := f.svc.PollDeviceLogin(ctx, f.google, "made-up"); code(err) != "device_login_expired" {
		t.Fatalf("unknown code: %v", err)
	}

	unverified := start()
	f.fake.ApproveDevice(unverified.UserCode, googletest.Account{Subject: "g-eve", Email: "eve@acme.test"})
	if _, err := f.svc.PollDeviceLogin(ctx, f.google, unverified.DeviceCode); code(err) != "email_not_verified" {
		t.Fatalf("unverified: %v", err)
	}
}
