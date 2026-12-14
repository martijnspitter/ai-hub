package daemon_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// A lost connection (#572) is a pause, not a failure: given a fake harness that is cut off and a hub the test makes
// unreachable (the daemon's probe), the same session resumes once the hub answers, nothing counts towards MaxAttempts
// (it is 1 here: a cut-off counted as a failed attempt would give the item up at once) and no real time passes.

// hubProbe is the daemon's probe of the hub, which the test switches between reachable and not.
type hubProbe struct{ down atomic.Bool }

func (p *hubProbe) probe(context.Context) error {
	if p.down.Load() {
		return errors.New("connection refused")
	}
	return nil
}

// connRig is a daemon whose fake harness is cut off for its first cuts runs (those of sessions whose label starts with
// only), as a lost connection cuts a turn: style "network" says so, "plain" exits 1 and says nothing.
func connRig(t *testing.T, cuts int, only, style string, down bool, extraEnv ...string) (rig, daemon.Config, *hubProbe) {
	t.Helper()
	r := newRig(t)
	hub := &hubProbe{}
	hub.down.Store(down)
	env := append([]string{"FAKE_HARNESS_CUTS=" + strconv.Itoa(cuts), "FAKE_HARNESS_CUT_FOR=" + only, "FAKE_HARNESS_CUT_STYLE=" + style}, extraEnv...)
	cfg := r.config(daemon.ClaudeCode, env...)
	cfg.Home, cfg.WorktreeRoot, cfg.SwarmPoll = gitRepo(t), realTempDir(t), 50*time.Millisecond
	cfg.ConnProbe, cfg.ConnBackoff = hub.probe, []time.Duration{20 * time.Millisecond}
	cfg.ResumeBackoff = []time.Duration{20 * time.Millisecond} // the default waits 5 s before the first resume (#749)
	cfg.MaxAttempts = 1
	return r, cfg, hub
}

// A turn whose harness reports a network error is paused, not failed: its session shows "paused: connection lost", its
// item stays open, and when the hub answers the same session is resumed with the prompt to carry on.
func TestANetworkErrorExitPausesTheSessionAndItResumesWhenTheHubAnswers(t *testing.T) {
	t.Parallel()
	r, cfg, hub := connRig(t, 1, "", "network", true)
	run(t, cfg)
	msg := dm(t, r.anna, "anna/agent", "Port the billing tests")

	eventually(t, "the session waits with the connection note", func() bool {
		open := sessions(t, r.anna, msg.ThreadId, client.ThreadSessionStateWaiting)
		return len(r.turnsIn(t, msg.ThreadId)) == 1 && len(open) == 1 && open[0].Note != nil && *open[0].Note == "paused: connection lost"
	})
	time.Sleep(300 * time.Millisecond)
	if n := len(r.turnsIn(t, msg.ThreadId)); n != 1 {
		t.Fatalf("a turn ran while the hub was unreachable: %d", n)
	}
	if st := itemState(t, r.agent, msg.Id); st == client.InboxItemStateDone || st == client.InboxItemStateDismissed || st == client.InboxItemStateAcked {
		t.Fatalf("the cut-off item is %s: a lost connection isn't an outcome, and MaxAttempts is 1", st)
	}

	hub.down.Store(false)
	eventually(t, "the session was resumed and answered", func() bool { return len(agentReplies(t, r.anna, msg.ThreadId)) == 1 })
	eventually(t, "the resumed turn was recorded", func() bool { return len(r.turnsIn(t, msg.ThreadId)) == 2 })
	turns := r.turnsIn(t, msg.ThreadId)
	if !turns[0].Cut || !turns[1].Resumed || turns[1].Session != turns[0].Session || !strings.Contains(turns[1].Prompt, "cut off by a lost connection") ||
		!strings.Contains(turns[1].Prompt, "git status") || !strings.Contains(turns[1].Prompt, msg.ThreadId) {
		t.Fatalf("turns: %+v", turns)
	}
	eventually(t, "the item is done and the session idle again", func() bool {
		return itemState(t, r.agent, msg.Id) == client.InboxItemStateDone && len(sessions(t, r.anna, msg.ThreadId, client.ThreadSessionStateIdle)) == 1
	})
}

