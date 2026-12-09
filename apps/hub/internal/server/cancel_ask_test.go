package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// secretWord is in the questions that get deleted: it must vanish everywhere.
const secretWord = "kiwi-quartz-17"

func deleteMessage(t *testing.T, c *client.ClientWithResponses, id string) {
	t.Helper()
	r, err := c.DeleteMessageWithResponse(context.Background(), id, &client.DeleteMessageParams{IdempotencyKey: key()})
	if err != nil || r.JSON200 == nil {
		t.Fatalf("delete_message: %v %s", err, r.Body)
	}
}

// waitForAsk long-polls get_ask in the background, like a runner waiting for its owner's answer.
func waitForAsk(c *client.ClientWithResponses, id string) <-chan *client.GetAskResponse {
	waited := make(chan *client.GetAskResponse, 1)
	go func() {
		r, _ := c.GetAskWithResponse(context.Background(), id, &client.GetAskParams{Wait: ptr(30)})
		waited <- r
	}()
	time.Sleep(200 * time.Millisecond)
	return waited
}

func waited(t *testing.T, ch <-chan *client.GetAskResponse) client.Ask {
	t.Helper()
	select {
	case r := <-ch:
		if r == nil || r.JSON200 == nil {
			t.Fatalf("get_ask?wait: %+v", r)
		}
		return *r.JSON200
	case <-time.After(10 * time.Second):
		t.Fatal("get_ask?wait didn't return when the question was deleted")
		return client.Ask{}
	}
}

