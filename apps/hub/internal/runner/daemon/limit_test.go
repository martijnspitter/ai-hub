package daemon_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
)

// Failed turns' last output is classified per harness, with the recipe's patterns (#340): a usage or rate limit, and
// when it says the limit resets; anything else is an ordinary failure.
func TestClassifyingAFailedTurnsOutput(t *testing.T) {
	now := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	at := func(h, m int) time.Time { return time.Date(2026, 12, 5, h, m, 0, 0, time.UTC) }
	for _, tc := range []struct {
		file    string
		recipe  daemon.Recipe
		limit   bool
		resetAt time.Time // zero: none given
	}{
		{"claude-code-epoch.json", daemon.ClaudeCode, true, at(12, 0)},
		{"claude-code-clock.json", daemon.ClaudeCode, true, at(14, 0)}, // 3pm in Amsterdam
		{"claude-code-no-reset.json", daemon.ClaudeCode, true, time.Time{}},
		{"claude-code-ordinary-failure.json", daemon.ClaudeCode, false, time.Time{}},
		{"pi-429.jsonl", daemon.Pi, true, at(11, 30)}, // retry-after: 5400 seconds
		{"pi-regain-access.jsonl", daemon.Pi, true, at(13, 0)},
		{"pi-overloaded.jsonl", daemon.Pi, true, time.Time{}},
		{"pi-ordinary-failure.jsonl", daemon.Pi, false, time.Time{}},
	} {
		t.Run(tc.file, func(t *testing.T) {
			out, err := os.ReadFile(filepath.Join("testdata", "limit", tc.file))
			if err != nil {
				t.Fatal(err)
			}
			got, ok := tc.recipe.Limit.Classify(string(out), now)
			if ok != tc.limit || !got.Reset.Equal(tc.resetAt) {
				t.Fatalf("Classify = (reset %v, limit %v), want (reset %v, limit %v)", got.Reset, ok, tc.resetAt, tc.limit)
			}
		})
	}
}

// A reset that has already passed (a clock that disagrees, a stale message) counts as none: the daemon backs off.
func TestAResetInThePastIsNotGiven(t *testing.T) {
	now := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	got, ok := daemon.ClaudeCode.Limit.Classify("Claude AI usage limit reached|1796457600", now) // 08:00Z
	if !ok || !got.Reset.IsZero() {
		t.Fatalf("Classify = %v %v", got, ok)
	}
}

// Both recipes carry their patterns as data (ADR-0029): a harness without any never classifies a limit.
func TestARecipeWithoutLimitPatternsNeverLimits(t *testing.T) {
	if _, ok := (daemon.LimitRecipe{}).Classify("usage limit reached", time.Now()); ok {
		t.Fatal("an empty LimitRecipe classified a limit")
	}
	if len(daemon.Pi.Limit.Patterns) == 0 || len(daemon.ClaudeCode.Limit.Patterns) == 0 {
		t.Fatal("a built-in recipe has no limit patterns")
	}
}
