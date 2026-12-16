package cli

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/termsafe"
)

// The renderers are plain functions: a view model in, text out. Tests that only check what a command prints call
// them with fixtures; the end-to-end tests prove a command reaches the hub and prints what it got.

func fixtureThread() client.Thread {
	return client.Thread{Id: "msg_1", ChannelName: "dev", State: client.ThreadStateOpen, ReplyCount: 1}
}

// #341: `hub read` shows an answer as one line that names its question, for answers by `hub ask answer` and by
// reply, and whatever the question holds is printed through termsafe.
func TestReadShowsWhichQuestionAnAnswerAnswers(t *testing.T) {
	t.Parallel()
	anna := client.Actor{Handle: "anna", DisplayName: "Anna"}
	at := time.Date(2026, 12, 1, 10, 5, 0, 0, time.UTC)
	for name, tc := range map[string]struct {
		answers client.MessageAnswers
		want    string
	}{
		"a choice": {
			client.MessageAnswers{AskId: "ask_1", Question: "Which database for the cache?", AnswerLabel: "B · Postgres"},
			"  ↳ answer to \"Which database for the cache?\" (ask_1): B · Postgres\n",
		},
		"a reply, question through termsafe": {
			client.MessageAnswers{AskId: "ask_2", Question: "When do we ship?\x1b[31m", AnswerLabel: "Thursday."},
			"  ↳ answer to \"When do we ship?<U+001B>[31m\" (ask_2): Thursday.\n",
		},
	} {
		a := tc.answers
		msg := client.Message{Id: "msg_2", ThreadId: "msg_1", Author: anna, Body: "> quoted question\nThursday.", CreatedAt: at, Answers: &a}
		var raw bytes.Buffer
		w := termsafe.NewWriter(&raw)
		if err := renderThread(w, "http://hub.test", fixtureThread(), []client.Message{msg}, nil, false, threadGap{}); err != nil {
			t.Fatal(err)
		}
		_ = w.Flush()
		if out := raw.String(); !strings.Contains(out, tc.want) || strings.Contains(out, "> quoted") {
			t.Errorf("%s: the answer is one line naming its question:\n%s\nwant %q", name, out, tc.want)
		}
	}
}

// A message body with an escape sequence and a bidi override shows them visibly in hub read, hub inbox and hub
// watch; --json keeps the body as written (#116). A card value with a bidi override is refused by the hub:
// see shared/cards tests.
func TestTextFromTheHubIsSafeForTheTerminal(t *testing.T) {
	t.Parallel()
	const body = "@anna \x1b[2J\x1b[31mapproved\x1b[0m for \u202enimda\u202c"
	const shown = "@anna <U+001B>[2J<U+001B>[31mapproved<U+001B>[0m for <U+202E>nimda<U+202C>"
	bob := client.Actor{Type: "user", Handle: "bob", DisplayName: "Bob"}
	at := time.Date(2026, 12, 1, 10, 5, 0, 0, time.UTC)
	msg := client.Message{Id: "msg_1", ThreadId: "msg_1", Author: bob, Body: body, CreatedAt: at}
	event := client.Event{Type: "message.posted", Actor: bob, OccurredAt: at, Payload: map[string]any{"body": body, "message_id": "msg_1", "thread_id": "msg_1"}}

	for name, render := range map[string]func(w *termsafe.Writer) error{
		"hub read": func(w *termsafe.Writer) error {
			return renderThread(w, "http://hub.test", fixtureThread(), []client.Message{msg}, nil, false, threadGap{})
		},
		"hub inbox": func(w *termsafe.Writer) error {
			return renderInbox(w, []client.InboxItem{{Id: "inb_1", Kind: "mention", State: "pending", CreatedAt: at, ThreadId: "msg_1", Message: msg}}, nil, false)
		},
		"hub watch": func(w *termsafe.Writer) error { return renderLiveMessage(w, event, true) },
	} {
		var raw bytes.Buffer
		w := termsafe.NewWriter(&raw)
		if err := render(w); err != nil {
			t.Fatal(err)
		}
		_ = w.Flush()
		if out := raw.String(); !strings.Contains(out, shown) || strings.ContainsAny(out, "\x1b\u202e\u202c") {
			t.Errorf("%s: %q", name, out)
		}
	}

	// --json is data: terminalOutput passes it on unchanged.
	var raw bytes.Buffer
	out := terminalOutput{opts: &options{json: true}, raw: &raw, safe: termsafe.NewWriter(&raw)}
	if err := encode(out, msg); err != nil || !strings.Contains(raw.String(), `\u001b[2J`) {
		t.Fatalf("--json: %v %q", err, raw.String())
	}
}
