package server_test

import (
	"net/http"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// An ask is answered only by a person it is for, never by its asker or by an agent (ADR-0027), whatever its kind.
// These pin the refusals of answer_ask for a text ask and a wake ask (the owner's approval of a wake-up).
func TestOnlyAPersonTheAskIsForAnswersIt(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)

	text, err := bob.CreateAskWithResponse(t.Context(), &client.CreateAskParams{IdempotencyKey: key()},
		completeAsk(client.CreateAskRequest{Kind: client.CreateAskKindText, Question: "Lunch?", For: []string{"anna"}}))
	if err != nil || text.JSON201 == nil {
		t.Fatalf("create_ask: %v %s", err, text.Body)
	}
	for name, c := range map[string]*client.ClientWithResponses{"the asker": bob, "the asker's agent": bobsAgent, "the asked person's agent": annasAgent} {
		if r := answerAsk(c, text.JSON201.Id, "noon"); r.JSON200 != nil || r.StatusCode() != http.StatusForbidden {
			t.Errorf("%s answering the text ask: %d %s", name, r.StatusCode(), r.Body)
		}
	}

	// A wake ask is for the agent's owner: not the agent, and not the sender whose message it is about.
	fromBob := dmItem(t, bob, "anna/agent", annasAgent, "Can you look at the flaky test?")
	wake := requestWake(t, annasAgent, fromBob.Id, client.WakeModeWork)
	if wake.Ask == nil {
		t.Fatalf("request_wake: %+v", wake)
	}
	for name, c := range map[string]*client.ClientWithResponses{"the sender": bob, "the agent itself": annasAgent, "the sender's agent": bobsAgent} {
		if r := answerAsk(c, wake.Ask.Id, "approve"); r.JSON200 != nil || (r.StatusCode() != http.StatusForbidden && r.StatusCode() != http.StatusNotFound) {
			t.Errorf("%s answering the wake ask: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	if got := openHandoffAsk(t, anna, wake.Ask.Id); got.State != client.AskStateOpen {
		t.Errorf("the refused answers closed the wake ask: %s", got.State)
	}
	if r := answerAsk(anna, wake.Ask.Id, "deny"); r.JSON200 == nil {
		t.Errorf("the owner answering the wake ask: %d %s", r.StatusCode(), r.Body)
	}
}
