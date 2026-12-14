package daemon_test

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// A clock the tests move: the daemon's gate and the fake harness's "limit until T" both go by it.
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func newClock() *clock { return &clock{t: time.Now()} }

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

// limitRig is a daemon whose fake harness answers "usage limit reached" for its first limits runs (those of sessions
// whose label starts with only), saying the limit resets two hours from now on clk.
func limitRig(t *testing.T, limits int, only string, extraEnv ...string) (rig, daemon.Config, *clock) {
	t.Helper()
	r := newRig(t)
	clk := newClock()
	env := append([]string{
		"FAKE_HARNESS_LIMITS=" + strconv.Itoa(limits), "FAKE_HARNESS_LIMIT_FOR=" + only,
		"FAKE_HARNESS_LIMIT_RESET=" + strconv.FormatInt(clk.Now().Add(2*time.Hour).Unix(), 10),
	}, extraEnv...)
	recipe := daemon.ClaudeCode
	if slices.Contains(env, "FAKE_HARNESS_LIMIT_STYLE=pi") {
		recipe = daemon.Pi
	}
	cfg := r.config(recipe, env...)
	cfg.Home, cfg.WorktreeRoot, cfg.SwarmPoll = gitRepo(t), realTempDir(t), 50*time.Millisecond
	cfg.Now, cfg.LimitPoll, cfg.LimitProbeGrace = clk.Now, 20*time.Millisecond, 100*time.Millisecond
	cfg.MaxAttempts = 1 // a limit counted as a failed turn would give the item up at once
	return r, cfg, clk
}

func openSession(t *testing.T, r rig, thread string) client.ThreadSession {
	t.Helper()
	open := sessions(t, r.anna, thread)
	if len(open) != 1 {
		t.Fatalf("open sessions of %s: %d", thread, len(open))
	}
	return open[0]
}

// ownerAsks are the open choice asks (the limit notices) in Anna's inbox of asks.
func ownerAsks(t *testing.T, r rig) []client.Ask {
	t.Helper()
	open := []client.AskState{client.AskStateOpen}
	resp, err := r.anna.ListAsksWithResponse(context.Background(), &client.ListAsksParams{State: &open})
	if err != nil || resp.JSON200 == nil {
		t.Fatalf("list_asks: %v", err)
	}
	var out []client.Ask
	for _, a := range resp.JSON200.Data {
		if a.Kind == client.AskKindChoice {
			out = append(out, a)
		}
	}
	return out
}

// A limited turn isn't a failure: the same session waits (reported waiting, with the time it waits until), the item stays
// open, the owner is told once, and when the reset has passed the session is resumed with the prompt to carry on (#340).
func TestALimitedTurnWaitsAndResumesTheSameSession(t *testing.T) {
	t.Parallel()
	r, cfg, clk := limitRig(t, 1, "")
	run(t, cfg)
	msg := dm(t, r.anna, "anna/agent", "Port the billing tests")

	eventually(t, "the first turn hit the limit and its session waits", func() bool {
		open := sessions(t, r.anna, msg.ThreadId, client.ThreadSessionStateWaiting)
		return len(r.turnsIn(t, msg.ThreadId)) == 1 && len(open) == 1 && open[0].Note != nil
	})
	first := waitFirst(t, "turnsIn", func() []Turn { return r.turnsIn(t, msg.ThreadId) })
	s := openSession(t, r, msg.ThreadId)
	if !first.Limited || !strings.Contains(*s.Note, "paused: usage limit until") || !strings.Contains(*s.Note, "resume_after=") {
		t.Fatalf("limited %v, note %q", first.Limited, *s.Note)
	}
	eventually(t, "the owner was told", func() bool { return len(ownerAsks(t, r)) == 1 })
	ask := waitFirst(t, "ownerAsks", func() []client.Ask { return ownerAsks(t, r) })
	if !strings.Contains(ask.Question, "paused until") || !slicesEqual(ask.Options, "wait", "stop") || ask.ExpiresAt == nil {
		t.Fatalf("the notice: %+v", ask)
	}

	time.Sleep(400 * time.Millisecond)
	if n := len(r.turnsIn(t, msg.ThreadId)); n != 1 {
		t.Fatalf("a turn ran before the limit reset: %d", n)
	}
	if st := itemState(t, r.agent, msg.Id); st == client.InboxItemStateDone || st == client.InboxItemStateDismissed {
		t.Fatalf("the limited item is %s: a limit isn't an outcome", st)
	}

	clk.advance(3 * time.Hour)
	eventually(t, "the session was resumed and answered", func() bool { return len(agentReplies(t, r.anna, msg.ThreadId)) == 1 })
	// The fake harness records a turn when its process ends, after the reply it posted: wait for the record too.
	eventually(t, "the resumed turn was recorded", func() bool { return len(r.turnsIn(t, msg.ThreadId)) == 2 })
	turns := r.turnsIn(t, msg.ThreadId)
	if len(turns) != 2 || !turns[1].Resumed || turns[1].Session != first.Session || !strings.Contains(turns[1].Prompt, "cut off by a usage limit") {
		t.Fatalf("turns: %+v", turns)
	}
	if !strings.Contains(turns[1].Prompt, "git status") || !strings.Contains(turns[1].Prompt, msg.ThreadId) {
		t.Fatalf("the continue prompt: %q", turns[1].Prompt)
	}
	eventually(t, "the item is done and the session idle again", func() bool {
		return itemState(t, r.agent, msg.Id) == client.InboxItemStateDone && len(sessions(t, r.anna, msg.ThreadId, client.ThreadSessionStateIdle)) == 1
	})
}

