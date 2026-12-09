package cli

import (
	"strings"
	"testing"
)

// hub runner repos (#603): the owner lists and sets where this machine's runner works in each repo; person-only,
// confirmed on a terminal, and a folder never reaches an agent's hands.
func TestRunnerReposListAndSetAFolder(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	if code, _, errOut := runAtTerminal(t, "yes\n", "admin", "repos", "add", "github.com/acme/web-app"); code != ExitOK {
		t.Fatalf("admin repos add: %s", errOut)
	}
	// Without a runner on this machine it says which to name.
	if code, _, errOut := run(t, "runner", "repos"); code != ExitUsage || !strings.Contains(errOut, "--runner") {
		t.Fatalf("no runner: %d %q", code, errOut)
	}
	code, out, errOut := runAtTerminal(t, "yes\n", "daemon", "login")
	id := runnerIDPattern.FindString(out)
	if code != ExitOK || id == "" {
		t.Fatalf("daemon login: %d %q %q", code, out, errOut)
	}

	if code, out, _ := run(t, "runner", "repos"); code != ExitOK || !strings.Contains(out, "github.com/acme/web-app") || !strings.Contains(out, "automatic") ||
		!strings.Contains(out, "CHECKED OUT") || !strings.Contains(out, "Disk used by the clones this runner made itself: 0 B") {
		t.Fatalf("runner repos: %d %q", code, out)
	}
	// Owner-only: confirmed at a terminal, and exactly one of --folder and --automatic.
	if code, _, _ := run(t, "runner", "repos", "set", "github.com/acme/web-app", "--folder", "~/src/web-app"); code != ExitForbidden {
		t.Fatalf("set without a terminal: %d", code)
	}
	if code, _, _ := runAtTerminal(t, "yes\n", "runner", "repos", "set", "github.com/acme/web-app"); code != ExitUsage {
		t.Fatalf("set with neither: %d", code)
	}
	if code, _, _ := runAtTerminal(t, "yes\n", "runner", "repos", "set", "github.com/acme/web-app", "--folder", "/a", "--automatic"); code != ExitUsage {
		t.Fatalf("set with both: %d", code)
	}
	if code, out, errOut := runAtTerminal(t, "yes\n", "runner", "repos", "set", "git@github.com:acme/web-app.git", "--folder", "~/src/web-app"); code != ExitOK ||
		!strings.Contains(out, "~/src/web-app") {
		t.Fatalf("set: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "runner", "repos"); code != ExitOK || !strings.Contains(out, "~/src/web-app") || !strings.Contains(out, "waiting for the daemon") {
		t.Fatalf("runner repos after set: %d %q", code, out)
	}
	if code, out, _ := run(t, "--json", "runners", "repos"); code != ExitOK || !strings.Contains(out, `"folder":"~/src/web-app"`) || !strings.Contains(out, `"mode":"folder"`) {
		t.Fatalf("runner repos --json: %d %q", code, out)
	}
	if code, _, errOut := runAtTerminal(t, "yes\n", "runner", "repos", "set", "github.com/acme/unknown", "--automatic"); code != ExitNotFound {
		t.Fatalf("an unknown repo: %d %q", code, errOut)
	}
	// A folder with control characters is refused by the hub and never echoed raw.
	if code, _, errOut := runAtTerminal(t, "yes\n", "runner", "repos", "set", "github.com/acme/web-app", "--folder", "/a\x1b[2Jb"); code == ExitOK || strings.Contains(errOut, "\x1b") {
		t.Fatalf("a control character: %d %q", code, errOut)
	}
	if code, out, errOut := runAtTerminal(t, "yes\n", "runner", "repos", "set", "github.com/acme/web-app", "--automatic"); code != ExitOK || !strings.Contains(out, "automatic") {
		t.Fatalf("set automatic: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "--json", "runner", "repos"); code != ExitOK || strings.Contains(out, "src/web-app") {
		t.Fatalf("the cleared folder: %q", out)
	}

	// An agent token can't: the hub says person_only, and never a path.
	setenv(t, "HUB_TOKEN", mintAgentToken(t))
	if code, _, errOut := run(t, "runner", "repos", "--runner", id); code != ExitForbidden || strings.Contains(errOut, "src/web-app") {
		t.Fatalf("an agent reads them: %d %q", code, errOut)
	}
}

func TestHumanBytes(t *testing.T) {
	for n, want := range map[int64]string{0: "0 B", 999: "999 B", 1000: "1.0 kB", 482344960: "482.3 MB", 1_200_000_000: "1.2 GB"} {
		if got := humanBytes(n); got != want {
			t.Errorf("humanBytes(%d) = %q, want %q", n, got, want)
		}
	}
}
