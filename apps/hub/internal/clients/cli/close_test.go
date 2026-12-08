package cli

import (
	"context"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// hub close and hub reopen, the state in hub read, and the lists that leave archived threads out (#287).
func TestClosingAndReopeningThreadsFromTheCLI(t *testing.T) {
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
	_, out, _ := run(t, "post", "dev", "Starting on #287")
	thread := threadID.FindString(out)

	// A thread with nothing open in it suggests closing.
	if code, out, errOut := run(t, "read", thread); code != ExitOK || !strings.Contains(out, "Nothing open here: hub close "+thread) {
		t.Fatalf("read: %d %q %q", code, out, errOut)
	}
	if code, out, errOut := run(t, "close", thread); code != ExitOK || !strings.Contains(out, "Closed thread "+thread+" · Closed") {
		t.Fatalf("close: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "read", thread); code != ExitOK || !strings.Contains(out, "Closed ") || !strings.Contains(out, "hub reopen "+thread) ||
		strings.Contains(out, "Nothing open here") {
		t.Fatalf("read a closed thread: %d\n%s", code, out)
	}
	if code, out, _ := run(t, "read", "dev"); code != ExitOK || !strings.Contains(out, thread+" · closed") {
		t.Fatalf("the channel list marks it: %d\n%s", code, out)
	}
	if code, out, _ := run(t, "close", thread, "--json"); code != ExitOK || !strings.Contains(out, `"state":"closed"`) || !strings.Contains(out, `"close_reason":"manual"`) {
		t.Fatalf("close --json: %d %s", code, out)
	}
	if code, out, errOut := run(t, "reopen", thread); code != ExitOK || !strings.Contains(out, "Reopened thread "+thread+" · open") {
		t.Fatalf("reopen: %d %q %q", code, out, errOut)
	}
	// A reply reopens too.
	run(t, "close", thread)
	if code, _, errOut := run(t, "reply", thread, "one more thing"); code != ExitOK {
		t.Fatalf("reply: %s", errOut)
	}
	if code, out, _ := run(t, "read", thread, "--json"); code != ExitOK || !strings.Contains(out, `"state":"open"`) {
		t.Fatalf("a reply reopens: %d %s", code, out)
	}

	// Archived threads are for --archived only; none yet.
	if code, out, _ := run(t, "read", "dev", "--archived"); code != ExitOK || !strings.Contains(out, "No archived threads.") {
		t.Fatalf("read --archived: %d\n%s", code, out)
	}
	if code, _, errOut := run(t, "close", "msg_00000000000000000000000000"); code != ExitNotFound {
		t.Fatalf("close of nothing: %d %q", code, errOut)
	}
}

// hub archive puts a thread away from any state, and hub close / hub archive ask first when a question for you is still
// open in the thread: exit code 4 names it, --cancel-asks closes anyway (#545).
func TestArchivingAndClosingWithAnOpenAskFromTheCLI(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	run(t, "channels", "create", "dev")
	_, out, _ := run(t, "post", "dev", "Can someone check #545?")
	thread := threadID.FindString(out)

	// Open: closed first, then archived; the channel list leaves it out, --archived has it.
	if code, out, errOut := run(t, "archive", thread); code != ExitOK || !strings.Contains(out, "Archived thread "+thread+" · Archived") {
		t.Fatalf("archive an open thread: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "read", "dev"); code != ExitOK || strings.Contains(out, thread) {
		t.Fatalf("an archived thread leaves the channel list: %d\n%s", code, out)
	}
	if code, out, _ := run(t, "archive", thread, "--json"); code != ExitOK || !strings.Contains(out, `"state":"archived"`) {
		t.Fatalf("archive --json, a repeat: %d %s", code, out)
	}
	if code, _, _ := run(t, "archive", "msg_00000000000000000000000000"); code != ExitNotFound {
		t.Fatalf("archive of nothing: %d", code)
	}

	// A closed thread is archived straight away.
	_, out, _ = run(t, "post", "dev", "Second thread")
	second := threadID.FindString(out)
	run(t, "close", second)
	if code, out, errOut := run(t, "archive", second); code != ExitOK || !strings.Contains(out, "Archived thread "+second) {
		t.Fatalf("archive a closed thread: %d %q %q", code, out, errOut)
	}

	// A question for Anna is open in a third thread: nothing is closed until she says so.
	_, out, _ = run(t, "post", "dev", "Third thread")
	third := threadID.FindString(out)
	bob := person(t, "bob@acme.test", "Bob")
	ask, err := bob.CreateAskWithResponse(ctx, &client.CreateAskParams{IdempotencyKey: newKey("")},
		client.CreateAskRequest{Kind: client.CreateAskKindText, Question: "Which branch?", For: []string{"anna"}, ThreadId: &third})
	if err != nil || ask.JSON201 == nil {
		t.Fatalf("create_ask: %v %s", err, ask.Body)
	}
	for _, verb := range []string{"close", "archive"} {
		if code, _, errOut := run(t, verb, third); code != ExitConflict || !strings.Contains(errOut, "thread_has_open_asks") ||
			!strings.Contains(errOut, ask.JSON201.Id) || !strings.Contains(errOut, "--cancel-asks") {
			t.Fatalf("%s with an open ask: %d %q", verb, code, errOut)
		}
	}
	if code, out, errOut := run(t, "close", third, "--cancel-asks"); code != ExitOK || !strings.Contains(out, "Closed thread "+third) {
		t.Fatalf("close --cancel-asks: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "ask", "show", ask.JSON201.Id); code != ExitOK || !strings.Contains(out, "cancelled") {
		t.Fatalf("the ask is cancelled: %d %s", code, out)
	}
}
