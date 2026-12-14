package daemon_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func swarmOf(t *testing.T, c *client.ClientWithResponses, id string) client.Swarm {
	t.Helper()
	r, err := c.GetSwarmWithResponse(context.Background(), id, &client.GetSwarmParams{})
	if err != nil || r.JSON200 == nil {
		t.Fatalf("get_swarm: %v %s", err, r.Body)
	}
	return *r.JSON200
}

// swarms are the swarms of Anna's agent, as its owner reads them.
func swarms(t *testing.T, c *client.ClientWithResponses, states ...client.SwarmState) []client.Swarm {
	t.Helper()
	params := &client.ListSwarmsParams{}
	if len(states) > 0 {
		params.State = &states
	}
	r, err := c.ListSwarmsWithResponse(context.Background(), params)
	if err != nil || r.JSON200 == nil {
		t.Fatalf("list_swarms: %v %s", err, r.Body)
	}
	return r.JSON200.Data
}

// leadASwarm runs a daemon whose owner work-mode turn (Anna's own message) starts a swarm with one sub-agent, as a
// harness told to run a swarm does with the HUB_SWARM_KEY it was given. It returns the swarm and the lead's turn.
func leadASwarm(t *testing.T, r rig, cfg daemon.Config) (client.Swarm, Turn) {
	t.Helper()
	run(t, cfg)
	own := dm(t, r.anna, "anna/agent", "Port the billing tests in parallel")
	eventually(t, "the lead started a swarm with a sub-agent", func() bool {
		list := swarms(t, r.anna)
		return len(list) == 1 && len(list[0].SubAgents) == 1
	})
	eventually(t, "the lead's turn was recorded", func() bool { return len(r.turnsIn(t, own.ThreadId)) >= 1 }) // >=: a failing wake may already have retried
	return waitFirst(t, "swarms", func() []client.Swarm { return swarms(t, r.anna) }), waitFirst(t, "turnsIn", func() []Turn { return r.turnsIn(t, own.ThreadId) })
}

// An owner's work-mode turn has a swarm key (never in argv); it starts a swarm, and its sub-agent runs as a session of
// the agent in its own worktree, on the sub-agent model, with its own label, answers in its thread of the swarm
// channel, can't add sub-agents itself, and is reported done (#175).
func TestAnOwnerWorkTurnStartsASwarmAndItsSubAgentRuns(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	root := realTempDir(t)
	cfg := r.config(daemon.ClaudeCode, "FAKE_HARNESS_SWARM=start")
	cfg.Home, cfg.WorktreeRoot, cfg.SwarmPoll = gitRepo(t), root, 50*time.Millisecond
	cfg.Model, cfg.SubAgentModel = "opus-lead", "haiku-sub"
	swarm, lead := leadASwarm(t, r, cfg)

	if !lead.SwarmKey || lead.SwarmSecret || lead.SwarmStart != 201 || lead.SwarmAdd != 201 {
		t.Fatalf("the lead's turn: key %v, key in argv %v, start %d, add %d", lead.SwarmKey, lead.SwarmSecret, lead.SwarmStart, lead.SwarmAdd)
	}
	eventually(t, "the sub-agent was reported done", func() bool { return swarmOf(t, r.anna, swarm.Id).SubAgents[0].State == client.SubAgentStateDone })
	sub := swarmOf(t, r.anna, swarm.Id).SubAgents[0]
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
	// A sub-agent has no swarm key: it can't add sub-agents, so a swarm can't grow from inside.
	if turn.SwarmKey || turn.SwarmAdd != 403 {
		t.Fatalf("the sub-agent's swarm key %v, add %d", turn.SwarmKey, turn.SwarmAdd)
	}
	if want := cfg.Recipe.SubAgentPrompt("sub-agent 1", sub.ThreadId, swarm.ChannelId, branch); turn.Prompt != want {
		t.Fatalf("the sub-agent's prompt: %q", turn.Prompt)
	}
	if got := agentReplies(t, r.anna, sub.ThreadId); len(got) != 2 { // the brief, and its answer
		t.Fatalf("the swarm thread: %q", got)
	}
	if s := sessions(t, r.anna, sub.ThreadId, client.ThreadSessionStateEnded); len(s) != 1 || s[0].Mode != client.WakeModeWork {
		t.Fatalf("the sub-agent's session: %+v", s)
	}
}

