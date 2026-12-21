package daemon_test

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The harness's own error event is read from each harness's output (#710): the message the owner needs to see.
func TestTheHarnessErrorIsReadFromItsGoldenOutput(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		file   string
		recipe daemon.Recipe
		want   string
	}{
		{"pi-model-refused.jsonl", daemon.Pi, "Claude Code 2.1.160 does not support this model; version 2.1.280 or newer is required."},
		{"claude-code-is-error.json", daemon.ClaudeCode, "Invalid API key · Please run /login"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			out, err := os.ReadFile(filepath.Join("testdata", "error", tc.file))
			if err != nil {
				t.Fatal(err)
			}
			if got := tc.recipe.Limit.ErrorText(out, nil, false); got != tc.want {
				t.Fatalf("ErrorText = %q, want %q", got, tc.want)
			}
		})
	}
}

// A turn the harness ended with an error is a failed turn, however it exited (pi's json mode exits 0): the thread says
// so, with the harness's message, the session is released as failed, the log says it at WARN, and the item isn't done.
func TestAHarnessErrorIsAFailedTurnWithItsMessage(t *testing.T) {
	t.Parallel()
	for _, style := range []string{"pi", "claude"} {
		t.Run(style, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			recipe := daemon.ClaudeCode
			if style == "pi" {
				recipe = daemon.Pi
			}
			cfg := r.config(recipe, "FAKE_HARNESS_ERROR_STYLE="+style, "FAKE_HARNESS_ERROR_TEXT=does not support this model; update it")
			buf := &syncBuf{}
			cfg.Logger = slog.New(slog.NewTextHandler(buf, nil))
			run(t, cfg)
			msg := dm(t, r.anna, "anna/agent", "Hello")
			eventually(t, "the thread says the turn failed and why", func() bool {
				for _, b := range agentReplies(t, r.anna, msg.ThreadId) {
					if strings.Contains(b, "My turn failed: does not support this model; update it") {
						return true
					}
				}
				return false
			})
			eventually(t, "the log says it at WARN", func() bool {
				return strings.Contains(buf.String(), "level=WARN msg=\"turn failed") && strings.Contains(buf.String(), "does not support this model")
			})
			if got := itemState(t, r.agent, msg.Id); got == client.InboxItemStateDone {
				t.Fatalf("the item after a harness error: %s", got)
			}
		})
	}
}

// The hub's secret guard reads what the thread is told (ADR-0012): a message it refuses is replaced by a note.
func TestAHarnessErrorThatLooksLikeASecretIsNotPostedInTheThread(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	token := "ghp_" + strings.Repeat("aB3dE5gH7j", 3) + "aB3dE5"
	run(t, r.config(daemon.Pi, "FAKE_HARNESS_ERROR_STYLE=pi", "FAKE_HARNESS_ERROR_TEXT=bad credentials "+token))
	msg := dm(t, r.anna, "anna/agent", "Hello")
	eventually(t, "the thread says the turn failed", func() bool {
		for _, b := range agentReplies(t, r.anna, msg.ThreadId) {
			if strings.Contains(b, "My turn failed") {
				return true
			}
		}
		return false
	})
	for _, b := range agentReplies(t, r.anna, msg.ThreadId) {
		if strings.Contains(b, token) {
			t.Fatalf("the thread carries the secret: %q", b)
		}
	}
}

// A sign-in failure says what to do about it (#847); any other error text says nothing of the kind.
func TestOnlyASignInFailureGetsAHint(t *testing.T) {
	t.Parallel()
	if got := daemon.ClaudeCode.SignIn.Hint("OAuth token has expired. Please obtain a new token or refresh your existing token."); !strings.Contains(got, "/login") {
		t.Fatalf("an expired token: %q", got)
	}
	if got := daemon.Pi.SignIn.Hint("No API key found for openai-codex."); got != "pi's sign-in to openai-codex failed; run `/login openai-codex` in pi" {
		t.Fatalf("no key: %q", got)
	}
	if got := daemon.Pi.SignIn.Hint("The sign-in feature needs a Cannot find module './extension.js'"); got != "" {
		t.Fatalf("an ordinary error: %q", got)
	}
	if got := (daemon.SignInRecipe{}).Hint("Please run /login"); got != "" {
		t.Fatalf("a recipe without one: %q", got)
	}
}
