package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// hub onboarding prints the checklist the hub keeps: ticked by what happened, with the hub's own commands.
func TestOnboardingShowsTheChecklistAndTicksItself(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	server := startHub(t)
	setenv(t, "HUB_SERVER", server)
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	agentToken := mintAgentToken(t)

	// `hub login` is itself the "hub login" item. What is left shows its commands.
	code, out, errOut := run(t, "onboarding")
	for _, want := range []string{
		"Get started on " + server + ": 2 of 5 steps done.",
		"[x] Sign in",
		"[x] Install hub and sign in with hub login",
		"[ ] Connect your machine",
		"$ hub daemon login",
		"[ ] Message your agent",
		"More",
		"[ ] Describe your agent",
		"[ ] Invite your team (admins)",
	} {
		if code != ExitOK || !strings.Contains(out, want) {
			t.Fatalf("hub onboarding: %d missing %q in\n%s%s", code, want, out, errOut)
		}
	}
	if strings.Contains(out, "$ hub login") {
		t.Fatalf("a finished item still shows its command:\n%s", out)
	}

	// Messaging the agent ticks the item; --json is the API's answer.
	if code, _, errOut := run(t, "dm", "anna/agent", "Hello agent"); code != ExitOK {
		t.Fatalf("dm: %s", errOut)
	}
	code, out, _ = run(t, "--json", "onboarding")
	var o client.Onboarding
	if err := json.Unmarshal([]byte(out), &o); code != ExitOK || err != nil || !o.Visible || o.Done {
		t.Fatalf("onboarding --json: %d %v %s", code, err, out)
	}
	done := map[string]bool{}
	for _, it := range o.Items {
		done[it.Key] = it.Done
	}
	if !done["first_message"] || done["first_answer"] || done["runner"] {
		t.Fatalf("items: %v", done)
	}
	if code, out, _ := run(t, "onboarding"); code != ExitOK || !strings.Contains(out, "[x] Message your agent") || !strings.Contains(out, "[ ] Get your agent's answer") {
		t.Fatalf("hub onboarding after a message: %d %s", code, out)
	}

	// Agents have no onboarding (ADR-0027).
	setenv(t, "HUB_TOKEN", agentToken)
	if code, out, errOut := run(t, "onboarding"); code != ExitForbidden || out != "" || !strings.Contains(errOut, "person_only") {
		t.Fatalf("an agent token: %d %q %q", code, out, errOut)
	}
}
