package server_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// TestTheHubDecidesWakeUpsAsItemsArrive covers #155: the hub decides the talk-mode wake-up as an item lands in an
// agent's inbox, so the owner's wake ask is there while no runner runs, and request_wake reads that decision.
func TestTheHubDecidesWakeUpsAsItemsArrive(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	base, _ := startServerOn(t, true, databaseURL)
	pool := openPool(t, databaseURL)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	registerRunner(t, anna, "anna's laptop") // the hub asks only for an agent with a runner (#167)
	wakeAsks := func() []client.InboxItem {
		return slices.DeleteFunc(inbox(t, anna), func(it client.InboxItem) bool { return it.Ask == nil || it.Ask.Kind != client.AskKindWake })
	}
	agentItem := func(id string) client.InboxItem {
		for _, it := range inbox(t, annasAgent) {
			if it.Id == id {
				return it
			}
		}
		t.Fatalf("no item %s in Anna's agent's inbox", id)
		return client.InboxItem{}
	}

	// Bob writes to Anna's agent. No runner asked anything, yet Anna's wake ask is in her inbox.
	fromBob := dmItem(t, bob, "anna/agent", annasAgent, "Can you look at the flaky test?")
	w := fromBob.Wake
	if w == nil || w.State != client.InboxItemWakePending || w.AskId == nil {
		t.Fatalf("the item's wake decision: %+v", w)
	}
	asks := wakeAsks()
	if len(asks) != 1 || asks[0].Ask.Id != *w.AskId || asks[0].Ask.Wake == nil || asks[0].Ask.Wake.ItemId != fromBob.Id ||
		asks[0].Ask.Wake.Mode != client.WakeModeTalk || !slices.Equal(asks[0].Ask.Options, []string{"approve", "approve_thread", "deny"}) {
		t.Fatalf("Anna's wake asks: %v", summary(asks))
	}

	// The runner's request_wake reads the decision: the same ask, no new one.
	if r := requestWake(t, annasAgent, fromBob.Id, client.WakeModeTalk); r.Decision != client.WakeRuleAskOwner || r.Ask == nil || r.Ask.Id != *w.AskId {
		t.Fatalf("request_wake: %+v", r)
	}
	if n := len(wakeAsks()); n != 1 {
		t.Fatalf("request_wake asked Anna again: %d wake asks", n)
	}

	// Anna approves; the item says so.
	if r := answerAsk(anna, *w.AskId, "approve"); r.JSON200 == nil {
		t.Fatalf("answer_ask: %d %s", r.StatusCode(), r.Body)
	}
	if got := agentItem(fromBob.Id).Wake; got == nil || got.State != client.InboxItemWakeApproved || got.AskId == nil || *got.AskId != *w.AskId {
		t.Fatalf("the item after the approval: %+v", got)
	}

	// Anna's own message is approved at once, without an ask (#68); her own items have no wake decision.
	fromAnna := dmItem(t, anna, "anna/agent", annasAgent, "Summarise #12 for me.")
	if got := fromAnna.Wake; got == nil || got.State != client.InboxItemWakeApproved || got.AskId != nil {
		t.Fatalf("the owner's message: %+v", got)
	}
	for _, it := range inbox(t, anna) {
		if it.Wake != nil {
			t.Fatalf("a person's item with a wake decision: %+v", it)
		}
	}

	// A deny rule declines at once, and Bob hears it in his thread.
	deny := client.WakeRuleDeny
	if r, _ := anna.SetAgentPolicyWithResponse(ctx, &client.SetAgentPolicyParams{IdempotencyKey: key()},
		client.SetAgentPolicyRequest{WakeTalk: &deny}); r.JSON200 == nil {
		t.Fatalf("set_agent_policy: %s", r.Body)
	}
	denied := dmItem(t, bob, "anna/agent", annasAgent, "And the other flaky test?")
	if got := denied.Wake; got == nil || got.State != client.InboxItemWakeDeclined || got.AskId != nil {
		t.Fatalf("a denied wake-up: %+v", got)
	}
	if notice := latestIn(t, bob, denied.ThreadId); notice.Author.Type != client.ActorTypeSystem ||
		!strings.Contains(notice.Body, "Anna doesn't let it wake up for talk") {
		t.Fatalf("the deny notice: %+v", notice)
	}
	if r := requestWake(t, annasAgent, denied.Id, client.WakeModeTalk); r.Decision != client.WakeRuleDeny {
		t.Fatalf("request_wake for a declined item: %+v", r)
	}

	// Items from before the hub decided have no decision until request_wake makes it.
	auto := client.WakeRuleAuto
	if r, _ := anna.SetAgentPolicyWithResponse(ctx, &client.SetAgentPolicyParams{IdempotencyKey: key()},
		client.SetAgentPolicyRequest{WakeTalk: &auto}); r.JSON200 == nil {
		t.Fatalf("set_agent_policy: %s", r.Body)
	}
	old := dmItem(t, bob, "anna/agent", annasAgent, "One more thing.")
	if _, err := pool.Exec(ctx, "DELETE FROM wake_requests WHERE item_id = $1", old.Id); err != nil {
		t.Fatal(err)
	}
	if got := agentItem(old.Id).Wake; got != nil {
		t.Fatalf("an item without a decision: %+v", got)
	}
	if r := requestWake(t, annasAgent, old.Id, client.WakeModeTalk); r.Decision != client.WakeRuleAuto {
		t.Fatalf("request_wake for an item from before: %+v", r)
	}
	if got := agentItem(old.Id).Wake; got == nil || got.State != client.InboxItemWakeApproved {
		t.Fatalf("the item after request_wake: %+v", got)
	}
}

