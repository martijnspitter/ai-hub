package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/termsafe"
)

// #406: hub ask show and hub asks --all print the note under the answer.
func TestAskShowsTheNoteOfItsAnswer(t *testing.T) {
	t.Parallel()
	anna := client.Actor{Type: "user", Handle: "anna", DisplayName: "Anna"}
	answered := time.Date(2026, 12, 1, 10, 40, 0, 0, time.UTC)
	answer := "Postgres"
	note := "Rename the flag to `cache_backend`.\nAnd keep Redis for a week."
	a := client.Ask{
		Id: "ask_1", Kind: client.AskKindChoice, State: client.AskStateAnswered, Question: "Which database for the cache?",
		Options: []string{"Redis", "Postgres"}, AskedBy: client.Actor{Type: "agent", Handle: "bob/agent", DisplayName: "Bob's agent"},
		AskedFor: []client.Actor{anna}, ThreadId: "msg_1", Answer: &answer, AnswerNote: &note, AnsweredBy: &anna, AnsweredAt: &answered,
	}
	var out bytes.Buffer
	if err := renderAsk(&out, a, true); err != nil {
		t.Fatal(err)
	}
	want := "  note: Rename the flag to `cache_backend`.\n        And keep Redis for a week.\n"
	if !strings.Contains(out.String(), want) {
		t.Errorf("hub ask show lacks %q:\n%s", want, out.String())
	}
	a.AnswerNote = nil
	out.Reset()
	if err := renderAsk(&out, a, true); err != nil || strings.Contains(out.String(), "note:") {
		t.Errorf("an answer without a note prints none: %v\n%s", err, out.String())
	}
}

// #406: hub read shows the note under the answer line.
func TestReadShowsTheNoteUnderTheAnswer(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 12, 1, 10, 5, 0, 0, time.UTC)
	note := "Rename the flag to `cache_backend`.\nThen rebase."
	msg := client.Message{
		Id: "msg_2", ThreadId: "msg_1", Author: client.Actor{Handle: "anna", DisplayName: "Anna"}, CreatedAt: at,
		Body:    "**Postgres** (answer to ask_1)\n\n" + note,
		Answers: &client.MessageAnswers{AskId: "ask_1", Question: "Which database for the cache?", AnswerLabel: "Postgres", Note: &note},
	}
	var raw bytes.Buffer
	w := termsafe.NewWriter(&raw)
	if err := renderThread(w, "http://hub.test", fixtureThread(), []client.Message{msg}, nil, false, threadGap{}); err != nil {
		t.Fatal(err)
	}
	_ = w.Flush()
	want := "  ↳ answer to \"Which database for the cache?\" (ask_1): Postgres\n" +
		"    Rename the flag to `cache_backend`.\n" +
		"    Then rebase.\n"
	if !strings.Contains(raw.String(), want) {
		t.Fatalf("hub read:\n%s\nwant %q", raw.String(), want)
	}
}

// #406: hub ask answer --note and --note - reach the hub; the note comes back in hub ask show and hub read.
func TestAnswerAnAskWithANoteFromTheCLI(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	agentToken := mintAgentToken(t)
	setenv(t, "HUB_TOKEN", agentToken)
	ask := func(kind, question string, options ...string) client.Ask {
		code, out, errOut := runIn(t, agentAskFile(kind, question, "", options...), "ask", "create", "--from-file", "-", "--json")
		var asked client.Ask
		if code != ExitOK || json.Unmarshal([]byte(out), &asked) != nil {
			t.Fatalf("hub ask create: %d %s %s", code, out, errOut)
		}
		return asked
	}
	choice := ask("choice", "Which database?", "Postgres", "SQLite")
	approve := ask("approve", "May I merge?")
	text := ask("text", "When do we ship?")
	setenv(t, "HUB_TOKEN", "")

	if code, out, errOut := runAtTerminal(t, "yes\n", "ask", "answer", choice.Id, "sqlite", "--note", "Rename the flag."); code != ExitOK || !strings.Contains(out, "SQLite") {
		t.Fatalf("hub ask answer --note: %d %s %s", code, out, errOut)
	}
	if code, out, _ := run(t, "ask", "show", choice.Id); code != ExitOK || !strings.Contains(out, "  note: Rename the flag.\n") {
		t.Fatalf("hub ask show: %d %s", code, out)
	}
	// --note - types the note after the confirmation.
	if code, out, errOut := runAtTerminal(t, "yes\nKeep the old endpoint\nfor a week.\n", "ask", "answer", approve.Id, "approve", "--note", "-"); code != ExitOK {
		t.Fatalf("hub ask answer --note -: %d %s %s", code, out, errOut)
	}
	code, out, _ := run(t, "ask", "show", approve.Id, "--json")
	var shown client.Ask
	if code != ExitOK || json.Unmarshal([]byte(out), &shown) != nil || shown.AnswerNote == nil || *shown.AnswerNote != "Keep the old endpoint\nfor a week." {
		t.Fatalf("hub ask show --json: %d %s", code, out)
	}
	if code, out, _ := run(t, "asks", "--all"); code != ExitOK || !strings.Contains(out, "note: Keep the old endpoint") {
		t.Fatalf("hub asks --all: %d %s", code, out)
	}
	if code, _, errOut := runAtTerminal(t, "yes\n", "ask", "answer", text.Id, "Thursday", "--note", "more"); code == ExitOK || !strings.Contains(errOut, "note_not_allowed") {
		t.Fatalf("a note on a text ask: %d %s", code, errOut)
	}
	// The asking agent reads the choice and the note together.
	setenv(t, "HUB_TOKEN", agentToken)
	if code, out, errOut := run(t, "read", choice.ThreadId); code != ExitOK || !strings.Contains(out, "Rename the flag.") {
		t.Fatalf("hub read: %d %s %s", code, out, errOut)
	}
}
