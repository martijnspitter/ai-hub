package daemon

import (
	"context"
	"sync"
	"testing"
	"time"
)

// A gate on a movable clock, no hub: the rules of when turns may start after a usage limit (#340).
type gateRig struct {
	d   *Daemon
	mu  sync.Mutex
	now time.Time
}

func newGateRig(t *testing.T) *gateRig {
	t.Helper()
	r := &gateRig{now: time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)}
	r.d = New(Config{Recipe: Pi, Now: func() time.Time { r.mu.Lock(); defer r.mu.Unlock(); return r.now }, LimitPoll: 5 * time.Millisecond})
	return r
}

func (r *gateRig) advance(by time.Duration) {
	r.mu.Lock()
	r.now = r.now.Add(by)
	r.mu.Unlock()
	r.d.kick()
}

func (r *gateRig) until(key string) time.Time {
	r.d.limits.mu.Lock()
	defer r.d.limits.mu.Unlock()
	if g := r.d.limits.gates[key]; g != nil {
		return g.until
	}
	return time.Time{}
}

func (r *gateRig) limit(key string, probe bool, reset time.Time) {
	r.d.gateDone(key, "m", probe, gateLimited, Limit{Reset: reset})
}

// Without a reset time the wait is 15 minutes, 30, an hour, 2: capped at the end of the window of the first limited turn.
func TestWithoutAResetTheBackoffGrowsAndIsCappedAtTheWindow(t *testing.T) {
	t.Parallel()
	r := newGateRig(t)
	start := r.now
	var waits []time.Duration
	for range 6 {
		r.limit("pi/m", false, time.Time{})
		waits = append(waits, r.until("pi/m").Sub(r.now))
		r.now = r.until("pi/m") // it waited, and the probe hit the limit again
	}
	want := []time.Duration{15 * time.Minute, 30 * time.Minute, time.Hour, 2 * time.Hour}
	for i, w := range want {
		if waits[i] != w {
			t.Fatalf("wait %d = %v, want %v (all: %v)", i, waits[i], w, waits)
		}
	}
	// 15m+30m+1h+2h = 3h45m in; the next 4h wait is cut at 5h from the first limited turn.
	if end := start.Add(DefaultLimitWindow); waits[4] != end.Sub(start.Add(15*time.Minute+30*time.Minute+time.Hour+2*time.Hour)) {
		t.Fatalf("wait 5 = %v, want the rest of the window", waits[4])
	}
	// Past the end of the window the quota is back: a limit after it starts a window anew.
	if waits[5] != 15*time.Minute {
		t.Fatalf("wait 6 = %v, want a new window's first backoff", waits[5])
	}
}

// A reset the harness reports is when to try again, even far beyond the window.
func TestAReportedResetIsWhenToTryAgain(t *testing.T) {
	t.Parallel()
	r := newGateRig(t)
	reset := r.now.Add(3 * 24 * time.Hour)
	r.limit("pi/m", false, reset)
	if got := r.until("pi/m"); !got.Equal(reset) {
		t.Fatalf("until = %v, want %v", got, reset)
	}
}

// One limited turn pauses new turns on the same harness and model, not on another model.
func TestTheGateIsPerModel(t *testing.T) {
	t.Parallel()
	r := newGateRig(t)
	r.limit("pi/m", false, r.now.Add(time.Hour))
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, err := r.d.gateWait(ctx, "pi/m", classOther, nil); err == nil {
		t.Fatal("a turn on the limited model started")
	}
	if probe, err := r.d.gateWait(context.Background(), "pi/other", classOther, nil); err != nil || probe {
		t.Fatalf("a turn on another model: probe %v, err %v", probe, err)
	}
}

