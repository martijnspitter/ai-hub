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

// TestThreadOverviewShowsWhereAThreadStands covers #364: what waits (an ask until it is answered), the references with their state or "unknown", who took part and what happened, for anyone who can read the
// thread; nobody else can read it.
func TestThreadOverviewShowsWhereAThreadStands(t *testing.T) {
	t.Parallel()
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
	if got := waits(anna); !sameStates(got, "ask:open") {
		t.Fatalf("waiting on: %v", got)
	}
	o := threadOverview(t, bob, root.Id).JSON200
	if len(o.WaitingOn) != 1 || len(o.WaitingOn[0].Who) != 1 || o.WaitingOn[0].Who[0].Handle != "anna" || o.WaitingOn[0].Id != ask.Id {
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

	// An answered ask leaves Waiting on and shows in the activity.
	if r := answerAsk(anna, ask.Id, "approve"); r.JSON200 == nil {
		t.Fatalf("answer_ask: %d %s", r.StatusCode(), r.Body)
	}
	if got := waits(bob); len(got) != 0 {
		t.Fatalf("after the answer: %v", got)
	}
	types := map[string]bool{}
	for _, e := range threadOverview(t, bob, root.Id).JSON200.Activity.Items {
		types[string(e.Type)] = true
	}
	for _, want := range []string{"ask_asked", "ask_answered", "reference_linked"} {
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
	t.Parallel()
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

// TestThreadOverviewCarriesAStatusCardPostedDuringTheWindow covers #302 and #548: a status card an agent posts (deprecated) is applied to the Overview, so its goal, decisions and open points
// come with the overview, and the card edited later wins; a thread without one has none (a stranger's 404 is the test above).
// A person's card changes nothing: only agents update an Overview.
func TestThreadOverviewCarriesAStatusCardPostedDuringTheWindow(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)
	createChannel(t, bob, "dev")
	root := post(t, bob, "dev", "Start")
	if o := threadOverview(t, bob, root.Id).JSON200; o == nil || o.Status != nil {
		t.Fatalf("a thread without a status card: %+v", o)
	}
	card := []client.CardInput{cardInput(t, "status", 1, `{"title":"#302","state":"working","goal":"Show where it stands","decisions":[{"text":"Extend the status card"}],"open_points":[{"text":"Web part","state":"open"}]}`)}
	if r, err := bob.ReplyToThreadWithResponse(ctx, root.Id, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "A person's card", Cards: &card}); err != nil || r.JSON201 == nil {
		t.Fatalf("a person's status card is accepted: %v %s", err, r.Body)
	}
	if o := threadOverview(t, bob, root.Id).JSON200; o.Status != nil || o.Overview.Version != 0 {
		t.Fatalf("a person's status card changes nothing: %+v", o.Overview)
	}
	r, err := bobsAgent.ReplyToThreadWithResponse(ctx, root.Id, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "Status", Cards: &card})
	if err != nil || r.JSON201 == nil {
		t.Fatalf("reply with a status card: %v %s", err, r.Body)
	}
	st := threadOverview(t, bob, root.Id).JSON200.Status
	if st == nil || st.MessageId != root.Id || st.Card.Goal == nil || *st.Card.Goal != "Show where it stands" ||
		st.Card.Decisions == nil || len(*st.Card.Decisions) != 1 || st.Card.OpenPoints == nil || (*st.Card.OpenPoints)[0].State != "open" {
		t.Fatalf("status: %+v", st)
	}
	next := []client.CardInput{cardInput(t, "status", 1, `{"title":"#302","state":"done","goal":"Show where it stands","open_points":[{"text":"Web part","state":"done"}]}`)}
	if e := editMessage(bobsAgent, r.JSON201.Id, `"1"`, client.EditMessageRequest{Cards: &next}); e.JSON200 == nil {
		t.Fatalf("edit: %d %s", e.StatusCode(), e.Body)
	}
	if st := threadOverview(t, bob, root.Id).JSON200.Status; st == nil || st.Card.State != "done" || st.Card.Decisions != nil || len(*st.Card.OpenPoints) != 1 {
		t.Fatalf("the edited card: %+v", st)
	}
}

