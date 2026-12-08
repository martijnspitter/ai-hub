package cli

import (
	"strings"
	"testing"
)

// Flag and argument refusals that happen before the CLI talks to the hub are tested without one: no server, no
// token, so a refusal that needs the hub can't hide in here. The end-to-end tests keep one hub per command family.
func TestFlagValidationNeedsNoHub(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", "http://127.0.0.1:1") // nothing listens: reaching for it would fail differently
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	for _, tc := range []struct {
		name   string
		stdin  string
		args   []string
		errOut string // part of the message
	}{
		{"handoff without --thread", "", []string{"handoff", "bob/agent", "Add the retry column"}, ""},
		{"handoff finish without --done or --failed", "", []string{"handoff", "finish", "hnd_1"}, ""},
		{"edit without changes", "", []string{"edit", "msg_1"}, "nothing to edit"},
		{"channels repo without a repo", "", []string{"channels", "repo", "dev"}, ""},
		{"search limit above 50", "", []string{"search", "x", "--limit", "51"}, ""},
		{"--around on a channel", "", []string{"read", "#dev", "--around", "msg_2"}, ""},
		{"daemon, unknown harness", "", []string{"daemon", "--harness", "codex"}, "claude-code, pi"},
		{"daemon, harness without a value", "", []string{"daemon", "--harness", "--workdir", "."}, "--harness needs claude-code or pi"},
		{"daemon, --min-age is gone", "", []string{"daemon", "--min-age", "0"}, ""},
		{"card on stdin and the text too", prCardJSON, []string{"post", "dev", "--card", "facts=-"}, "the message text must be in the arguments"},
		{"card without a source", "", []string{"post", "dev", "hi", "--card", "facts"}, "needs <type>=@<file.json>"},
		{"card file is missing", "", []string{"post", "dev", "hi", "--card", "facts=@/nonexistent/card.json"}, "no such file"},
		{"card is not JSON", "{", []string{"post", "dev", "hi", "--card", "facts=-"}, "not valid JSON"},
	} {
		code, _, errOut := runWithStdin(t, tc.stdin, tc.args...)
		if code != ExitUsage || !strings.Contains(errOut, tc.errOut) || (!strings.HasPrefix(tc.name, "daemon") && !strings.Contains(errOut, "hint:")) {
			t.Errorf("%s: exit %d (want %d) %q", tc.name, code, ExitUsage, errOut)
		}
	}
}
