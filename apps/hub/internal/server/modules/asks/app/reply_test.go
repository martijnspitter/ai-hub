package app_test

import (
	"context"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// messagesIn counts the messages of a thread, the root included.
func (h hub) messagesIn(t *testing.T, thread string) int {
	t.Helper()
	var n int
	if err := h.pool.QueryRow(context.Background(), `SELECT count(*) FROM messages WHERE thread_id = $1`, thread).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// askItemOpen reports whether the person has an open ask item for the ask's question.
func (h hub) askItemOpen(t *testing.T, who auth.Actor, v app.AskView) bool {
	t.Helper()
	var n int
	if err := h.pool.QueryRow(context.Background(),
		`SELECT count(*) FROM inbox_items WHERE recipient_id = $1 AND message_id = $2 AND kind = 'ask' AND state IN ('pending', 'delivered', 'acked')`,
		who.ID, v.Ask.MessageID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n > 0
}

func (h hub) agentOf(t *testing.T, owner auth.Actor, handle string) auth.Actor {
	t.Helper()
	found, err := h.identity.ProfilesByHandle(context.Background(), []string{handle})
	if err != nil || found[handle].ID == "" {
		t.Fatalf("agent %s: %v %v", handle, found, err)
	}
	return auth.Actor{Kind: auth.KindAgent, ID: found[handle].ID, UserID: owner.UserID, Credential: auth.CredentialAgent}
}

// TestReplyingToATextAskAnswersItInOneWrite covers #271: the addressee's reply, naming the ask, is the answer: one
// message (not two), the ask answered with the reply's text, and the inbox item done.
func TestReplyingToATextAskAnswersItInOneWrite(t *testing.T) {
	ctx := context.Background()
	h := setup(t)
	anna, bob := h.person(t, "anna@acme.test", "Anna"), h.person(t, "bob@acme.test", "Bob")
	ask, err := h.asks.Create(ctx, bob, "k1", app.CreateAsk{Kind: domain.KindText, Question: "When do we ship?", For: []string{"anna"}})
	if err != nil {
		t.Fatal(err)
	}
	if !h.askItemOpen(t, anna, ask) {
		t.Fatal("the ask is not in Anna's inbox")
	}

	if _, err := h.messaging.Reply(ctx, anna, "k2", ask.Ask.ThreadID, "Thursday.", nil, "", ask.Ask.ID); err != nil {
		t.Fatal(err)
	}

	got, err := h.asks.Ask(ctx, anna, ask.Ask.ID)
	if err != nil || got.Ask.State != domain.StateAnswered || got.Ask.Answer == nil || *got.Ask.Answer != "Thursday." ||
		got.AnsweredBy == nil || got.AnsweredBy.ID != anna.ID {
		t.Fatalf("the ask after the reply: %+v %v", got.Ask, err)
	}
	if h.askItemOpen(t, anna, got) {
		t.Fatal("the ask item stays open")
	}
	if n := h.messagesIn(t, ask.Ask.ThreadID); n != 2 {
		t.Fatalf("messages in the thread: %d, want the question and one reply", n)
	}
}

func TestReplyingWithoutNamingAnAskLeavesATextAskOpen(t *testing.T) {
	ctx := context.Background()
	h := setup(t)
	anna, bob := h.person(t, "anna@acme.test", "Anna"), h.person(t, "bob@acme.test", "Bob")
	ask, err := h.asks.Create(ctx, bob, "k1", app.CreateAsk{Kind: domain.KindText, Question: "When do we ship?", For: []string{"anna"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.messaging.Reply(ctx, anna, "k2", ask.Ask.ThreadID, "Not an answer.", nil, "", ""); err != nil {
		t.Fatal(err)
	}
	got, _ := h.asks.Ask(ctx, anna, ask.Ask.ID)
	if got.Ask.State != domain.StateOpen || !h.askItemOpen(t, anna, got) {
		t.Fatalf("a reply that names no ask changed it: %+v", got.Ask)
	}
}

// TestReplyingToAChoiceAskCompletesTheItemOnly: free text isn't one of the options, so the ask stays open.
func TestReplyingToAChoiceOrApproveAskCompletesTheItemOnly(t *testing.T) {
	ctx := context.Background()
	h := setup(t)
	anna, bob, carol := h.person(t, "anna@acme.test", "Anna"), h.person(t, "bob@acme.test", "Bob"), h.person(t, "carol@acme.test", "Carol")
	for _, in := range []app.CreateAsk{
		{Kind: domain.KindChoice, Question: "Which database?", Options: []string{"Postgres", "SQLite"}, For: []string{"anna", "carol"}},
		{Kind: domain.KindApprove, Question: "Deploy now?", For: []string{"anna", "carol"}},
	} {
		ask, err := h.asks.Create(ctx, bob, "ask-"+in.Kind, in)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := h.messaging.Reply(ctx, anna, "reply-"+in.Kind, ask.Ask.ThreadID, "Let me think about it.", nil, "", ""); err != nil {
			t.Fatal(err)
		}
		got, _ := h.asks.Ask(ctx, anna, ask.Ask.ID)
		if got.Ask.State != domain.StateOpen {
			t.Fatalf("%s: the ask closed: %+v", in.Kind, got.Ask)
		}
		if h.askItemOpen(t, anna, got) {
			t.Fatalf("%s: Anna's item stays open", in.Kind)
		}
		if !h.askItemOpen(t, carol, got) {
			t.Fatalf("%s: Carol's item was completed by Anna's reply", in.Kind)
		}
	}
}

func TestOnlyThePersonAskedAnswersByReplying(t *testing.T) {
	ctx := context.Background()
	h := setup(t)
	anna, bob := h.person(t, "anna@acme.test", "Anna"), h.person(t, "bob@acme.test", "Bob")
	ask, err := h.asks.Create(ctx, bob, "k1", app.CreateAsk{Kind: domain.KindText, Question: "When do we ship?", For: []string{"anna"}})
	if err != nil {
		t.Fatal(err)
	}
	// The asker is in the thread, but the ask isn't for them.
	if _, err := h.messaging.Reply(ctx, bob, "k2", ask.Ask.ThreadID, "Friday.", nil, "", ask.Ask.ID); code(err) != "not_asked" {
		t.Fatalf("the asker answering: %v", err)
	}
	got, _ := h.asks.Ask(ctx, anna, ask.Ask.ID)
	if got.Ask.State != domain.StateOpen {
		t.Fatalf("someone else answered: %+v", got.Ask)
	}
	if n := h.messagesIn(t, ask.Ask.ThreadID); n != 1 {
		t.Fatalf("a refused answer posted its reply: %d messages", n)
	}
}

func TestAnAgentNeverAnswersOrClearsAnAskByReplying(t *testing.T) {
	ctx := context.Background()
	h := setup(t)
	anna, bob := h.person(t, "anna@acme.test", "Anna"), h.person(t, "bob@acme.test", "Bob")
	agent := h.agentOf(t, anna, "anna/agent")
	ask, err := h.asks.Create(ctx, bob, "k1", app.CreateAsk{Kind: domain.KindText, Question: "When do we ship?", For: []string{"anna"}})
	if err != nil {
		t.Fatal(err)
	}
	choice, err := h.asks.Create(ctx, bob, "k2", app.CreateAsk{Kind: domain.KindApprove, Question: "Deploy now?", For: []string{"anna"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.messaging.Reply(ctx, agent, "k3", ask.Ask.ThreadID, "Thursday.", nil, "", ask.Ask.ID); code(err) != "person_only" {
		t.Fatalf("an agent naming an ask: %v", err)
	}
	// Anna's agent replies in the threads of both asks, as itself (it was told about the thread): nothing changes.
	for _, thread := range []string{ask.Ask.ThreadID, choice.Ask.ThreadID} {
		_, _ = h.messaging.Reply(ctx, agent, "k4-"+thread, thread, "On it.", nil, "", "")
	}
	for _, v := range []app.AskView{ask, choice} {
		got, _ := h.asks.Ask(ctx, anna, v.Ask.ID)
		if got.Ask.State != domain.StateOpen || !h.askItemOpen(t, anna, got) {
			t.Fatalf("the agent changed %s: %+v", v.Ask.Kind, got.Ask)
		}
	}
}

func TestAReplyInAnotherThreadDoesNotAnswer(t *testing.T) {
	ctx := context.Background()
	h := setup(t)
	anna, bob := h.person(t, "anna@acme.test", "Anna"), h.person(t, "bob@acme.test", "Bob")
	ask, err := h.asks.Create(ctx, bob, "k1", app.CreateAsk{Kind: domain.KindText, Question: "When do we ship?", For: []string{"anna"}})
	if err != nil {
		t.Fatal(err)
	}
	other, err := h.messaging.PostDirect(ctx, bob, "k2", mustSpace(t, h, ask), "Something else.", nil, "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.messaging.Reply(ctx, anna, "k3", other.Message.ID, "Thursday.", nil, "", ask.Ask.ID); code(err) != "ask_not_in_thread" {
		t.Fatalf("a reply in another thread: %v", err)
	}
	if n := h.messagesIn(t, other.Message.ThreadID); n != 1 {
		t.Fatalf("a refused answer posted its reply: %d messages", n)
	}
	// And a plain reply there leaves the ask alone.
	if _, err := h.messaging.Reply(ctx, anna, "k4", other.Message.ID, "Thursday.", nil, "", ""); err != nil {
		t.Fatal(err)
	}
	if got, _ := h.asks.Ask(ctx, anna, ask.Ask.ID); got.Ask.State != domain.StateOpen {
		t.Fatalf("a reply in another thread answered: %+v", got.Ask)
	}
}

func mustSpace(t *testing.T, h hub, v app.AskView) string {
	t.Helper()
	return v.Ask.SpaceID
}
