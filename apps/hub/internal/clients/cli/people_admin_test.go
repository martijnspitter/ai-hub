package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAdminManagesPeople(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	annasConfig, bobsConfig := t.TempDir(), t.TempDir()
	as := func(dir string) { t.Helper(); setenv(t, "HUB_CONFIG_DIR", dir) }

	as(annasConfig) // the first person: admin
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("anna login: %s", errOut)
	}
	as(bobsConfig)
	if code, _, errOut := run(t, "login", "--email", "bob@acme.test", "--name", "Bob"); code != ExitOK {
		t.Fatalf("bob login: %s", errOut)
	}
	bobsAgent := mintAgentToken(t)

	as(annasConfig)
	if code, out, errOut := run(t, "admin", "users"); code != ExitOK || !strings.Contains(out, "@bob") || !strings.Contains(out, "member") ||
		!strings.Contains(out, "active") {
		t.Fatalf("admin users: %d %q %q", code, out, errOut)
	}
	if code, out, errOut := run(t, "admin", "tokens", "bob"); code != ExitOK || !strings.Contains(out, "person") || !strings.Contains(out, "agent") {
		t.Fatalf("admin tokens: %d %q %q", code, out, errOut)
	}

	// Changes are confirmed on a terminal: an agent's tool shell can't make them.
	if code, _, errOut := run(t, "admin", "deactivate", "bob"); code != ExitForbidden || !strings.Contains(errOut, "owner-only") {
		t.Fatalf("deactivate without a terminal: %d %q", code, errOut)
	}
	code, out, errOut := runAtTerminal(t, "yes\n", "admin", "deactivate", "bob")
	if code != ExitOK || !strings.Contains(out, "@bob (Bob): member, deactivated") {
		t.Fatalf("admin deactivate: %d %q %q", code, out, errOut)
	}
	// Bob's CLI and his agent stop working.
	as(bobsConfig)
	if code, _, errOut := run(t, "whoami"); code != ExitUnauthenticated {
		t.Fatalf("bob's CLI after deactivation: %d %q", code, errOut)
	}
	setenv(t, "HUB_TOKEN", bobsAgent)
	if code, _, errOut := run(t, "whoami"); code != ExitUnauthenticated {
		t.Fatalf("bob's agent after deactivation: %d %q", code, errOut)
	}
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "bob@acme.test"); code != ExitForbidden || !strings.Contains(errOut, "reactivate") {
		t.Fatalf("bob signing in while deactivated: %d %q", code, errOut)
	}

	as(annasConfig)
	if code, _, errOut := runAtTerminal(t, "yes\n", "admin", "role", "anna", "member"); code != ExitConflict || !strings.Contains(errOut, "last_admin") {
		t.Fatalf("the last admin stepping down: %d %q", code, errOut)
	}
	if code, out, errOut := runAtTerminal(t, "yes\n", "admin", "reactivate", "bob", "--json"); code != ExitOK || strings.Contains(out, "deactivated_at") {
		t.Fatalf("admin reactivate: %d %q %q", code, out, errOut)
	}
	as(bobsConfig)
	if code, _, errOut := run(t, "login", "--email", "bob@acme.test"); code != ExitOK {
		t.Fatalf("bob signing in after reactivation: %d %q", code, errOut)
	}

	as(annasConfig)
	if code, _, errOut := runAtTerminal(t, "yes\n", "admin", "revoke", "bob"); code != ExitUsage {
		t.Fatalf("revoke without a token or --all: %d %q", code, errOut)
	}
	if code, out, errOut := runAtTerminal(t, "yes\n", "admin", "revoke", "bob", "--all"); code != ExitOK || out != "Revoked all tokens of @bob.\n" {
		t.Fatalf("admin revoke --all: %d %q %q", code, out, errOut)
	}
	code, out, _ = run(t, "admin", "tokens", "bob", "--json")
	var tokens []any
	if code != ExitOK || json.Unmarshal([]byte(out), &tokens) != nil || len(tokens) != 0 {
		t.Fatalf("bob's tokens after revoking all: %d %q", code, out)
	}
	as(bobsConfig)
	if code, _, _ := run(t, "whoami"); code != ExitUnauthenticated {
		t.Fatalf("bob's CLI after revoke --all: %d", code)
	}

	// An agent never manages people, not even the admin's own agent (ADR-0027).
	as(annasConfig)
	setenv(t, "HUB_TOKEN", mintAgentToken(t))
	if code, _, errOut := runAtTerminal(t, "yes\n", "admin", "deactivate", "bob"); code != ExitForbidden || !strings.Contains(errOut, "person_only") {
		t.Fatalf("deactivate with an agent token: %d %q", code, errOut)
	}
}
