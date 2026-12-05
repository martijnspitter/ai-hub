package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAdminRebuild(t *testing.T) {
	t.Setenv("HUB_CONFIG_DIR", t.TempDir())
	t.Setenv("HUB_SERVER", startHub(t))
	t.Setenv("HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	for _, args := range [][]string{{"channels", "create", "dev"}, {"post", "dev", "hello"}} {
		if code, _, errOut := run(t, args...); code != ExitOK {
			t.Fatalf("%v: %s", args, errOut)
		}
	}

	code, out, errOut := run(t, "admin", "rebuild", "all")
	if code != ExitOK || !strings.HasPrefix(out, "Rebuilt identity, messaging, inbox, asks, sessions, memory, tasks, swarms, onboarding, activity from ") {
		t.Fatalf("rebuild all: %d %q %q", code, out, errOut)
	}
	code, out, _ = run(t, "admin", "rebuild", "messaging", "--json")
	var rebuilt struct {
		Projections []string `json:"projections"`
		Events      int      `json:"events"`
	}
	if code != ExitOK || json.Unmarshal([]byte(out), &rebuilt) != nil || len(rebuilt.Projections) != 1 || rebuilt.Events == 0 {
		t.Fatalf("rebuild messaging --json: %d %q", code, out)
	}
	if code, _, errOut = run(t, "admin", "rebuild", "nope"); code != ExitNotFound || !strings.Contains(errOut, "hint: Rebuild one of identity, messaging, inbox, asks, sessions, memory, tasks, swarms, onboarding, activity, or all.") {
		t.Fatalf("unknown projection: %d %q", code, errOut)
	}
	// An agent never administers the hub, not even the admin's own agent (ADR-0027).
	t.Setenv("HUB_TOKEN", mintAgentToken(t))
	if code, _, errOut = run(t, "admin", "rebuild", "all"); code != ExitForbidden || !strings.Contains(errOut, "person_only") {
		t.Fatalf("rebuild with an agent token: %d %q", code, errOut)
	}
}