// A sub-agent stopped by a limit pauses: it doesn't end, its lead isn't woken, and it carries on in its own session after
// the reset (#340). A turn on another model isn't held by it.
func TestALimitedSubAgentPausesAndTheLeadIsNotWoken(t *testing.T) {
	t.Parallel()
	r, cfg, clk := limitRig(t, 1, "sub-agent", "FAKE_HARNESS_SWARM=start")
	cfg.Model, cfg.SubAgentModel = "opus-lead", "haiku-sub"
	swarm, lead := leadASwarm(t, r, cfg)
	sub := swarm.SubAgents[0]

	eventually(t, "the sub-agent hit the limit and its session waits", func() bool {
		return len(r.turnsIn(t, sub.ThreadId)) == 1 && len(sessions(t, r.anna, sub.ThreadId, client.ThreadSessionStateWaiting)) == 1
	})
	// Another model isn't held by the limit: Anna's next message gets its turn now.
	other := dm(t, r.anna, "anna/agent", "And another thing")
	eventually(t, "a turn on the lead's model ran", func() bool { return len(r.turnsIn(t, other.ThreadId)) == 1 })

	time.Sleep(400 * time.Millisecond)
	if st := swarmOf(t, r.anna, swarm.Id).SubAgents[0].State; st != client.SubAgentStateRunning {
		t.Fatalf("the paused sub-agent is %s, want running", st)
	}
	if n := len(r.turnsIn(t, lead.Thread)); n != 1 {
		t.Fatalf("the lead was woken by a limit: %d turns", n)
	}

	clk.advance(3 * time.Hour)
	eventually(t, "the sub-agent carried on and ended", func() bool { return swarmOf(t, r.anna, swarm.Id).SubAgents[0].State == client.SubAgentStateDone })
	turns := r.turnsIn(t, sub.ThreadId)
	if len(turns) != 2 || !turns[1].Resumed || turns[1].Session != turns[0].Session || !strings.Contains(turns[1].Prompt, "cut off by a usage limit") {
		t.Fatalf("the sub-agent's turns: %+v", turns)
	}
	eventually(t, "the lead was woken once the sub-agent ended", func() bool { return len(r.turnsIn(t, lead.Thread)) >= 2 })
}

// A restarted daemon keeps waiting: the pause is on the session's note, and it reads it back instead of trying at once.
func TestARestartedDaemonKeepsWaitingForTheLimit(t *testing.T) {
	t.Parallel()
	r, cfg, clk := limitRig(t, 1, "")
	stop := run(t, cfg)
	first := dm(t, r.anna, "anna/agent", "Port the billing tests")
	eventually(t, "the session waits", func() bool { return len(sessions(t, r.anna, first.ThreadId, client.ThreadSessionStateWaiting)) == 1 })
	stop()
	if open := sessions(t, r.anna, first.ThreadId, client.ThreadSessionStateWaiting); len(open) != 1 || open[0].Note == nil {
		t.Fatalf("the stopped daemon didn't leave the session waiting with its note: %+v", open)
	}

	second := dm(t, r.anna, "anna/agent", "Something else")
	run(t, cfg)
	time.Sleep(600 * time.Millisecond)
	if n := len(r.turnsIn(t, second.ThreadId)); n != 0 {
		t.Fatalf("the restarted daemon ran a turn before the limit reset: %d", n)
	}
	clk.advance(3 * time.Hour)
	eventually(t, "the waiting message got its turn after the reset", func() bool { return len(r.turnsIn(t, second.ThreadId)) == 1 })
}

