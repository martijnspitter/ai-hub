package command

import (
	"bytes"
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
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/exitcode"
)

// testSystem fakes the terminal; interactive says whether stdin counts as a person's terminal.
func testSystem(interactive bool) system {
	return system{interactive: func(io.Reader) bool { return interactive }}
}

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := runWith(context.Background(), testSystem(false), args, strings.NewReader(""), &out, &errOut)
	return code, out.String(), errOut.String()
}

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

func startHub(t *testing.T) string {
	t.Helper()
	cfg := config.Defaults()
	cfg.Dev = true
	cfg.Database.URL = testpg.Database(t)
	cfg.DataDir = t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	s, err := server.New(ctx, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", "127.0.0.1:0")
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
	return "http://" + ln.Addr().String()
}

func TestHealthcheckSucceedsOnlyForAReadyHub(t *testing.T) {
	hub := startHub(t)
	if code, _, errOut := run(t, "healthcheck", "--url", hub+"/readyz"); code != exitcode.OK {
		t.Fatalf("ready hub: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "healthcheck", "--url", "http://127.0.0.1:1/readyz"); code != exitcode.Error || !strings.Contains(errOut, "not ready") {
		t.Fatalf("no hub: %d %q", code, errOut)
	}
}

func TestServeWithInvalidConfigExitsWithConfigCode(t *testing.T) {
	t.Setenv("HUB_DATABASE_URL", "")
	code, _, errOut := run(t, "serve", "--dev", "--addr", "0.0.0.0:8080")
	if code != exitcode.Config {
		t.Fatalf("exit code = %d, want %d (stderr %q)", code, exitcode.Config, errOut)
	}
	for _, want := range []string{"database.url is required", "dev mode refuses", "hint:"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("stderr missing %q: %q", want, errOut)
		}
	}
}

func TestVersionShowsReleaseAndAPIVersion(t *testing.T) {
	code, out, _ := run(t, "version")
	if code != exitcode.OK || !strings.HasPrefix(out, "hub-server ") || !strings.Contains(out, "(API ") {
		t.Fatalf("version: code %d, output %q", code, out)
	}
	code, out, _ = run(t, "version", "--json")
	if code != exitcode.OK || !strings.Contains(out, `"version"`) || !strings.Contains(out, `"api_version":"`) {
		t.Fatalf("version --json: code %d, output %q", code, out)
	}
}
