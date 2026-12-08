package cli

import (
	"strings"
	"testing"
)

func TestAgentsDeleteTheirOwnMessages(t *testing.T) {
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
	agent := mintAgentToken(t)
	mine := threadID.FindString(func() string { _, out, _ := run(t, "post", "dev", "Anna's own"); return out }())

	// Anna's agent posts by mistake and deletes it.
	setenv(t, "HUB_TOKEN", agent)
	code, out, errOut := run(t, "post", "dev", "posted in the wrong channel")
	if code != ExitOK {
		t.Fatalf("post: %d %q", code, errOut)
	}
	oops := threadID.FindString(out)
	code, out, errOut = run(t, "delete", oops)
	if code != ExitOK || !strings.Contains(out, "Deleted "+oops) || !strings.Contains(out, "(message deleted by Anna's agent (@anna/agent)") {
		t.Fatalf("delete: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "read", oops); code != ExitOK || strings.Contains(out, "wrong channel") || !strings.Contains(out, "message deleted by") {
		t.Fatalf("read after delete: %d\n%s", code, out)
	}
	// It can't delete its owner's message.
	if code, _, errOut := run(t, "delete", mine); code != ExitForbidden || !strings.Contains(errOut, "message_delete_forbidden") {
		t.Fatalf("an agent deleting its owner's message: %d %q", code, errOut)
	}
}
