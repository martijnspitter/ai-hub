package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAdminsCurateTheOrgsRepos(t *testing.T) {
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
	annasAgent := mintAgentToken(t)
	as(bobsConfig)
	if code, _, errOut := run(t, "login", "--email", "bob@acme.test", "--name", "Bob"); code != ExitOK {
		t.Fatalf("bob login: %s", errOut)
	}

	as(annasConfig)
	if code, out, errOut := run(t, "repos"); code != ExitOK || !strings.Contains(out, "No repos on the org's list yet") {
		t.Fatalf("hub repos on an empty list: %d %q %q", code, out, errOut)
	}
	// Changes are confirmed on a terminal: an agent's tool shell can't make them.
	if code, _, errOut := run(t, "admin", "repos", "add", "github.com/acme/web-app"); code != ExitForbidden || !strings.Contains(errOut, "owner-only") {
		t.Fatalf("add without a terminal: %d %q", code, errOut)
	}
	code, out, errOut := runAtTerminal(t, "yes\n", "admin", "repos", "add", "git@github.com:acme/web-app.git", "--name", "Web app", "--default-branch", "develop")
	if code != ExitOK || !strings.Contains(out, "added github.com/acme/web-app (Web app, branch develop)") {
		t.Fatalf("admin repos add: %d %q %q", code, out, errOut)
	}
	if code, _, errOut := runAtTerminal(t, "yes\n", "admin", "repos", "add", "github.com/acme/web-app"); code != ExitConflict || !strings.Contains(errOut, "repo_already_added") {
		t.Fatalf("add twice: %d %q", code, errOut)
	}

	// Anyone reads the list; Bob can't change it.
	as(bobsConfig)
	if code, out, errOut := run(t, "repos"); code != ExitOK || !strings.Contains(out, "github.com/acme/web-app") || !strings.Contains(out, "Web app") || !strings.Contains(out, "develop") {
		t.Fatalf("hub repos as bob: %d %q %q", code, out, errOut)
	}
	if code, _, errOut := runAtTerminal(t, "yes\n", "admin", "repos", "add", "github.com/acme/api"); code != ExitForbidden || !strings.Contains(errOut, "admin_required") {
		t.Fatalf("a member adding: %d %q", code, errOut)
	}
	// An agent reads too, and can't change it (ADR-0027).
	as(annasConfig)
	setenv(t, "HUB_TOKEN", annasAgent)
	if code, out, _ := run(t, "repos", "--json"); code != ExitOK {
		t.Fatalf("hub repos as an agent: %d %q", code, out)
	} else {
		var listing struct {
			Repos       []map[string]any `json:"repos"`
			Suggestions []any            `json:"suggestions"`
		}
		if err := json.Unmarshal([]byte(out), &listing); err != nil || len(listing.Repos) != 1 || listing.Suggestions == nil {
			t.Fatalf("hub repos --json: %v %q", err, out)
		}
	}
	if code, _, errOut := runAtTerminal(t, "yes\n", "admin", "repos", "remove", "github.com/acme/web-app"); code != ExitForbidden || !strings.Contains(errOut, "person_only") {
		t.Fatalf("an agent removing: %d %q", code, errOut)
	}
	setenv(t, "HUB_TOKEN", "")

	// Remove by remote in any form; the list leaves it out, --removed shows it.
	if code, _, errOut := runAtTerminal(t, "yes\n", "admin", "repos", "remove", "github.com/acme/nope"); code != ExitNotFound || !strings.Contains(errOut, "repo_not_found") {
		t.Fatalf("remove unknown: %d %q", code, errOut)
	}
	if code, out, errOut := runAtTerminal(t, "yes\n", "admin", "repos", "remove", "https://github.com/acme/web-app.git"); code != ExitOK || !strings.Contains(out, "removed github.com/acme/web-app") {
		t.Fatalf("admin repos remove: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "repos"); code != ExitOK || strings.Contains(out, "Web app") {
		t.Fatalf("hub repos after removing: %d %q", code, out)
	}
	if code, out, _ := run(t, "repos", "--removed"); code != ExitOK || !strings.Contains(out, "removed ") {
		t.Fatalf("hub repos --removed: %d %q", code, out)
	}
}
