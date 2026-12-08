package app_test

import (
	"context"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/domain"
	messagingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// answerOf returns the answers reference of the one reply in the thread after its root.
func (h hub) answerMessage(t *testing.T, who auth.Actor, thread string) messagingapp.MessageView {
	t.Helper()
	_, msgs, _, err := h.messaging.Thread(context.Background(), who, thread, "", 50)
	if err != nil {
		t.Fatal(err)
	}
	var found []messagingapp.MessageView
	for _, m := range msgs {
		if m.Answers != nil {
			found = append(found, m)
		}
	}
	if len(found) != 1 {
		t.Fatalf("answer messages in %s: %d, want 1", thread, len(found))
	}
	return found[0]
}

// TestEveryAnswerKindCarriesItsQuestion covers #341: text, choice and approve answers (answer_ask) and an answer by
// reply each reference their ask, and the body quotes the question for text-only readers.
func TestEveryAnswerKindCarriesItsQuestion(t *testing.T) {
	ctx := context.Background()
	h := setup(t)
	anna, bob := h.person(t, "anna@acme.test", "Anna"), h.person(t, "bob@acme.test", "Bob")
	for _, tc := range []struct {
		name, answer, label string
		create              app.CreateAsk
		byReply             bool
	}{
		{"text", "after lunch", "after lunch", app.CreateAsk{Kind: domain.KindText, Question: "When do we ship?"}, false},
		{"choice", "postgres", "Postgres", app.CreateAsk{Kind: domain.KindChoice, Question: "Which database?", Options: []string{"Postgres", "SQLite"}}, false},
		{"approve", "approve", "Approved", app.CreateAsk{Kind: domain.KindApprove, Question: "May I merge?"}, false},
		{"deny", "deny", "Denied", app.CreateAsk{Kind: domain.KindApprove, Question: "May I deploy?"}, false},
		{"reply", "Thursday.", "Thursday.", app.CreateAsk{Kind: domain.KindText, Question: "And the release?"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.create.For = []string{"anna"}
			ask, err := h.asks.Create(ctx, bob, "c-"+tc.name, tc.create)
			if err != nil {
				t.Fatal(err)
			}
			if tc.byReply {
				_, err = h.messaging.Reply(ctx, anna, "r-"+tc.name, ask.Ask.ThreadID, tc.answer, nil, "", ask.Ask.ID)
			} else {
				_, err = h.asks.Answer(ctx, anna, "a-"+tc.name, ask.Ask.ID, tc.answer)
			}
			if err != nil {
				t.Fatal(err)
			}
			m := h.answerMessage(t, bob, ask.Ask.ThreadID)
			want := messagingapp.AnswerRef{
				AskID: ask.Ask.ID, QuestionMessageID: ask.Ask.MessageID, Question: tc.create.Question, Kind: tc.create.Kind,
				Answer: tc.answer, AnswerLabel: tc.label,
			}
			if tc.create.Kind == domain.KindChoice {
				want.Answer = "Postgres"
			}
			if *m.Answers != want {
				t.Fatalf("answers = %+v, want %+v", *m.Answers, want)
			}
			if !tc.byReply && m.Message.Body != domain.AnswerBody(ask.Ask.ID, tc.create.Kind, want.Answer, "") {
				t.Fatalf("body = %q", m.Message.Body)
			}
			if tc.byReply && m.Message.Body != tc.answer {
				t.Fatalf("an answer by reply keeps the person's own words: %q", m.Message.Body)
			}
		})
	}
}

// TestAnswersOutOfOrderEachNameTheirAsk covers #341: three open asks answered out of order, and each answer
// message names its own ask.
func TestAnswersOutOfOrderEachNameTheirAsk(t *testing.T) {
	ctx := context.Background()
	h := setup(t)
	anna, bob := h.person(t, "anna@acme.test", "Anna"), h.person(t, "bob@acme.test", "Bob")
	var asks []app.AskView
	for i, q := range []string{"Summary or full report?", "Keep the old API?", "Start the migration?"} {
		ask, err := h.asks.Create(ctx, bob, "c"+string(rune('0'+i)), app.CreateAsk{Kind: domain.KindApprove, Question: q, For: []string{"anna"}})
		if err != nil {
			t.Fatal(err)
		}
		asks = append(asks, ask)
	}
	for i, n := range []int{2, 0, 1} {
		if _, err := h.asks.Answer(ctx, anna, "a"+string(rune('0'+i)), asks[n].Ask.ID, "deny"); err != nil {
			t.Fatal(err)
		}
	}
	for _, ask := range asks {
		m := h.answerMessage(t, bob, ask.Ask.ThreadID)
		if m.Answers.AskID != ask.Ask.ID || m.Answers.Question != ask.Ask.Question {
			t.Fatalf("answer in the thread of %q names %+v", ask.Ask.Question, *m.Answers)
		}
	}
}

// TestDeletingTheAnswerRedactsItsReference: what the question and the answer said goes with the message.
func TestDeletingTheAnswerRedactsItsReference(t *testing.T) {
	ctx := context.Background()
	h := setup(t)
	anna, bob := h.person(t, "anna@acme.test", "Anna"), h.person(t, "bob@acme.test", "Bob")
	ask, err := h.asks.Create(ctx, bob, "c", app.CreateAsk{Kind: domain.KindText, Question: "Secret plan?", For: []string{"anna"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.asks.Answer(ctx, anna, "a", ask.Ask.ID, "the hidden answer"); err != nil {
		t.Fatal(err)
	}
	m := h.answerMessage(t, bob, ask.Ask.ThreadID)
	if _, err := h.messaging.DeleteMessage(ctx, anna, "d", m.Message.ID, nil); err != nil {
		t.Fatal(err)
	}
	var inEvents, inModel int
	if err := h.pool.QueryRow(ctx, `SELECT count(*) FROM events WHERE type = 'message.posted' AND payload::text LIKE '%hidden answer%'`).Scan(&inEvents); err != nil {
		t.Fatal(err)
	}
	if err := h.pool.QueryRow(ctx, `SELECT count(*) FROM messages WHERE id = $1 AND answers IS NOT NULL`, m.Message.ID).Scan(&inModel); err != nil {
		t.Fatal(err)
	}
	if inEvents != 0 || inModel != 0 {
		t.Fatalf("after deleting: %d events and %d rows still hold the answer", inEvents, inModel)
	}
}

func (h hub) rebuild(ctx context.Context) error {
	_, err := h.events.Rebuild(ctx, eventstore.AllProjections)
	return err
}

// TestDeletingTheQuestionKeepsTheAnswer: the answer is someone else's message (ADR-0027), so deleting the question
// removes only its copy: in the read model, in the events, and on replay.
func TestDeletingTheQuestionKeepsTheAnswer(t *testing.T) {
	ctx := context.Background()
	h := setup(t)
	anna, bob := h.person(t, "anna@acme.test", "Anna"), h.person(t, "bob@acme.test", "Bob")
	for _, tc := range []struct {
		name, answer string
		byReply      bool
		create       app.CreateAsk
	}{
		{"answer_ask", "approve", false, app.CreateAsk{Kind: domain.KindApprove, Question: "Secret plan?"}},
		{"reply", "Anna's own words.", true, app.CreateAsk{Kind: domain.KindText, Question: "Secret plan too?"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.create.For = []string{"anna"}
			ask, err := h.asks.Create(ctx, bob, "c-"+tc.name, tc.create)
			if err != nil {
				t.Fatal(err)
			}
			if tc.byReply {
				_, err = h.messaging.Reply(ctx, anna, "r-"+tc.name, ask.Ask.ThreadID, tc.answer, nil, "", ask.Ask.ID)
			} else {
				_, err = h.asks.Answer(ctx, anna, "a-"+tc.name, ask.Ask.ID, tc.answer)
			}
			if err != nil {
				t.Fatal(err)
			}
			before := h.answerMessage(t, bob, ask.Ask.ThreadID)
			// Bob's agent deletes its own question; Anna's answer is not its to delete.
			if _, err := h.messaging.DeleteMessage(ctx, bob, "d-"+tc.name, ask.Ask.MessageID, nil); err != nil {
				t.Fatal(err)
			}
			after := h.answerMessage(t, bob, ask.Ask.ThreadID)
			if after.Message.DeletedAt != nil || after.Message.Body != before.Message.Body || after.Message.Body == "" {
				t.Fatalf("the answer message changed: %+v", after.Message)
			}
			want := *before.Answers
			want.Question = ""
			if *after.Answers != want {
				t.Fatalf("answers = %+v, want %+v", *after.Answers, want)
			}
			var inEvents, inModel, answerEvents int
			q := tc.create.Question
			if err := h.pool.QueryRow(ctx, `SELECT count(*) FROM events WHERE payload::text LIKE '%' || $1 || '%'`, q[:6]).Scan(&inEvents); err != nil {
				t.Fatal(err)
			}
			if err := h.pool.QueryRow(ctx, `SELECT count(*) FROM messages WHERE answers::text LIKE '%' || $1 || '%' OR body LIKE '%' || $1 || '%'`, q[:6]).Scan(&inModel); err != nil {
				t.Fatal(err)
			}
			if err := h.pool.QueryRow(ctx, `SELECT count(*) FROM events WHERE type = 'message.posted' AND payload->'answers'->>'ask_id' = $1 AND redacted_by IS NOT NULL AND payload->>'answers_question' = ''`,
				ask.Ask.ID).Scan(&answerEvents); err != nil {
				t.Fatal(err)
			}
			if inEvents != 0 || inModel != 0 || answerEvents != 1 {
				t.Fatalf("after deleting the question: %d events and %d rows still hold it, %d answer events redacted (want 1)", inEvents, inModel, answerEvents)
			}
			// Replaying the log rebuilds the same read model: the answer, without the question.
			if err := h.rebuild(ctx); err != nil {
				t.Fatal(err)
			}
			replayed := h.answerMessage(t, bob, ask.Ask.ThreadID)
			if *replayed.Answers != want || replayed.Message.Body != before.Message.Body {
				t.Fatalf("after replay: %+v body %q", *replayed.Answers, replayed.Message.Body)
			}
		})
	}
}
