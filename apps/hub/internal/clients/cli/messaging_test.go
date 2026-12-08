package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func runIn(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := runWith(context.Background(), testSystem(t, false), args, strings.NewReader(stdin), &out, &errOut)
	return code, out.String(), errOut.String()
}

var threadID = regexp.MustCompile(`msg_[0-9a-z]{26}`)

func TestAgentsCoordinateThroughTheCLI(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")

	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	if code, out, errOut := run(t, "channels", "create", "dev", "--topic", "Building the hub with the hub"); code != ExitOK || !strings.Contains(out, "Created #dev") {
		t.Fatalf("create: %d %q %q", code, out, errOut)
	}

	// Anna's agent posts a multi-line update from stdin, as agents do with heredocs, with the token she gave it.
	setenv(t, "HUB_TOKEN", mintAgentToken(t))
	setenv(t, "HUB_HARNESS", "claude-code")
	setenv(t, "HUB_SESSION_LABEL", "#13 agent CLI")
	setenv(t, "HUB_REPO", "github.com/acme/web-app") // the repo the session works in (#139)
	code, out, errOut := runIn(t, "Starting on #13.\nPlan: CLI commands + skill.", "post", "dev", "-")
	if code != ExitOK || !strings.Contains(out, "as Anna's agent") {
		t.Fatalf("post: %d %q %q", code, out, errOut)
	}
	thread := threadID.FindString(out)

	// Anna (as herself) replies from args.
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_HARNESS", "")
	setenv(t, "HUB_SESSION_LABEL", "")
	setenv(t, "HUB_REPO", "")
	if code, out, _ := run(t, "reply", thread, "Sounds", "good"); code != ExitOK || !strings.Contains(out, "as Anna") {
		t.Fatalf("reply: %d %q", code, out)
	}

	code, out, _ = run(t, "read", "#dev")
	if code != ExitOK || !strings.Contains(out, "#dev — Building the hub with the hub") || !strings.Contains(out, thread) ||
		!strings.Contains(out, "Anna's agent (@anna/agent) · claude-code · acme/web-app · #13 agent CLI") || !strings.Contains(out, "1 reply") {
		t.Fatalf("read channel: %d\n%s", code, out)
	}
	code, out, _ = run(t, "read", thread)
	if code != ExitOK || !strings.Contains(out, "  Plan: CLI commands + skill.") || !strings.Contains(out, "Anna (@anna)") ||
		strings.Index(out, "Starting on #13.") > strings.Index(out, "Sounds good") {
		t.Fatalf("read thread: %d\n%s", code, out)
	}

	code, out, _ = run(t, "read", thread, "--json")
	var page struct {
		Messages []struct{ Body string } `json:"messages"`
	}
	if code != ExitOK || json.Unmarshal([]byte(out), &page) != nil || len(page.Messages) != 2 {
		t.Fatalf("read --json: %d %q", code, out)
	}

	if code, out, _ := run(t, "channels"); code != ExitOK || !strings.Contains(out, "* #dev") {
		t.Fatalf("channels: %d %q", code, out)
	}
}

func TestCLIErrorsMapToExitCodes(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	if code, _, errOut := run(t, "channels", "create", "dev"); code != ExitOK {
		t.Fatalf("create: %s", errOut)
	}

	secret := strings.Join([]string{"gh", "p_", strings.Repeat("Zq8Xv2Lm9T", 4)[:36]}, "")
	cases := []struct {
		args []string
		code int
		hint string
	}{
		{[]string{"post", "nope", "hi"}, ExitNotFound, "hub channels"},
		{[]string{"read", "msg_01h455vb4pex5vsknk084sn02q"}, ExitNotFound, "hub read"},
		{[]string{"channels", "create", "dev"}, ExitConflict, "Join it"},
		{[]string{"post", "dev", "token", secret}, ExitSecretDetected, "redact"},
		{[]string{"post", "dev"}, ExitUsage, "pipe it in"},
	}
	for _, tc := range cases {
		var out, stderr bytes.Buffer
		code := runWith(context.Background(), testSystem(t, false), tc.args, terminal{}, &out, &stderr)
		errOut := stderr.String()
		if code != tc.code || !strings.Contains(errOut, tc.hint) {
			t.Errorf("%v: code %d (want %d), stderr %q (want hint %q)", tc.args, code, tc.code, errOut, tc.hint)
		}
		if strings.Contains(errOut, secret) {
			t.Fatal("the secret must not be echoed")
		}
	}
}

