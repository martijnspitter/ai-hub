package server_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func stopThreadSession(c *client.ClientWithResponses, id string) *client.StopThreadSessionResponse {
	r, _ := c.StopThreadSessionWithResponse(context.Background(), id, &client.StopThreadSessionParams{IdempotencyKey: key()})
	return r
}

// The owner stops a running turn by asking its holder; a session nobody holds ends at once (#191).
func TestTheOwnerStopsARunningTurnByAskingItsHolder(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	createChannel(t, anna, "dev")
	thread := post(t, anna, "dev", "@anna/agent what does the migration do?")
	held := startSession(t, annasAgent, thread.Id, "pi", "r1", "daemon-1")

	// The agent can't stop its own turn on the owner's behalf, nor can anyone else.
	if r := stopThreadSession(annasAgent, held.Id); r.StatusCode() != 403 || problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "person_only" {
		t.Fatalf("the agent stopping: %d %s", r.StatusCode(), r.Body)
	}
	if r := stopThreadSession(bob, held.Id); r.StatusCode() != 404 {
		t.Fatalf("bob stopping anna's session: %d %s", r.StatusCode(), r.Body)
	}
	// The owner's request is on the session; the holder sees it when it renews, and releases it ended.
	if r := stopThreadSession(anna, held.Id); r.JSON200 == nil || !r.JSON200.StopRequested || r.JSON200.State == client.ThreadSessionStateEnded {
		t.Fatalf("stop_thread_session of a held session: %d %s", r.StatusCode(), r.Body)
	}
	if r := holdSession(annasAgent, held.Id, "daemon-1"); r.JSON200 == nil || !r.JSON200.StopRequested {
		t.Fatalf("the holder sees the request when it renews: %d %s", r.StatusCode(), r.Body)
	}
	if r := stopThreadSession(anna, held.Id); r.JSON200 == nil || !r.JSON200.StopRequested {
		t.Fatalf("asking twice: %d %s", r.StatusCode(), r.Body)
	}
	if r := releaseSession(annasAgent, held.Id, "daemon-1", client.ReleaseThreadSessionStateEnded); r.JSON200 == nil || r.JSON200.StopRequested || r.JSON200.State != client.ThreadSessionStateEnded {
		t.Fatalf("release after the stop: %d %s", r.StatusCode(), r.Body)
	}
	if r := stopThreadSession(anna, held.Id); r.JSON200 == nil || r.JSON200.State != client.ThreadSessionStateEnded {
		t.Fatalf("stopping an ended session changes nothing: %d %s", r.StatusCode(), r.Body)
	}

	// Nobody holds an idle session: stopping ends it at once.
	again := startSession(t, annasAgent, thread.Id, "pi", "r2", "daemon-1")
	releaseSession(annasAgent, again.Id, "daemon-1", client.ReleaseThreadSessionStateIdle)
	if r := stopThreadSession(anna, again.Id); r.JSON200 == nil || r.JSON200.State != client.ThreadSessionStateEnded || r.JSON200.StopRequested {
		t.Fatalf("stopping an idle session: %d %s", r.StatusCode(), r.Body)
	}
}

