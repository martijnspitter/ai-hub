package server_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// TestAnOpenAsksQuestionCantBeEdited covers #128: while an ask is open its question can't be edited (409
// ask_question_locked), so everyone answers what the ask recorded; others still get 403 first; an edit that changes
// nothing passes; once the ask is answered the message may change, and the ask keeps the question as it was asked.
func TestAnOpenAsksQuestionCantBeEdited(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base, _ := startServerOn(t, true, testpg.Database(t))
	annaToken := devToken(t, base, "anna@acme.test", "Anna") // the first person: admin
	anna := api(t, base, client.Credentials{Token: annaToken})
	annasAgent := api(t, base, client.Credentials{Token: agentToken(t, base, annaToken)})
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)

	createChannel(t, bob, "dev")
	root := post(t, bob, "dev", "Release day")
	ask := createAsk(t, annasAgent, client.CreateAskRequest{
		Kind: client.CreateAskKindApprove, Question: "May I deploy v2?", For: []string{"anna"}, ThreadId: &root.Id,
	})

	changed := "May I deploy v3?"
	if r := editMessage(annasAgent, ask.MessageId, `"1"`, client.EditMessageRequest{Body: &changed}); r.StatusCode() != http.StatusConflict ||
		problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "ask_question_locked" {
		t.Fatalf("editing an open ask's question: %d %s", r.StatusCode(), r.Body)
	}
	if r := editMessage(bob, ask.MessageId, `"1"`, client.EditMessageRequest{Body: &changed}); problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "message_edit_forbidden" {
		t.Fatalf("someone else: %d %s", r.StatusCode(), r.Body)
	}
	same := "May I deploy v2?"
	if r := editMessage(annasAgent, ask.MessageId, `"1"`, client.EditMessageRequest{Body: &same}); r.JSON200 == nil || r.JSON200.Version != 1 {
		t.Fatalf("an edit that changes nothing: %d %s", r.StatusCode(), r.Body)
	}
	if m, _ := anna.GetMessageWithResponse(ctx, ask.MessageId); m.JSON200 == nil || m.JSON200.Body != same || m.JSON200.Version != 1 {
		t.Fatalf("the question changed: %s", m.Body)
	}

	// Answered: the message may change; the ask keeps what was asked.
	if r := answerAsk(anna, ask.Id, "approve"); r.JSON200 == nil {
		t.Fatalf("answer_ask: %d %s", r.StatusCode(), r.Body)
	}
	// (Version 2: the hub updated the question's approval card with the answer, #90.)
	if r := editMessage(annasAgent, ask.MessageId, `"2"`, client.EditMessageRequest{Body: &changed}); r.JSON200 == nil || r.JSON200.Body != changed {
		t.Fatalf("editing an answered ask's question: %d %s", r.StatusCode(), r.Body)
	}
	if got, _ := anna.GetAskWithResponse(ctx, ask.Id, &client.GetAskParams{}); got.JSON200 == nil || got.JSON200.Question != same {
		t.Fatalf("the ask's record of its question: %s", got.Body)
	}

	// A message that asks nothing is edited as before.
	plain := post(t, bob, "dev", "Lunch?")
	later := "Lunch at noon?"
	if r := editMessage(bob, plain.Id, `"1"`, client.EditMessageRequest{Body: &later}); r.JSON200 == nil {
		t.Fatalf("a plain message: %d %s", r.StatusCode(), r.Body)
	}
}