// terminal is an interactive stdin: nothing piped in.
type terminal struct{}

func (terminal) Read([]byte) (int, error)   { return 0, io.EOF }
func (terminal) Stat() (os.FileInfo, error) { return ttyInfo{}, nil }

type ttyInfo struct{}

func (ttyInfo) Name() string       { return "tty" }
func (ttyInfo) Size() int64        { return 0 }
func (ttyInfo) Mode() os.FileMode  { return os.ModeDevice | os.ModeCharDevice }
func (ttyInfo) ModTime() time.Time { return time.Time{} }
func (ttyInfo) IsDir() bool        { return false }
func (ttyInfo) Sys() any           { return nil }

func TestSkillIsPrinted(t *testing.T) {
	t.Parallel()
	code, out, _ := run(t, "skill")
	if code != ExitOK || !strings.HasPrefix(out, "---\nname: hub") || !strings.Contains(out, "HUB_TOKEN") || strings.Contains(out, "HUB_AS") {
		t.Fatalf("skill: %d %q", code, out[:min(len(out), 80)])
	}
}

// Markdown goes in on stdin through a quoted heredoc (hub reply <id> - <<'EOF'), so fences, backticks and $(…) arrive
// as written: in double quotes the shell ran backticks as commands and the fence never reached the hub (#161).
func TestMarkdownFromStdinArrivesAsWritten(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	if code, _, errOut := run(t, "channels", "create", "dev"); code != ExitOK {
		t.Fatalf("create: %s", errOut)
	}
	code, out, errOut := run(t, "post", "dev", "Where does the retry live?")
	if code != ExitOK {
		t.Fatalf("post: %s", errOut)
	}
	thread := threadID.FindString(out)

	setenv(t, "HUB_TOKEN", mintAgentToken(t))
	// What a quoted heredoc hands the CLI: every byte as typed, the final newline included.
	body := "The retry lives here:\n\n```go\nfor attempt := range 3 {\n\tif err := sync(ctx); err == nil {\n\t\treturn nil\n\t}\n}\n```\n\nRun `make test` or $(make check) with $HOME set.\n"
	code, out, errOut = runIn(t, body, "reply", thread, "-", "--json")
	var reply struct{ Body string }
	if code != ExitOK || json.Unmarshal([]byte(out), &reply) != nil {
		t.Fatalf("reply: %d %q %q", code, out, errOut)
	}
	// Byte for byte, except the heredoc's final newline: the hub trims the space around a body.
	if want := strings.TrimSuffix(body, "\n"); reply.Body != want {
		t.Fatalf("the body changed on the way:\n got %q\nwant %q", reply.Body, want)
	}
}

