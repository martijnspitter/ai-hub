package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

// The hub swarm commands: the agent starts a swarm, adds sub-agents and stops it; its owner reads the status (#175).
func TestSwarmCommandsStartAddStatusStop(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	agentToken := mintAgentToken(t)

	// The owner can't start one: sub-agents are the agent's.
	if code, _, errOut := run(t, "swarm", "start", "Migrate the billing tests"); code == ExitOK || !strings.Contains(errOut, "swarms_agents_only") {
		t.Fatalf("the owner starting a swarm: %d %q", code, errOut)
	}

	setenv(t, "HUB_TOKEN", agentToken)
	// Without the swarm key only an owner's work-mode turn has, even the agent can't start one.
	if code, _, errOut := run(t, "swarm", "start", "Migrate the billing tests"); code == ExitOK || !strings.Contains(errOut, "swarm_needs_owner_work") {
		t.Fatalf("starting without a swarm key: %d %q", code, errOut)
	}
	setenv(t, "HUB_SWARM_KEY", "lead-key")
	code, out, errOut := run(t, "--json", "swarm", "start", "Migrate the billing tests", "--max-sub-agents", "2")
	if code != ExitOK {
		t.Fatalf("swarm start: %d %s", code, errOut)
	}
	var swarm struct {
		ID, State string
		Max       int `json:"max_sub_agents"`
	}
	if err := json.Unmarshal([]byte(out), &swarm); err != nil || !strings.HasPrefix(swarm.ID, "swm_") || swarm.State != "working" || swarm.Max != 2 {
		t.Fatalf("swarm start output: %v %s", err, out)
	}
	if code, out, errOut := run(t, "swarm", "add", swarm.ID, "Port the invoice tests"); code != ExitOK || !strings.Contains(out, "Anna's agent › sub-agent 1") ||
		!strings.Contains(out, "requested") {
		t.Fatalf("swarm add: %d %q %q", code, out, errOut)
	}
	// A brief from stdin (-) is stored whole; status shows its first line, --long all of it.
	setenv(t, "HUB_SWARM_KEY", "lead-key")
	if code, out, errOut := runWithStdin(t, "Second brief line one\nsecond line", "swarm", "add", swarm.ID, "-"); code != ExitOK || strings.Contains(out, "second line") || !strings.Contains(out, "Second brief line one …") {
		t.Fatalf("swarm add - prints a brief's first line only: %d %q %q", code, out, errOut)
	}
	if code, _, errOut := run(t, "swarm", "stop", swarm.ID, "--sub-agent", "1"); code != ExitOK {
		t.Fatalf("swarm stop --sub-agent 1: %d %q", code, errOut)
	}
	setenv(t, "HUB_SWARM_KEY", "lead-key")
	if code, out, errOut := runWithStdin(t, "Third brief line one\nthird line", "swarm", "add", swarm.ID, "--long", "-"); code != ExitOK || !strings.Contains(out, "third line") {
		t.Fatalf("swarm add --long: %d %q %q", code, out, errOut)
	}
	// The brief thread starts with the whole brief: hub read folds it, --long shows it.
	_, statusJSON, _ := run(t, "--json", "swarm", "status", swarm.ID)
	var detail struct {
		SubAgents []struct {
			Number   int
			ThreadID string `json:"thread_id"`
		} `json:"sub_agents"`
	}
	if err := json.Unmarshal([]byte(statusJSON), &detail); err != nil || len(detail.SubAgents) != 3 {
		t.Fatalf("swarm status --json: %v %s", err, statusJSON)
	}
	thread := detail.SubAgents[1].ThreadID
	if code, out, errOut := run(t, "read", thread); code != ExitOK || !strings.Contains(out, "Second brief line one …") || strings.Contains(out, "second line") || !strings.Contains(out, "hub read "+thread+" --long") {
		t.Fatalf("hub read folds the brief: %d %q %q", code, out, errOut)
	}
	if code, out, errOut := run(t, "read", thread, "--long"); code != ExitOK || !strings.Contains(out, "second line") {
		t.Fatalf("hub read --long: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "swarm", "status"); code != ExitOK || !strings.Contains(out, "Second brief line one …") || strings.Contains(out, "second line") || strings.Contains(out, "  -\n") {
		t.Fatalf("swarm status first line: %d %q", code, out)
	}
	if code, out, _ := run(t, "swarm", "status", "--long"); code != ExitOK || !strings.Contains(out, "second line") {
		t.Fatalf("swarm status --long: %d %q", code, out)
	}
	if code, out, errOut := run(t, "swarm", "status"); code != ExitOK || !strings.Contains(out, "Migrate the billing tests") || !strings.Contains(out, "sub-agent 1") {
		t.Fatalf("swarm status: %d %q %q", code, out, errOut)
	}
	if code, out, errOut := run(t, "swarm", "stop", swarm.ID, "--sub-agent", "3"); code != ExitOK || !strings.Contains(out, "stopped") || strings.Contains(out, "third line") {
		t.Fatalf("swarm stop --sub-agent: %d %q %q", code, out, errOut)
	}
	if code, _, errOut := run(t, "swarm", "stop", swarm.ID); code != ExitOK {
		t.Fatalf("swarm stop: %d %s", code, errOut)
	}
	if code, out, _ := run(t, "swarm", "status"); code != ExitOK || !strings.Contains(out, "No swarms") || !strings.Contains(out, "--stopped") {
		t.Fatalf("swarm status after stopping: %d %q", code, out)
	}
	if code, out, _ := run(t, "swarm", "status", "--stopped"); code != ExitOK || !strings.Contains(out, swarm.ID) {
		t.Fatalf("swarm status --stopped: %d %q", code, out)
	}
}