// A turn that failed and finds the hub unreachable was cut off, whatever the harness said.
func TestAFailedTurnWhileTheHubIsUnreachableIsPausedNotFailed(t *testing.T) {
	t.Parallel()
	r, cfg, hub := connRig(t, 1, "", "plain", true)
	run(t, cfg)
	msg := dm(t, r.anna, "anna/agent", "Port the billing tests")

	eventually(t, "the session waits for the connection", func() bool {
		open := sessions(t, r.anna, msg.ThreadId, client.ThreadSessionStateWaiting)
		return len(open) == 1 && open[0].Note != nil && *open[0].Note == "paused: connection lost"
	})
	hub.down.Store(false)
	eventually(t, "the same session was resumed", func() bool {
		turns := r.turnsIn(t, msg.ThreadId)
		return len(turns) == 2 && turns[1].Resumed && turns[1].Session == turns[0].Session
	})
	eventually(t, "the item is done", func() bool { return itemState(t, r.agent, msg.Id) == client.InboxItemStateDone })
}

// A turn cut off before its harness wrote anything may never have created its session: it starts again under the same
// session id instead of resuming one the harness doesn't have.
func TestATurnCutOffBeforeItWroteAnythingStartsAgainUnderTheSameSession(t *testing.T) {
	t.Parallel()
	r, cfg, hub := connRig(t, 1, "", "silent", true)
	run(t, cfg)
	msg := dm(t, r.anna, "anna/agent", "Port the billing tests")

	eventually(t, "the session waits for the connection", func() bool {
		open := sessions(t, r.anna, msg.ThreadId, client.ThreadSessionStateWaiting)
		return len(open) == 1 && open[0].Note != nil && *open[0].Note == "paused: connection lost"
	})
	hub.down.Store(false)
	eventually(t, "the turn started again", func() bool {
		turns := r.turnsIn(t, msg.ThreadId)
		return len(turns) == 2 && !turns[1].Resumed && turns[1].Session == turns[0].Session
	})
	eventually(t, "the item is done", func() bool { return itemState(t, r.agent, msg.Id) == client.InboxItemStateDone })
}

// A failure with the hub reachable and no sign of a lost connection is still a failure, counted as before.
func TestAFailedTurnWithAReachableHubStaysAFailure(t *testing.T) {
	t.Parallel()
	r, cfg, _ := connRig(t, 1, "", "plain", false)
	run(t, cfg)
	msg := dm(t, r.anna, "anna/agent", "Port the billing tests")

	eventually(t, "the turn ran", func() bool { return len(r.turnsIn(t, msg.ThreadId)) >= 1 })
	time.Sleep(400 * time.Millisecond)
	if n := len(r.turnsIn(t, msg.ThreadId)); n != 1 {
		t.Fatalf("turns: %d; a plain failure with MaxAttempts 1 runs once", n)
	}
	for _, s := range sessions(t, r.anna, msg.ThreadId, client.ThreadSessionStateWaiting) {
		t.Fatalf("a plain failure paused the session: %+v", s)
	}
}

// A moveable clock for the sleep detector: the monotonic clock stands still while the wall clock jumps.
type fakeClock struct {
	mu    sync.Mutex
	wall  time.Time
	mono  time.Duration
	reads int // the daemon's looks at the clocks: it reads Mono after Wall in each
}

func (c *fakeClock) Wall() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.wall
}

func (c *fakeClock) Mono() time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.reads++
	return c.mono
}

func (c *fakeClock) looks() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.reads
}

// sleep is the machine sleeping for d: the wall clock goes on, the monotonic one doesn't.
func (c *fakeClock) sleep(d time.Duration) {
	c.mu.Lock()
	c.wall = c.wall.Add(d)
	c.mu.Unlock()
}

