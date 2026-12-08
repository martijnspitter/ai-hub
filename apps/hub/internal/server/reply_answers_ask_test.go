package server_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func replyNaming(c *client.ClientWithResponses, thread, body string, ask *string) *client.ReplyToThreadResponse {
	r, _ := c.ReplyToThreadWithResponse(context.Background(), thread, &client.ReplyToThreadParams{IdempotencyKey: key()},
		client.ReplyToThreadRequest{Body: body, AnswersAskId: ask})
	return r
}

// TestReplyingToAnAskInItsThreadAnswersIt covers #271 over HTTP: the addressee's reply naming the ask is its answer
// (one message), a plain reply to a choice ask only completes the item, and an agent token, a session token
// included, can do neither.
func TestReplyingToAnAskInItsThreadAnswersIt(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	// Bob asks Anna in the thread Carol started; Anna's agent is woken in it, with a thread-scoped session token.
	text := createAsk(t, w.bob, client.CreateAskRequest{Kind: client.CreateAskKindText, Question: "@anna when do we ship?", For: []string{"anna"}, ThreadId: &w.woke.Id})
	choice := createAsk(t, w.bob, client.CreateAskRequest{
		Kind: client.CreateAskKindChoice, Question: "@anna Postgres or SQLite?", For: []string{"anna"}, ThreadId: &w.woke.Id,
		Options: &[]string{"Postgres", "SQLite"},
	})
	messages := func() int {
		r, _ := w.anna.GetThreadWithResponse(ctx, w.woke.ThreadId, &client.GetThreadParams{})
		if r.JSON200 == nil {
			t.Fatalf("get_thread: %s", r.Body)
		}
		return len(r.JSON200.Messages)
	}
	before := messages()

	// An agent token, and its session token, can't name an ask: person_only, and nothing is posted.
	for name, c := range map[string]*client.ClientWithResponses{"agent token": w.annasAgent, "session token": w.woken(t)} {
		r := replyNaming(c, w.woke.ThreadId, "Thursday.", &text.Id)
		if r.StatusCode() != http.StatusForbidden || problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "person_only" {
			t.Fatalf("%s naming an ask: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	// And the agent's plain reply in the thread clears neither of its owner's asks.
	if r := replyNaming(w.annasAgent, w.woke.ThreadId, "On it.", nil); r.JSON201 == nil {
		t.Fatalf("the agent's plain reply: %d %s", r.StatusCode(), r.Body)
	}
	for _, id := range []string{text.Id, choice.Id} {
		got, _ := w.anna.GetAskWithResponse(ctx, id, &client.GetAskParams{})
		if got.JSON200 == nil || got.JSON200.State != client.AskStateOpen {
			t.Fatalf("the agent changed ask %s: %s", id, got.Body)
		}
	}
	if itemOfKind(inbox(t, w.anna), client.InboxItemKindAsk, text.MessageId) == nil || itemOfKind(inbox(t, w.anna), client.InboxItemKindAsk, choice.MessageId) == nil {
		t.Fatal("the agent's reply cleared an ask item")
	}
	if n := messages(); n != before+1 {
		t.Fatalf("messages: %d, want %d (only the agent's plain reply)", n, before+1)
	}

	// Someone the ask isn't for: refused, nothing posted.
	if r := replyNaming(w.bob, w.woke.ThreadId, "Friday.", &text.Id); r.StatusCode() != http.StatusForbidden || problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "not_asked" {
		t.Fatalf("the asker naming the ask: %d %s", r.StatusCode(), r.Body)
	}
	// Another thread: refused.
	if r := replyNaming(w.anna, w.elsewhere.ThreadId, "Friday.", &text.Id); r.StatusCode() != http.StatusUnprocessableEntity || problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "ask_not_in_thread" {
		t.Fatalf("a reply in another thread: %d %s", r.StatusCode(), r.Body)
	}
	// A choice ask can't be answered by a reply.
	if r := replyNaming(w.anna, w.woke.ThreadId, "Postgres", &choice.Id); r.StatusCode() != http.StatusUnprocessableEntity || problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "reply_cannot_answer" {
		t.Fatalf("a reply naming a choice ask: %d %s", r.StatusCode(), r.Body)
	}
	if n := messages(); n != before+1 {
		t.Fatalf("a refused reply posted: %d messages", n)
	}

	// Anna's reply naming the text ask is the answer: one message, the ask answered, its item done.
	r := replyNaming(w.anna, w.woke.ThreadId, "Thursday.", &text.Id)
	if r.JSON201 == nil {
		t.Fatalf("the answering reply: %d %s", r.StatusCode(), r.Body)
	}
	got, _ := w.anna.GetAskWithResponse(ctx, text.Id, &client.GetAskParams{})
	if got.JSON200 == nil || got.JSON200.State != client.AskStateAnswered || got.JSON200.Answer == nil || *got.JSON200.Answer != "Thursday." ||
		got.JSON200.AnsweredBy == nil || got.JSON200.AnsweredBy.Id != w.annaMe.User.Id {
		t.Fatalf("the ask after the reply: %s", got.Body)
	}
	if itemOfKind(inbox(t, w.anna), client.InboxItemKindAsk, text.MessageId) != nil {
		t.Fatal("the text ask's item stays open")
	}
	if n := messages(); n != before+2 {
		t.Fatalf("messages: %d, want %d (one for the answer)", n, before+2)
	}
	if bobs := latestIn(t, w.bob, w.woke.ThreadId); bobs.Id != r.JSON201.Id || bobs.Body != "Thursday." {
		t.Fatalf("the asker sees the answer as the thread's last message: %+v", bobs)
	}

	// A plain reply to the choice ask completes Anna's item; the ask stays open with its options.
	if r := replyNaming(w.anna, w.woke.ThreadId, "Still thinking.", nil); r.JSON201 == nil {
		t.Fatalf("the plain reply: %d %s", r.StatusCode(), r.Body)
	}
	if itemOfKind(inbox(t, w.anna), client.InboxItemKindAsk, choice.MessageId) != nil {
		t.Fatal("the choice ask's item stays open after a reply")
	}
	if got, _ := w.anna.GetAskWithResponse(ctx, choice.Id, &client.GetAskParams{}); got.JSON200 == nil || got.JSON200.State != client.AskStateOpen {
		t.Fatalf("the choice ask after a free-text reply: %s", got.Body)
	}
	// It can still be answered with an option.
	if r := answerAsk(w.anna, choice.Id, "Postgres"); r.JSON200 == nil {
		t.Fatalf("answering the choice ask after: %d %s", r.StatusCode(), r.Body)
	}
}
