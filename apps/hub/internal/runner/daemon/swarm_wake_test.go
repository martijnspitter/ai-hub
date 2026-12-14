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
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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
	swarm := waitFirst(t, "swarms", func() []client.Swarm { return swarms(t, r.anna) })
	stop()
	run(t, cfg)
	eventually(t, "the restarted daemon woke the lead with the same key", func() bool {
		turns := r.turnsIn(t, own.ThreadId)
		return len(turns) >= 2 && turns[1].SwarmKeyHash == swarm.KeyHash && turns[1].SwarmAdd == 201
	})
}

// After `hub swarm stop` nothing wakes the lead and the raw key is forgotten (its hash stays for earlier requests).
func TestAStoppedSwarmWakesNoLead(t *testing.T) {
	t.Parallel()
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

// The wake names the sub-agent that ended, how, and its brief thread (#219), so the lead needn't ask for the status.
func TestTheLeadWakeNamesTheSubAgentThatEnded(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	cfg := r.config(daemon.ClaudeCode, "FAKE_HARNESS_SWARM=start")
	cfg.Home, cfg.WorktreeRoot, cfg.SwarmPoll = gitRepo(t), realTempDir(t), 50*time.Millisecond
	swarm, first := leadASwarm(t, r, cfg)
	eventually(t, "the lead was woken", func() bool { return len(r.turnsIn(t, first.Thread)) >= 2 })
	sub := swarmOf(t, r.anna, swarm.Id).SubAgents[0]
	want := "sub-agent 1 done (brief thread " + sub.ThreadId + ")"
	if p := r.turnsIn(t, first.Thread)[1].Prompt; !strings.Contains(p, want) || !strings.Contains(p, swarm.Id) {
		t.Fatalf("the wake prompt doesn't say %q:\n%s", want, p)
	}
}

func TestTheLeadWakePromptSaysHowEachEnded(t *testing.T) {
	t.Parallel()
	p := daemon.ClaudeCode.LeadWakePrompt("msg_lead", "spc_1", "", "swm_1", []daemon.EndedSubAgent{
		{Number: 2, How: "failed", Thread: "msg_b"}, {Number: 3, How: "asked", Thread: "msg_c"},
	})
	for _, want := range []string{"sub-agent 2 failed (brief thread msg_b)", "sub-agent 3 asked (brief thread msg_c)"} {
		if !strings.Contains(p, want) {
			t.Fatalf("missing %q in %q", want, p)
		}
	}
}

// A lead wake whose turn crashes is tried again, with a pause, up to MaxAttempts times, and the lead is still told
// which sub-agent ended (#195).
func TestAFailedLeadWakeIsRetried(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	cfg := r.config(daemon.ClaudeCode, "FAKE_HARNESS_SWARM=start", "FAKE_HARNESS_WAKE_FAILS=2")
	cfg.Home, cfg.WorktreeRoot, cfg.SwarmPoll, cfg.LeadWakeBackoff = gitRepo(t), realTempDir(t), 50*time.Millisecond, 20*time.Millisecond
	_, first := leadASwarm(t, r, cfg)
	eventually(t, "the wake was tried until it ran", func() bool { return len(r.turnsIn(t, first.Thread)) >= 4 })
	turns := r.turnsIn(t, first.Thread)
	for i := 1; i <= 3; i++ {
		if !strings.Contains(turns[i].Prompt, "sub-agent 1 done") {
			t.Fatalf("attempt %d doesn't name the sub-agent: %s", i, turns[i].Prompt)
		}
	}
}

// Retries are bounded: a harness that always crashes on the wake gets MaxAttempts tries, not a storm.
func TestLeadWakeRetriesAreBounded(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	cfg := r.config(daemon.ClaudeCode, "FAKE_HARNESS_SWARM=start", "FAKE_HARNESS_WAKE_FAILS=100")
	cfg.Home, cfg.WorktreeRoot, cfg.SwarmPoll, cfg.LeadWakeBackoff = gitRepo(t), realTempDir(t), 50*time.Millisecond, 10*time.Millisecond
	cfg.MaxAttempts = 3
	_, first := leadASwarm(t, r, cfg)
	eventually(t, "the first wake and its retries ran", func() bool { return len(r.turnsIn(t, first.Thread)) >= 4 })
	time.Sleep(700 * time.Millisecond)
	if n := len(r.turnsIn(t, first.Thread)); n != 4 {
		t.Fatalf("turns of the lead: %d, want its first plus 3 wakes", n)
	}
}

// A sub-agent that switched its worktree to a branch of its own (feat/…) leaves no worktree behind when its swarm
// stops, if there's nothing to lose; one with uncommitted work is kept (#195).
func TestStoppingASwarmCleansRenamedBranchWorktrees(t *testing.T) {
	t.Parallel()
	for _, dirty := range []bool{false, true} {
		t.Run(map[bool]string{false: "clean", true: "uncommitted work"}[dirty], func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			cfg := r.config(daemon.ClaudeCode, "FAKE_HARNESS_SWARM=start", "FAKE_HARNESS_SUB_SLEEP=60s")
			cfg.Home, cfg.WorktreeRoot, cfg.SwarmPoll = gitRepo(t), realTempDir(t), 50*time.Millisecond
			swarm, _ := leadASwarm(t, r, cfg)
			var dir string
			eventually(t, "the sub-agent runs in its worktree", func() bool {
				list, ok := tryGit(t, cfg.Home, "worktree", "list", "--porcelain")
				if !ok {
					return false
				}
				for _, line := range strings.Split(list, "\n") {
					if p, ok := strings.CutPrefix(line, "worktree "); ok && strings.HasPrefix(p, cfg.WorktreeRoot) && strings.HasSuffix(p, swarmOf(t, r.anna, swarm.Id).SubAgents[0].ThreadId[len(swarmOf(t, r.anna, swarm.Id).SubAgents[0].ThreadId)-8:]) {
						dir = p
					}
				}
				return dir != ""
			})
			gitIn(t, dir, "branch", "-m", "feat/187-handoffs-web")
			if dirty {
				if err := os.WriteFile(filepath.Join(dir, "wip.txt"), []byte("work"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			stopSwarm(t, r, swarm.Id)
			if dirty {
				time.Sleep(time.Second)
				if _, err := os.Stat(dir); err != nil {
					t.Fatalf("a worktree with uncommitted work was removed: %v", err)
				}
				return
			}
			eventually(t, "the worktree was removed", func() bool { _, err := os.Stat(dir); return os.IsNotExist(err) })
		})
	}
}

// The owner answers in the lead thread of an idle swarm at work (#264): that work turn gets the swarm's own key
// (never in argv), so it adds a sub-agent to that swarm instead of being refused or starting another.
func TestTheOwnersReplyInAnIdleSwarmsLeadThreadCanDirectTheSwarm(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	cfg := r.config(daemon.ClaudeCode, "FAKE_HARNESS_SWARM=start", "FAKE_HARNESS_SWARM_ADD_MINE=1", "FAKE_HARNESS_SUB_SLEEP=60s")
	cfg.Home, cfg.WorktreeRoot, cfg.SwarmPoll = gitRepo(t), realTempDir(t), 50*time.Millisecond
	swarm, first := leadASwarm(t, r, cfg)
	eventually(t, "the lead is idle and the swarm works", func() bool {
		return len(sessions(t, r.anna, first.Thread, client.ThreadSessionStateIdle)) == 1 &&
			swarmOf(t, r.anna, swarm.Id).SubAgents[0].State == client.SubAgentStateRunning
	})

	reply(t, r.anna, first.Thread, "Also port the invoice tests")
	eventually(t, "the owner's reply got a turn", func() bool { return len(r.turnsIn(t, first.Thread)) == 2 })
	second := r.turnsIn(t, first.Thread)[1]
	if !second.SwarmKey || second.SwarmSecret || second.SwarmKeyHash != swarm.KeyHash {
		t.Fatalf("the reply's key: has %v, in argv %v, hash %q, swarm's %q", second.SwarmKey, second.SwarmSecret, second.SwarmKeyHash, swarm.KeyHash)
	}
	if second.SwarmAdd != 201 || second.SwarmStart != 0 {
		t.Fatalf("the reply's turn: add %d, start %d; want the swarm directed, no new one", second.SwarmAdd, second.SwarmStart)
	}
	eventually(t, "the swarm has its second sub-agent", func() bool { return len(swarmOf(t, r.anna, swarm.Id).SubAgents) == 2 })
	if n := len(swarms(t, r.anna, client.SwarmStateWorking, client.SwarmStateStopped)); n != 1 {
		t.Fatalf("swarms: %d", n)
	}
}