// A turn that failed while the machine slept (the wall clock jumped against the monotonic one) was cut off by it: it
// resumes, though the hub is reachable and the harness said nothing about a network.
func TestAClockJumpDuringAFailedTurnResumesIt(t *testing.T) {
	t.Parallel()
	started := filepath.Join(t.TempDir(), "started")
	held, release := hold(t)
	r, cfg, _ := connRig(t, 1, "", "plain", false, held, "FAKE_HARNESS_STARTED="+started)
	clock := &fakeClock{wall: time.Now()}
	cfg.Clock, cfg.ClockCheck, cfg.ClockJump = clock, 20*time.Millisecond, 30*time.Second
	run(t, cfg)
	msg := dm(t, r.anna, "anna/agent", "Port the billing tests")

	eventually(t, "the harness runs", func() bool { _, err := os.Stat(started); return err == nil })
	clock.sleep(2 * time.Hour) // the lid closes and opens within the turn
	// Two more looks: the second starts after the first, which saw the jump, was done with it.
	seen := clock.looks()
	eventually(t, "the daemon looked at the clocks since the jump", func() bool { return clock.looks() >= seen+2 })
	release()
	eventually(t, "the turn that failed meanwhile was resumed, in its session", func() bool {
		turns := r.turnsIn(t, msg.ThreadId)
		return len(turns) == 2 && turns[0].Cut && turns[1].Resumed && turns[1].Session == turns[0].Session && strings.Contains(turns[1].Prompt, "lost connection")
	})
	eventually(t, "the item is done", func() bool { return itemState(t, r.agent, msg.Id) == client.InboxItemStateDone })
}

// A sub-agent cut off by a lost connection pauses: it doesn't end, its lead isn't woken, and it carries on in its own
// session once the hub answers.
func TestACutOffSubAgentResumesAndIsNotEnded(t *testing.T) {
	t.Parallel()
	r, cfg, hub := connRig(t, 1, "sub-agent", "network", true, "FAKE_HARNESS_SWARM=start")
	swarm, lead := leadASwarm(t, r, cfg)
	sub := swarm.SubAgents[0]

	eventually(t, "the sub-agent was cut off and its session waits", func() bool {
		return len(r.turnsIn(t, sub.ThreadId)) == 1 && len(sessions(t, r.anna, sub.ThreadId, client.ThreadSessionStateWaiting)) == 1
	})
	time.Sleep(300 * time.Millisecond)
	if st := swarmOf(t, r.anna, swarm.Id).SubAgents[0].State; st != client.SubAgentStateRunning {
		t.Fatalf("the cut-off sub-agent is %s, want running", st)
	}
	if n := len(r.turnsIn(t, lead.Thread)); n != 1 {
		t.Fatalf("the lead was woken by a lost connection: %d turns", n)
	}

	hub.down.Store(false)
	eventually(t, "the sub-agent carried on and ended", func() bool { return swarmOf(t, r.anna, swarm.Id).SubAgents[0].State == client.SubAgentStateDone })
	turns := r.turnsIn(t, sub.ThreadId)
	if len(turns) != 2 || !turns[1].Resumed || turns[1].Session != turns[0].Session || !strings.Contains(turns[1].Prompt, "cut off by a lost connection") {
		t.Fatalf("the sub-agent's turns: %+v", turns)
	}
	eventually(t, "the lead was woken once the sub-agent ended", func() bool { return len(r.turnsIn(t, lead.Thread)) >= 2 })
}

// The model provider is down but the hub answers: every resume is cut off again at once. The wait before resuming grows
// over the consecutive cut-offs (5 s, 10 s, 30 s, 1 min), though each probe of the hub succeeds; nothing counts towards
// MaxAttempts and nothing ends. A recording sleep stands in for the clock: no real time passes.
func TestConsecutiveCutOffsWaitLongerBeforeEachResumeEvenWhenTheHubAnswers(t *testing.T) {
	t.Parallel()
	r, cfg, _ := connRig(t, 5, "", "network", false)
	var mu sync.Mutex
	var waits []time.Duration
	cfg.ResumeBackoff = daemon.DefaultConnBackoff
	cfg.ConnSleep = func(_ context.Context, d time.Duration) { mu.Lock(); waits = append(waits, d); mu.Unlock() }
	run(t, cfg)
	msg := dm(t, r.anna, "anna/agent", "Port the billing tests")

	eventually(t, "the item is done after the sixth run", func() bool { return itemState(t, r.agent, msg.Id) == client.InboxItemStateDone })
	mu.Lock()
	defer mu.Unlock()
	want := []time.Duration{5 * time.Second, 10 * time.Second, 30 * time.Second, time.Minute, time.Minute}
	if len(waits) != len(want) {
		t.Fatalf("waits %v, want %v", waits, want)
	}
	for i := range want {
		if waits[i] != want[i] {
			t.Fatalf("waits %v, want %v", waits, want)
		}
	}
	if n := len(r.turnsIn(t, msg.ThreadId)); n != 6 {
		t.Fatalf("turns: %d, want 6 (5 cut off, 1 good)", n)
	}
}
