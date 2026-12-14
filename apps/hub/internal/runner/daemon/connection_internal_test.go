package daemon

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// The connection, no hub and no harness (#572): the rules of who goes first when it is back, and how the probe backs off.

func newConnRig(t *testing.T, probe func(context.Context) error, backoff ...time.Duration) *Daemon {
	t.Helper()
	d := New(Config{Recipe: Pi, ConnProbe: probe, ConnBackoff: backoff})
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(func() { cancel(); d.wg.Wait() })
	d.mu.Lock()
	d.root = ctx
	d.mu.Unlock()
	return d
}

// When the hub answers again, the turns that waited go leads first, then sub-agents, then the rest.
func TestWaitingTurnsGoLeadsFirstWhenTheConnectionIsBack(t *testing.T) {
	t.Parallel()
	var up atomic.Bool
	d := newConnRig(t, func(context.Context) error {
		if up.Load() {
			return nil
		}
		return errors.New("down")
	}, time.Millisecond)
	d.connectionLost("test")

	var order []int // the order connWait released the turns, recorded under the connection's lock (not the order they resume)
	d.conn.released = func(class int) { order = append(order, class) }
	var wg sync.WaitGroup
	waiting := make(chan int, classes)
	for _, class := range []int{classOther, classSubAgent, classLead} { // the worst order: the lead arrives last
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := d.connWait(context.Background(), class, func() { waiting <- class }); err != nil {
				t.Error(err)
				return
			}
		}()
		<-waiting
	}
	time.Sleep(20 * time.Millisecond)
	d.conn.mu.Lock()
	if len(order) != 0 {
		t.Fatalf("turns went while the hub was unreachable: %v", order)
	}
	d.conn.mu.Unlock()

	up.Store(true)
	wg.Wait()
	d.conn.mu.Lock()
	defer d.conn.mu.Unlock()
	if len(order) != 3 || order[0] != classLead || order[1] != classSubAgent || order[2] != classOther {
		t.Fatalf("order %v, want lead, sub-agent, other", order)
	}
}

// The probe waits 5 s, 10 s, 30 s, then a minute, and keeps asking at that pace.
func TestTheProbeBacksOffAndKeepsTheLastPause(t *testing.T) {
	t.Parallel()
	d := New(Config{Recipe: Pi})
	var got []time.Duration
	for i := range 6 {
		got = append(got, d.cfg.ConnBackoff[min(i, len(d.cfg.ConnBackoff)-1)])
	}
	want := []time.Duration{5 * time.Second, 10 * time.Second, 30 * time.Second, time.Minute, time.Minute, time.Minute}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("pause %d = %v, want %v (all: %v)", i, got[i], want[i], got)
		}
	}
}

// A turn waiting for the connection stops waiting when it is cancelled (a stop, or the daemon stopping).
func TestAWaitingTurnStopsWhenItIsCancelled(t *testing.T) {
	t.Parallel()
	d := newConnRig(t, func(context.Context) error { return errors.New("down") }, time.Millisecond)
	d.connectionLost("test")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- d.connWait(ctx, classLead, nil) }()
	time.Sleep(10 * time.Millisecond)
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("connWait after cancel: %v", err)
	}
}

// "terminated" is undici's own error: it counts in the harness's error text, not in a tool's output.
func TestATerminatedInAToolsOutputIsNotANetworkError(t *testing.T) {
	t.Parallel()
	tool := []byte(`{"type":"user","message":{"content":[{"type":"tool_result","content":"process terminated"}]}}` + "\n" +
		`{"type":"result","is_error":false,"result":"done"}` + "\n")
	if text := ClaudeCode.Network.ErrorText(tool, nil, false); ClaudeCode.Network.Matches(text) {
		t.Fatalf("a tool's output counted as a network error: %q", text)
	}
	own := []byte(`{"type":"result","is_error":true,"result":"TypeError: terminated"}` + "\n")
	if text := ClaudeCode.Network.ErrorText(own, nil, true); !ClaudeCode.Network.Matches(text) {
		t.Fatalf("the harness's own terminated wasn't a network error: %q", text)
	}
}
