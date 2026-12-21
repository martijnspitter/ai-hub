package daemon_test

import (
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// A command whose turn failed says what the harness reported, as a talk turn does (#847, #710): one sentence, the same on the
// invocation and in the thread, with what to do when the harness isn't signed in.

// failingCommand runs the gate command on a daemon whose fake harness fails as env says, and returns the failed invocation and
// what the agent said in the thread.
func failingCommand(t *testing.T, recipe daemon.Recipe, env ...string) (client.CommandInvocation, []string) {
	t.Helper()
	r := newRig(t)
	createDev(t, r.anna)
	thread := channelThread(t, r.anna, "dev", "Is this needed?")
	linkGate(t, r.anna)
	cfg := r.config(recipe, env...)
	cfg.CommandPoll = commandConfig(r, "").CommandPoll
	dir := extensionFolder(t)
	cfg.ExtensionDir = func(id string) (string, bool) { return dir, id == "acme-gate" }
	run(t, cfg)
	inv := runCommandIn(t, r.anna, "gate", thread.ThreadId, map[string]string{"issue": "1"})
	failed := waitInvocation(t, r.agent, inv.Id, client.CommandInvocationStateFailed)
	var said []string
	eventually(t, "the thread says why", func() bool { said = agentReplies(t, r.anna, thread.ThreadId); return len(said) > 0 })
	return failed, said
}

func TestAFailedCommandSaysWhatTheHarnessReported(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		recipe daemon.Recipe
		env    []string
		want   string
	}{
		{
			"pi sign-in", daemon.Pi,
			[]string{"FAKE_HARNESS_ERROR_STYLE=pi", `FAKE_HARNESS_ERROR_TEXT=Authentication failed for "anthropic". Credentials may have expired or network is unavailable. Run '/login anthropic' to re-authenticate.`},
			"pi's sign-in to anthropic failed; run `/login anthropic` in pi",
		},
		{
			"pi token refresh", daemon.Pi,
			[]string{"FAKE_HARNESS_ERROR_STYLE=pi", "FAKE_HARNESS_ERROR_TEXT=Anthropic token refresh failed: invalid_grant"},
			"pi's sign-in to anthropic failed; run `/login anthropic` in pi",
		},
		{
			"claude code sign-in", daemon.ClaudeCode,
			[]string{"FAKE_HARNESS_ERROR_STYLE=claude", "FAKE_HARNESS_ERROR_TEXT=Invalid API key · Please run /login"},
			"Claude Code's sign-in failed; run `/login` in Claude Code",
		},
		{
			"another harness error", daemon.ClaudeCode,
			[]string{"FAKE_HARNESS_ERROR_STYLE=claude", "FAKE_HARNESS_ERROR_TEXT=does not support this model;\n update it"},
			"the turn failed: does not support this model; update it",
		},
		{"a crash", daemon.ClaudeCode, []string{"FAKE_HARNESS_EXIT=3"}, "the turn failed (exit status 3)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			inv, said := failingCommand(t, tc.recipe, tc.env...)
			if inv.Reason == nil || *inv.Reason != tc.want {
				t.Fatalf("the invocation's reason = %v, want %q", inv.Reason, tc.want)
			}
			want := "I couldn't run `/acme-gate/gate`: " + tc.want + "."
			if len(said) != 1 || said[0] != want {
				t.Fatalf("the thread says %q, want %q", said, want)
			}
		})
	}
}

// The hub's secret guard reads the reason and the thread's message (ADR-0012): what it refuses is replaced by words of the daemon's own.
func TestAFailedCommandWhoseHarnessErrorLooksLikeASecretSaysOnlyThatItFailed(t *testing.T) {
	t.Parallel()
	token := "ghp_" + strings.Repeat("aB3dE5gH7j", 3) + "aB3dE5"
	inv, said := failingCommand(t, daemon.Pi, "FAKE_HARNESS_ERROR_STYLE=pi", "FAKE_HARNESS_ERROR_TEXT=bad credentials "+token)
	if inv.Reason == nil || *inv.Reason != "the turn failed" {
		t.Fatalf("the invocation's reason = %v", inv.Reason)
	}
	if len(said) != 1 || strings.Contains(said[0], token) || !strings.Contains(said[0], "the turn failed") {
		t.Fatalf("the thread says %q", said)
	}
}
