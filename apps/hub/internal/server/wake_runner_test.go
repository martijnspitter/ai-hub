package server_test

import (
	"context"
	"slices"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// TestWakeAsksComeOnlyForAgentsWithARunner covers #167: without a runner (none registered, or all revoked) nothing
// could act on a wake ask, so the decision stays pending without one; a runner that asks later gets the asks of the
// last 24 hours.
func TestWakeAsksComeOnlyForAgentsWithARunner(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	base, _ := startServerOn(t, true, databaseURL)
	pool := openPool(t, databaseURL)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	wakeAsks := func() []client.InboxItem {
		return slices.DeleteFunc(inbox(t, anna), func(it client.InboxItem) bool { return it.Ask == nil || it.Ask.Kind != client.AskKindWake })
	}
	wakeOf := func(id string) *client.InboxItemWake {
		for _, it := range inbox(t, annasAgent) {
			if it.Id == id {
				return it.Wake
			}
		}
		t.Fatalf("no item %s in Anna's agent's inbox", id)
		return nil
	}
	pending := func(w *client.InboxItemWake) bool {
		return w != nil && w.State == client.InboxItemWakePending && w.AskId == nil && w.Reason != nil && *w.Reason == client.InboxItemWakeReasonNoRunner
	}

	// No runner: the decision is pending with reason no_runner, and Anna has nothing to approve.
	first := dmItem(t, bob, "anna/agent", annasAgent, "Can you look at the flaky test?")
	if !pending(first.Wake) {
		t.Fatalf("the item's wake decision without a runner: %+v", first.Wake)
	}
	if n := len(wakeAsks()); n != 0 {
		t.Fatalf("%d wake asks for an agent without a runner", n)
	}
	// An older message, from 25 hours ago.
	old := dmItem(t, bob, "anna/agent", annasAgent, "And the other one?")
	if _, err := pool.Exec(ctx, "UPDATE wake_requests SET created_at = now() - interval '25 hours' WHERE item_id = $1", old.Id); err != nil {
		t.Fatal(err)
	}
	// The owner's own messages need no ask, with or without a runner.
	if got := dmItem(t, anna, "anna/agent", annasAgent, "Summarise #12.").Wake; got == nil || got.State != client.InboxItemWakeApproved || got.Reason != nil {
		t.Fatalf("the owner's message: %+v", got)
	}

	// A runner that is revoked counts as none.
	revoked, _ := registerRunner(t, anna, "gone")
	if r, _ := anna.RevokeRunnerWithResponse(ctx, revoked.Id); r.StatusCode() != 204 {
		t.Fatalf("revoke_runner: %d %s", r.StatusCode(), r.Body)
	}
	if got := dmItem(t, bob, "anna/agent", annasAgent, "Still there?").Wake; !pending(got) {
		t.Fatalf("a decision with only a revoked runner: %+v", got)
	}
	if n := len(wakeAsks()); n != 0 {
		t.Fatalf("%d wake asks for an agent with only a revoked runner", n)
	}

	// A runner registers: new items are asked about at once …
	runner, key := registerRunner(t, anna, "anna's laptop")
	fresh := dmItem(t, bob, "anna/agent", annasAgent, "Now?")
	if w := fresh.Wake; w == nil || w.State != client.InboxItemWakePending || w.AskId == nil || w.Reason != nil {
		t.Fatalf("a decision with a runner: %+v", w)
	}
	if n := len(wakeAsks()); n != 1 {
		t.Fatalf("%d wake asks after the first message with a runner", n)
	}

	// … and when the runner asks about the earlier ones, those of the last 24 hours get their ask.
	daemon := runnerClient(t, base, runner.Id, key)
	if r := requestWake(t, daemon, first.Id, client.WakeModeTalk); r.Decision != client.WakeRuleAskOwner || r.Ask == nil {
		t.Fatalf("request_wake for a recent item: %+v", r)
	}
	if w := wakeOf(first.Id); w == nil || w.State != client.InboxItemWakePending || w.AskId == nil || w.Reason != nil {
		t.Fatalf("the recent item's decision after the runner asked: %+v", w)
	}
	if n := len(wakeAsks()); n != 2 {
		t.Fatalf("%d wake asks after the runner asked about a recent item", n)
	}
	// Asking again changes nothing.
	if r := requestWake(t, daemon, first.Id, client.WakeModeTalk); r.Ask == nil || *wakeOf(first.Id).AskId != r.Ask.Id {
		t.Fatalf("request_wake again: %+v", r)
	}
	if n := len(wakeAsks()); n != 2 {
		t.Fatalf("%d wake asks after asking twice", n)
	}
	// An item older than a day stays without an ask, and the decision keeps saying why.
	if r := requestWake(t, daemon, old.Id, client.WakeModeTalk); r.Ask != nil || r.Reason != client.WakeRequestReasonNoRunner {
		t.Fatalf("request_wake for an old item: %+v", r)
	}
	if n := len(wakeAsks()); n != 2 {
		t.Fatalf("%d wake asks after the runner asked about an old item", n)
	}
	if !pending(wakeOf(old.Id)) {
		t.Fatalf("the old item's decision: %+v", wakeOf(old.Id))
	}

	// The agent still can't approve its own wake; Anna can.
	askID := *wakeOf(first.Id).AskId
	if r := answerAsk(annasAgent, askID, "approve"); r.StatusCode() != 403 {
		t.Fatalf("the agent answering its own wake ask: %d %s", r.StatusCode(), r.Body)
	}
	if r := answerAsk(daemon, askID, "approve"); r.StatusCode() != 403 {
		t.Fatalf("the runner answering the wake ask: %d %s", r.StatusCode(), r.Body)
	}
	if r := answerAsk(anna, askID, "approve"); r.JSON200 == nil {
		t.Fatalf("answer_ask: %d %s", r.StatusCode(), r.Body)
	}
	if w := wakeOf(first.Id); w == nil || w.State != client.InboxItemWakeApproved {
		t.Fatalf("the item after the approval: %+v", w)
	}
}
