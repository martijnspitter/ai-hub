package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

const tailResumeID = "7b1e0c52-3a4d-4f6e-8a90-1c2d3e4f5a6b"

// tailFixture signs Anna in, registers this "machine" as her runner and starts a pi session through that runner. It
// returns the session's id; the HOME is a temp dir, so no real transcripts are read.
func tailFixture(t *testing.T) (sessionID, home string) {
	t.Helper()
	ctx := context.Background()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	home = t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("PI_CODING_AGENT_DIR", "")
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
	if code, out, errOut := runAtTerminal(t, "yes\n", "daemon", "login", "--name", "anna's laptop"); code != ExitOK {
		t.Fatalf("daemon login: %d %s %s", code, out, errOut)
	}
	key, ok, err := runnerKeyFor(getenvFor(t), getenvFor(t)("HUB_SERVER"))
	if err != nil || !ok {
		t.Fatalf("runner key: %v %v", ok, err)
	}
	anon, err := client.NewClientWithResponses(getenvFor(t)("HUB_SERVER") + "/v1")
	if err != nil {
		t.Fatal(err)
	}
	token, err := daemon.NewRunnerTokens(key, anon, "").Token(ctx)
	if err != nil {
		t.Fatalf("runner token: %v", err)
	}
	setenv(t, "HUB_TOKEN", token)
	talk := client.WakeModeTalk
	started, err := agentClient(t).StartThreadSessionWithResponse(ctx, &client.StartThreadSessionParams{IdempotencyKey: "start-tail"},
		client.StartThreadSessionRequest{ThreadId: thread, Harness: "pi", ResumeId: tailResumeID, Mode: &talk, Holder: "hub-daemon@laptop/1"})
	if err != nil || started.JSON201 == nil {
		t.Fatalf("start_thread_session: %v %s", err, started.Body)
	}
	setenv(t, "HUB_TOKEN", "") // Anna, the owner
	return started.JSON201.Id, home
}

func putPiTranscript(t *testing.T, home, fixture string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "shared", "transcript", "testdata", fixture))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".pi", "agent", "sessions", "--work-acme-web-app--", "2026-01-05T09-00-00-000Z_"+tailResumeID+".jsonl")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSessionTailRendersTheTranscriptOnTheRunnersMachine(t *testing.T) {
	id, home := tailFixture(t)
	putPiTranscript(t, home, "pi.jsonl")

	code, out, errOut := run(t, "session", "tail", id)
	want, _ := os.ReadFile(filepath.Join("..", "..", "shared", "transcript", "testdata", "pi.golden"))
	if code != ExitOK || out != string(want) {
		t.Fatalf("session tail: %d\n%s\n%s", code, out, errOut)
	}
	if code, out, _ := run(t, "session", "tail", id, "--full"); code != ExitOK || !strings.Contains(out, "line five") || strings.Contains(out, "more lines") {
		t.Fatalf("session tail --full: %d %s", code, out)
	}
	code, out, _ = run(t, "session", "tail", id, "--json")
	if code != ExitOK || !strings.HasPrefix(out, `{"type":"session"`) || !strings.Contains(out, "private thoughts") {
		t.Fatalf("session tail --json passes the raw events: %d %q", code, out)
	}
}

func TestSessionTailFollowsAppendedLines(t *testing.T) {
	id, home := tailFixture(t)
	path := putPiTranscript(t, home, "pi.jsonl")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var out, errOut syncBuffer
	done := make(chan int, 1)
	go func() {
		done <- runWith(ctx, testSystem(t, false), []string{"session", "tail", id, "--follow"}, strings.NewReader(""), &out, &errOut)
	}()
	waitFor(t, &out, "Done.")
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString(`{"type":"message","timestamp":"2026-01-05T09:20:00.000Z","message":{"role":"assistant","content":[{"type":"toolCall","name":"bash","arguments":{"command":"make check"}}]}}` + "\n")
	_ = f.Close()
	waitFor(t, &out, "• Bash: make check")
	cancel()
	if code := <-done; code != ExitOK {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
}

func TestSessionTailErrors(t *testing.T) {
	id, home := tailFixture(t)

	// No transcript: the paths it tried, exit 3.
	code, _, errOut := run(t, "session", "tail", id)
	if code != ExitNotFound || !strings.Contains(errOut, filepath.Join(home, ".pi", "agent", "sessions", "*", "*_"+tailResumeID+".jsonl")) ||
		!strings.Contains(errOut, filepath.Join("ai-hub", "sandbox", "pi")) {
		t.Fatalf("no transcript: %d %s", code, errOut)
	}

	// Another machine (a config dir without this runner's key): its name, exit 3.
	putPiTranscript(t, home, "pi.jsonl")
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	if code, out, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %d %s %s", code, out, errOut)
	}
	code, out, errOut := run(t, "session", "tail", id)
	if code != ExitNotFound || !strings.Contains(errOut, "this session ran on anna's laptop") || !strings.Contains(errOut, "run the command there") || out != "" {
		t.Fatalf("wrong runner: %d %q %s", code, out, errOut)
	}

	// Not your agent's session: Bob's owner can't read it, and nor can a session id that doesn't exist (exit 5).
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	if code, _, errOut := run(t, "login", "--email", "bob@acme.test", "--name", "Bob"); code != ExitOK {
		t.Fatalf("login bob: %s", errOut)
	}
	for _, other := range []string{id, "ses_00000000000000000000000000"} {
		if code, out, errOut := run(t, "session", "tail", other); code != ExitForbidden || out != "" || !strings.Contains(errOut, "isn't a session of your agent") {
			t.Fatalf("someone else's session %s: %d %q %s", other, code, out, errOut)
		}
	}
}

func TestSessionTailShowsControlCharactersVisibly(t *testing.T) {
	id, home := tailFixture(t)
	path := putPiTranscript(t, home, "pi.jsonl")
	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	_, _ = f.WriteString(`{"type":"message","message":{"role":"assistant","content":[{"type":"text","text":"hi \u001b[31mred \u202eevil"}]}}` + "\n")
	_ = f.Close()
	code, out, _ := run(t, "session", "tail", id)
	if code != ExitOK || strings.Contains(out, "\x1b") || !strings.Contains(out, "<U+001B>") || !strings.Contains(out, "<U+202E>") {
		t.Fatalf("termsafe: %d %q", code, out)
	}
}
