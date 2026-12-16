package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAdminRebuild(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	for _, args := range [][]string{{"channels", "create", "dev"}, {"post", "dev", "hello"}} {
		if code, _, errOut := run(t, args...); code != ExitOK {
			t.Fatalf("%v: %s", args, errOut)
		}
	}

	code, out, errOut := run(t, "admin", "rebuild", "all")
	if code != ExitOK || !strings.HasPrefix(out, "Rebuilt identity, messaging, inbox, asks, sessions, memory, overview, swarms, onboarding, activity, push, connections, extensions, artifacts from ") {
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
	if code, _, errOut = run(t, "admin", "rebuild", "nope"); code != ExitNotFound || !strings.Contains(errOut, "hint: Rebuild one of identity, messaging, inbox, asks, sessions, memory, overview, swarms, onboarding, activity, push, connections, extensions, artifacts, or all.") {
		t.Fatalf("unknown projection: %d %q", code, errOut)
	}
	// An agent never administers the hub, not even the admin's own agent (ADR-0027).
	setenv(t, "HUB_TOKEN", mintAgentToken(t))
	if code, _, errOut = run(t, "admin", "rebuild", "all"); code != ExitForbidden || !strings.Contains(errOut, "person_only") {
		t.Fatalf("rebuild with an agent token: %d %q", code, errOut)
	}
}

// #294: `hub admin audit` lists what changed who can do what, newest first; admins with a person token only.
func TestAdminAudit(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	if code, out, _ := run(t, "admin", "audit", "--type", "user.role_changed"); code != ExitOK || strings.TrimSpace(out) != "No audit entries." {
		t.Fatalf("an empty audit log: %d %q", code, out)
	}
	if code, _, errOut := run(t, "login", "--email", "bob@acme.test", "--name", "Bob"); code != ExitOK {
		t.Fatalf("login bob: %s", errOut)
	}
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login anna: %s", errOut)
	}
	if code, _, errOut := runAtTerminal(t, "yes\n", "admin", "role", "bob", "admin"); code != ExitOK {
		t.Fatalf("admin role: %s", errOut)
	}

	// Signing in mints tokens (#334): `hub admin audit --type token.issued` lists them.
	if code, out, _ := run(t, "admin", "audit", "--type", "token.issued"); code != ExitOK || strings.Count(out, "token.issued") < 2 || strings.Contains(out, "hubt_") {
		t.Fatalf("hub admin audit --type token.issued: %d %q", code, out)
	}
	code, out, errOut := run(t, "admin", "audit", "--type", "user.role_changed")
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if code != ExitOK || len(lines) != 2 || !strings.HasPrefix(lines[0], "WHEN") ||
		!strings.Contains(lines[1], "user.role_changed") || !strings.Contains(lines[1], "@anna") || !strings.Contains(lines[1], "role=admin") {
		t.Fatalf("hub admin audit: %d %q %q", code, out, errOut)
	}
	code, out, _ = run(t, "admin", "audit", "--json", "--type", "user.role_changed", "--limit", "5")
	var entries []struct {
		Type string `json:"type"`
	}
	if code != ExitOK || json.Unmarshal([]byte(out), &entries) != nil || len(entries) != 1 || entries[0].Type != "user.role_changed" {
		t.Fatalf("hub admin audit --json: %d %q", code, out)
	}
	if code, _, errOut = run(t, "admin", "audit", "--type", "message.posted"); code == ExitOK || !strings.Contains(errOut, "invalid_audit_type") {
		t.Fatalf("an unaudited type: %d %q", code, errOut)
	}
	// An agent never reads the audit log, not even the admin's own agent (ADR-0027).
	setenv(t, "HUB_TOKEN", mintAgentToken(t))
	if code, _, errOut = run(t, "admin", "audit"); code != ExitForbidden || !strings.Contains(errOut, "person_only") {
		t.Fatalf("audit with an agent token: %d %q", code, errOut)
	}
}