// TestDeletingAnAsksQuestionCancelsIt covers #117: deleting the question cancels an open ask (a waiting get_ask
// returns cancelled, answering is ask_closed, the inbox items close), a wake ask's runner reads it as deny, and
// what the question said is gone from the API, the stream replay, the database and a rebuild, whatever the ask's
// state.
func TestDeletingAnAsksQuestionCancelsIt(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	base, _ := startServerOn(t, true, databaseURL)
	pool := openPool(t, databaseURL)

	annaToken := devToken(t, base, "anna@acme.test", "Anna") // the first person: admin
	anna := api(t, base, client.Credentials{Token: annaToken})
	annasAgent := api(t, base, client.Credentials{Token: agentToken(t, base, annaToken)})
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	carol, _ := signIn(t, base, "carol@acme.test", "Carol", false)

	// Bob asks Anna and Carol in a channel thread, waits for the answer, then deletes his question.
	createChannel(t, bob, "dev")
	root := post(t, bob, "dev", "Which flavour for the release name?")
	choice := createAsk(t, bob, client.CreateAskRequest{
		Kind: client.CreateAskKindChoice, Question: "Is it " + secretWord + "?", For: []string{"anna", "carol"},
		ThreadId: &root.Id, Options: &[]string{secretWord, "something else"},
	})
	if itemOfKind(inbox(t, anna), client.InboxItemKindAsk, choice.MessageId) == nil {
		t.Fatalf("Anna has no ask item: %v", summary(inbox(t, anna)))
	}
	bobWaits := waitForAsk(bob, choice.Id)
	deleteMessage(t, bob, choice.MessageId)
	if got := waited(t, bobWaits); got.State != client.AskStateCancelled || got.Question != "" || len(got.Options) != 0 || got.Answer != nil {
		t.Fatalf("the waiting asker gets the cancelled ask: %+v", got)
	}
	if r := answerAsk(carol, choice.Id, secretWord); r.StatusCode() != http.StatusConflict || problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "ask_closed" {
		t.Fatalf("answering a cancelled ask: %d %s", r.StatusCode(), r.Body)
	}
	for name, c := range map[string]*client.ClientWithResponses{"anna": anna, "carol": carol} {
		if it := itemOfKind(inbox(t, c), client.InboxItemKindAsk, choice.MessageId); it != nil {
			t.Fatalf("%s's ask item stays open: %+v", name, it)
		}
		closed := itemOfKind(inbox(t, c, client.InboxItemStateDismissed), client.InboxItemKindAsk, choice.MessageId)
		if closed == nil || closed.Ask == nil || closed.Ask.State != client.AskStateCancelled || closed.Ask.Question != "" {
			t.Fatalf("%s's closed ask item: %+v", name, closed)
		}
	}
	listed, _ := bob.ListAsksWithResponse(ctx, &client.ListAsksParams{State: &[]client.AskState{client.AskStateCancelled}})
	if listed.JSON200 == nil || len(listed.JSON200.Data) != 1 || listed.JSON200.Data[0].Id != choice.Id {
		t.Fatalf("list_asks?state=cancelled: %s", listed.Body)
	}
	if open, _ := bob.ListAsksWithResponse(ctx, &client.ListAsksParams{}); open.JSON200 == nil || len(open.JSON200.Data) != 0 {
		t.Fatalf("list_asks (open): %s", open.Body)
	}

	// An answered ask stays answered when its question is deleted, but loses what the question said.
	// Its context (#609) is part of what the question said: it goes too, wherever it was copied.
	approve := createAsk(t, annasAgent, client.CreateAskRequest{
		Kind: client.CreateAskKindApprove, Question: "May I ship " + secretWord + "?", For: []string{"anna"},
		Context:        ptr("About " + secretWord + ".\n\n```mermaid\ngraph LR; A-->B\n```\n\n```go\nfunc main() {}\n```"),
		Analyses:       &[]client.AskOptionAnalysis{{Option: "approve", Analysis: "Ships " + secretWord + "."}},
		Recommendation: ptr("Approve " + secretWord + "."),
	})
	if approve.Context == nil || !strings.Contains(*approve.Context, secretWord) || approve.Analyses == nil || len(*approve.Analyses) != 1 {
		t.Fatalf("the ask carries its context: %+v", approve)
	}
	if r := answerAsk(anna, approve.Id, "approve"); r.JSON200 == nil {
		t.Fatalf("answer_ask: %d %s", r.StatusCode(), r.Body)
	}
	deleteMessage(t, annasAgent, approve.MessageId)
	if got, _ := anna.GetAskWithResponse(ctx, approve.Id, &client.GetAskParams{}); got.JSON200 == nil ||
		got.JSON200.State != client.AskStateAnswered || got.JSON200.Question != "" || *got.JSON200.Answer != "approve" ||
		got.JSON200.Context != nil || got.JSON200.Recommendation != nil || got.JSON200.Analyses == nil || len(*got.JSON200.Analyses) != 0 {
		t.Fatalf("an answered ask whose question was deleted: %s", got.Body)
	}

	// A wake ask: Bob writes to Anna's agent, its runner waits for Anna, and Anna deletes the question instead of
	// answering it. The runner gets cancelled: it doesn't start.
	fromBob := dmItem(t, bob, "anna/agent", annasAgent, "Can you look at the flaky test?")
	wake := requestWake(t, annasAgent, fromBob.Id, client.WakeModeWork)
	if wake.Ask == nil {
		t.Fatalf("request_wake: %+v", wake)
	}
	runnerWaits := waitForAsk(annasAgent, wake.Ask.Id)
	deleteMessage(t, anna, wake.Ask.MessageId)
	if got := waited(t, runnerWaits); got.State != client.AskStateCancelled || got.Answer != nil {
		t.Fatalf("the waiting runner gets the cancelled wake ask: %+v", got)
	}
	if r := answerAsk(anna, wake.Ask.Id, "approve"); r.StatusCode() != http.StatusConflict {
		t.Fatalf("approving a cancelled wake ask: %d %s", r.StatusCode(), r.Body)
	}
	if again := requestWake(t, annasAgent, fromBob.Id, client.WakeModeWork); again.Ask == nil || again.Ask.State != client.AskStateCancelled {
		t.Fatalf("asking again returns the cancelled wake ask: %+v", again)
	}

	// The stream's replay never shows the deleted questions.
	streamCtx, stop := context.WithCancel(ctx)
	defer stop()
	resp, frames := openStream(t, streamCtx, base, annaToken, "?after=0", "")
	defer func() { _ = resp.Body.Close() }()
	for cancelled := 0; cancelled < 2; {
		f := next(t, frames)
		raw, _ := json.Marshal(f.data)
		if strings.Contains(string(raw), secretWord) {
			t.Fatalf("the replay shows a deleted question: %s", raw)
		}
		if f.event == "ask.cancelled" {
			cancelled++
		}
	}

	// Nor does the database: read models and the event log, also after a rebuild.
	noQuestion := func(when string) {
		t.Helper()
		for table, data := range readModels(t, pool) {
			if strings.Contains(data, secretWord) {
				t.Fatalf("%s: %s still holds a deleted question", when, table)
			}
		}
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM events WHERE payload::text LIKE '%' || $1 || '%'`, secretWord).Scan(&n); err != nil || n != 0 {
			t.Fatalf("%s: %d events still hold a deleted question (%v)", when, n, err)
		}
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM events WHERE type = 'ask.created' AND redacted_by IS NOT NULL`).Scan(&n); err != nil || n != 3 {
			t.Fatalf("%s: %d ask.created events are marked redacted, want 3 (%v)", when, n, err)
		}
	}
	noQuestion("after the deletions")
	before := readModels(t, pool)
	if r := rebuild(t, anna, "all"); r.JSON200 == nil {
		t.Fatalf("rebuild: %s", r.Body)
	}
	if after := readModels(t, pool); !reflect.DeepEqual(after, before) {
		t.Fatalf("a rebuild changed the read models:\nbefore %v\nafter  %v", before, after)
	}
	noQuestion("after a rebuild")
}