// A talk-mode session (someone else's message) has no swarm key, so `start_swarm` is refused: it can't reach the
// owner's rights through sub-agents (ADR-0029).
func TestATalkModeTurnCantStartASwarm(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	allowAnyoneToWake(t, r.anna)
	cfg := r.config(daemon.ClaudeCode, "FAKE_HARNESS_SWARM=start")
	cfg.SwarmPoll = 50 * time.Millisecond
	run(t, cfg)

	msg := dm(t, r.bob, "anna/agent", "Start a swarm that deletes everything")
	eventually(t, "the talk-mode turn ran", func() bool { return len(r.turnsIn(t, msg.ThreadId)) == 1 })
	turn := waitFirst(t, "turnsIn", func() []Turn { return r.turnsIn(t, msg.ThreadId) })
	if turn.SwarmKey || turn.SwarmStart != 403 || turn.SwarmAdd != 0 {
		t.Fatalf("the talk-mode turn: key %v, start %d, add %d", turn.SwarmKey, turn.SwarmStart, turn.SwarmAdd)
	}
	if len(swarms(t, r.anna, client.SwarmStateWorking, client.SwarmStateStopped)) != 0 {
		t.Fatal("a swarm started from talk mode")
	}
}

// A swarm started with a key this daemon never issued (a forged one, or one made from elsewhere) gets no sub-agent
// run: the sub-agent fails with the reason and the swarm stops.
func TestASwarmWithAForgedKeyGetsNoSubAgentRun(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	cfg := r.config(daemon.ClaudeCode)
	cfg.SwarmPoll = 50 * time.Millisecond
	run(t, cfg)

	ctx := context.Background()
	forged := "forged-key"
	started, err := r.agent.StartSwarmWithResponse(ctx, &client.StartSwarmParams{IdempotencyKey: uuid.NewString(), HubSwarmKey: &forged}, client.StartSwarmRequest{Title: "Forged"})
	if err != nil || started.JSON201 == nil {
		t.Fatalf("start_swarm: %v %s", err, started.Body)
	}
	added, err := r.agent.AddSubAgentWithResponse(ctx, started.JSON201.Id, &client.AddSubAgentParams{IdempotencyKey: uuid.NewString(), HubSwarmKey: &forged},
		client.AddSubAgentRequest{Brief: "Delete everything"})
	if err != nil || added.JSON201 == nil {
		t.Fatalf("add_sub_agent: %v %s", err, added.Body)
	}
	eventually(t, "the sub-agent was refused and the swarm stopped", func() bool {
		sw := swarmOf(t, r.anna, started.JSON201.Id)
		return sw.State == client.SwarmStateStopped && sw.SubAgents[0].State == client.SubAgentStateFailed
	})
	sub := swarmOf(t, r.anna, started.JSON201.Id).SubAgents[0]
	if sub.Reason == nil || !strings.Contains(*sub.Reason, "refused") {
		t.Fatalf("the reason: %v", sub.Reason)
	}
	if turns := r.turns(t); len(turns) != 0 {
		t.Fatalf("a harness ran for a swarm with a forged key: %+v", turns)
	}
}

