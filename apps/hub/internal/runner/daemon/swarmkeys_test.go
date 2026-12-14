package daemon

import (
	"testing"
	"time"
)

func TestSwarmKeysAreGoodOnlyWhileTheirTurnRuns(t *testing.T) {
	t.Parallel()
	t0 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	skew := 5 * time.Second
	ended := swarmKeyEntry{Windows: []keyWindow{{IssuedAt: t0, EndedAt: t0.Add(time.Minute)}}}
	running := swarmKeyEntry{Windows: []keyWindow{{IssuedAt: t0}}}
	for name, tc := range map[string]struct {
		w    swarmKeyEntry
		at   time.Time
		want bool
	}{
		"requested during the turn":           {ended, t0.Add(30 * time.Second), true},
		"requested just after it, in skew":    {ended, t0.Add(time.Minute + 3*time.Second), true},
		"requested after the turn ended":      {ended, t0.Add(time.Minute + time.Hour), false},
		"requested before the turn began":     {ended, t0.Add(-time.Minute), false},
		"requested while the turn still runs": {running, t0.Add(time.Hour), true},
	} {
		if got := tc.w.covers(tc.at, skew); got != tc.want {
			t.Errorf("%s: %v, want %v", name, got, tc.want)
		}
	}
}

func TestAKeyHasOneWindowPerLeadTurn(t *testing.T) {
	t.Parallel()
	t0 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	e := swarmKeyEntry{Windows: []keyWindow{
		{IssuedAt: t0, EndedAt: t0.Add(time.Minute)},
		{IssuedAt: t0.Add(time.Hour), EndedAt: t0.Add(time.Hour + time.Minute)},
	}}
	if !e.covers(t0.Add(time.Hour+30*time.Second), time.Second) || !e.covers(t0.Add(30*time.Second), time.Second) {
		t.Fatal("a request inside one of the windows was refused")
	}
	if e.covers(t0.Add(30*time.Minute), time.Second) {
		t.Fatal("a request between the windows was accepted")
	}
}

func oneWindow(issued time.Time, ended time.Time) swarmKeyEntry {
	return swarmKeyEntry{Windows: []keyWindow{{IssuedAt: issued, EndedAt: ended}}}
}

func TestPruningKeepsTheNewestAndWhatARunningSwarmUses(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	keys := map[string]swarmKeyEntry{
		"aaa-old":     oneWindow(now.Add(-9*24*time.Hour), now.Add(-8*24*time.Hour)),
		"zzz-old":     oneWindow(now.Add(-9*24*time.Hour), now.Add(-8*24*time.Hour)),
		"old-in-use":  oneWindow(now.Add(-9*24*time.Hour), now.Add(-8*24*time.Hour)),
		"recent":      oneWindow(now.Add(-2*24*time.Hour), now.Add(-2*24*time.Hour)),
		"still-going": oneWindow(now.Add(-30*24*time.Hour), time.Time{}),
	}
	kept := pruneSwarmKeys(keys, map[string]bool{"old-in-use": true}, now)
	if len(kept) != 3 || len(kept["recent"].Windows) == 0 || len(kept["still-going"].Windows) == 0 || len(kept["old-in-use"].Windows) == 0 {
		t.Fatalf("kept: %+v", kept)
	}
	if _, ok := kept["aaa-old"]; ok {
		t.Fatal("an old key was kept")
	}
}

// The raw key is kept only while its swarm works: once no swarm at work uses it and no turn of its lead runs, it goes.
func TestTheRawKeyIsForgottenOnceItsSwarmIsNotAtWork(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	ended := oneWindow(now.Add(-time.Hour), now.Add(-time.Minute))
	ended.Key = "raw-ended"
	working := ended
	working.Key = "raw-working"
	running := oneWindow(now.Add(-time.Hour), time.Time{})
	running.Key = "raw-running"
	endedAfterList := oneWindow(now.Add(-time.Hour), now.Add(time.Minute))
	endedAfterList.Key = "raw-just-ended"
	keys := map[string]swarmKeyEntry{"stopped": ended, "working": working, "running": running, "just-ended": endedAfterList}
	got := forgetRawKeys(keys, map[string]bool{"working": true}, now)
	if got["stopped"].Key != "" || got["working"].Key == "" || got["running"].Key == "" || got["just-ended"].Key == "" {
		t.Fatalf("raw keys kept: stopped %q working %q running %q just-ended %q", got["stopped"].Key, got["working"].Key, got["running"].Key, got["just-ended"].Key)
	}
	if len(got["stopped"].Windows) != 1 {
		t.Fatal("the windows must stay: sub-agents requested earlier still run")
	}
}
