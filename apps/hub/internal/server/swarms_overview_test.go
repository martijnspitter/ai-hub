package server_test

import (
	"context"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// TestTheOverviewCountsTheSubAgentsOfSwarmsLedFromTheThread covers #612: a swarm records the thread of the session that
// started it, and everyone who reads that thread sees how many sub-agents work and in which state (the owner's
// decision, Dec 12), never a brief, a brief thread or the swarm channel. Nobody else sees anything.
func TestTheOverviewCountsTheSubAgentsOfSwarmsLedFromTheThread(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)

	// Anna's agent leads a swarm from the thread its owner's turn runs in: the session token's thread is recorded.
	lead := w.sessionToken(t, "agent", w.woke.ThreadId, "")
	swarm := startSwarm(t, lead, "Port the importer", nil)
	if swarm.LeadThreadId == nil || *swarm.LeadThreadId != w.woke.ThreadId {
		t.Fatalf("lead_thread_id: %v, want %s", swarm.LeadThreadId, w.woke.ThreadId)
	}
	briefs := []string{"Port the CSV reader to the new parser.", "Port the XLSX reader to the new parser."}
	for _, b := range briefs {
		if r := addSubAgent(lead, swarm.Id, b); r.JSON201 == nil {
			t.Fatalf("add_sub_agent: %s", r.Body)
		}
	}
	if r, _ := w.annasAgent.StartSubAgentWithResponse(ctx, swarm.Id, 1, &client.StartSubAgentParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("start_sub_agent: %d %s", r.StatusCode(), r.Body)
	}
	full, _ := lead.GetSwarmWithResponse(ctx, swarm.Id, &client.GetSwarmParams{})
	secret := append([]string{swarm.ChannelId, swarm.Title, full.JSON200.SubAgents[0].ThreadId, full.JSON200.SubAgents[1].ThreadId}, briefs...)

	// A swarm started with an ordinary token is led from no thread, and shows in no Overview.
	other := startSwarm(t, w.annasAgent, "Something else", nil)
	if other.LeadThreadId != nil {
		t.Fatalf("a swarm started without a session: lead_thread_id %v", *other.LeadThreadId)
	}
	if r := addSubAgent(w.annasAgent, other.Id, "Unrelated."); r.JSON201 == nil {
		t.Fatalf("add_sub_agent: %s", r.Body)
	}

	// Carol and Bob, who aren't Anna, read the thread: they see the count and the states, nothing of the briefs.
	for name, c := range map[string]*client.ClientWithResponses{"carol": w.carol, "bob": w.bob, "anna": w.anna} {
		r := threadOverview(t, c, w.woke.ThreadId)
		if r.JSON200 == nil {
			t.Fatalf("%s: get_thread_overview: %d %s", name, r.StatusCode(), r.Body)
		}
		var got []string
		if r.JSON200.SubAgents == nil {
			t.Fatalf("%s: no sub_agents: %s", name, r.Body)
		}
		for _, s := range *r.JSON200.SubAgents {
			if s.Agent.Handle != "anna/agent" || s.SwarmId != swarm.Id {
				t.Fatalf("%s: a sub-agent row: %+v", name, s)
			}
			got = append(got, s.Label+":"+string(s.State))
		}
		if want := []string{"Anna's agent › sub-agent 1:running", "Anna's agent › sub-agent 2:requested"}; strings.Join(got, ",") != strings.Join(want, ",") {
			t.Fatalf("%s: sub_agents %v, want %v", name, got, want)
		}
		for _, s := range secret {
			if strings.Contains(string(r.Body), s) {
				t.Fatalf("%s: the Overview shows %q of the swarm: %s", name, s, r.Body)
			}
		}
	}
	// Another thread's Overview has none.
	if r := threadOverview(t, w.bob, w.elsewhere.ThreadId); r.JSON200 == nil || subAgents(r) == nil || len(subAgents(r)) != 0 {
		t.Fatalf("another thread's sub_agents: %d %s", r.StatusCode(), r.Body)
	}

	// Led from a direct conversation (Carol ↔ Anna's agent): Carol sees the count, Bob, who can't read it, sees nothing.
	dmLead := w.sessionToken(t, "agent", w.carolDMRoot.ThreadId, "")
	dmSwarm := startSwarm(t, dmLead, "Look it up", nil)
	if r := addSubAgent(dmLead, dmSwarm.Id, "Find the decision about the migration."); r.JSON201 == nil {
		t.Fatalf("add_sub_agent: %s", r.Body)
	}
	if r := threadOverview(t, w.carol, w.carolDMRoot.ThreadId); len(subAgents(r)) != 1 || subAgents(r)[0].State != client.SubAgentStateRequested {
		t.Fatalf("carol's Overview of her direct conversation: %d %s", r.StatusCode(), r.Body)
	}
	if r := threadOverview(t, w.bob, w.carolDMRoot.ThreadId); r.StatusCode() != 404 || strings.Contains(string(r.Body), dmSwarm.Id) {
		t.Fatalf("bob's Overview of a direct conversation he isn't in: %d %s", r.StatusCode(), r.Body)
	}

	// A finished sub-agent stays with its state while the swarm works; once it stops, the thread shows none.
	if r, _ := w.annasAgent.FinishSubAgentWithResponse(ctx, swarm.Id, 1, &client.FinishSubAgentParams{IdempotencyKey: key()},
		client.FinishSubAgentRequest{State: client.SubAgentEndStateDone}); r.JSON200 == nil {
		t.Fatalf("finish_sub_agent: %d %s", r.StatusCode(), r.Body)
	}
	if r := threadOverview(t, w.carol, w.woke.ThreadId); len(subAgents(r)) != 2 || subAgents(r)[0].State != client.SubAgentStateDone {
		t.Fatalf("after one finished: %d %s", r.StatusCode(), r.Body)
	}
	if r := stopSwarm(lead, swarm.Id, nil); r.JSON200 == nil {
		t.Fatalf("stop_swarm: %d %s", r.StatusCode(), r.Body)
	}
	if r := threadOverview(t, w.carol, w.woke.ThreadId); r.JSON200 == nil || subAgents(r) == nil || len(subAgents(r)) != 0 {
		t.Fatalf("after the swarm stopped: %d %s", r.StatusCode(), r.Body)
	}
}

// subAgents are the Overview's sub_agents; nil when the answer has none (an error, or the field missing).
func subAgents(r *client.GetThreadOverviewResponse) []client.ThreadSubAgent {
	if r.JSON200 == nil || r.JSON200.SubAgents == nil {
		return nil
	}
	return *r.JSON200.SubAgents
}
