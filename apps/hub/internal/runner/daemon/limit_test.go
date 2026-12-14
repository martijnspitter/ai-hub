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
	t.Parallel()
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
			text := tc.recipe.Limit.ErrorText(out, nil, true) // the harness's own error text, whatever the exit code
			if text == "" {
				t.Fatal("no error text in the golden")
			}
			got, ok := tc.recipe.Limit.Classify(text, now)
			if ok != tc.limit || !got.Reset.Equal(tc.resetAt) {
				t.Fatalf("Classify = (reset %v, limit %v), want (reset %v, limit %v)", got.Reset, ok, tc.resetAt, tc.limit)
			}
		})
	}
}

// A reset that has already passed (a clock that disagrees, a stale message) counts as none: the daemon backs off.
func TestAResetInThePastIsNotGiven(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	got, ok := daemon.ClaudeCode.Limit.Classify("Claude AI usage limit reached|1796457600", now) // 08:00Z
	if !ok || !got.Reset.IsZero() {
		t.Fatalf("Classify = %v %v", got, ok)
	}
}

// Both recipes carry their patterns as data (ADR-0029): a harness without any never classifies a limit.
func TestARecipeWithoutLimitPatternsNeverLimits(t *testing.T) {
	t.Parallel()
	if _, ok := (daemon.LimitRecipe{}).Classify("usage limit reached", time.Now()); ok {
		t.Fatal("an empty LimitRecipe classified a limit")
	}
	if len(daemon.Pi.Limit.Patterns) == 0 || len(daemon.ClaudeCode.Limit.Patterns) == 0 {
		t.Fatal("a built-in recipe has no limit patterns")
	}
}

// Only what the harness says went wrong is classified: tool outputs around it (this daemon's code, logs) may mention
// "429" or "rate limit" and a turn that failed for another reason is an ordinary failure, not a limit to wait out.
func TestToolOutputThatMentionsALimitIsNotALimit(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	noise := "grep: if status == 429 { rate limit exceeded; overloaded, usage limit reached|1796472000 }"
	piStdout := `{"type":"agent_start"}
{"type":"message_end","message":{"role":"toolResult","content":[{"type":"text","text":"` + noise + `"}]}}
{"type":"message_end","message":{"role":"assistant","content":[],"stopReason":"error","errorMessage":"Error: Cannot find module './extension.js'"}}
`
	claudeStdout := `{"type":"user","message":{"content":[{"type":"tool_result","content":"` + noise + `"}]}}
{"type":"result","is_error":true,"result":"Error: session not found"}
`
	for name, tc := range map[string]struct {
		recipe         daemon.Recipe
		stdout, stderr string
	}{
		"pi":                    {daemon.Pi, piStdout, ""},
		"claude code":           {daemon.ClaudeCode, claudeStdout, ""},
		"claude code, json":     {daemon.ClaudeCode, `{"type":"result","is_error":true,"result":"Error: boom"}`, noise},
		"pi, stderr is no tool": {daemon.Pi, piStdout, noise},
	} {
		t.Run(name, func(t *testing.T) {
			text := tc.recipe.Limit.ErrorText([]byte(tc.stdout), []byte(tc.stderr), true)
			if _, ok := tc.recipe.Limit.Classify(text, now); ok {
				t.Fatalf("classified a limit from %q", text)
			}
		})
	}
}

// pi's last assistant message decides: an error that a later successful message follows (a retry that worked) is none,
// and agent_end's messages count when no message_end came before.
func TestPiErrorTextIsTheLastAssistantMessagesError(t *testing.T) {
	t.Parallel()
	errMsg := `{"type":"message_end","message":{"role":"assistant","stopReason":"error","errorMessage":"429 rate limit"}}` + "\n"
	ok := `{"type":"message_end","message":{"role":"assistant","stopReason":"stop","content":[]}}` + "\n"
	for name, tc := range map[string]struct{ out, want string }{
		"error":              {errMsg, "429 rate limit"},
		"error then ok":      {errMsg + ok, ""},
		"ok":                 {ok, ""},
		"cut-off first line": {`ning":"x"}}` + "\n" + errMsg, "429 rate limit"},
		"agent_end":          {`{"type":"agent_end","messages":[{"role":"user"},{"role":"assistant","stopReason":"error","errorMessage":"overloaded"}]}` + "\n", "overloaded"},
	} {
		if got := daemon.Pi.Limit.ErrorText([]byte(tc.out), nil, false); got != tc.want {
			t.Errorf("%s: %q, want %q", name, got, tc.want)
		}
	}
}

// Claude Code: a result that isn't an error is no error text, even when stderr says something.
func TestClaudeCodeErrorTextNeedsAnErrorResult(t *testing.T) {
	t.Parallel()
	if got := daemon.ClaudeCode.Limit.ErrorText([]byte(`{"type":"result","is_error":false,"result":"429"}`), []byte("429"), true); got != "" {
		t.Fatalf("%q", got)
	}
	if got := daemon.ClaudeCode.Limit.ErrorText([]byte(`{"type":"assistant"}`), []byte("429 too many requests"), true); got != "429 too many requests" {
		t.Fatalf("no result event: stderr is the text, got %q", got)
	}
}

// Claude Code's plain-text talk mode: stdout is the final answer. An answer that succeeded and mentions a limit is no
// limit; the same text from a failed turn is.
func TestClaudeCodePlainTextCountsOnlyWhenTheTurnFailed(t *testing.T) {
	t.Parallel()
	answer := []byte("The usage limit feature pauses on a 429 and a limit reached message.")
	if got := daemon.ClaudeCode.Limit.ErrorText(answer, []byte("limit reached"), false); got != "" {
		t.Fatalf("a succeeded turn's plain answer is no error text, got %q", got)
	}
	got := daemon.ClaudeCode.Limit.ErrorText(answer, nil, true)
	if _, ok := daemon.ClaudeCode.Limit.Classify(got, time.Now()); !ok {
		t.Fatalf("a failed turn's plain text should classify, got %q", got)
	}
	if got := daemon.ClaudeCode.Limit.ErrorText([]byte(`{"type":"result","is_error":true,"result":"429 rate limit"}`), nil, false); got == "" {
		t.Fatal("a structured error counts whatever the exit code")
	}
}
