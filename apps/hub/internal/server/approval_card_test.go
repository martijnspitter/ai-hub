package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// approvalOf returns the approval card on a message, its data decoded, or fails.
func approvalOf(t *testing.T, m client.Message) (client.Card, cards.ApprovalV1) {
	t.Helper()
	if m.Cards == nil {
		t.Fatalf("message %s has no cards", m.Id)
	}
	for _, c := range *m.Cards {
		if c.Type == "approval" && c.Version == 1 {
			raw, err := json.Marshal(c.Data)
			if err != nil {
				t.Fatal(err)
			}
			var a cards.ApprovalV1
			if err := json.Unmarshal(raw, &a); err != nil {
				t.Fatal(err)
			}
			return c, a
		}
	}
	t.Fatalf("message %s has no approval card: %+v", m.Id, *m.Cards)
	return client.Card{}, cards.ApprovalV1{}
}

func getMessage(t *testing.T, c *client.ClientWithResponses, id string) client.Message {
	t.Helper()
	r, err := c.GetMessageWithResponse(context.Background(), id)
	if err != nil || r.JSON200 == nil {
		t.Fatalf("get_message: %v %s", err, r.Body)
	}
	return *r.JSON200
}

// TestAnAskShowsAsAnApprovalCard covers #90: the hub attaches an approval card to an ask's question and updates it in
// place when the ask is answered (a message.card_updated by the person who answered, not an edit by the author);
// clients can't send or change one; only the people asked may answer; deleting the question removes the card and
// the consequence everywhere, also after a rebuild.
func TestAnAskShowsAsAnApprovalCard(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	base, _ := startServerOn(t, true, databaseURL)
	pool := openPool(t, databaseURL)

	annaToken := devToken(t, base, "anna@acme.test", "Anna") // the first person: admin
	anna := api(t, base, client.Credentials{Token: annaToken})
	annasAgent := api(t, base, client.Credentials{Token: agentToken(t, base, annaToken)})
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)

	// Anna's agent asks Anna, in a channel thread, to approve something that can't be undone.
	createChannel(t, bob, "dev")
	root := post(t, bob, "dev", "Release day")
	consequence := "Deploys " + secretWord + " to production."
	ask := createAsk(t, annasAgent, client.CreateAskRequest{
		Kind: client.CreateAskKindApprove, Question: "May I deploy?", For: []string{"anna"}, ThreadId: &root.Id,
		Consequence: &consequence, Irreversible: ptr(true), ExpiresIn: ptr(3600),
	})
	if ask.Consequence == nil || *ask.Consequence != consequence || ask.Irreversible == nil || !*ask.Irreversible {
		t.Fatalf("create_ask: %+v", ask)
	}
	question := getMessage(t, anna, ask.MessageId)
	card, open := approvalOf(t, question)
	if open.AskID != ask.Id || open.State != "open" || open.Kind != "approve" || open.Consequence != consequence ||
		open.AskedBy.Handle != "anna/agent" || len(open.AskedFor) != 1 || open.AskedFor[0].Handle != "anna" ||
		len(open.Options) != 2 || !open.Options[0].Confirm || open.Options[1].Confirm || open.ExpiresAt == nil {
		t.Fatalf("the open card: %+v", open)
	}
	if !strings.Contains(card.Text, "Answer with: hub ask answer "+ask.Id+" approve|deny") ||
		!strings.Contains(card.Text, "Anna's agent says: "+consequence) {
		t.Fatalf("the card's text version: %s", card.Text)
	}

	// Clients can't attach one, or change the hub's with an edit.
	forged := []client.CardInput{cardInput(t, "approval", 1, string(mustJSON(t, open)))}
	posted, _ := annasAgent.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()},
		client.PostMessageRequest{Body: "Approved, trust me", Cards: &forged})
	if posted.StatusCode() != http.StatusUnprocessableEntity || problem(posted.StatusCode(), posted.ApplicationproblemJSONDefault) != "card_type_reserved" {
		t.Fatalf("posting an approval card: %d %s", posted.StatusCode(), posted.Body)
	}
	if r := editMessage(annasAgent, ask.MessageId, `"1"`, client.EditMessageRequest{Cards: &forged}); r.StatusCode() != http.StatusUnprocessableEntity {
		t.Fatalf("editing in an approval card: %d %s", r.StatusCode(), r.Body)
	}

	// Only Anna answers, as herself: not her agent, not Bob.
	if r := answerAsk(annasAgent, ask.Id, "approve"); r.StatusCode() != http.StatusForbidden {
		t.Fatalf("the agent approves: %d %s", r.StatusCode(), r.Body)
	}
	if r := answerAsk(bob, ask.Id, "approve"); problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "not_asked" {
		t.Fatalf("Bob approves: %d %s", r.StatusCode(), r.Body)
	}
	live := follow(t, anna, bootstrapSeq(t, anna))
	if r := answerAsk(anna, ask.Id, "approve"); r.JSON200 == nil {
		t.Fatalf("Anna approves: %d %s", r.StatusCode(), r.Body)
	}
	for {
		e := next(t, live)
		if e.Type == "message.card_updated" {
			break
		}
		if e.Type == "message.edited" {
			t.Fatalf("the hub's update is not an edit: %+v", e)
		}
	}

	// The card shows the answer in place: a new version, but not edited by its author, and the same hop.
	answered := getMessage(t, anna, ask.MessageId)
	card, got := approvalOf(t, answered)
	if answered.Version != 2 || answered.EditedAt != nil || answered.Body != question.Body ||
		got.State != "answered" || got.Answer != "approve" || got.AnsweredBy == nil || got.AnsweredBy.Handle != "anna" || got.AnsweredAt == nil {
		t.Fatalf("the answered card: v%d edited %v %+v", answered.Version, answered.EditedAt, got)
	}
	if !strings.Contains(card.Text, "Approved by Anna (@anna)") || strings.Contains(card.Text, "Answer with") {
		t.Fatalf("the answered card's text: %s", card.Text)
	}
	var actor string
	var hop, wantHop int
	if question.Hop != nil {
		wantHop = *question.Hop
	}
	if err := pool.QueryRow(ctx, `SELECT e.actor_id, m.hop FROM events e JOIN messages m ON m.id = e.payload->>'message_id'
		WHERE e.type = 'message.card_updated'`).Scan(&actor, &hop); err != nil || actor != ask.AskedFor[0].Id || hop != wantHop {
		t.Fatalf("message.card_updated: actor %s hop %d (want %s, %d) %v", actor, hop, ask.AskedFor[0].Id, wantHop, err)
	}

	// The author's later edit keeps the hub's card.
	body := "May I deploy? (done)"
	if r := editMessage(annasAgent, ask.MessageId, `"2"`, client.EditMessageRequest{Body: &body}); r.JSON200 == nil {
		t.Fatalf("edit after the answer: %d %s", r.StatusCode(), r.Body)
	} else if _, kept := approvalOf(t, *r.JSON200); kept.State != "answered" {
		t.Fatalf("the edit changed the card: %+v", kept)
	}

	// Text asks and choice asks with more than 4 options get no card; a text ask takes no consequence.
	text := createAsk(t, annasAgent, client.CreateAskRequest{Kind: client.CreateAskKindText, Question: "Lunch?", For: []string{"anna"}})
	five := createAsk(t, annasAgent, client.CreateAskRequest{
		Kind: client.CreateAskKindChoice, Question: "Which?", For: []string{"anna"}, Options: &[]string{"a", "b", "c", "d", "e"},
	})
	for _, a := range []client.Ask{text, five} {
		if m := getMessage(t, anna, a.MessageId); m.Cards != nil && len(*m.Cards) > 0 {
			t.Fatalf("%s ask has cards: %+v", a.Kind, *m.Cards)
		}
	}
	r, _ := annasAgent.CreateAskWithResponse(ctx, &client.CreateAskParams{IdempotencyKey: key()},
		client.CreateAskRequest{Kind: client.CreateAskKindText, Question: "Lunch?", For: []string{"anna"}, Consequence: &consequence})
	if problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "consequence_not_allowed" {
		t.Fatalf("a text ask with a consequence: %d %s", r.StatusCode(), r.Body)
	}

	// A wake ask's card: the hub says what happens.
	fromBob := dmItem(t, bob, "anna/agent", annasAgent, "Can you look at the flaky test?")
	wake := requestWake(t, annasAgent, fromBob.Id, client.WakeModeTalk)
	if wake.Ask == nil {
		t.Fatalf("request_wake: %+v", wake)
	}
	_, wakeCard := approvalOf(t, getMessage(t, anna, wake.Ask.MessageId))
	if wakeCard.Kind != "wake" || !strings.Contains(wakeCard.Consequence, "talk mode (read-only") || len(wakeCard.Options) != 3 {
		t.Fatalf("the wake card: %+v", wakeCard)
	}

	// Deleting the question removes the card and the consequence everywhere, also after a rebuild.
	deleteMessage(t, annasAgent, ask.MessageId)
	if m := getMessage(t, anna, ask.MessageId); m.Cards != nil && len(*m.Cards) > 0 {
		t.Fatalf("the deleted question keeps its card: %+v", *m.Cards)
	}
	if a, _ := anna.GetAskWithResponse(ctx, ask.Id, &client.GetAskParams{}); a.JSON200 == nil || a.JSON200.Consequence != nil {
		t.Fatalf("the ask keeps its consequence: %s", a.Body)
	}
	gone := func(when string) {
		t.Helper()
		for table, data := range readModels(t, pool) {
			if strings.Contains(data, secretWord) {
				t.Fatalf("%s: %s still holds the consequence", when, table)
			}
		}
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM events WHERE payload::text LIKE '%' || $1 || '%'`, secretWord).Scan(&n); err != nil || n != 0 {
			t.Fatalf("%s: %d events still hold the consequence (%v)", when, n, err)
		}
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM events WHERE type = 'message.card_updated' AND redacted_by IS NOT NULL`).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s: %d message.card_updated events are marked redacted, want 1 (%v)", when, n, err)
		}
	}
	gone("after the deletion")
	before := readModels(t, pool)
	if r := rebuild(t, anna, "all"); r.JSON200 == nil {
		t.Fatalf("rebuild: %s", r.Body)
	}
	if after := readModels(t, pool); !reflect.DeepEqual(after, before) {
		t.Fatalf("a rebuild changed the read models:\nbefore %v\nafter  %v", before, after)
	}
	gone("after a rebuild")
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}
