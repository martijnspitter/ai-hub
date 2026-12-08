package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAdminOrgShowsAndSets(t *testing.T) {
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

	as(annasConfig)
	if code, out, _ := run(t, "whoami"); code != ExitOK || strings.Contains(out, "org ") {
		t.Fatalf("whoami of an unnamed Org: %d %q", code, out)
	}
	if code, out, errOut := run(t, "admin", "org"); code != ExitOK || !strings.Contains(out, "(not named)") || !strings.Contains(out, "[default]") {
		t.Fatalf("admin org: %d %q %q", code, out, errOut)
	}

	// Changes are confirmed on a terminal, and need something to change.
	if code, _, errOut := run(t, "admin", "org", "set", "--name", "Acme"); code != ExitForbidden || !strings.Contains(errOut, "owner-only") {
		t.Fatalf("set without a terminal: %d %q", code, errOut)
	}
	if code, _, errOut := runAtTerminal(t, "yes\n", "admin", "org", "set"); code != ExitUsage || !strings.Contains(errOut, "nothing to change") {
		t.Fatalf("set with nothing: %d %q", code, errOut)
	}
	code, out, errOut := runAtTerminal(t, "yes\n", "admin", "org", "set", "--name", "Acme", "--domain", "acme.test", "--email", "carol@partner.test")
	if code != ExitOK || !strings.Contains(out, "Org Acme  [database]") || !strings.Contains(out, "domains: acme.test") || !strings.Contains(out, "emails:  carol@partner.test") {
		t.Fatalf("admin org set: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "whoami"); code != ExitOK || !strings.Contains(out, "org Acme") {
		t.Fatalf("whoami: %d %q", code, out)
	}
	if code, out, _ := run(t, "info"); code != ExitOK || !strings.Contains(out, "org Acme") {
		t.Fatalf("info: %d %q", code, out)
	}

	// The hub's guards come through, with --json for the rest.
	if code, _, errOut := runAtTerminal(t, "yes\n", "admin", "org", "set", "--domain", "other.test", "--email", ""); code != ExitError || !strings.Contains(errOut, "allow_list_locks_you_out") {
		t.Fatalf("locking yourself out: %d %q", code, errOut)
	}
	code, out, errOut = runAtTerminal(t, "yes\n", "admin", "org", "set", "--domain", "", "--email", "anna@acme.test", "--json")
	var settings struct {
		Domains         []string `json:"domains"`
		Emails          []string `json:"emails"`
		UnmatchedPeople int      `json:"unmatched_people"`
	}
	if code != ExitOK || json.Unmarshal([]byte(out), &settings) != nil || len(settings.Domains) != 0 || len(settings.Emails) != 1 || settings.UnmatchedPeople != 1 {
		t.Fatalf("admin org set --json: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "admin", "org"); code != ExitOK || !strings.Contains(out, "1 active people no longer match") {
		t.Fatalf("admin org: %d %q", code, out)
	}

	// A member is refused.
	as(bobsConfig)
	if code, _, errOut := run(t, "admin", "org"); code != ExitForbidden || !strings.Contains(errOut, "admin_required") {
		t.Fatalf("a member: %d %q", code, errOut)
	}
}
