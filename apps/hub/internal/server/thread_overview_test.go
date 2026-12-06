package server_test

import (
	"context"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func threadOverview(t *testing.T, c *client.ClientWithResponses, thread string) *client.GetThreadOverviewResponse {
	t.Helper()
	r, err := c.GetThreadOverviewWithResponse(context.Background(), thread, &client.GetThreadOverviewParams{})
	if err != nil {
		t.Fatalf("get_thread_overview: %v", err)
	}
	return r
}

// TestThreadOverviewShowsWhereAThreadStands covers #364: what waits (an ask until it is answered, a task until it is
// done), the references with their state or "unknown", who took part and what happened, for anyone who can read the
// thread; nobody else can read it.
func TestThreadOverviewShowsWhereAThreadStands(t *testing.T) {
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	createChannel(t, bob, "dev")
	root := post(t, bob, "dev", "Fix the flaky test, see acme/web-app#9 and `acme/web-app#77`.")
	linked := []client.CardInput{cardInput(t, "link", 1, `{"kind":"pull_request","title":"agent CLI","url":"https://github.com/acme/web-app/pull/42","state":"merged","repo":"acme/web-app","number":42}`)}
	if r, err := annasAgent.ReplyToThreadWithResponse(ctx, root.Id, &client.ReplyToThreadParams{IdempotencyKey: key()},
		client.ReplyToThreadRequest{Body: "PR is up.", Cards: &linked}); err != nil || r.JSON201 == nil {
		t.Fatalf("reply with a link card: %v %s", err, r.Body)
	}
	ask := createAsk(t, bob, client.CreateAskRequest{Kind: client.CreateAskKindApprove, Question: "@anna may I merge?", For: []string{"anna"}, ThreadId: &root.Id})
	createTask(t, bob, root.Id, "Add the clock fake")
	waits := func(c *client.ClientWithResponses) []string {
		r := threadOverview(t, c, root.Id)
		if r.JSON200 == nil {
			t.Fatalf("get_thread_overview: %d %s", r.StatusCode(), r.Body)
		}
		var out []string
		for _, w := range r.JSON200.WaitingOn {
			out = append(out, string(w.Kind)+":"+w.State)
		}
		return out
	}
	if got := waits(anna); !sameStates(got, "ask:open", "task:open") {
		t.Fatalf("waiting on: %v", got)
	}
	o := threadOverview(t, bob, root.Id).JSON200
	if len(o.WaitingOn) != 2 || len(o.WaitingOn[0].Who) != 1 || o.WaitingOn[0].Who[0].Handle != "anna" || o.WaitingOn[0].Id != ask.Id {
		t.Fatalf("the ask waits on Anna: %+v", o.WaitingOn)
	}
	// References: the one in the text has no state, the card's has; code is skipped.
	refs := map[string]string{}
	for _, r := range o.References {
		refs[r.Label] = r.State
	}
	if len(refs) != 2 || refs["acme/web-app#9"] != "unknown" || refs["acme/web-app#42"] != "merged" {
		t.Fatalf("references: %+v", o.References)
	}
	if len(o.Participants) != 3 || o.Participants[0].Handle != "bob" || o.Participants[1].Handle != "anna/agent" || o.Participants[2].Handle != "anna" {
		t.Fatalf("participants: %+v", o.Participants)
	}
	if o.State != "open" { // (the ask woke Anna's agent, which shows as an agent state)
		t.Fatalf("agents and state: %+v", o)
	}

	// An answered ask leaves Waiting on and shows in the activity; a claimed task moves.
	if r := answerAsk(anna, ask.Id, "approve"); r.JSON200 == nil {
		t.Fatalf("answer_ask: %d %s", r.StatusCode(), r.Body)
	}
	if got := waits(bob); !sameStates(got, "task:open") {
		t.Fatalf("after the answer: %v", got)
	}
	if claimReady(t, annasAgent) == nil {
		t.Fatal("no task to claim")
	}
	if got := waits(bob); !sameStates(got, "task:claimed") {
		t.Fatalf("after the claim: %v", got)
	}
	types := map[string]bool{}
	for _, e := range threadOverview(t, bob, root.Id).JSON200.Activity.Items {
		types[string(e.Type)] = true
	}
	for _, want := range []string{"ask_asked", "ask_answered", "task_created", "task_updated", "reference_linked"} {
		if !types[want] {
			t.Errorf("no %s in the activity: %v", want, types)
		}
	}
	if r, _ := bob.GetThreadOverviewWithResponse(ctx, root.Id, &client.GetThreadOverviewParams{ActivityLimit: ptr(2)}); r.JSON200 == nil || len(r.JSON200.Activity.Items) != 2 || !r.JSON200.Activity.More {
		t.Fatalf("a capped activity: %s", r.Body)
	}
}

// TestThreadOverviewIsAsInvisibleAsTheThread covers #364 and ADR-0007: a direct conversation's overview is a 404 for
// someone outside it, and what an agent is doing shows as state only (the response has no session, transcript or note).
func TestThreadOverviewIsAsInvisibleAsTheThread(t *testing.T) {
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	carol, _ := signIn(t, base, "carol@acme.test", "Carol", false)
	item := dmItem(t, bob, "anna/agent", annasAgent, "Can you look at the flaky test?")
	for name, c := range map[string]*client.ClientWithResponses{"bob": bob, "anna": anna} {
		r := threadOverview(t, c, item.ThreadId)
		if r.JSON200 == nil || len(r.JSON200.Agents) != 1 || r.JSON200.Agents[0].Agent.Handle != "anna/agent" {
			t.Fatalf("%s's overview: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	if r := threadOverview(t, carol, item.ThreadId); r.StatusCode() != 404 {
		t.Fatalf("a stranger's overview of a direct thread: %d %s", r.StatusCode(), r.Body)
	}
}
