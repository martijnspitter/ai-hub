package app_test

import (
	"context"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/domain"
)

// TestAnAnswerCarriesItsNote covers #406: the note of a choice or approve answer is on the event, the ask, the answer
// message (body and answers) and so in the asker's inbox item; the ask and the message are what the web reads.
func TestAnAnswerCarriesItsNote(t *testing.T) {
	ctx := context.Background()
	h := setup(t)
	anna, bob := h.person(t, "anna@acme.test", "Anna"), h.person(t, "bob@acme.test", "Bob")
	for _, tc := range []struct {
		name, answer, label, note string
		create                    app.CreateAsk
	}{
		{"choice", "postgres", "Postgres", "Rename the flag to `cache_backend`.", app.CreateAsk{Kind: domain.KindChoice, Question: "Which database?", Options: []string{"Redis", "Postgres"}}},
		{"approve", "approve", "Approved", "Keep the old endpoint for a week.", app.CreateAsk{Kind: domain.KindApprove, Question: "May I merge?"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.create.For = []string{"anna"}
			ask, err := h.asks.Create(ctx, bob, "c-"+tc.name, tc.create)
			if err != nil {
				t.Fatal(err)
			}
			view, err := h.asks.AnswerWithNote(ctx, anna, "a-"+tc.name, ask.Ask.ID, tc.answer, "  "+tc.note+"\n")
			if err != nil {
				t.Fatal(err)
			}
			if view.Ask.AnswerNote == nil || *view.Ask.AnswerNote != tc.note {
				t.Fatalf("the ask's note = %v", view.Ask.AnswerNote)
			}
			m := h.answerMessage(t, bob, ask.Ask.ThreadID)
			if m.Answers.Note != tc.note || m.Answers.AnswerLabel != tc.label {
				t.Fatalf("answers = %+v", *m.Answers)
			}
			if want := domain.AnswerBody(ask.Ask.ID, tc.create.Kind, m.Answers.Answer, tc.note); m.Message.Body != want {
				t.Fatalf("body = %q, want %q", m.Message.Body, want)
			}
			var onEvent int
			if err := h.pool.QueryRow(ctx, `SELECT count(*) FROM events WHERE type = 'ask.answered' AND payload->>'ask_id' = $1
				AND payload->>'note' = $2 AND payload->>'answer_message_id' = $3`, ask.Ask.ID, tc.note, m.Message.ID).Scan(&onEvent); err != nil {
				t.Fatal(err)
			}
			if onEvent != 1 {
				t.Fatalf("ask.answered events with the note: %d, want 1", onEvent)
			}
		})
	}
}

// TestAnAnswerWithoutANoteHasNone: no note on the event, the message or the ask.
func TestAnAnswerWithoutANoteHasNone(t *testing.T) {
	ctx := context.Background()
	h := setup(t)
	anna, bob := h.person(t, "anna@acme.test", "Anna"), h.person(t, "bob@acme.test", "Bob")
	ask, err := h.asks.Create(ctx, bob, "c", app.CreateAsk{Kind: domain.KindApprove, Question: "May I merge?", For: []string{"anna"}})
	if err != nil {
		t.Fatal(err)
	}
	view, err := h.asks.AnswerWithNote(ctx, anna, "a", ask.Ask.ID, "approve", "   ")
	if err != nil || view.Ask.AnswerNote != nil {
		t.Fatalf("answer: %v note %v", err, view.Ask.AnswerNote)
	}
	if m := h.answerMessage(t, bob, ask.Ask.ThreadID); m.Answers.Note != "" || strings.Contains(m.Message.Body, "\n") {
		t.Fatalf("the message: %+v", m)
	}
}

// TestATextAskRefusesANote: the answer already is text (422), and the ask stays open.
func TestATextAskRefusesANote(t *testing.T) {
	ctx := context.Background()
	h := setup(t)
	anna, bob := h.person(t, "anna@acme.test", "Anna"), h.person(t, "bob@acme.test", "Bob")
	ask, err := h.asks.Create(ctx, bob, "c", app.CreateAsk{Kind: domain.KindText, Question: "When?", For: []string{"anna"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.asks.AnswerWithNote(ctx, anna, "a", ask.Ask.ID, "Thursday", "and more"); code(err) != "note_not_allowed" {
		t.Fatalf("a note on a text ask: %v", err)
	}
	if view, err := h.asks.Ask(ctx, anna, ask.Ask.ID); err != nil || view.Ask.State != domain.StateOpen {
		t.Fatalf("the ask: %+v %v", view.Ask, err)
	}
}

// TestDeletingTheAnswerRemovesTheNote covers #406 with #114: the note goes from the answer message, the event, and the ask.
func TestDeletingTheAnswerRemovesTheNote(t *testing.T) {
	ctx := context.Background()
	h := setup(t)
	anna, bob := h.person(t, "anna@acme.test", "Anna"), h.person(t, "bob@acme.test", "Bob")
	ask, err := h.asks.Create(ctx, bob, "c", app.CreateAsk{Kind: domain.KindApprove, Question: "May I merge?", For: []string{"anna"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.asks.AnswerWithNote(ctx, anna, "a", ask.Ask.ID, "approve", "the hidden note"); err != nil {
		t.Fatal(err)
	}
	m := h.answerMessage(t, bob, ask.Ask.ThreadID)
	if _, err := h.messaging.DeleteMessage(ctx, anna, "d", m.Message.ID, nil); err != nil {
		t.Fatal(err)
	}
	var inEvents, inAsk, inMessages int
	if err := h.pool.QueryRow(ctx, `SELECT count(*) FROM events WHERE payload::text LIKE '%hidden note%'`).Scan(&inEvents); err != nil {
		t.Fatal(err)
	}
	if err := h.pool.QueryRow(ctx, `SELECT count(*) FROM asks WHERE id = $1 AND answer_note IS NOT NULL`, ask.Ask.ID).Scan(&inAsk); err != nil {
		t.Fatal(err)
	}
	if err := h.pool.QueryRow(ctx, `SELECT count(*) FROM messages WHERE body LIKE '%hidden note%' OR answers::text LIKE '%hidden note%'`).Scan(&inMessages); err != nil {
		t.Fatal(err)
	}
	if inEvents != 0 || inAsk != 0 || inMessages != 0 {
		t.Fatalf("after deleting: %d events, %d asks, %d messages still hold the note", inEvents, inAsk, inMessages)
	}
	// The answer itself stays on the ask: only the note is the message's.
	if view, err := h.asks.Ask(ctx, anna, ask.Ask.ID); err != nil || view.Ask.State != domain.StateAnswered || view.Ask.AnswerNote != nil {
		t.Fatalf("the ask: %+v %v", view.Ask, err)
	}
	// A rebuild from the log (the note is blanked there) doesn't bring it back.
	if err := h.rebuild(ctx); err != nil {
		t.Fatal(err)
	}
	if err := h.pool.QueryRow(ctx, `SELECT count(*) FROM asks WHERE id = $1 AND answer_note IS NOT NULL`, ask.Ask.ID).Scan(&inAsk); err != nil || inAsk != 0 {
		t.Fatalf("after a rebuild: %d %v", inAsk, err)
	}
}
