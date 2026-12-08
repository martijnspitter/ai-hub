package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func hit(thread, message, title, snippet string, name *string, kind string, ago time.Duration) client.SearchHit {
	h := client.SearchHit{
		ThreadId: thread, MessageId: message, Title: title, Snippet: snippet, State: "open",
		LastActivityAt: time.Now().Add(-ago), MatchCount: 1,
	}
	h.Space.Id, h.Space.Kind, h.Space.Name = "spc_x", kind, name
	return h
}

// The one-line-per-thread output of `hub search` (golden): thread, where, title, age, snippet with the matches in
// bold, and an arrow to the matching message when it isn't the root.
func TestRenderSearchGolden(t *testing.T) {
	t.Parallel()
	dev, next := "dev", "0.5:42"
	hits := []client.SearchHit{
		hit("msg_01aaaaaaaaaaaaaaaaaaaaaaaa", "msg_01aaaaaaaaaaaaaaaaaaaaaaaa", "Which migration runs first?", "We decided the <mark>migration</mark> goes out Friday", &dev, "channel", 2*24*time.Hour),
		hit("msg_01bbbbbbbbbbbbbbbbbbbbbbbb", "msg_01cccccccccccccccccccccccc", "Lunch\nplans", `…said "<mark>migration</mark>"…`, nil, "direct", 3*time.Hour),
	}
	var out bytes.Buffer
	if err := renderSearch(&out, "migration", hits, &next); err != nil {
		t.Fatal(err)
	}
	want := `msg_01aaaaaaaaaaaaaaaaaaaaaaaa #dev · Which migration runs first? · 2d · "We decided the **migration** goes out Friday"
msg_01bbbbbbbbbbbbbbbbbbbbbbbb dm · Lunch plans · 3h · "…said \"**migration**\"…" → msg_01cccccccccccccccccccccccc
More: hub search "migration" --after 0.5:42
`
	if out.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out.String(), want)
	}
	out.Reset()
	if err := renderSearch(&out, "nothing", nil, nil); err != nil || out.String() != "No matches.\n" {
		t.Fatalf("empty: %q %v", out.String(), err)
	}
}

func TestSearchThenReadAround(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	run(t, "channels", "create", "dev")
	_, out, _ := run(t, "post", "dev", "Plan for the importer")
	thread := threadID.FindString(out)
	for _, body := range []string{"one", "two", "three", "the rollout needs a flag", "five", "six", "seven"} {
		run(t, "reply", thread, body)
	}
	run(t, "post", "dev", "Something else entirely")
	setenv(t, "HUB_TOKEN", mintAgentToken(t))

	code, out, errOut := run(t, "search", "rollout", "in:#dev")
	ids := threadID.FindAllString(out, -1)
	if len(ids) != 2 {
		t.Fatalf("hub search names the thread and the message: %q", out)
	}
	match := ids[1]
	if code != ExitOK || strings.Count(out, "\n") != 1 || !strings.HasPrefix(out, thread+" #dev · Plan for the importer · now · ") ||
		!strings.Contains(out, "the **rollout** needs a flag") || !strings.HasSuffix(out, " → "+match+"\n") {
		t.Fatalf("hub search: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "search", "nothingmatchesthis"); code != ExitOK || out != "No matches.\n" {
		t.Fatalf("no match: %d %q", code, out)
	}

	code, out, errOut = run(t, "read", thread, "--around", match, "--context", "1")
	if code != ExitOK || !strings.Contains(out, "Plan for the importer") || !strings.Contains(out, "three") || !strings.Contains(out, "the rollout needs a flag") ||
		!strings.Contains(out, "five") || strings.Contains(out, "seven") || strings.Contains(out, "two\n") || !strings.Contains(out, "2 earlier replies skipped") {
		t.Fatalf("hub read --around: %d\n%s\n%s", code, out, errOut)
	}

	// --json is compact: the hits, no next_cursor on the last page, no null fields.
	code, out, _ = run(t, "search", "rollout", "--json")
	var got map[string]any
	if code != ExitOK || json.Unmarshal([]byte(out), &got) != nil || got["next_cursor"] != nil || strings.Contains(out, "null") || strings.Contains(out, `"body"`) {
		t.Fatalf("hub search --json: %d %s", code, out)
	}
	if code, _, errOut := run(t, "search", "after:yesterday"); code == ExitOK || !strings.Contains(errOut, "after:yesterday") {
		t.Fatalf("a bad operator: %d %q", code, errOut)
	}
	if code, _, _ := run(t, "search", "x", "--limit", "51"); code != ExitUsage {
		t.Fatalf("limit 51: %d", code)
	}
	if code, _, _ := run(t, "read", "#dev", "--around", match); code != ExitUsage {
		t.Fatalf("--around on a channel: %d", code)
	}
}
