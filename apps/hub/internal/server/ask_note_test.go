package server_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func answerAskWithNote(c *client.ClientWithResponses, id, answer, note string) *client.AnswerAskResponse {
	resp, _ := c.AnswerAskWithResponse(context.Background(), id, &client.AnswerAskParams{IdempotencyKey: key()},
		client.AnswerAskRequest{Answer: answer, Note: &note})
	return resp
}

// An answer to a choice or approve ask can carry a note (#406): the ask, the answer message and so the asker's inbox
// item show it. A text ask, a note that is too long and a secret are refused, and the ask stays open.
func TestAnAnswerCarriesANote(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)

	choice := createAsk(t, bob, client.CreateAskRequest{
		Kind: client.CreateAskKindChoice, Question: "Which database for the cache?", For: []string{"anna"}, Options: &[]string{"Redis", "Postgres"},
	})
	secret := "use " + strings.Join([]string{"gh", "p_", strings.Repeat("Zq8Xv2Lm9T", 4)[:36]}, "")
	for name, tc := range map[string]struct{ note, code string }{
		"too long": {strings.Repeat("x", 4001), "note_too_long"},
		"a secret": {secret, "secret_detected"},
	} {
		if r := answerAskWithNote(anna, choice.Id, "Postgres", tc.note); r.StatusCode() != http.StatusUnprocessableEntity ||
			problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != tc.code {
			t.Fatalf("%s: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	if got, _ := anna.GetAskWithResponse(context.Background(), choice.Id, &client.GetAskParams{}); got.JSON200 == nil || got.JSON200.State != client.AskStateOpen {
		t.Fatalf("the ask after the refusals: %s", got.Body)
	}

	r := answerAskWithNote(anna, choice.Id, "postgres", "Rename the flag to `cache_backend`.")
	if a := r.JSON200; a == nil || a.Answer == nil || *a.Answer != "Postgres" || a.AnswerNote == nil || *a.AnswerNote != "Rename the flag to `cache_backend`." {
		t.Fatalf("answer_ask: %d %s", r.StatusCode(), r.Body)
	}
	var found *client.InboxItem
	for _, it := range inbox(t, bob) {
		if it.Message.Answers != nil && it.Message.Answers.AskId == choice.Id {
			found = &it
		}
	}
	if found == nil || found.Message.Answers.Note == nil || *found.Message.Answers.Note != "Rename the flag to `cache_backend`." ||
		found.Message.Body != "**Postgres** (answer to "+choice.Id+")\n\nRename the flag to `cache_backend`." {
		t.Fatalf("Bob's inbox: %v %+v", summary(inbox(t, bob)), found)
	}

	text := createAsk(t, bob, client.CreateAskRequest{Kind: client.CreateAskKindText, Question: "When do we ship?", For: []string{"anna"}})
	if r := answerAskWithNote(anna, text.Id, "Thursday", "and more"); r.StatusCode() != http.StatusUnprocessableEntity ||
		problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "note_not_allowed" {
		t.Fatalf("a note on a text ask: %d %s", r.StatusCode(), r.Body)
	}
}