// When the gate opens one turn goes first (a lead's if one waits); the rest wait for it. If it gets through, they
// follow, leads then sub-agents then other wakes; if it hits the limit again, back to waiting.
func TestTheGateReopensWithOneProbeLeadsFirst(t *testing.T) {
	t.Parallel()
	r := newGateRig(t)
	r.limit("pi/m", false, r.now.Add(time.Hour))
	var mu sync.Mutex
	var order []string
	probes := map[string]bool{}
	var wg sync.WaitGroup
	start := func(name string, class int) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			probe, err := r.d.gateWait(context.Background(), "pi/m", class, nil)
			if err != nil {
				t.Error(err)
				return
			}
			mu.Lock()
			order = append(order, name)
			probes[name] = probe
			mu.Unlock()
		}()
	}
	// The other wake registers first: the lead still goes first.
	start("other", classOther)
	waitFor(t, func() bool { return waiting(r.d, "pi/m", classOther) == 1 })
	start("sub", classSubAgent)
	start("lead", classLead)
	waitFor(t, func() bool { return waiting(r.d, "pi/m", classLead) == 1 && waiting(r.d, "pi/m", classSubAgent) == 1 })

	r.advance(time.Hour + time.Second)
	waitFor(t, func() bool { mu.Lock(); defer mu.Unlock(); return len(order) == 1 })
	time.Sleep(50 * time.Millisecond)
	mu.Lock()
	if len(order) != 1 || order[0] != "lead" || !probes["lead"] {
		t.Fatalf("after the gate opened: %v (probe %v), want only the lead, as the probe", order, probes)
	}
	mu.Unlock()

	// The probe hits the limit again: everyone waits again, nobody has started.
	r.limit("pi/m", true, r.now.Add(time.Hour))
	time.Sleep(50 * time.Millisecond)
	mu.Lock()
	if len(order) != 1 {
		t.Fatalf("a turn started while the gate was closed again: %v", order)
	}
	mu.Unlock()

	// The gate opens again; the next probe (sub-agent) gets through and the others follow in order.
	r.advance(time.Hour + time.Second)
	waitFor(t, func() bool { mu.Lock(); defer mu.Unlock(); return len(order) == 2 })
	r.d.gateDone("pi/m", "m", true, gateOK, Limit{})
	wg.Wait()
	mu.Lock()
	defer mu.Unlock()
	if len(order) != 3 || order[1] != "sub" || order[2] != "other" || !probes["sub"] || probes["other"] {
		t.Fatalf("order %v, probes %v", order, probes)
	}
	r.d.limits.mu.Lock()
	defer r.d.limits.mu.Unlock()
	if len(r.d.limits.gates) != 0 {
		t.Fatalf("the gate stayed after every turn went: %v", r.d.limits.gates)
	}
}

// A probe that runs a while without hitting the limit again has got through (the grace), not only one that ends.
func TestAProbeThatRunsOnWithoutALimitOpensTheGate(t *testing.T) {
	t.Parallel()
	r := newGateRig(t)
	r.limit("pi/m", false, r.now.Add(time.Hour))
	r.advance(time.Hour + time.Second)
	probe, err := r.d.gateWait(context.Background(), "pi/m", classLead, nil)
	if err != nil || !probe {
		t.Fatalf("probe %v err %v", probe, err)
	}
	released := make(chan bool, 1)
	go func() {
		p, _ := r.d.gateWait(context.Background(), "pi/m", classOther, nil)
		released <- p
	}()
	select {
	case <-released:
		t.Fatal("a turn went while the probe was running")
	case <-time.After(50 * time.Millisecond):
	}
	r.d.gateClear("pi/m", true)
	select {
	case p := <-released:
		if p {
			t.Fatal("the follower was a probe too")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the follower never went")
	}
}

// The session's note carries what a restarted daemon reads back.
func TestTheLimitNoteRoundTrips(t *testing.T) {
	t.Parallel()
	r := newGateRig(t)
	until := r.now.Add(90 * time.Minute)
	note := r.d.limitNote("claude-opus", until, false)
	got, model, ok := parseLimitNote(note)
	if !ok || !got.Equal(until) || model != "claude-opus" {
		t.Fatalf("note %q parsed as %v %q %v", note, got, model, ok)
	}
	if _, model, ok := parseLimitNote(r.d.limitNote("", until, false)); !ok || model != "" {
		t.Fatalf("the default model: %q %v", model, ok)
	}
	if _, _, ok := parseLimitNote("Waiting: the harness was denied these commands"); ok {
		t.Fatal("another note parsed as a limit")
	}
}

func waiting(d *Daemon, key string, class int) int {
	d.limits.mu.Lock()
	defer d.limits.mu.Unlock()
	if g := d.limits.gates[key]; g != nil {
		return g.waiting[class]
	}
	return 0
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal("timed out")
		}
		time.Sleep(5 * time.Millisecond)
	}
}