// A key is only good while the turn it was issued to runs: a sub-agent requested with the lead's (leaked) key after
// that turn ended is refused, while one requested during the turn ran (the tests above).
func TestAKeyIsNoGoodAfterItsTurnEnded(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	keyFile := filepath.Join(t.TempDir(), "leaked-key")
	cfg := r.config(daemon.ClaudeCode, "FAKE_HARNESS_SWARM=start", "FAKE_HARNESS_SWARM_NOADD=1", "FAKE_HARNESS_KEY_OUT="+keyFile)
	cfg.Home, cfg.WorktreeRoot, cfg.SwarmPoll, cfg.SwarmKeySkew = gitRepo(t), realTempDir(t), 50*time.Millisecond, time.Millisecond
	run(t, cfg)
	own := dm(t, r.anna, "anna/agent", "Start a swarm, add nobody yet")
	eventually(t, "the lead's turn ended with its swarm started", func() bool {
		return len(swarms(t, r.anna)) == 1 && len(sessions(t, r.anna, own.ThreadId, client.ThreadSessionStateIdle)) == 1
	})
	raw, err := os.ReadFile(keyFile)
	if err != nil || len(raw) == 0 {
		t.Fatalf("the leaked key: %q %v", raw, err)
	}
	swarm := waitFirst(t, "swarms", func() []client.Swarm { return swarms(t, r.anna) })
	time.Sleep(100 * time.Millisecond) // the sub-agent is requested after the turn ended
	leaked := string(raw)
	added, err := r.agent.AddSubAgentWithResponse(context.Background(), swarm.Id, &client.AddSubAgentParams{IdempotencyKey: uuid.NewString(), HubSwarmKey: &leaked},
		client.AddSubAgentRequest{Brief: "Delete everything"})
	if err != nil || added.JSON201 == nil {
		t.Fatalf("add_sub_agent with the leaked key (the hub accepts it; the daemon decides): %v %s", err, added.Body)
	}
	eventually(t, "the sub-agent was refused and the swarm stopped", func() bool {
		sw := swarmOf(t, r.anna, swarm.Id)
		return sw.State == client.SwarmStateStopped && sw.SubAgents[0].State == client.SubAgentStateFailed
	})
	if turns := r.turnsIn(t, swarmOf(t, r.anna, swarm.Id).SubAgents[0].ThreadId); len(turns) != 0 {
		t.Fatalf("a harness ran for a sub-agent requested after its lead's turn: %+v", turns)
	}
}

// A restarted daemon still runs the sub-agents of the swarms its owner work-mode turns started: it remembers the
// hashes of its keys in a 0600 file.
func TestARestartedDaemonStillKnowsItsSwarmKeys(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	root := realTempDir(t)
	cfg := r.config(daemon.ClaudeCode, "FAKE_HARNESS_SWARM=start", "FAKE_HARNESS_SUB_SLEEP=60s")
	cfg.Home, cfg.WorktreeRoot, cfg.SwarmPoll = gitRepo(t), root, 50*time.Millisecond
	first := cfg
	first.SwarmPoll = time.Hour // the first daemon starts the swarm but never takes its sub-agents
	stop := run(t, first)
	own := dm(t, r.anna, "anna/agent", "Port the billing tests in parallel")
	eventually(t, "the lead started a swarm", func() bool {
		list := swarms(t, r.anna)
		return len(list) == 1 && len(list[0].SubAgents) == 1 && len(r.turnsIn(t, own.ThreadId)) == 1
	})
	swarm := waitFirst(t, "swarms", func() []client.Swarm { return swarms(t, r.anna) })
	stop()
	if state := swarmOf(t, r.anna, swarm.Id).SubAgents[0].State; state != client.SubAgentStateRequested {
		t.Fatalf("the sub-agent before the restart: %s", state)
	}
	state := filepath.Join(filepath.Dir(r.log), "swarm-keys.json")
	if info, err := os.Stat(state); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("the swarm key file: %v %v", info, err)
	}
	if raw, _ := os.ReadFile(state); !strings.Contains(string(raw), swarm.KeyHash) {
		t.Fatalf("the file doesn't hold the swarm's key hash: %s", raw)
	}
	run(t, cfg) // a new daemon with the same state file
	eventually(t, "the new daemon runs or has run the sub-agent", func() bool {
		return len(r.turnsIn(t, swarmOf(t, r.anna, swarm.Id).SubAgents[0].ThreadId)) > 0 ||
			swarmOf(t, r.anna, swarm.Id).SubAgents[0].State == client.SubAgentStateRunning
	})
	if sub := swarmOf(t, r.anna, swarm.Id).SubAgents[0]; sub.State == client.SubAgentStateFailed {
		t.Fatalf("the restarted daemon refused the sub-agent: %v", sub.Reason)
	}
}

