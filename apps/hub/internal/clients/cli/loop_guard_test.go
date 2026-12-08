package cli

import (
	"strings"
	"testing"
)

// A woken session's writes carry HUB_TRIGGER as Hub-Trigger, so the hub's loop guard can count (#95).
func TestWritesSendTheTriggerFromTheEnvironment(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	setenv(t, "HUB_TRIGGER", "")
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

	setenv(t, "HUB_TRIGGER", "msg_nope")
	if code, _, errOut := run(t, "reply", thread, "It adds an index."); code == ExitOK || !strings.Contains(errOut, "invalid_trigger") {
		t.Fatalf("reply with an unknown trigger: %d %q", code, errOut)
	}
	setenv(t, "HUB_TRIGGER", thread)
	if code, out, errOut := run(t, "reply", thread, "It adds an index.", "--json"); code != ExitOK || !strings.Contains(out, `"hop":1`) {
		t.Fatalf("reply with the trigger: %d %q %q", code, out, errOut)
	}
}