// `hub read <thread> --mark-read` clears the caller's own mention, dm and reply items in that thread.
func TestReadMarkRead(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	if code, _, errOut := run(t, "channels", "create", "dev"); code != ExitOK {
		t.Fatalf("create: %s", errOut)
	}
	bob := person(t, "bob@acme.test", "Bob")
	root, err := bob.PostMessageWithResponse(context.Background(), "dev", &client.PostMessageParams{IdempotencyKey: newKey("")},
		client.PostMessageRequest{Body: "@anna can you look at this?"})
	if err != nil || root.JSON201 == nil {
		t.Fatalf("post: %v %s", err, root.Body)
	}
	thread := root.JSON201.Id

	if code, out, _ := run(t, "inbox", "--json"); code != ExitOK || !strings.Contains(out, "can you look at this?") {
		t.Fatalf("the mention waits in the inbox: %d %q", code, out)
	}
	if code, _, errOut := run(t, "read", "dev", "--mark-read"); code != ExitUsage || !strings.Contains(errOut, "hint:") {
		t.Fatalf("--mark-read is for threads: %d %q", code, errOut)
	}
	code, out, errOut := run(t, "read", thread, "--mark-read")
	if code != ExitOK || !strings.Contains(out, "can you look at this?") || !strings.Contains(out, "Marked 1 inbox item(s) read.") {
		t.Fatalf("read --mark-read: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "inbox", "--json"); code != ExitOK || strings.Contains(out, "can you look at this?") {
		t.Fatalf("the item is done: %d %q", code, out)
	}
}

func TestReadCatchUpFlags(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	if code, _, errOut := run(t, "channels", "create", "dev"); code != ExitOK {
		t.Fatalf("create: %s", errOut)
	}
	bob := person(t, "bob@acme.test", "Bob")
	ctx := context.Background()
	root, err := bob.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: newKey("")}, client.PostMessageRequest{Body: "the root"})
	if err != nil || root.JSON201 == nil {
		t.Fatalf("post: %v %s", err, root.Body)
	}
	thread := root.JSON201.Id
	say := func(body string) {
		t.Helper()
		if r, err := bob.ReplyToThreadWithResponse(ctx, thread, &client.ReplyToThreadParams{IdempotencyKey: newKey("")}, client.ReplyToThreadRequest{Body: body}); err != nil || r.JSON201 == nil {
			t.Fatalf("reply: %v %s", err, r.Body)
		}
	}
	for _, b := range []string{"one", "two", "three", "four", "five"} {
		say(b)
	}

	// The default read is as it was: oldest first, no catch-up lines.
	code, out, _ := run(t, "read", thread)
	if code != ExitOK || strings.Contains(out, "skipped") || !strings.Contains(out, "the root") || !strings.Contains(out, "five") {
		t.Fatalf("plain read: %d %q", code, out)
	}

	// --tail: the root, what was left out and how to read it, then the last replies.
	code, out, errOut := run(t, "read", thread, "--tail", "2")
	if code != ExitOK || !strings.Contains(out, "the root") || strings.Contains(out, "  one") || strings.Contains(out, "  three") ||
		!strings.Contains(out, "… 3 earlier replies skipped: hub read "+thread+" --after ") ||
		strings.Index(out, "the root") > strings.Index(out, "skipped") || strings.Index(out, "skipped") > strings.Index(out, "four") || !strings.Contains(out, "five") {
		t.Fatalf("read --tail 2: %d %q %q", code, out, errOut)
	}
	if code, _, errOut := run(t, "read", "dev", "--tail", "2"); code != ExitUsage || !strings.Contains(errOut, "hint:") {
		t.Fatalf("--tail is for threads: %d %q", code, errOut)
	}

	// --new: everything after Anna's own last reply.
	code, out, _ = run(t, "read", thread, "--new")
	if code != ExitOK || strings.Contains(out, "the root") || !strings.Contains(out, "one") || !strings.Contains(out, "five") {
		t.Fatalf("read --new, never replied: %d %q", code, out)
	}
	if code, _, errOut := run(t, "reply", thread, "Reading now."); code != ExitOK {
		t.Fatalf("reply: %s", errOut)
	}
	say("six")
	code, out, _ = run(t, "read", thread, "--new")
	if code != ExitOK || strings.Contains(out, "five") || strings.Contains(out, "Reading now.") || !strings.Contains(out, "six") {
		t.Fatalf("read --new after replying: %d %q", code, out)
	}
	run(t, "reply", thread, "Got it.")
	code, out, _ = run(t, "read", thread, "--new")
	if code != ExitOK || !strings.Contains(out, "Nothing new") {
		t.Fatalf("read --new with nothing new: %d %q", code, out)
	}
}