// pi's `--mode json` exits 0 when a 429 cut the turn off: the limit is read from the events, not the exit code.
func TestAPiTurnThatHitTheLimitAndExitedZeroWaits(t *testing.T) {
	t.Parallel()
	r, cfg, clk := limitRig(t, 1, "", "FAKE_HARNESS_LIMIT_STYLE=pi")
	run(t, cfg)
	msg := dm(t, r.anna, "anna/agent", "Port the billing tests")

	eventually(t, "the session waits for the limit", func() bool {
		open := sessions(t, r.anna, msg.ThreadId, client.ThreadSessionStateWaiting)
		return len(open) == 1 && open[0].Note != nil && strings.Contains(*open[0].Note, "paused: usage limit until")
	})
	clk.advance(3 * time.Hour)
	eventually(t, "the same session was resumed", func() bool {
		turns := r.turnsIn(t, msg.ThreadId)
		return len(turns) == 2 && turns[1].Session == turns[0].Session && strings.Contains(turns[1].Prompt, "cut off by a usage limit")
	})
}

// A turn that failed for another reason, after tool output that mentions a limit, is an ordinary failure: no pause,
// no owner ask, no retry loop outside MaxAttempts.
func TestAFailedTurnWhoseToolOutputMentionsALimitIsNoLimit(t *testing.T) {
	t.Parallel()
	r, cfg, _ := limitRig(t, 0, "", "FAKE_HARNESS_LIMIT_STYLE=pi", "FAKE_HARNESS_NOISY_FAILURE=1")
	run(t, cfg)
	msg := dm(t, r.anna, "anna/agent", "Port the billing tests")

	eventually(t, "the turn ran", func() bool { return len(r.turnsIn(t, msg.ThreadId)) >= 1 })
	time.Sleep(600 * time.Millisecond)
	if n := len(r.turnsIn(t, msg.ThreadId)); n != 1 {
		t.Fatalf("turns: %d, an ordinary failure with MaxAttempts 1 runs once", n)
	}
	for _, s := range sessions(t, r.anna, msg.ThreadId, client.ThreadSessionStateWaiting) {
		if s.Note != nil && strings.Contains(*s.Note, "paused") {
			t.Fatalf("the failed turn paused the session: %q", *s.Note)
		}
	}
	if asks := ownerAsks(t, r); len(asks) != 0 {
		t.Fatalf("the owner was told about a limit: %+v", asks)
	}
}

func slicesEqual(got []string, want ...string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

// A reset further away than the window (a weekly cap) isn't waited out silently: the notice is a question, and answering
// stop stops the swarm at work (#340).
func TestAResetBeyondTheWindowAsksWaitOrStop(t *testing.T) {
	t.Parallel()
	far := strconv.FormatInt(time.Now().Add(72*time.Hour).Unix(), 10)
	r, cfg, _ := limitRig(t, 1, "sub-agent", "FAKE_HARNESS_SWARM=start", "FAKE_HARNESS_LIMIT_RESET="+far)
	swarm, _ := leadASwarm(t, r, cfg)
	eventually(t, "the owner was asked", func() bool { return len(ownerAsks(t, r)) == 1 })
	ask := waitFirst(t, "ownerAsks", func() []client.Ask { return ownerAsks(t, r) })
	if !strings.Contains(ask.Question, "further away") || !slicesEqual(ask.Options, "wait", "stop") {
		t.Fatalf("the question: %+v", ask)
	}
	time.Sleep(300 * time.Millisecond)
	if st := swarmOf(t, r.anna, swarm.Id).State; st != client.SwarmStateWorking {
		t.Fatalf("the swarm is %s before anyone answered: it waits by default", st)
	}
	resp, err := r.anna.AnswerAskWithResponse(context.Background(), ask.Id, &client.AnswerAskParams{IdempotencyKey: "stop-" + ask.Id}, client.AnswerAskRequest{Answer: "stop"})
	if err != nil || resp.JSON200 == nil {
		t.Fatalf("answer_ask: %v %s", err, resp.Body)
	}
	eventually(t, "the swarm stopped and its sub-agent with it", func() bool {
		sw := swarmOf(t, r.anna, swarm.Id)
		return sw.State == client.SwarmStateStopped && sw.SubAgents[0].State == client.SubAgentStateStopped
	})
}
