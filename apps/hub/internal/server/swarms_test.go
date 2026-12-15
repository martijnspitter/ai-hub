package server_test

import (
	"context"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func startSwarm(t *testing.T, c *client.ClientWithResponses, title string, max *int) client.Swarm {
	t.Helper()
	r, err := c.StartSwarmWithResponse(context.Background(), &client.StartSwarmParams{IdempotencyKey: key(), HubSwarmKey: ptr("lead-key")},
		client.StartSwarmRequest{Title: title, MaxSubAgents: max})
	if err != nil || r.JSON201 == nil {
		t.Fatalf("start_swarm: %v %s", err, r.Body)
	}
	return *r.JSON201
}

func addSubAgent(c *client.ClientWithResponses, swarmID, brief string) *client.AddSubAgentResponse {
	r, _ := c.AddSubAgentWithResponse(context.Background(), swarmID, &client.AddSubAgentParams{IdempotencyKey: key(), HubSwarmKey: ptr("lead-key")}, client.AddSubAgentRequest{Brief: brief})
	return r
}

func stopSwarm(c *client.ClientWithResponses, swarmID string, subAgent *int) *client.StopSwarmResponse {
	r, _ := c.StopSwarmWithResponse(context.Background(), swarmID, &client.StopSwarmParams{IdempotencyKey: key()}, client.StopSwarmJSONRequestBody{SubAgent: subAgent})
	return r
}

// A personal agent runs a swarm: sub-agents are sessions of its own, the swarm channel is read by its unit only, and
// only the swarm writes there (#175).
func TestASwarmIsTheAgentsAndItsChannelIsPrivateToItsUnit(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)

	// Only a personal agent starts a swarm.
	if r, _ := anna.StartSwarmWithResponse(ctx, &client.StartSwarmParams{IdempotencyKey: key()}, client.StartSwarmRequest{Title: "x"}); r.StatusCode() != 403 ||
		problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "swarms_agents_only" {
		t.Fatalf("a person starting a swarm: %d %s", r.StatusCode(), r.Body)
	}
	// Without the swarm key an owner's work-mode turn has (a talk-mode session, a sub-agent), even the agent can't.
	if r, _ := annasAgent.StartSwarmWithResponse(ctx, &client.StartSwarmParams{IdempotencyKey: key()}, client.StartSwarmRequest{Title: "x"}); r.StatusCode() != 403 ||
		problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "swarm_needs_owner_work" {
		t.Fatalf("starting a swarm without a key: %d %s", r.StatusCode(), r.Body)
	}
	two := 2
	swarm := startSwarm(t, annasAgent, "Migrate the billing tests", &two)
	if swarm.State != client.SwarmStateWorking || swarm.MaxSubAgents != 2 || len(swarm.SubAgents) != 0 || swarm.Agent.Handle != "anna/agent" {
		t.Fatalf("start_swarm: %+v", swarm)
	}
	// The hub caps nothing (#770): a swarm's own cap is what the lead asked for, without one it follows the owner's setting (4 by default).
	if big := startSwarm(t, annasAgent, "Big", ptr(99)); big.MaxSubAgents != 99 {
		t.Fatalf("a swarm's own cap isn't capped by the hub: %+v", big)
	}

	// The owner sees the agent's swarms; nobody else does.
	if r, _ := anna.ListSwarmsWithResponse(ctx, &client.ListSwarmsParams{}); r.JSON200 == nil || len(r.JSON200.Data) != 2 {
		t.Fatalf("the owner's list_swarms: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := bob.ListSwarmsWithResponse(ctx, &client.ListSwarmsParams{}); r.JSON200 == nil || len(r.JSON200.Data) != 0 {
		t.Fatalf("bob's list_swarms: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := bobsAgent.GetSwarmWithResponse(ctx, swarm.Id, &client.GetSwarmParams{}); r.StatusCode() != 404 {
		t.Fatalf("another agent's get_swarm: %d %s", r.StatusCode(), r.Body)
	}

	// The lead adds sub-agents; each brief starts a thread in the swarm channel.
	if r := addSubAgent(anna, swarm.Id, "nope"); r.StatusCode() != 403 {
		t.Fatalf("the owner adding a sub-agent: %d %s", r.StatusCode(), r.Body)
	}
	if r := addSubAgent(bobsAgent, swarm.Id, "nope"); r.StatusCode() != 404 {
		t.Fatalf("another agent adding a sub-agent: %d %s", r.StatusCode(), r.Body)
	}
	// Only the lead session with the swarm's own key adds sub-agents: not one without a key, not a forged one.
	for name, k := range map[string]*string{"no key": nil, "a forged key": ptr("forged")} {
		if r, _ := annasAgent.AddSubAgentWithResponse(ctx, swarm.Id, &client.AddSubAgentParams{IdempotencyKey: key(), HubSwarmKey: k}, client.AddSubAgentRequest{Brief: "x"}); r.StatusCode() != 403 ||
			problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "swarm_needs_owner_work" {
			t.Fatalf("add_sub_agent with %s: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	one := addSubAgent(annasAgent, swarm.Id, "Port the invoice tests")
	if one.JSON201 == nil || len(one.JSON201.SubAgents) != 1 {
		t.Fatalf("add_sub_agent: %d %s", one.StatusCode(), one.Body)
	}
	sub := one.JSON201.SubAgents[0]
	if sub.Number != 1 || sub.State != client.SubAgentStateRequested || sub.Label != "Anna's agent › sub-agent 1" || sub.Brief != "Port the invoice tests" {
		t.Fatalf("the sub-agent: %+v", sub)
	}
	if r := addSubAgent(annasAgent, swarm.Id, "Port the receipt tests"); r.JSON201 == nil {
		t.Fatalf("add_sub_agent 2: %d %s", r.StatusCode(), r.Body)
	}
	if r := addSubAgent(annasAgent, swarm.Id, "one too many"); r.StatusCode() != 409 || problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "sub_agent_limit" {
		t.Fatalf("add_sub_agent over the limit: %d %s", r.StatusCode(), r.Body)
	}

	// The swarm channel is in no channel list; its unit reads it, nobody else does, and only the agent writes.
	if r, _ := bob.ListChannelsWithResponse(ctx, &client.ListChannelsParams{}); r.JSON200 == nil || len(r.JSON200.Data) != 0 {
		t.Fatalf("list_channels shows the swarm channel: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := anna.GetThreadWithResponse(ctx, sub.ThreadId, &client.GetThreadParams{}); r.JSON200 == nil || r.JSON200.Thread.Kind != client.ThreadKindSwarm ||
		r.JSON200.Thread.ChannelId != swarm.ChannelId || r.JSON200.Thread.Root.Author.Handle != "anna/agent" {
		t.Fatalf("the owner reads a sub-agent's thread: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := bob.GetThreadWithResponse(ctx, sub.ThreadId, &client.GetThreadParams{}); r.StatusCode() != 404 {
		t.Fatalf("bob reads the swarm channel: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := anna.PostMessageWithResponse(ctx, swarm.ChannelId, &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "hi"}); r.StatusCode() != 403 ||
		problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "swarm_channel_read_only" {
		t.Fatalf("the owner writes in the swarm channel: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := bob.ReplyToThreadWithResponse(ctx, sub.ThreadId, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "hi"}); r.StatusCode() != 404 {
		t.Fatalf("bob writes in the swarm channel: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := bob.PostMessageWithResponse(ctx, swarm.ChannelId, &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "hi"}); r.StatusCode() != 404 {
		t.Fatalf("bob posts in the swarm channel: %d %s", r.StatusCode(), r.Body)
	}
	reply(t, annasAgent, sub.ThreadId, "@bob/agent look at this") // the swarm writes; a mention wakes nobody
	if items := inbox(t, bobsAgent); len(items) != 0 {
		t.Fatalf("a swarm channel message reached another agent's inbox: %+v", items)
	}
	if items := inbox(t, annasAgent); len(items) != 0 {
		t.Fatalf("a swarm channel message reached the swarm's own inbox: %+v", items)
	}

	// A runner takes a sub-agent once, and reports how it ended with what it cost.
	if r, _ := annasAgent.StartSubAgentWithResponse(ctx, swarm.Id, 1, &client.StartSubAgentParams{IdempotencyKey: key()}); r.JSON200 == nil ||
		r.JSON200.SubAgents[0].State != client.SubAgentStateRunning {
		t.Fatalf("start_sub_agent: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := annasAgent.StartSubAgentWithResponse(ctx, swarm.Id, 1, &client.StartSubAgentParams{IdempotencyKey: key()}); r.StatusCode() != 409 ||
		problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "sub_agent_taken" {
		t.Fatalf("taking a sub-agent twice: %d %s", r.StatusCode(), r.Body)
	}
	cost, in := 0.42, 81000
	if r, _ := annasAgent.FinishSubAgentWithResponse(ctx, swarm.Id, 1, &client.FinishSubAgentParams{IdempotencyKey: key()},
		client.FinishSubAgentRequest{State: client.SubAgentEndStateDone, CostUsd: &cost, InputTokens: &in}); r.JSON200 == nil ||
		r.JSON200.SubAgents[0].State != client.SubAgentStateDone || r.JSON200.SubAgents[0].CostUsd == nil || *r.JSON200.SubAgents[0].CostUsd != 0.42 ||
		r.JSON200.SubAgents[0].InputTokens == nil || *r.JSON200.SubAgents[0].InputTokens != 81000 {
		t.Fatalf("finish_sub_agent: %d %s", r.StatusCode(), r.Body)
	}
	// A finished sub-agent makes room for another.
	if r := addSubAgent(annasAgent, swarm.Id, "Port the credit note tests"); r.JSON201 == nil || r.JSON201.SubAgents[2].Number != 3 {
		t.Fatalf("add_sub_agent after one finished: %d %s", r.StatusCode(), r.Body)
	}

	// Stopping: a sub-agent nobody took ends at once, a running one is asked to stop.
	if r := stopSwarm(annasAgent, swarm.Id, ptr(3)); r.JSON200 == nil || r.JSON200.SubAgents[2].State != client.SubAgentStateStopped {
		t.Fatalf("stopping a requested sub-agent: %d %s", r.StatusCode(), r.Body)
	}
	if r := stopSwarm(anna, swarm.Id, nil); r.StatusCode() != 403 {
		t.Fatalf("the owner stopping the swarm: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := annasAgent.StartSubAgentWithResponse(ctx, swarm.Id, 2, &client.StartSubAgentParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("start_sub_agent 2: %d %s", r.StatusCode(), r.Body)
	}
	stopped := stopSwarm(annasAgent, swarm.Id, nil)
	if stopped.JSON200 == nil || stopped.JSON200.State != client.SwarmStateStopped || stopped.JSON200.SubAgents[1].State != client.SubAgentStateStopping {
		t.Fatalf("stop_swarm: %d %s", stopped.StatusCode(), stopped.Body)
	}
	if r := stopSwarm(annasAgent, swarm.Id, nil); r.JSON200 == nil {
		t.Fatalf("stopping again: %d %s", r.StatusCode(), r.Body)
	}
	// The channel is archived and the swarm takes no more sub-agents.
	if r, _ := annasAgent.ReplyToThreadWithResponse(ctx, sub.ThreadId, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "late"}); r.StatusCode() != 409 ||
		problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "swarm_channel_archived" {
		t.Fatalf("writing in an archived swarm channel: %d %s", r.StatusCode(), r.Body)
	}
	if r := addSubAgent(annasAgent, swarm.Id, "late"); r.StatusCode() != 409 || problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "swarm_stopped" {
		t.Fatalf("adding to a stopped swarm: %d %s", r.StatusCode(), r.Body)
	}
	// The runner reports the stopped sub-agent; stopped swarms are listed on request.
	if r, _ := annasAgent.FinishSubAgentWithResponse(ctx, swarm.Id, 2, &client.FinishSubAgentParams{IdempotencyKey: key()},
		client.FinishSubAgentRequest{State: client.SubAgentEndStateStopped}); r.JSON200 == nil || r.JSON200.SubAgents[1].State != client.SubAgentStateStopped {
		t.Fatalf("finishing a stopping sub-agent: %d %s", r.StatusCode(), r.Body)
	}
	states := []client.SwarmState{client.SwarmStateStopped}
	if r, _ := anna.ListSwarmsWithResponse(ctx, &client.ListSwarmsParams{State: &states}); r.JSON200 == nil || len(r.JSON200.Data) != 1 || r.JSON200.Data[0].Id != swarm.Id {
		t.Fatalf("list_swarms stopped: %d %s", r.StatusCode(), r.Body)
	}
}
