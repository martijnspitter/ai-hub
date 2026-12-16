package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// deploy/install.sh (the one setup command a hub serves at /install, #799) skips each step that is already done by
// reading what these commands say: the exit code of whoami, and the lines of hub skill status and hub daemon status.
// deploy/install_test.sh runs the script against a fake hub; this test keeps the real one saying what the script reads.
// Change a line here and the script's grep in the same commit.
var (
	skillNeedsInstall = regexp.MustCompile(`: (not installed|stale|an old stub)`)
	runnerRegistered  = regexp.MustCompile(`(?m)^Runner [^ ]+ on .*: (working|idle|offline)`)
	daemonRunning     = regexp.MustCompile(`(?m)^(Background daemon: running|A hub daemon runs in the foreground)`)
)

func TestTheInstallScriptReadsTheseAnswersOfTheCLI(t *testing.T) {
	t.Parallel()
	e := newDaemonEnv(t)
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o700); err != nil {
		t.Fatal(err)
	}
	setenv(t, "HOME", home)
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")

	// 1. whoami: exit 0 only with a sign-in to this hub.
	if code, _, _ := e.run("", "whoami"); code != ExitUnauthenticated {
		t.Fatalf("whoami signed out: %d", code)
	}
	if code, _, errOut := e.run("", "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %d %q", code, errOut)
	}
	if code, _, _ := e.run("", "whoami"); code != ExitOK {
		t.Fatalf("whoami signed in: %d", code)
	}

	// 2. hub skill status: ": not installed" until the stub is written, then nothing to do.
	if _, out, _ := e.run("", "skill", "status"); !skillNeedsInstall.MatchString(out) {
		t.Fatalf("skill status before install: %q", out)
	}
	if code, _, errOut := e.run("", "skill", "install", "--yes"); code != ExitOK {
		t.Fatalf("skill install: %d %q", code, errOut)
	}
	if _, out, _ := e.run("", "skill", "status"); skillNeedsInstall.MatchString(out) {
		t.Fatalf("skill status after install: %q", out)
	}

	// 3. hub daemon status: a "Runner <id> on <hub>: <presence>" line once this machine is registered.
	if _, out, _ := e.run("", "daemon", "status"); runnerRegistered.MatchString(out) || daemonRunning.MatchString(out) {
		t.Fatalf("daemon status before: %q", out)
	}
	if code, _, errOut := e.run("yes\nn\n", "daemon", "login"); code != ExitOK {
		t.Fatalf("daemon login: %d %q", code, errOut)
	}
	if _, out, _ := e.run("", "daemon", "status"); !runnerRegistered.MatchString(out) || daemonRunning.MatchString(out) {
		t.Fatalf("daemon status after login: %q", out)
	}

	// 4. ... and "Background daemon: running" once it runs.
	if code, _, errOut := e.run("\nyes\n", "daemon", "start"); code != ExitOK {
		t.Fatalf("daemon start: %d %q", code, errOut)
	}
	if _, out, _ := e.run("", "daemon", "status"); !runnerRegistered.MatchString(out) || !daemonRunning.MatchString(out) {
		t.Fatalf("daemon status after start: %q", out)
	}
	// The script greps exactly these patterns.
	script, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", "deploy", "install.sh"))
	if err != nil {
		t.Fatal(err)
	}
	for _, re := range []*regexp.Regexp{skillNeedsInstall, runnerRegistered, daemonRunning} {
		if pattern := strings.TrimPrefix(re.String(), "(?m)"); !strings.Contains(string(script), "'"+pattern+"'") {
			t.Errorf("deploy/install.sh doesn't grep for %q", pattern)
		}
	}
	// The script gives every command --server, which the saved default makes unnecessary but never wrong.
	if _, out, _ := e.run("", "daemon", "status", "--server", getenvFor(t)("HUB_SERVER")); !strings.Contains(out, "Runner ") {
		t.Fatalf("daemon status --server: %q", out)
	}
}
