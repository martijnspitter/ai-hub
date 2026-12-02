package cli

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/client"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/pibridge"
)

// hub daemon runs with the agent's token only, never with the owner's sign-in (ADR-0027).
func TestDaemonRunsOnlyWithAnAgentToken(t *testing.T) {
	t.Setenv("HUB_CONFIG_DIR", t.TempDir())
	t.Setenv("HUB_SERVER", startHub(t))
	t.Setenv("HUB_TOKEN", "")
	t.Setenv("HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	harness, err := exec.LookPath("true") // stands in for the harness; nothing arrives, so it never runs
	if err != nil {
		t.Skip("no true(1) on this system")
	}
	agentToken := mintAgentToken(t)
	bridge := filepath.Join("..", "..", "..", "..", "packages", "pi-hub-bridge")

	if code, _, errOut := run(t, "daemon", "--harness-bin", harness, "--pi-bridge", bridge); code != ExitUnauthenticated || !strings.Contains(errOut, "hub agent token") {
		t.Fatalf("daemon on the owner's sign-in: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "daemon", "--harness", "codex"); code != ExitUsage || !strings.Contains(errOut, "claude-code, pi") {
		t.Fatalf("daemon with an unknown harness: %d %q", code, errOut)
	}
	// A missing harness value takes the next flag; that used to end in `unknown command "./…"`.
	if code, _, errOut := run(t, "daemon", "--harness", "--pi-bridge", bridge); code != ExitUsage || !strings.Contains(errOut, "--harness needs claude-code or pi") {
		t.Fatalf("daemon --harness without a value: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "daemon", "--harness-bin", "/nonexistent/pi", "--pi-bridge", bridge); code != ExitConfig {
		t.Fatalf("daemon without its harness: %d %q", code, errOut)
	}
	// pi without a bridge that has the hub tools doesn't start: no falling back to bash (#127).
	if code, _, errOut := run(t, "daemon", "--harness-bin", harness, "--pi-bridge", t.TempDir()); code != ExitConfig ||
		!strings.Contains(errOut, "hub tools") || !strings.Contains(errOut, "leave out --pi-bridge") {
		t.Fatalf("daemon --harness pi without the bridge: %d %q", code, errOut)
	}

	t.Setenv("HUB_TOKEN", agentToken)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var out, errOut bytes.Buffer
	if code := RunContext(ctx, []string{"daemon", "--harness", "claude-code", "--harness-bin", harness}, strings.NewReader(""), &out, &errOut); code != ExitOK ||
		!strings.Contains(errOut.String(), "hub daemon running") || strings.Contains(errOut.String(), agentToken) {
		t.Fatalf("daemon with an agent token: %d %q", code, errOut.String())
	}
}

// hub daemon --harness pi needs no flag: it loads the bridge the hub carries, extracted (#142); --pi-bridge loads
// another one.
func TestDaemonLoadsTheBridgeTheHubCarries(t *testing.T) {
	t.Setenv("HUB_CONFIG_DIR", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("HUB_SERVER", startHub(t))
	t.Setenv("HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	harness, err := exec.LookPath("true") // stands in for pi; nothing arrives, so it never runs
	if err != nil {
		t.Skip("no true(1) on this system")
	}
	t.Setenv("HUB_TOKEN", mintAgentToken(t))
	hash, err := pibridge.Hash(pibridge.Files())
	if err != nil {
		t.Fatal(err)
	}
	checkout, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "packages", "pi-hub-bridge"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, filepath.Join(os.Getenv("XDG_DATA_HOME"), "ai-hub", "pi-hub-bridge", hash)},
		{[]string{"--pi-bridge", checkout}, checkout},
	} {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		var out, errOut bytes.Buffer
		code := RunContext(ctx, append([]string{"daemon", "--harness", "pi", "--harness-bin", harness}, tc.args...), strings.NewReader(""), &out, &errOut)
		cancel()
		if code != ExitOK || !strings.Contains(errOut.String(), "pi_bridge="+tc.want+"\n") {
			t.Errorf("daemon %v: %d, want pi_bridge=%s in %q", tc.args, code, tc.want, errOut.String())
		}
	}
}

// hub sessions lists the agent's thread sessions; restart ends one, so the next wake-up starts a new session.
func TestSessionsListsAndRestartsThreadSessions(t *testing.T) {
	ctx := context.Background()
	t.Setenv("HUB_CONFIG_DIR", t.TempDir())
	t.Setenv("HUB_SERVER", startHub(t))
	t.Setenv("HUB_TOKEN", "")
	t.Setenv("HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	if code, _, errOut := run(t, "channels", "create", "dev"); code != ExitOK {
		t.Fatalf("create: %s", errOut)
	}
	code, out, errOut := run(t, "post", "dev", "@anna/agent what does the migration do?")
	if code != ExitOK {
		t.Fatalf("post: %s", errOut)
	}
	thread := threadID.FindString(out)
	t.Setenv("HUB_TOKEN", mintAgentToken(t))
	started, _ := agentClient(t).StartThreadSessionWithResponse(ctx, &client.StartThreadSessionParams{IdempotencyKey: "start-1"},
		client.StartThreadSessionRequest{
			ThreadId: thread, Harness: "claude-code", ResumeId: "3f0c2a8e-6b1d-4c57-9a2e-0d4b7e1f5c93",
			Mode: client.WakeModeTalk, Holder: "hub-daemon@laptop/1",
		})
	if started.JSON201 == nil {
		t.Fatalf("start_thread_session: %s", started.Body)
	}
	holder := "hub-daemon@laptop/1"
	if r, _ := agentClient(t).ReleaseThreadSessionWithResponse(ctx, started.JSON201.Id, &client.ReleaseThreadSessionParams{IdempotencyKey: "release-1"},
		client.ReleaseThreadSessionRequest{Holder: &holder, State: client.ReleaseThreadSessionStateIdle}); r.JSON200 == nil {
		t.Fatalf("release_thread_session: %s", r.Body)
	}
	t.Setenv("HUB_TOKEN", "") // the owner, signed in

	if code, out, _ := run(t, "sessions"); code != ExitOK || !strings.Contains(out, started.JSON201.Id+" · thread "+thread+" · claude-code talk · idle") {
		t.Fatalf("sessions: %d %q", code, out)
	}
	if code, out, _ := run(t, "sessions", "restart", thread); code != ExitOK || !strings.Contains(out, "Ended session "+started.JSON201.Id) {
		t.Fatalf("sessions restart: %d %q", code, out)
	}
	if code, out, _ := run(t, "sessions", "--thread", thread); code != ExitOK || out != "No thread sessions.\n" {
		t.Fatalf("sessions after the restart: %d %q", code, out)
	}
	if code, out, _ := run(t, "sessions", "--all"); code != ExitOK || !strings.Contains(out, "· ended ·") {
		t.Fatalf("sessions --all: %d %q", code, out)
	}
	if code, _, errOut := run(t, "sessions", "restart", thread); code != ExitNotFound {
		t.Fatalf("restarting a thread without a session: %d %q", code, errOut)
	}
}