// TestOneOpenWakeAskPerThreadAndSender covers #730: while the owner's wake ask for a sender's message in a thread is
// open, that sender's next message there joins it instead of asking again, and the one answer decides both.
func TestOneOpenWakeAskPerThreadAndSender(t *testing.T) {
	t.Parallel()
	databaseURL := testpg.Database(t)
	base, _ := startServerOn(t, true, databaseURL)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	carol, _ := signIn(t, base, "carol@acme.test", "Carol", false)
	registerRunner(t, anna, "anna's laptop")
	openWakeAsks := func() int {
		n := 0
		for _, it := range inbox(t, anna) {
			if it.Ask != nil && it.Ask.Kind == client.AskKindWake && it.Ask.State == client.AskStateOpen {
				n++
			}
		}
		return n
	}
	itemFor := func(messageID string) client.InboxItem {
		for _, it := range inbox(t, annasAgent) {
			if it.MessageId == messageID {
				return it
			}
		}
		t.Fatalf("no item for %s in Anna's agent's inbox", messageID)
		return client.InboxItem{}
	}

	first := dmItem(t, bob, "anna/agent", annasAgent, "Can you look at the flaky test?")
	if first.Wake == nil || first.Wake.AskId == nil {
		t.Fatalf("the first message's wake: %+v", first.Wake)
	}
	ask := *first.Wake.AskId

	// Bob's follow-up in the same thread joins the open ask.
	second := itemFor(reply(t, bob, first.ThreadId, "@anna/agent It fails about once in ten runs.").Id)
	if second.Wake == nil || second.Wake.State != client.InboxItemWakePending || second.Wake.AskId == nil || *second.Wake.AskId != ask {
		t.Fatalf("the follow-up's wake: %+v (want ask %s)", second.Wake, ask)
	}
	if r := requestWake(t, annasAgent, second.Id, client.WakeModeTalk); r.Ask == nil || r.Ask.Id != ask {
		t.Fatalf("request_wake for the follow-up: %+v", r)
	}
	if n := openWakeAsks(); n != 1 {
		t.Fatalf("%d open wake asks after Bob's follow-up, want 1", n)
	}

	// Someone else in the same thread is asked about on their own: approving Bob says nothing about Carol.
	createChannel(t, anna, "dev")
	root := post(t, bob, "dev", "@anna/agent the deploy is red")
	bobs := itemFor(root.Id)
	carols := itemFor(reply(t, carol, root.Id, "@anna/agent and the staging one too").Id)
	if bobs.Wake == nil || carols.Wake == nil || bobs.Wake.AskId == nil || carols.Wake.AskId == nil ||
		*bobs.Wake.AskId == *carols.Wake.AskId || *bobs.Wake.AskId == ask {
		t.Fatalf("two senders in a thread: %+v, %+v", bobs.Wake, carols.Wake)
	}

	// One answer decides both of Bob's messages in the first thread.
	if r := answerAsk(anna, ask, "approve"); r.JSON200 == nil {
		t.Fatalf("answer_ask: %d %s", r.StatusCode(), r.Body)
	}
	for _, id := range []string{first.MessageId, second.MessageId} {
		if got := itemFor(id).Wake; got == nil || got.State != client.InboxItemWakeApproved {
			t.Fatalf("after the approval, %s: %+v", id, got)
		}
	}

	// Once it is answered, Bob's next message is a new question.
	third := itemFor(reply(t, bob, first.ThreadId, "@anna/agent Still failing.").Id)
	if third.Wake == nil || third.Wake.AskId == nil || *third.Wake.AskId == ask {
		t.Fatalf("a message after the answer: %+v", third.Wake)
	}
}