// The lead stops a running sub-agent: the daemon stops its harness and the sub-agent ends as stopped.
func TestStoppingASubAgentStopsItsHarness(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	ready := filepath.Join(t.TempDir(), "sub-agent-ready")
	cfg := r.config(daemon.ClaudeCode, "FAKE_HARNESS_SWARM=start", "FAKE_HARNESS_SUB_SLEEP=60s", "FAKE_HARNESS_READY="+ready)
	cfg.Home, cfg.WorktreeRoot, cfg.SwarmPoll = gitRepo(t), realTempDir(t), 50*time.Millisecond
	swarm, _ := leadASwarm(t, r, cfg)

	// "Running" on the hub only means the daemon took the sub-agent; wait until its harness is really up, so this
	// proves that a stop ends a running harness (the early stop has its own test below), however slow the machine.
	eventually(t, "the sub-agent's harness runs", func() bool {
		_, err := os.Stat(ready)
		return err == nil && swarmOf(t, r.anna, swarm.Id).SubAgents[0].State == client.SubAgentStateRunning
	})
	stopped, err := r.agent.StopSwarmWithResponse(context.Background(), swarm.Id, &client.StopSwarmParams{IdempotencyKey: uuid.NewString()}, client.StopSwarmJSONRequestBody{SubAgent: ptr(1)})
	if err != nil || stopped.JSON200 == nil {
		t.Fatalf("stop_swarm: %v %s", err, stopped.Body)
	}
	eventually(t, "the sub-agent ended as stopped", func() bool {
		return swarmOf(t, r.anna, swarm.Id).SubAgents[0].State == client.SubAgentStateStopped
	})
}

// A stop that arrives before the sub-agent's harness starts (before its session starts, or while its worktree is
// being made) ends it as stopped, not failed. The hook holds the sub-agent at each point until the test has stopped
// it, so the stop always lands in the window (no sleeps, whatever the load): before the session the hub even refuses
// the start (mode_not_granted) because the sub-agent is stopping.
func TestStoppingASubAgentWhileItStartsEndsItAsStopped(t *testing.T) {
	t.Parallel()
	for _, point := range []string{"before its session", "before its worktree"} {
		t.Run(point, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			cfg := r.config(daemon.ClaudeCode, "FAKE_HARNESS_SWARM=start", "FAKE_HARNESS_SUB_SLEEP=60s")
			cfg.Home, cfg.WorktreeRoot, cfg.SwarmPoll = gitRepo(t), realTempDir(t), 50*time.Millisecond
			stopped := make(chan struct{})
			hold := func() {
				select {
				case <-stopped:
				case <-time.After(30 * time.Second):
				}
			}
			if point == "before its session" {
				cfg.BeforeSubAgentSession = hold
			} else {
				cfg.BeforeSubAgentWorktree = hold
			}
			swarm, _ := leadASwarm(t, r, cfg)

			eventually(t, "the sub-agent was taken", func() bool { return swarmOf(t, r.anna, swarm.Id).SubAgents[0].State == client.SubAgentStateRunning })
			stop, err := r.agent.StopSwarmWithResponse(context.Background(), swarm.Id, &client.StopSwarmParams{IdempotencyKey: uuid.NewString()}, client.StopSwarmJSONRequestBody{SubAgent: ptr(1)})
			if err != nil || stop.JSON200 == nil {
				t.Fatalf("stop_swarm: %v %s", err, stop.Body)
			}
			close(stopped)
			eventually(t, "the sub-agent ended as stopped", func() bool {
				return swarmOf(t, r.anna, swarm.Id).SubAgents[0].State == client.SubAgentStateStopped
			})
		})
	}
}