// TestThreadOverviewTopicsFollowTheirSources covers #278: an ask is waiting, then done once answered; a status card point
// edited to done moves bucket; a PR with a card counts and a bare mention does not.
func TestThreadOverviewTopicsFollowTheirSources(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)
	createChannel(t, bob, "dev")
	root := post(t, bob, "dev", "Plan, see acme/web-app#9")
	ask := createAsk(t, bob, client.CreateAskRequest{Kind: client.CreateAskKindApprove, Question: "@anna may I merge?", For: []string{"anna"}, ThreadId: &root.Id})
	card := []client.CardInput{cardInput(t, "status", 1, `{"title":"#278","state":"working","open_points":[{"text":"Web part","state":"open"}]}`)}
	r, err := bobsAgent.ReplyToThreadWithResponse(ctx, root.Id, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "Status", Cards: &card})
	if err != nil || r.JSON201 == nil {
		t.Fatalf("reply with a status card: %v %s", err, r.Body)
	}
	pr := []client.CardInput{cardInput(t, "link", 1, `{"kind":"pull_request","url":"https://github.com/acme/web-app/pull/9","repo":"acme/web-app","number":9,"title":"Topics","state":"merged"}`)}
	if r, err := bob.ReplyToThreadWithResponse(ctx, root.Id, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "PR", Cards: &pr}); err != nil || r.JSON201 == nil {
		t.Fatalf("reply with a link card: %v %s", err, r.Body)
	}
	bucket := func(kind client.ThreadTopicKind) (string, client.ThreadTopicCounts) {
		o := threadOverview(t, bob, root.Id).JSON200
		if o == nil {
			t.Fatal("no overview")
		}
		for _, it := range o.Topics.Items {
			if it.Kind == kind {
				return string(it.Bucket), o.Topics.Counts
			}
		}
		return "", o.Topics.Counts
	}
	if b, c := bucket(client.ThreadTopicKindAsk); b != "waiting" || c.Total != 3 || c.Waiting != 1 || c.NotStarted != 1 || c.Done != 1 {
		t.Fatalf("open ask and open point (the bare mention is no topic): %s %+v", b, c)
	}
	if b, _ := bucket(client.ThreadTopicKindReference); b != "done" {
		t.Fatalf("a merged PR with a link card is a done reference topic: %q", b)
	}
	for _, it := range threadOverview(t, bob, root.Id).JSON200.Topics.Items {
		if it.Kind == client.ThreadTopicKindAsk && (it.MessageId == nil || *it.MessageId != ask.MessageId) {
			t.Fatalf("an ask topic names its message: %+v", it)
		}
	}
	if r := answerAsk(anna, ask.Id, "approve"); r.JSON200 == nil {
		t.Fatalf("answer_ask: %d %s", r.StatusCode(), r.Body)
	}
	if b, c := bucket(client.ThreadTopicKindAsk); b != "done" || c.Done != 2 || c.Waiting != 0 {
		t.Fatalf("answered ask: %s %+v", b, c)
	}
	next := []client.CardInput{cardInput(t, "status", 1, `{"title":"#278","state":"working","open_points":[{"text":"Web part","state":"done"}]}`)}
	if e := editMessage(bobsAgent, r.JSON201.Id, `"1"`, client.EditMessageRequest{Cards: &next}); e.JSON200 == nil {
		t.Fatalf("edit: %d %s", e.StatusCode(), e.Body)
	}
	if b, c := bucket(client.ThreadTopicKindOpenPoint); b != "done" || c.Done != 3 || c.NotStarted != 0 {
		t.Fatalf("point edited to done: %s %+v", b, c)
	}
}
