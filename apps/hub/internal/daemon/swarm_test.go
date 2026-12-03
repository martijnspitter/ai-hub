package daemon_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/client"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/daemon"
)

func swarmOf(t *testing.T, c *client.ClientWithResponses, id string) client.Swarm {
	t.Helper()
	r, err := c.GetSwarmWithResponse(context.Background(), id, &client.GetSwarmParams{})
	if err != nil || r.JSON200 == nil {
		t.Fatalf("get_swarm: %v %s", err, r.Body)
	}
	return *r.JSON200
}

func startSwarmWithSubAgent(t *testing.T, r rig) (client.Swarm, client.SubAgent) {
	t.Helper()
	ctx := context.Background()
	started, err := r.agent.StartSwarmWithResponse(ctx, &client.StartSwarmParams{IdempotencyKey: uuid.NewString()}, client.StartSwarmRequest{Title: "Migrate the billing tests"})
	if err != nil || started.JSON201 == nil {
		t.Fatalf("start_swarm: %v %s", err, started.Body)
	}
	added, err := r.agent.AddSubAgentWithResponse(ctx, started.JSON201.Id, &client.AddSubAgentParams{IdempotencyKey: uuid.NewString()},
		client.AddSubAgentRequest{Brief: "Port the invoice tests"})
	if err != nil || added.JSON201 == nil {
		t.Fatalf("add_sub_agent: %v %s", err, added.Body)
	}
	return *added.JSON201, added.JSON201.SubAgents[0]
}

// A requested sub-agent runs as a session of the agent in its own worktree, on the sub-agent model and with its own
// label, answers in its thread of the swarm channel, and is reported done (#175).
func TestASubAgentRunsInItsOwnWorktreeOnTheSubAgentModel(t *testing.T) {
	r := newRig(t)
	root := realTempDir(t)
	cfg := r.config(daemon.ClaudeCode)
	cfg.Home, cfg.WorktreeRoot, cfg.SwarmPoll = gitRepo(t), root, 50*time.Millisecond
	cfg.Model, cfg.SubAgentModel = "opus-lead", "haiku-sub"
	run(t, cfg)

	swarm, sub := startSwarmWithSubAgent(t, r)
	eventually(t, "the sub-agent was reported done", func() bool {
		return swarmOf(t, r.anna, swarm.Id).SubAgents[0].State == client.SubAgentStateDone
	})
	turns := r.turnsIn(t, sub.ThreadId)
	if len(turns) != 1 {
		t.Fatalf("the sub-agent's turns: %+v", turns)
	}
	turn := turns[0]
	branch := "agent/" + sub.ThreadId[len(sub.ThreadId)-8:]
	if !strings.HasPrefix(turn.Dir, root) { // its worktree is removed once it ended: its branch had no changes
		t.Fatalf("the sub-agent ran in %q, want a worktree under %s", turn.Dir, root)
	}
	if len(turn.Args) < 2 || turn.Args[0] != "--model" || turn.Args[1] != "haiku-sub" {
		t.Fatalf("the sub-agent's model: %q", turn.Args)
	}
	if turn.SessionLabel != "sub-agent 1" || turn.TokenInEnv || turn.Trigger != sub.ThreadId {
		t.Fatalf("the sub-agent's environment: label %q, token in env %v, trigger %q", turn.SessionLabel, turn.TokenInEnv, turn.Trigger)
	}
	if want := cfg.Recipe.SubAgentPrompt("sub-agent 1", sub.ThreadId, swarm.ChannelId, branch); turn.Prompt != want {
		t.Fatalf("the sub-agent's prompt: %q", turn.Prompt)
	}
	// It answered in its thread of the swarm channel, which its owner reads; its session ended with it.
	if got := agentReplies(t, r.anna, sub.ThreadId); len(got) != 2 { // the brief, and its answer
		t.Fatalf("the swarm thread: %q", got)
	}
	if s := sessions(t, r.anna, sub.ThreadId, client.ThreadSessionStateEnded); len(s) != 1 || s[0].Mode != client.WakeModeWork {
		t.Fatalf("the sub-agent's session: %+v", s)
	}
}

// The lead stops a running sub-agent: the daemon stops its harness and the sub-agent ends as stopped.
func TestStoppingASubAgentStopsItsHarness(t *testing.T) {
	r := newRig(t)
	cfg := r.config(daemon.ClaudeCode, "FAKE_HARNESS_SLEEP=60s")
	cfg.Home, cfg.WorktreeRoot, cfg.SwarmPoll = gitRepo(t), realTempDir(t), 50*time.Millisecond
	run(t, cfg)

	swarm, _ := startSwarmWithSubAgent(t, r)
	eventually(t, "the sub-agent runs", func() bool { return swarmOf(t, r.anna, swarm.Id).SubAgents[0].State == client.SubAgentStateRunning })
	stopped, err := r.agent.StopSwarmWithResponse(context.Background(), swarm.Id, &client.StopSwarmParams{IdempotencyKey: uuid.NewString()}, client.StopSwarmJSONRequestBody{SubAgent: ptr(1)})
	if err != nil || stopped.JSON200 == nil {
		t.Fatalf("stop_swarm: %v %s", err, stopped.Body)
	}
	eventually(t, "the sub-agent ended as stopped", func() bool {
		return swarmOf(t, r.anna, swarm.Id).SubAgents[0].State == client.SubAgentStateStopped
	})
}
