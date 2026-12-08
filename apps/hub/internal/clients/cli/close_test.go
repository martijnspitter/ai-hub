package cli

import (
	"strings"
	"testing"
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
	if code, _, errOut := run(t, "read", thread, "--archived"); code != ExitUsage || !strings.Contains(errOut, "--archived is for a channel") {
		t.Fatalf("--archived with a thread: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "close", "msg_00000000000000000000000000"); code != ExitNotFound {
		t.Fatalf("close of nothing: %d %q", code, errOut)
	}
}
