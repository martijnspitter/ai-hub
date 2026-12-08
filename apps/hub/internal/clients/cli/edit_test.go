package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// An agent posts a status card when it starts and moves it to done with hub edit; hub read shows one message that
// changed (#87).
func TestEditMovesAStatusCardAlong(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	run(t, "channels", "create", "dev")
	dir := t.TempDir()
	write := func(name, data string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	working := write("working.json", `{"title": "#87 edit messages", "state": "working", "steps": [{"title": "Spec", "state": "done"}, {"title": "CLI", "state": "working"}]}`)
	done := write("done.json", `{"title": "#87 edit messages", "state": "done", "link": {"label": "PR #92", "url": "https://github.com/acme/web-app/pull/92"}}`)

	setenv(t, "HUB_TOKEN", mintAgentToken(t))
	code, out, errOut := run(t, "post", "dev", "Working on #87", "--card", "status=@"+working, "--json")
	var posted client.Message
	if code != ExitOK || json.Unmarshal([]byte(out), &posted) != nil || posted.Version != 1 {
		t.Fatalf("post with a status card: %d %s %s", code, out, errOut)
	}

	code, out, errOut = run(t, "edit", posted.Id, "Done with #87", "--card", "status=@"+done)
	if code != ExitOK || !strings.Contains(out, "Edited "+posted.Id+" in thread "+posted.Id+" (version 2)") ||
		!strings.Contains(out, "  Done with #87\n\n  done · #87 edit messages\n    PR #92 (https://github.com/acme/web-app/pull/92)\n") {
		t.Fatalf("hub edit: %d %q %s", code, out, errOut)
	}
	code, out, _ = run(t, "read", posted.Id)
	if code != ExitOK || !strings.Contains(out, " · edited ") || !strings.Contains(out, "done · #87 edit messages") || strings.Contains(out, "working") {
		t.Fatalf("hub read after the edit:\n%s", out)
	}

	// The cards alone, at the version read; a stale version is a conflict; removing the cards; nothing to edit.
	if code, out, errOut := run(t, "edit", posted.Id, "--card", "status=@"+working, "--if-match", "2"); code != ExitOK || !strings.Contains(out, "(version 3)") ||
		!strings.Contains(out, "  Done with #87\n") {
		t.Fatalf("hub edit --card --if-match: %d %q %s", code, out, errOut)
	}
	if code, _, errOut := run(t, "edit", posted.Id, "Too late", "--if-match", "2"); code != ExitConflict || !strings.Contains(errOut, "message_version_mismatch") {
		t.Fatalf("a stale edit: %d %s", code, errOut)
	}
	if code, out, _ := run(t, "edit", posted.Id, "--no-cards"); code != ExitOK || strings.Contains(out, "#87 edit messages") {
		t.Fatalf("hub edit --no-cards: %d %q", code, out)
	}
	if code, _, errOut := run(t, "edit", posted.Id); code != ExitUsage || !strings.Contains(errOut, "nothing to edit") {
		t.Fatalf("hub edit without changes: %d %s", code, errOut)
	}

	// Only the author edits: not Anna, whose agent wrote it.
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "edit", posted.Id, "Anna's words"); code != ExitForbidden || !strings.Contains(errOut, "message_edit_forbidden") {
		t.Fatalf("the owner editing her agent's message: %d %s", code, errOut)
	}
}
