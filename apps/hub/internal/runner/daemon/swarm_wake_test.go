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

func keyStateFile(r rig) string { return filepath.Join(filepath.Dir(r.log), "swarm-keys.json") }

// A sub-agent this daemon ran that ends done wakes its lead (#195): a work-mode turn of the lead's thread with the
// swarm's own key, in a window of its own, so it can add a sub-agent. The raw key is on the 0600 state file while
// the swarm works.
func TestASubAgentEndingWakesItsLeadWithTheSameKey(t *testing.T) {
	r := newRig(t)
	cfg := r.config(daemon.ClaudeCode, "FAKE_HARNESS_SWARM=start")
	cfg.Home, cfg.WorktreeRoot, cfg.SwarmPoll = gitRepo(t), realTempDir(t), 50*time.Millisecond
	swarm, first := leadASwarm(t, r, cfg)

	eventually(t, "the lead was woken twice: after each sub-agent ended", func() bool { return len(r.turnsIn(t, first.Thread)) == 3 })
	turns := r.turnsIn(t, first.Thread)
	second := turns[1]
	if !second.SwarmKey || second.SwarmSecret || second.SwarmKeyHash != swarm.KeyHash || first.SwarmKeyHash != swarm.KeyHash {
		t.Fatalf("the woken lead's key: has %v, in argv %v, hash %q, first turn's %q, swarm's %q", second.SwarmKey, second.SwarmSecret, second.SwarmKeyHash, first.SwarmKeyHash, swarm.KeyHash)
	}
	if second.SwarmAdd != 201 {
		t.Fatalf("the woken lead couldn't add a sub-agent with the same key: %d", second.SwarmAdd)
	}
	if !strings.Contains(second.Prompt, "hub swarm stop") || !strings.Contains(second.Prompt, "hub swarm status") {
		t.Fatalf("the lead's prompt doesn't say to read its sub-agents' threads and to stop: %q", second.Prompt)
	}
	if len(second.Args) == 0 || second.SwarmStart != 0 {
		t.Fatalf("the woken lead started a swarm: %+v", second)
	}
	eventually(t, "both sub-agents ran and ended", func() bool {
		sw := swarmOf(t, r.anna, swarm.Id)
		return len(sw.SubAgents) == 2 && sw.SubAgents[0].State == client.SubAgentStateDone && sw.SubAgents[1].State == client.SubAgentStateDone
	})
	if len(swarms(t, r.anna, client.SwarmStateWorking, client.SwarmStateStopped)) != 1 {
		t.Fatal("a woken lead started another swarm")
	}
	info, err := os.Stat(keyStateFile(r))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("the state file: %v %v", info, err)
	}
}

// A talk-mode turn has no key and no swarm, so nothing is tracked and nothing wakes a lead.
func TestATalkModeTurnCantCauseALeadWake(t *testing.T) {
	r := newRig(t)
	allowAnyoneToWake(t, r.anna)
	cfg := r.config(daemon.ClaudeCode, "FAKE_HARNESS_SWARM=start")
	cfg.SwarmPoll = 50 * time.Millisecond
	run(t, cfg)
	msg := dm(t, r.bob, "anna/agent", "Start a swarm")
	eventually(t, "the talk turn ran", func() bool { return len(r.turnsIn(t, msg.ThreadId)) == 1 })
	time.Sleep(500 * time.Millisecond)
	if n := len(r.turns(t)); n != 1 {
		t.Fatalf("turns after a talk turn: %d", n)
	}
	if raw, _ := os.ReadFile(keyStateFile(r)); strings.Contains(string(raw), "swarm_key") {
		t.Fatalf("a raw key was kept: %s", raw)
	}
}

// A restarted daemon keeps waking: it keeps the raw key of a swarm at work on its state file.
func TestARestartedDaemonStillWakesTheLead(t *testing.T) {
	r := newRig(t)
	cfg := r.config(daemon.ClaudeCode, "FAKE_HARNESS_SWARM=start")
	cfg.Home, cfg.WorktreeRoot, cfg.SwarmPoll = gitRepo(t), realTempDir(t), 50*time.Millisecond
	first := cfg
	first.SwarmPoll = time.Hour // the first daemon starts the swarm but never takes its sub-agent
	stop := run(t, first)
	own := dm(t, r.anna, "anna/agent", "Port the billing tests in parallel")
	eventually(t, "the lead started a swarm", func() bool {
		list := swarms(t, r.anna)
		return len(list) == 1 && len(list[0].SubAgents) == 1 && len(r.turnsIn(t, own.ThreadId)) == 1
	})
	swarm := swarms(t, r.anna)[0]
	stop()
	run(t, cfg)
	eventually(t, "the restarted daemon woke the lead with the same key", func() bool {
		turns := r.turnsIn(t, own.ThreadId)
		return len(turns) >= 2 && turns[1].SwarmKeyHash == swarm.KeyHash && turns[1].SwarmAdd == 201
	})
}

// After `hub swarm stop` nothing wakes the lead and the raw key is forgotten (its hash stays for earlier requests).
func TestAStoppedSwarmWakesNoLead(t *testing.T) {
	r := newRig(t)
	cfg := r.config(daemon.ClaudeCode, "FAKE_HARNESS_SWARM=start", "FAKE_HARNESS_SUB_SLEEP=60s")
	cfg.Home, cfg.WorktreeRoot, cfg.SwarmPoll = gitRepo(t), realTempDir(t), 50*time.Millisecond
	swarm, first := leadASwarm(t, r, cfg)
	eventually(t, "the sub-agent runs and the raw key is on the state file", func() bool {
		raw, _ := os.ReadFile(keyStateFile(r))
		return swarmOf(t, r.anna, swarm.Id).SubAgents[0].State == client.SubAgentStateRunning && strings.Contains(string(raw), "swarm_key")
	})
	stopSwarm(t, r, swarm.Id)
	eventually(t, "the sub-agent ended as stopped and the raw key is gone", func() bool {
		raw, _ := os.ReadFile(keyStateFile(r))
		return swarmOf(t, r.anna, swarm.Id).SubAgents[0].State == client.SubAgentStateStopped && !strings.Contains(string(raw), "swarm_key")
	})
	time.Sleep(500 * time.Millisecond)
	if n := len(r.turnsIn(t, first.Thread)); n != 1 {
		t.Fatalf("the lead was woken for a stopped swarm: %d turns", n)
	}
}

func stopSwarm(t *testing.T, r rig, id string) {
	t.Helper()
	stopped, err := r.agent.StopSwarmWithResponse(context.Background(), id, &client.StopSwarmParams{IdempotencyKey: uuid.NewString()}, client.StopSwarmJSONRequestBody{})
	if err != nil || stopped.JSON200 == nil {
		t.Fatalf("stop_swarm: %v %s", err, stopped.Body)
	}
}