// The owner chooses the models and the sub-agent limit of their agent's swarms; the agent reads them and can't
// change them, and a new swarm's limit defaults to them (#191).
func TestTheOwnerSetsSwarmSettingsTheAgentReads(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)

	get := func(c *client.ClientWithResponses) client.SwarmSettings {
		t.Helper()
		r, err := c.GetSwarmSettingsWithResponse(ctx, &client.GetSwarmSettingsParams{})
		if err != nil || r.JSON200 == nil {
			t.Fatalf("get_swarm_settings: %v %s", err, r.Body)
		}
		return *r.JSON200
	}
	set := func(c *client.ClientWithResponses, req client.SetSwarmSettingsRequest) *client.SetSwarmSettingsResponse {
		r, _ := c.SetSwarmSettingsWithResponse(ctx, &client.SetSwarmSettingsParams{IdempotencyKey: key()}, req)
		return r
	}
	if s := get(anna); s.Model != "" || s.SubAgentModel != "" || s.MaxSubAgents != 4 || s.HubMaxSubAgents != 4 {
		t.Fatalf("the defaults: %+v", s)
	}
	if r := set(annasAgent, client.SetSwarmSettingsRequest{Model: ptr("opus")}); r.StatusCode() != 403 || problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "person_only" {
		t.Fatalf("the agent changing its settings: %d %s", r.StatusCode(), r.Body)
	}
	for name, req := range map[string]client.SetSwarmSettingsRequest{
		"a flag as model": {Model: ptr("--dangerously-skip-permissions")}, "a flag as sub-agent model": {SubAgentModel: ptr("-x")},
		"zero sub-agents": {MaxSubAgents: ptr(0)}, "fewer than none": {MaxSubAgents: ptr(-1)},
	} {
		if r := set(anna, req); r.StatusCode() != 422 {
			t.Fatalf("%s: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	if r := set(anna, client.SetSwarmSettingsRequest{Model: ptr("opus"), SubAgentModel: ptr("sonnet"), MaxSubAgents: ptr(2)}); r.JSON200 == nil ||
		r.JSON200.Model != "opus" || r.JSON200.SubAgentModel != "sonnet" || r.JSON200.MaxSubAgents != 2 || r.JSON200.HubMaxSubAgents != 2 {
		t.Fatalf("set_swarm_settings: %d %s", r.StatusCode(), r.Body)
	}
	// The agent (what hub daemon reads) and the owner see them; bob has his own.
	if s := get(annasAgent); s.Model != "opus" || s.SubAgentModel != "sonnet" || s.MaxSubAgents != 2 {
		t.Fatalf("the agent reads them: %+v", s)
	}
	if s := get(bob); s.Model != "" || s.MaxSubAgents != 4 {
		t.Fatalf("bob's settings: %+v", s)
	}
	// A swarm's limit is the setting; asking for a cap of its own at the start still wins.
	if sw := startSwarm(t, annasAgent, "Default limit", nil); sw.MaxSubAgents != 2 {
		t.Fatalf("a swarm takes the owner's limit: %+v", sw)
	}
	if sw := startSwarm(t, annasAgent, "Own limit", ptr(3)); sw.MaxSubAgents != 3 {
		t.Fatalf("an explicit limit wins: %+v", sw)
	}
	// There is no upper bound: the owner knows their hardware (#770).
	if r := set(anna, client.SetSwarmSettingsRequest{MaxSubAgents: ptr(64)}); r.JSON200 == nil || r.JSON200.MaxSubAgents != 64 || r.JSON200.Model != "opus" {
		t.Fatalf("a high limit: %d %s", r.StatusCode(), r.Body)
	}
}

// The owner's number is the one that decides, live: raising it lets a running swarm add more at once, without a restart
// and without the swarm having been started with a higher cap (#770).
func TestARunningSwarmFollowsTheOwnersSettingLive(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	set := func(n int) {
		t.Helper()
		if r, _ := anna.SetSwarmSettingsWithResponse(ctx, &client.SetSwarmSettingsParams{IdempotencyKey: key()}, client.SetSwarmSettingsRequest{MaxSubAgents: ptr(n)}); r.JSON200 == nil {
			t.Fatalf("set_swarm_settings %d: %d %s", n, r.StatusCode(), r.Body)
		}
	}
	swarm := startSwarm(t, annasAgent, "Migrate", nil) // no cap of its own: the default, 4
	if swarm.MaxSubAgents != 4 {
		t.Fatalf("a new swarm follows the default: %+v", swarm)
	}
	for i := 1; i <= 4; i++ {
		if r := addSubAgent(annasAgent, swarm.Id, "Part "+strconv.Itoa(i)); r.JSON201 == nil {
			t.Fatalf("add_sub_agent %d: %d %s", i, r.StatusCode(), r.Body)
		}
	}
	if r := addSubAgent(annasAgent, swarm.Id, "Part 5"); r.StatusCode() != 409 || problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "sub_agent_limit" {
		t.Fatalf("a fifth sub-agent over the default: %d %s", r.StatusCode(), r.Body)
	}
	set(6)
	for i := 5; i <= 6; i++ {
		if r := addSubAgent(annasAgent, swarm.Id, "Part "+strconv.Itoa(i)); r.JSON201 == nil {
			t.Fatalf("add_sub_agent %d after raising the setting: %d %s", i, r.StatusCode(), r.Body)
		}
	}
	if r := addSubAgent(annasAgent, swarm.Id, "Part 7"); r.StatusCode() != 409 {
		t.Fatalf("a seventh sub-agent over the raised setting: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := annasAgent.GetSwarmWithResponse(ctx, swarm.Id, &client.GetSwarmParams{}); r.JSON200 == nil || r.JSON200.MaxSubAgents != 6 {
		t.Fatalf("get_swarm shows the live limit: %d %s", r.StatusCode(), r.Body)
	}
	// A swarm started with a cap of its own keeps it, whatever the setting.
	capped := startSwarm(t, annasAgent, "Capped", ptr(1))
	set(8)
	if r := addSubAgent(annasAgent, capped.Id, "One"); r.JSON201 == nil {
		t.Fatalf("add_sub_agent 1: %d %s", r.StatusCode(), r.Body)
	}
	if r := addSubAgent(annasAgent, capped.Id, "Two"); r.StatusCode() != 409 {
		t.Fatalf("a second sub-agent over the swarm's own cap: %d %s", r.StatusCode(), r.Body)
	}
}

// The owner stops a single sub-agent from the web; the whole swarm stays the agent's to stop (#191).
func TestTheOwnerStopsASubAgentButNotTheSwarm(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	swarm := startSwarm(t, annasAgent, "Migrate", nil)
	if r := addSubAgent(annasAgent, swarm.Id, "Port the tests"); r.JSON201 == nil {
		t.Fatalf("add_sub_agent: %d %s", r.StatusCode(), r.Body)
	}
	if r := stopSwarm(anna, swarm.Id, nil); r.StatusCode() != 403 {
		t.Fatalf("the owner stopping the swarm: %d %s", r.StatusCode(), r.Body)
	}
	if r := stopSwarm(bob, swarm.Id, ptr(1)); r.StatusCode() != 404 {
		t.Fatalf("bob stopping a sub-agent: %d %s", r.StatusCode(), r.Body)
	}
	r := stopSwarm(anna, swarm.Id, ptr(1))
	if r.JSON200 == nil || r.JSON200.State != client.SwarmStateWorking || r.JSON200.SubAgents[0].State != client.SubAgentStateStopped {
		t.Fatalf("the owner stopping a sub-agent: %d %s", r.StatusCode(), r.Body)
	}
}
