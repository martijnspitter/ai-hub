package server_test

import (
	"context"
	"slices"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The direct message the hub posts for an ask lands where the agent's other direct messages do (ADR-0008, #833): Anna's
// agent asking Bob is the conversation of Anna and Bob, with the agent as author and not a participant, and Bob's answer
// still reaches it. An ask to its own owner stays their conversation.
func TestAnAgentsAskToAPersonLandsInItsOwnersConversation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)

	annaBob := startDM(t, anna, "bob")
	ask := createAsk(t, annasAgent, client.CreateAskRequest{Kind: client.CreateAskKindApprove, Question: "May I merge #12?", For: []string{"bob"}})
	if ask.ChannelId != annaBob.Id {
		t.Fatalf("the ask is in conversation %s, want the one of Anna and Bob, %s", ask.ChannelId, annaBob.Id)
	}
	if r, _ := bob.ListDirectConversationsWithResponse(ctx, &client.ListDirectConversationsParams{}); r.JSON200 == nil || len(r.JSON200.Data) != 1 {
		t.Fatalf("Bob has one conversation, with Anna: %s", r.Body)
	}
	if r, _ := bob.GetDirectConversationWithResponse(ctx, annaBob.Id); r.JSON200 == nil || !slices.Equal(handles(r.JSON200.Participants), []string{"anna", "bob"}) {
		t.Fatalf("the agent is not added as a participant: %s", r.Body)
	}

	// Bob is asked, and so is Anna (the normal direct message item: it is her conversation); her agent is not told of its own ask.
	if itemOfKind(inbox(t, bob), client.InboxItemKindAsk, ask.MessageId) == nil {
		t.Fatalf("Bob's inbox has no ask item: %v", summary(inbox(t, bob)))
	}
	if it, ok := itemsOf(t, anna, annaBob.Id)[ask.MessageId]; !ok || it.Kind != client.InboxItemKindDM {
		t.Fatalf("Anna's item for her agent's ask: %+v (found %v)", it, ok)
	}
	if items := itemsOf(t, annasAgent, annaBob.Id); len(items) != 0 {
		t.Fatalf("the agent is told of its own ask: %+v", items)
	}

	// Bob's answer reaches the agent, though it is no participant: it wrote the thread. The ask is answered.
	if r := answerAsk(bob, ask.Id, "approve"); r.JSON200 == nil || r.JSON200.State != client.AskStateAnswered {
		t.Fatalf("answer_ask: %d %s", r.StatusCode(), r.Body)
	}
	got := itemsOf(t, annasAgent, annaBob.Id)
	var answers int
	for _, it := range got {
		if it.Message.Answers != nil && it.Message.Answers.AskId == ask.Id && it.Message.Answers.Answer == "approve" {
			answers++
		}
	}
	if answers != 1 {
		t.Fatalf("the agent's inbox has %d items with the answer, want 1: %+v", answers, got)
	}
	if r, _ := annasAgent.GetAskWithResponse(ctx, ask.Id, &client.GetAskParams{}); r.JSON200 == nil || r.JSON200.State != client.AskStateAnswered ||
		r.JSON200.Answer == nil || *r.JSON200.Answer != "approve" {
		t.Fatalf("the asker's view of the ask: %s", r.Body)
	}

	// An ask to its own owner is their conversation, as before.
	own := createAsk(t, annasAgent, client.CreateAskRequest{Kind: client.CreateAskKindApprove, Question: "May I deploy?", For: []string{"anna"}})
	if own.ChannelId == annaBob.Id {
		t.Fatalf("the ask to the owner went to the conversation with Bob")
	}
	if r, _ := anna.GetDirectConversationWithResponse(ctx, own.ChannelId); r.JSON200 == nil || !sameHandles(r.JSON200.Participants, "anna", "anna/agent") {
		t.Fatalf("an ask to the owner: %s", r.Body)
	}
}
