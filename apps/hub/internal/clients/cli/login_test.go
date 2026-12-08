package cli

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
)

// smallPool keeps each test hub to a few Postgres connections: tests run in parallel, one hub each, and the shared
// Postgres refuses more than 100 connections in all (the default pool is one per CPU).
const smallPool = "&pool_max_conns=4"

func startHub(t *testing.T) string {
	t.Helper()
	cfg := config.Defaults()
	cfg.Dev = true
	cfg.Database.URL = testpg.Database(t) + smallPool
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

func TestLoginWhoamiLogout(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	setenv(t, "HUB_CONFIG_DIR", dir)
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")

	code, out, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna")
	if code != ExitOK || !strings.Contains(out, "Signed in") || !strings.Contains(out, "@anna/agent") {
		t.Fatalf("login: %d %q %q", code, out, errOut)
	}
	info, err := os.Stat(filepath.Join(dir, "credentials.json"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("credentials file: %v %v", err, info)
	}

	code, out, _ = run(t, "whoami")
	if code != ExitOK || !strings.HasPrefix(out, "Anna (@anna)") {
		t.Fatalf("whoami: %d %q", code, out)
	}

	setenv(t, "HUB_HARNESS", "claude-code")
	code, out, _ = run(t, "whoami", "--json")
	var me struct {
		ActingAs struct{ Handle string } `json:"acting_as"`
		Via      struct{ Credential, Harness string }
	}
	if code != ExitOK || json.Unmarshal([]byte(out), &me) != nil || me.ActingAs.Handle != "anna" || me.Via.Harness != "claude-code" ||
		me.Via.Credential != "person" {
		t.Fatalf("whoami --json: %d %q", code, out)
	}
	setenv(t, "HUB_HARNESS", "")

	if code, out, _ = run(t, "logout"); code != ExitOK || !strings.Contains(out, "Signed out") {
		t.Fatalf("logout: %d %q", code, out)
	}
	code, _, errOut = run(t, "whoami")
	if code != ExitUnauthenticated || !strings.Contains(errOut, "hub login") {
		t.Fatalf("whoami after logout: %d %q", code, errOut)
	}
}

func TestUnreachableHubHasItsOwnExitCode(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	code, _, errOut := run(t, "whoami", "--server", "http://127.0.0.1:9")
	if code != ExitUnavailable || !strings.Contains(errOut, "hint:") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
}
