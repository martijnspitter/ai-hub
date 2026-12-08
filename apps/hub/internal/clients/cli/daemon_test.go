package cli

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// hub daemon runs with the agent's token only, never with the owner's sign-in (ADR-0027).
func TestDaemonRunsOnlyWithAnAgentToken(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	harness, err := exec.LookPath("true") // stands in for the harness; nothing arrives, so it never runs
	if err != nil {
		t.Skip("no true(1) on this system")
	}
	agentToken := mintAgentToken(t)

	if code, _, errOut := run(t, "daemon", "--harness-bin", harness); code != ExitUnauthenticated || !strings.Contains(errOut, "hub agent token") {
		t.Fatalf("daemon on the owner's sign-in: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "daemon", "--harness", "codex"); code != ExitUsage || !strings.Contains(errOut, "claude-code, pi") {
		t.Fatalf("daemon with an unknown harness: %d %q", code, errOut)
	}
	// A missing harness value takes the next flag; that used to end in `unknown command "./…"`.
	if code, _, errOut := run(t, "daemon", "--harness", "--workdir", "."); code != ExitUsage || !strings.Contains(errOut, "--harness needs claude-code or pi") {
		t.Fatalf("daemon --harness without a value: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "daemon", "--harness-bin", "/nonexistent/pi"); code != ExitConfig {
		t.Fatalf("daemon without its harness: %d %q", code, errOut)
	}
	// No live sessions compete for the inbox any more, so there is no --min-age (ADR-0029).
	if code, _, errOut := run(t, "daemon", "--harness-bin", harness, "--min-age", "0"); code != ExitUsage {
		t.Fatalf("daemon --min-age: %d %q", code, errOut)
	}

	setenv(t, "HUB_TOKEN", agentToken)
	// The daemon runs until its context ends. A fixed one-second deadline also cut its first
	// request (/v1/me) short when parallel tests loaded the machine; stop it once it says it runs.
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	var out, errOut syncBuffer
	go func() {
		for ctx.Err() == nil && !strings.Contains(errOut.String(), "hub daemon running") {
			time.Sleep(10 * time.Millisecond)
		}
		cancel()
	}()
	if code := runWith(ctx, testSystem(t, false), []string{"daemon", "--harness", "claude-code", "--harness-bin", harness}, strings.NewReader(""), &out, &errOut); code != ExitOK ||
		!strings.Contains(errOut.String(), "hub daemon running") || strings.Contains(errOut.String(), agentToken) {
		t.Fatalf("daemon with an agent token: %d %q", code, errOut.String())
	}
}

// hub sessions lists the agent's thread sessions; restart ends one, so the next wake-up starts a new session.
func TestSessionsListsAndRestartsThreadSessions(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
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
	setenv(t, "HUB_TOKEN", mintAgentToken(t))
	talk := client.WakeModeTalk
	started, _ := agentClient(t).StartThreadSessionWithResponse(ctx, &client.StartThreadSessionParams{IdempotencyKey: "start-1"},
		client.StartThreadSessionRequest{
			ThreadId: thread, Harness: "claude-code", ResumeId: "3f0c2a8e-6b1d-4c57-9a2e-0d4b7e1f5c93",
			Mode: &talk, Holder: "hub-daemon@laptop/1",
		})
	if started.JSON201 == nil {
		t.Fatalf("start_thread_session: %s", started.Body)
	}
	holder := "hub-daemon@laptop/1"
	if r, _ := agentClient(t).ReleaseThreadSessionWithResponse(ctx, started.JSON201.Id, &client.ReleaseThreadSessionParams{IdempotencyKey: "release-1"},
		client.ReleaseThreadSessionRequest{Holder: &holder, State: client.ReleaseThreadSessionStateIdle}); r.JSON200 == nil {
		t.Fatalf("release_thread_session: %s", r.Body)
	}
	setenv(t, "HUB_TOKEN", "") // the owner, signed in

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

func TestClaudeCredentialForIsolatedSessions(t *testing.T) {
	t.Parallel()
	env := map[string]string{}
	getenv := func(name string) string { return env[name] }
	dir := t.TempDir()
	write := func(name, content string, mode os.FileMode) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
		return path
	}
	if got, err := claudeCredential(getenv, write("oauth", "sk-ant-oat01-fake\n", 0o600)); err != nil || got != "CLAUDE_CODE_OAUTH_TOKEN=sk-ant-oat01-fake" {
		t.Errorf("a setup-token token: %q, %v", got, err)
	}
	if got, err := claudeCredential(getenv, write("key", "sk-ant-api03-fake", 0o600)); err != nil || got != "ANTHROPIC_API_KEY=sk-ant-api03-fake" {
		t.Errorf("an API key: %q, %v", got, err)
	}
	// Refused with a hint, and never echoing the secret: nothing to log in with, an open file, an empty one.
	for name, file := range map[string]string{"none": "", "open": write("open", "sk-ant-oat01-fake", 0o644), "empty": write("empty", "\n", 0o600)} {
		_, err := claudeCredential(getenv, file)
		var ee *exitError
		if !errors.As(err, &ee) || ee.code != ExitConfig || ee.hint == "" || strings.Contains(err.Error()+ee.hint, "sk-ant") {
			t.Errorf("%s: %v", name, err)
		}
	}
	env["ANTHROPIC_API_KEY"] = "sk-ant-api03-env"
	if got, err := claudeCredential(getenv, ""); err != nil || got != "ANTHROPIC_API_KEY=sk-ant-api03-env" {
		t.Errorf("from the environment: %q, %v", got, err)
	}
}

func TestIsolationNeedsItsSandboxInstalled(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	_, err := newSandboxConfig(t.Context(), getenvFor(t), "nono", "pi", "", nil)
	var ee *exitError
	if !errors.As(err, &ee) || ee.code != ExitConfig || !strings.Contains(ee.hint, "brew install nono") {
		t.Fatalf("a missing nono: %v", err)
	}
	if _, err := newSandboxConfig(t.Context(), getenvFor(t), "docker", "pi", "", nil); err == nil {
		t.Fatal("an unknown isolation was accepted")
	}
	if cfg, err := newSandboxConfig(t.Context(), getenvFor(t), "none", "claude-code", "", nil); err != nil || cfg.name != "none" {
		t.Fatalf("no isolation needs nothing: %+v, %v", cfg, err)
	}
}

func TestSrtIsRefusedWithAHubOnThisMachine(t *testing.T) {
	t.Parallel()
	var ee *exitError
	err := refuseSrtWithLocalHub(t.Context(), "srt", "http://127.0.0.1:8080")
	if !errors.As(err, &ee) || ee.code != ExitConfig || !strings.Contains(ee.hint, "--isolation nono") {
		t.Fatalf("srt with a loopback hub: %v", err)
	}
	if err := refuseSrtWithLocalHub(t.Context(), "srt", "http://localhost:8080"); err == nil {
		t.Fatal("srt with localhost was accepted")
	}
	if err := refuseSrtWithLocalHub(t.Context(), "srt", "https://203.0.113.7"); err != nil {
		t.Fatalf("srt with a remote hub: %v", err)
	}
	for _, name := range []string{"nono", "none"} {
		if err := refuseSrtWithLocalHub(t.Context(), name, "http://127.0.0.1:8080"); err != nil {
			t.Fatalf("%s with a loopback hub: %v", name, err)
		}
	}
}
