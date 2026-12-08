package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

const prCardJSON = `{
  "title": "Pull request",
  "rows": [
    {"label": "PR", "value": "#42 agent CLI", "link": "https://github.com/acme/web-app/pull/42"},
    {"label": "Checks", "value": "all green"}
  ]
}`

// The text version of a message with a facts card, as `hub read` and `hub wait` print it (golden).
const prReplyText = `  PR is up for #13: green, ready for review.

  Pull request
    PR      #42 agent CLI (https://github.com/acme/web-app/pull/42)
    Checks  all green
`

// An agent replies with a facts card from the CLI; hub read, hub watch and --json show it (#86).
func TestPostAndReadCards(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	run(t, "channels", "create", "dev")
	_, out, _ := run(t, "post", "dev", "Starting on #13.")
	thread := threadID.FindString(out)
	setenv(t, "HUB_TOKEN", mintAgentToken(t))
	file := filepath.Join(t.TempDir(), "pr.json")
	if err := os.WriteFile(file, []byte(prCardJSON), 0o600); err != nil {
		t.Fatal(err)
	}

	live, _, stop := startWatch(t, thread)
	waitFor(t, live, "Watching thread")

	if code, out, errOut := run(t, "reply", thread, "PR is up for #13: green, ready for review.", "--card", "facts=@"+file); code != ExitOK {
		t.Fatalf("reply --card: %d %s %s", code, out, errOut)
	}
	code, out, _ := run(t, "read", thread)
	if code != ExitOK || !strings.Contains(out, prReplyText) {
		t.Fatalf("hub read shows the card's text below the body:\n%s", out)
	}
	waitFor(t, live, prReplyText)
	stop()

	code, out, _ = run(t, "read", thread, "--json")
	var page struct {
		Messages []client.Message `json:"messages"`
	}
	if code != ExitOK || json.Unmarshal([]byte(out), &page) != nil || len(page.Messages) != 2 || page.Messages[1].Cards == nil {
		t.Fatalf("read --json: %d %s", code, out)
	}
	card := (*page.Messages[1].Cards)[0]
	facts, err := card.Data.AsFactsCardV1()
	if err != nil || card.Type != "facts" || card.Version != 1 || facts.Title == nil || *facts.Title != "Pull request" || len(facts.Rows) != 2 {
		t.Fatalf("--json returns the card's data: %+v %v", card, err)
	}

	// The card's JSON can come from stdin; the text then goes in the arguments.
	if code, _, errOut := runWithStdin(t, prCardJSON, "post", "dev", "Release notes", "--card", "facts@1=-"); code != ExitOK {
		t.Fatalf("--card facts@1=-: %d %s", code, errOut)
	}
	for _, tc := range []struct {
		name, stdin string
		args        []string
		code        int
		errOut      string
	}{
		{"stdin for card and text", prCardJSON, []string{"post", "dev", "--card", "facts=-"}, ExitUsage, "the message text must be in the arguments"},
		{"no source", "", []string{"post", "dev", "hi", "--card", "facts"}, ExitUsage, "needs <type>=@<file.json>"},
		{"missing file", "", []string{"post", "dev", "hi", "--card", "facts=@" + file + ".nope"}, ExitUsage, "no such file"},
		{"not JSON", "{", []string{"post", "dev", "hi", "--card", "facts=-"}, ExitUsage, "not valid JSON"},
		{"invalid data", `{"rows": []}`, []string{"post", "dev", "hi", "--card", "facts=-"}, ExitError, "invalid_card"},
		{"unknown type", `{}`, []string{"post", "dev", "hi", "--card", "progress=-"}, ExitError, "unknown_card_type"},
	} {
		code, _, errOut := runWithStdin(t, tc.stdin, tc.args...)
		if code != tc.code || !strings.Contains(errOut, tc.errOut) || !strings.Contains(errOut, "hint:") {
			t.Errorf("%s: %d %q", tc.name, code, errOut)
		}
	}
}

func runWithStdin(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut strings.Builder
	code := runWith(context.Background(), testSystem(t, false), args, strings.NewReader(stdin), &out, &errOut)
	return code, out.String(), errOut.String()
}
