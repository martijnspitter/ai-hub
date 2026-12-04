package daemon

import (
	"testing"
	"time"
)

func TestSwarmKeysAreGoodOnlyWhileTheirTurnRuns(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	skew := 5 * time.Second
	ended := keyWindow{IssuedAt: t0, EndedAt: t0.Add(time.Minute)}
	running := keyWindow{IssuedAt: t0}
	for name, tc := range map[string]struct {
		w    keyWindow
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

func TestPruningKeepsTheNewestAndWhatARunningSwarmUses(t *testing.T) {
	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	keys := map[string]keyWindow{
		"aaa-old":     {IssuedAt: now.Add(-9 * 24 * time.Hour), EndedAt: now.Add(-8 * 24 * time.Hour)},
		"zzz-old":     {IssuedAt: now.Add(-9 * 24 * time.Hour), EndedAt: now.Add(-8 * 24 * time.Hour)},
		"old-in-use":  {IssuedAt: now.Add(-9 * 24 * time.Hour), EndedAt: now.Add(-8 * 24 * time.Hour)},
		"recent":      {IssuedAt: now.Add(-2 * 24 * time.Hour), EndedAt: now.Add(-2 * 24 * time.Hour)},
		"still-going": {IssuedAt: now.Add(-30 * 24 * time.Hour)},
	}
	kept := pruneSwarmKeys(keys, map[string]bool{"old-in-use": true}, now)
	if len(kept) != 3 || kept["recent"].IssuedAt.IsZero() || kept["still-going"].IssuedAt.IsZero() || kept["old-in-use"].IssuedAt.IsZero() {
		t.Fatalf("kept: %+v", kept)
	}
	if _, ok := kept["aaa-old"]; ok {
		t.Fatal("an old key was kept")
	}
}
