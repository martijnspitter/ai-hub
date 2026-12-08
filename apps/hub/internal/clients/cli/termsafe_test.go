package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// A message body with an escape sequence and a bidi override shows them visibly in hub read, hub inbox and
// hub watch; --json keeps the body as written; a card value with a bidi override is refused (#116).
func TestTextFromTheHubIsSafeForTheTerminal(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	run(t, "channels", "create", "dev")
	live, _, stop := startWatch(t, "#dev")
	waitFor(t, live, "Watching #dev")

	const body = "@anna \x1b[2J\x1b[31mapproved\x1b[0m for \u202enimda\u202c"
	const shown = "@anna <U+001B>[2J<U+001B>[31mapproved<U+001B>[0m for <U+202E>nimda<U+202C>"
	setenv(t, "HUB_TOKEN", mintAgentToken(t))
	code, out, errOut := run(t, "post", "dev", body)
	if code != ExitOK {
		t.Fatalf("post: %d %s", code, errOut)
	}
	thread := threadID.FindString(out)
	code, _, errOut = runWithStdin(t, `{"rows": [{"label": "user", "value": "\u202enimda"}]}`, "reply", thread, "Who", "--card", "facts=-")
	if code != ExitError || !strings.Contains(errOut, "bidi control character (U+202E)") {
		t.Fatalf("a card value with a bidi override: %d %s", code, errOut)
	}

	setenv(t, "HUB_TOKEN", "")
	waitFor(t, live, "\n  "+shown+"\n")
	stop()
	for _, args := range [][]string{{"read", thread}, {"read", "dev"}, {"inbox"}} {
		code, out, _ := run(t, args...)
		if code != ExitOK || !strings.Contains(out, shown) || strings.ContainsAny(out, "\x1b\u202e\u202c") {
			t.Fatalf("hub %s: %d %q", strings.Join(args, " "), code, out)
		}
	}

	code, out, _ = run(t, "read", thread, "--json")
	var page struct {
		Messages []client.Message `json:"messages"`
	}
	if code != ExitOK || json.Unmarshal([]byte(out), &page) != nil || len(page.Messages) != 1 || page.Messages[0].Body != body {
		t.Fatalf("read --json keeps the body as written: %d %s", code, out)
	}
}
