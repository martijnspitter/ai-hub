package cli

import (
	"context"
	"io"
	"log/slog"
	"net"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/google/googletest"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
)

// startGoogleHub runs a hub that is not in dev mode, with Google sign-in against fake, admitting acme.test.
func startGoogleHub(t *testing.T, fake *googletest.Fake) string {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.Database.URL = testpg.Database(t)
	cfg.DataDir = t.TempDir()
	cfg.HTTP.PublicURL = "http://" + ln.Addr().String()
	cfg.Auth = config.Auth{
		Google: config.Google{
			ClientID: googletest.ClientID, ClientSecret: googletest.ClientSecret,
			DeviceClientID: googletest.DeviceClientID, DeviceClientSecret: googletest.DeviceClientSecret, Issuer: fake.URL,
		},
		AllowedDomains: []string{"acme.test"},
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
	return cfg.HTTP.PublicURL
}

func TestLoginWithGoogleDeviceFlow(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_TOKEN", "")
	fake := googletest.New(t)
	setenv(t, "HUB_SERVER", startGoogleHub(t, fake))
	fake.ApproveDevicesAs(googletest.Account{Subject: "g-anna", Email: "anna@acme.test", EmailVerified: true, Name: "Anna Smith"})

	code, out, errOut := run(t, "login", "--no-browser")
	if code != ExitOK || !strings.Contains(out, fake.URL+"/device") || !strings.Contains(out, "enter the code") ||
		!strings.Contains(out, "Signed in") || !strings.Contains(out, "@anna/agent") {
		t.Fatalf("login: %d %q %q", code, out, errOut)
	}
	if code, out, _ = run(t, "whoami"); code != ExitOK || !strings.HasPrefix(out, "Anna Smith (@anna)") {
		t.Fatalf("whoami: %d %q", code, out)
	}

	// Signing in again works even though the stored token was revoked meanwhile; --json keeps stdout for the result.
	if code, _, _ = run(t, "logout"); code != ExitOK {
		t.Fatalf("logout: %d", code)
	}
	code, out, errOut = run(t, "login", "--no-browser", "--json")
	if code != ExitOK || !strings.HasPrefix(out, "{") || !strings.Contains(out, `"handle":"anna"`) || !strings.Contains(errOut, "enter the code") {
		t.Fatalf("login --json: %d %q %q", code, out, errOut)
	}

	// Someone outside the allow-list is told why, with a hint.
	fake.ApproveDevicesAs(googletest.Account{Subject: "g-eve", Email: "eve@evil.test", EmailVerified: true})
	code, _, errOut = run(t, "login", "--no-browser")
	if code != ExitForbidden || !strings.Contains(errOut, "sign_in_not_allowed") || !strings.Contains(errOut, "hint: Sign in with an account from acme.test") {
		t.Fatalf("not allowed: %d %q", code, errOut)
	}
}

func TestLoginWithGoogleOnADevHubWithoutGoogle(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	code, _, errOut := run(t, "login", "--google", "--no-browser")
	if code != ExitNotFound || !strings.Contains(errOut, "device_login_disabled") || !strings.Contains(errOut, "HUB_GOOGLE_DEVICE_CLIENT_ID") {
		t.Fatalf("login --google: %d %q", code, errOut)
	}
}
