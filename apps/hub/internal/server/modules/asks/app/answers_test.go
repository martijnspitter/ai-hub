package app_test

import (
	"context"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/domain"
	messagingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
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
			if !tc.byReply && m.Message.Body != domain.AnswerBody(ask.Ask.ID, tc.create.Question, tc.create.Kind, want.Answer) {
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

// TestDeletingTheQuestionDeletesItsAnswerMessage: the answer message quotes the question, so it goes with it.
func TestDeletingTheQuestionDeletesItsAnswerMessage(t *testing.T) {
	ctx := context.Background()
	h := setup(t)
	anna, bob := h.person(t, "anna@acme.test", "Anna"), h.person(t, "bob@acme.test", "Bob")
	ask, err := h.asks.Create(ctx, bob, "c", app.CreateAsk{Kind: domain.KindApprove, Question: "Secret plan?", For: []string{"anna"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.asks.Answer(ctx, anna, "a", ask.Ask.ID, "approve"); err != nil {
		t.Fatal(err)
	}
	if _, err := h.messaging.DeleteMessage(ctx, bob, "d", ask.Ask.MessageID, nil); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := h.pool.QueryRow(ctx, `SELECT count(*) FROM messages WHERE thread_id = $1 AND deleted_at IS NULL AND (body LIKE '%Secret plan%' OR answers IS NOT NULL)`,
		ask.Ask.ThreadID).Scan(&left); err != nil {
		t.Fatal(err)
	}
	var inLog int
	if err := h.pool.QueryRow(ctx, `SELECT count(*) FROM events WHERE type = 'message.posted' AND payload::text LIKE '%Secret plan%'`).Scan(&inLog); err != nil {
		t.Fatal(err)
	}
	if left != 0 || inLog != 0 {
		t.Fatalf("after deleting the question: %d messages and %d events still quote it", left, inLog)
	}
}
