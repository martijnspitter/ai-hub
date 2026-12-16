package cli

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var runnerIDPattern = regexp.MustCompile(`run_[0-9a-z]{26}`)

// hub daemon login registers this machine as a runner, owner-only and confirmed at the terminal; the private key
// stays in the config dir; hub daemon then runs on the runner's tokens; hub runners lists and revokes (#11).
func TestDaemonLoginRegistersARunnerTheDaemonRunsWith(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	setenv(t, "HUB_CONFIG_DIR", dir)
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	harness, err := exec.LookPath("true")
	if err != nil {
		t.Skip("no true(1) on this system")
	}

	// Not at a terminal (an agent's tool shell): refused.
	if code, _, errOut := run(t, "daemon", "login"); code != ExitForbidden || !strings.Contains(errOut, "owner-only") {
		t.Fatalf("daemon login without a terminal: %d %q", code, errOut)
	}
	// With an agent token: the hub refuses it.
	agentToken := mintAgentToken(t)
	setenv(t, "HUB_TOKEN", agentToken)
	if code, _, errOut := runAtTerminal(t, "yes\n", "daemon", "login"); code != ExitForbidden || !strings.Contains(errOut, "person_only") {
		t.Fatalf("daemon login with an agent token: %d %q", code, errOut)
	}
	setenv(t, "HUB_TOKEN", "")

	code, out, errOut := runAtTerminal(t, "yes\n", "daemon", "login", "--name", "anna's laptop")
	first := runnerIDPattern.FindString(out)
	if code != ExitOK || first == "" {
		t.Fatalf("daemon login: %d %q %q", code, out, errOut)
	}
	st, err := os.Stat(filepath.Join(dir, "runners.json"))
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("runners.json: %v %v", st, err)
	}

	// The daemon runs on the runner's key and reports as the runner.
	if code, derr := runDaemonUntilRunning(t, "--harness", "claude-code", "--harness-bin", harness); code != ExitOK ||
		!strings.Contains(derr, "hub daemon running") {
		t.Fatalf("daemon on the runner's key: %d %q", code, derr)
	}
	code, out, errOut = run(t, "--json", "runners")
	var listed []struct {
		ID        string   `json:"id"`
		Name      string   `json:"name"`
		Presence  string   `json:"presence"`
		Harnesses []string `json:"harnesses"`
	}
	if code != ExitOK || json.Unmarshal([]byte(out), &listed) != nil || len(listed) != 1 || listed[0].ID != first ||
		listed[0].Name != "anna's laptop" || listed[0].Presence != "offline" || len(listed[0].Harnesses) == 0 {
		t.Fatalf("runners: %d %q %q", code, out, errOut)
	}
	if !strings.Contains(out, `"setup":{"checks":[],"version":""}`) { // a daemon that hasn't reported its checks (#798)
		t.Fatalf("runners --json has no empty setup: %q", out)
	}

	// Keep-awake (#572): off by default, owner-only and confirmed at the terminal, shown in the list.
	if out := listRunners(t); !strings.Contains(out, "AWAKE") || strings.Contains(runnerRow(out), "keeping awake") || strings.Contains(runnerRow(out), " on ") {
		t.Fatalf("runners before keep-awake: %q", out)
	}
	if code, _, _ := run(t, "runners", "keep-awake", first, "on"); code != ExitForbidden {
		t.Fatalf("keep-awake without a terminal: %d", code)
	}
	if code, _, errOut := runAtTerminal(t, "yes\n", "runners", "keep-awake", first, "maybe"); code != ExitUsage {
		t.Fatalf("keep-awake maybe: %d %q", code, errOut)
	}
	if code, out, errOut := runAtTerminal(t, "yes\n", "runners", "keep-awake", first, "on"); code != ExitOK || !strings.Contains(out, "Keep-awake is on") {
		t.Fatalf("keep-awake on: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "--json", "runners"); code != ExitOK || !strings.Contains(out, `"keep_awake":true`) || !strings.Contains(out, `"keeping_awake":false`) {
		t.Fatalf("runners --json after keep-awake on: %q", out)
	}
	if out := listRunners(t); !strings.Contains(runnerRow(out), " on ") {
		t.Fatalf("runners after keep-awake on: %q", out)
	}

	// Logging in again replaces this machine's runner: the old one is revoked.
	code, out, errOut = runAtTerminal(t, "yes\n", "daemon", "login")
	second := runnerIDPattern.FindString(out)
	if code != ExitOK || second == "" || second == first {
		t.Fatalf("daemon login again: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "runners"); code != ExitOK || strings.Contains(out, first) || !strings.Contains(out, "* "+second) {
		t.Fatalf("runners after replacing: %q", out)
	}

	// Revoking it is owner-only and forgets the key; the daemon then has nothing to run with.
	if code, _, _ := run(t, "runners", "revoke", second); code != ExitForbidden {
		t.Fatalf("revoke without a terminal: %d", code)
	}
	if code, out, errOut := runAtTerminal(t, "yes\n", "runners", "revoke", second); code != ExitOK || !strings.Contains(out, "Revoked") {
		t.Fatalf("runners revoke: %d %q %q", code, out, errOut)
	}
	if code, _, errOut := run(t, "daemon", "--harness", "claude-code", "--harness-bin", harness); code != ExitUnauthenticated ||
		!strings.Contains(errOut, "hub daemon login") {
		t.Fatalf("daemon after revoking: %d %q", code, errOut)
	}
}

// A daemon's sessions work in its workdir's repo: origin first, then the other remotes, as normalised remotes only
// (never local paths, ADR-0013; #139).
func TestWorkdirReposPutOriginFirst(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	dir := t.TempDir()
	ctx := context.Background()
	for _, args := range [][]string{
		{"init", "-q"},
		{"remote", "add", "fork", "git@github.com:anna/web-app.git"},
		{"remote", "add", "origin", "https://github.com/acme/web-app.git"},
		{"remote", "add", "local", "/srv/git/web-app"},
	} {
		if out, err := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	got := workdirRepos(ctx, dir)
	if want := []string{"github.com/acme/web-app", "github.com/anna/web-app"}; strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("workdirRepos = %v, want %v", got, want)
	}
	if got := workdirRepos(ctx, t.TempDir()); len(got) != 0 {
		t.Errorf("no git checkout: %v", got)
	}
}

func listRunners(t *testing.T) string {
	t.Helper()
	code, out, errOut := run(t, "runners")
	if code != ExitOK {
		t.Fatalf("runners: %d %q", code, errOut)
	}
	return out
}

// runnerRow is the line of the runner this machine runs (marked *) in hub runners' table.
func runnerRow(out string) string {
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "* run_") {
			return line
		}
	}
	return ""
}
