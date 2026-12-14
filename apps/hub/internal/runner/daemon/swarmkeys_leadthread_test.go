package daemon

import (
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func leadThreadDaemon(t *testing.T, keys map[string]swarmKeyEntry) *Daemon {
	t.Helper()
	d := New(Config{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	d.keys.entries = keys
	return d
}

func leadEntry(raw, thread string, end time.Time) swarmKeyEntry {
	e := oneWindow(end.Add(-time.Minute), end)
	e.Key, e.LeadThread, e.LeadSpace = raw, thread, "spc_1"
	return e
}

// The owner's own work turn in the lead thread of a swarm at work gets that swarm's key, in a new window (#264).
func TestAnOwnerWorkTurnInALeadThreadGetsItsSwarmsKey(t *testing.T) {
	t.Parallel()
	now := time.Now()
	d := leadThreadDaemon(t, map[string]swarmKeyEntry{hashSwarmKey("raw-a"): leadEntry("raw-a", "thr_a", now.Add(-time.Hour))})
	got := d.swarmKeyFor(client.WakeModeWork, false, "thr_a", "spc_1")
	if got != "raw-a" {
		t.Fatalf("the key: %q, want the swarm's own", got)
	}
	if e := d.keys.entries[hashSwarmKey("raw-a")]; len(e.Windows) != 2 || !e.openWindow() {
		t.Fatalf("windows: %+v, want a new open one", e.Windows)
	}
	if len(d.keys.entries) != 1 {
		t.Fatalf("a second key was issued: %d entries", len(d.keys.entries))
	}
}

// Refusals (ADR-0029): talk mode and work for others never get a key, also not in a lead thread.
func TestNoKeyForTalkOrHandoffWorkInALeadThread(t *testing.T) {
	t.Parallel()
	d := leadThreadDaemon(t, map[string]swarmKeyEntry{hashSwarmKey("raw-a"): leadEntry("raw-a", "thr_a", time.Now().Add(-time.Hour))})
	if k := d.swarmKeyFor(client.WakeModeTalk, false, "thr_a", "spc_1"); k != "" {
		t.Fatalf("a talk turn got a key: %q", k)
	}
	if k := d.swarmKeyFor(client.WakeModeWork, true, "thr_a", "spc_1"); k != "" {
		t.Fatalf("handoff work got a key: %q", k)
	}
	if e := d.keys.entries[hashSwarmKey("raw-a")]; len(e.Windows) != 1 {
		t.Fatalf("a refused turn opened a window: %+v", e.Windows)
	}
}

// Another thread's turn never gets the swarm's key; it gets a fresh one (its own swarm, if it starts one).
func TestAnotherThreadDoesNotGetTheLeadThreadsKey(t *testing.T) {
	t.Parallel()
	d := leadThreadDaemon(t, map[string]swarmKeyEntry{hashSwarmKey("raw-a"): leadEntry("raw-a", "thr_a", time.Now().Add(-time.Hour))})
	k := d.swarmKeyFor(client.WakeModeWork, false, "thr_other", "spc_1")
	if k == "" || k == "raw-a" {
		t.Fatalf("the key: %q", k)
	}
}

// A swarm whose raw key is gone (stopped), or whose lead is running a turn, doesn't hand it out: the turn gets a fresh key.
func TestAStoppedOrRunningLeadThreadGivesNoOldKey(t *testing.T) {
	t.Parallel()
	now := time.Now()
	stopped := leadEntry("", "thr_a", now.Add(-time.Hour))
	running := oneWindow(now.Add(-time.Minute), time.Time{})
	running.Key, running.LeadThread = "raw-b", "thr_b"
	d := leadThreadDaemon(t, map[string]swarmKeyEntry{"stopped": stopped, hashSwarmKey("raw-b"): running})
	if k := d.swarmKeyFor(client.WakeModeWork, false, "thr_a", "spc_1"); k == "" {
		t.Fatal("no fresh key")
	}
	if k := d.swarmKeyFor(client.WakeModeWork, false, "thr_b", "spc_1"); k == "raw-b" || k == "" {
		t.Fatalf("the running lead's key: %q", k)
	}
	if len(d.keys.entries[hashSwarmKey("raw-b")].Windows) != 1 {
		t.Fatal("a window was opened beside a running turn")
	}
}

// Several swarms in one lead thread: the one whose lead's turn ended last, always the same.
func TestSeveralSwarmsInOneLeadThreadPickTheLatest(t *testing.T) {
	t.Parallel()
	now := time.Now()
	for i := 0; i < 20; i++ {
		d := leadThreadDaemon(t, map[string]swarmKeyEntry{
			hashSwarmKey("raw-old"):  leadEntry("raw-old", "thr_a", now.Add(-2*time.Hour)),
			hashSwarmKey("raw-new"):  leadEntry("raw-new", "thr_a", now.Add(-time.Hour)),
			hashSwarmKey("raw-new2"): leadEntry("raw-new2", "thr_a", now.Add(-3*time.Hour)),
		})
		if k := d.swarmKeyFor(client.WakeModeWork, false, "thr_a", "spc_1"); k != "raw-new" {
			t.Fatalf("the key: %q", k)
		}
	}
	// A tie is decided by the smaller hash.
	a, b := hashSwarmKey("raw-x"), hashSwarmKey("raw-y")
	want := "raw-x"
	if b < a {
		want = "raw-y"
	}
	d := leadThreadDaemon(t, map[string]swarmKeyEntry{a: leadEntry("raw-x", "thr_a", now), b: leadEntry("raw-y", "thr_a", now)})
	if k := d.swarmKeyFor(client.WakeModeWork, false, "thr_a", "spc_1"); k != want {
		t.Fatalf("tie: %q, want %q", k, want)
	}
}
