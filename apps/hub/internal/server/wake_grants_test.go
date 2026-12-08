package server_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// TestApproveForThisThreadGrantsTheSendersFollowUps covers #156: answering a talk wake ask with approve_thread lets
// the same sender's follow-ups in that thread wake the agent without a new ask, until the owner revokes it; anyone
// else, and other threads, are asked about as usual. Only the owner lists and revokes grants.
func TestApproveForThisThreadGrantsTheSendersFollowUps(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	carol, _ := signIn(t, base, "carol@acme.test", "Carol", false)
	createChannel(t, anna, "dev")
	agentItem := func(messageID string) client.InboxItem {
		t.Helper()
		for _, it := range inbox(t, annasAgent) {
			if it.MessageId == messageID {
				return it
			}
		}
		t.Fatalf("no item for %s in Anna's agent's inbox", messageID)
		return client.InboxItem{}
	}
	grants := func(c *client.ClientWithResponses) []client.WakeGrant {
		t.Helper()
		r, _ := c.ListWakeGrantsWithResponse(ctx, &client.ListWakeGrantsParams{})
		if r.JSON200 == nil {
			t.Fatalf("list_wake_grants: %d %s", r.StatusCode(), r.Body)
		}
		return r.JSON200.Data
	}

	// Bob asks Anna's agent in #dev; the talk wake ask offers approve for this thread.
	root := post(t, bob, "dev", "@anna/agent can you look at the flaky test?")
	first := agentItem(root.Id)
	if first.Wake == nil || first.Wake.State != client.InboxItemWakePending {
		t.Fatalf("the first item: %+v", first.Wake)
	}
	ask := requestWake(t, annasAgent, first.Id, client.WakeModeTalk).Ask
	if ask == nil || !slices.Equal(ask.Options, []string{"approve", "approve_thread", "deny"}) {
		t.Fatalf("the talk wake ask: %+v", ask)
	}
	if r := answerAsk(anna, ask.Id, "approve-thread"); r.JSON200 == nil || *r.JSON200.Answer != "approve_thread" {
		t.Fatalf("answer_ask approve-thread: %d %s", r.StatusCode(), r.Body)
	}
	if got := agentItem(root.Id).Wake; got == nil || got.State != client.InboxItemWakeApproved {
		t.Fatalf("the approved item: %+v", got)
	}
	g := grants(anna)
	if len(g) != 1 || g[0].ThreadId != root.Id || g[0].Sender.Handle != "bob" || g[0].Agent.Handle != "anna/agent" ||
		g[0].AskId != ask.Id || g[0].ExpiresAt.Sub(g[0].CreatedAt).Round(time.Minute) != 24*time.Hour {
		t.Fatalf("Anna's grants: %+v", g)
	}

	// Bob's follow-up in the thread wakes the agent without a new ask.
	followUp := reply(t, bob, root.Id, "@anna/agent the logs are in the CI run.")
	if got := agentItem(followUp.Id).Wake; got == nil || got.State != client.InboxItemWakeApproved || got.AskId != nil {
		t.Fatalf("Bob's follow-up: %+v", got)
	}
	if r := requestWake(t, annasAgent, agentItem(followUp.Id).Id, client.WakeModeTalk); r.Decision != client.WakeRuleAuto ||
		r.Reason != client.WakeRequestReasonThreadGrant {
		t.Fatalf("request_wake for the follow-up: %+v", r)
	}
	// Carol in the same thread, and Bob in another thread, are asked about as usual.
	fromCarol := reply(t, carol, root.Id, "@anna/agent and the other one?")
	if got := agentItem(fromCarol.Id).Wake; got == nil || got.State != client.InboxItemWakePending {
		t.Fatalf("Carol in the granted thread: %+v", got)
	}
	elsewhere := post(t, bob, "dev", "@anna/agent unrelated: the deploy script?")
	if got := agentItem(elsewhere.Id).Wake; got == nil || got.State != client.InboxItemWakePending {
		t.Fatalf("Bob in another thread: %+v", got)
	}

	// Only Anna sees and revokes her grants.
	if got := grants(bob); len(got) != 0 {
		t.Fatalf("Bob sees Anna's grants: %+v", got)
	}
	if r, _ := bob.RevokeWakeGrantWithResponse(ctx, g[0].Id); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("Bob revoking Anna's grant: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := annasAgent.RevokeWakeGrantWithResponse(ctx, g[0].Id); r.StatusCode() != http.StatusForbidden {
		t.Fatalf("the agent revoking its grant: %d %s", r.StatusCode(), r.Body)
	}
	for range 2 { // revoking a revoked grant changes nothing
		if r, _ := anna.RevokeWakeGrantWithResponse(ctx, g[0].Id); r.StatusCode() != http.StatusNoContent {
			t.Fatalf("revoke_wake_grant: %d %s", r.StatusCode(), r.Body)
		}
	}
	if got := grants(anna); len(got) != 0 {
		t.Fatalf("a revoked grant is listed: %+v", got)
	}
	again := reply(t, bob, root.Id, "@anna/agent one more thing.")
	if got := agentItem(again.Id).Wake; got == nil || got.State != client.InboxItemWakePending {
		t.Fatalf("Bob's follow-up after the revocation: %+v", got)
	}
}
