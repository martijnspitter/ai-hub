package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/skills"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/setupcheck"
)

// doctorOn runs hub doctor --json on sys and returns the exit code, the report by check id, and stdout and stderr.
func doctorOn(t *testing.T, sys system, args ...string) (int, map[string]setupcheck.Result, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := runWith(context.Background(), sys, append([]string{"doctor", "--json"}, args...), strings.NewReader(""), &out, &errOut)
	var report doctorReport
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("doctor --json: %v: %q (stderr %q)", err, out.String(), errOut.String())
	}
	if (code == ExitOK) != report.OK {
		t.Errorf("exit code %d but ok is %v", code, report.OK)
	}
	byID := map[string]setupcheck.Result{}
	for i, c := range report.Checks {
		if want := setupcheck.IDs()[i]; c.ID != want {
			t.Errorf("check %d is %q, want %q", i, c.ID, want)
		}
		byID[c.ID] = c
	}
	return code, byID, out.String(), errOut.String()
}

func wantCheck(t *testing.T, got map[string]setupcheck.Result, id string, status setupcheck.Status, detail, fix string) {
	t.Helper()
	c := got[id]
	if c.Status != status || !strings.Contains(c.Detail, detail) || c.Fix != fix {
		t.Errorf("%s: got %+v, want %s containing %q, fix %q", id, c, status, detail, fix)
	}
}

func TestDoctorSkipsWhatAnUnreachableHubMakesMoot(t *testing.T) {
	t.Parallel()
	e := newDaemonEnv(t) // the hub is at 127.0.0.1:1: nothing answers
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HOME", t.TempDir())
	sys := e.system(false)
	sys.exec = func(context.Context, string, ...string) ([]byte, error) { return []byte("pi 1.6.0\n"), nil }
	code, got, out, _ := doctorOn(t, sys)
	if code != ExitConfig {
		t.Errorf("exit code %d", code)
	}
	wantCheck(t, got, "hub", setupcheck.Fail, "cannot reach hub at "+e.server, "check the address (--server or HUB_SERVER) and that the hub runs, then run hub doctor again")
	wantCheck(t, got, "login", setupcheck.Skipped, "the hub check failed", "")
	wantCheck(t, got, "runner", setupcheck.Skipped, "the hub check failed", "")
	// The checks that need no hub still run.
	wantCheck(t, got, "skill", setupcheck.OK, "no harness folder", "")
	wantCheck(t, got, "harness", setupcheck.OK, "pi starts: pi 1.6.0", "")
	wantCheck(t, got, "daemon", setupcheck.Fail, "isn't installed", "hub daemon start")
	if strings.Contains(out, "hubt_") {
		t.Errorf("a token in the output: %q", out)
	}
}

func TestDoctorChecksTheHubTheSignInAndTheRunner(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	setenv(t, "HOME", t.TempDir())
	sys := testSystem(t, false)

	// Not signed in.
	code, got, _, _ := doctorOn(t, sys)
	if code != ExitConfig {
		t.Errorf("exit code %d", code)
	}
	wantCheck(t, got, "hub", setupcheck.OK, "compatible", "")
	wantCheck(t, got, "login", setupcheck.Fail, "not signed in", "hub login")
	wantCheck(t, got, "runner", setupcheck.Skipped, "you aren't signed in", "")

	// Signed in, no runner yet.
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %q", errOut)
	}
	_, got, _, _ = doctorOn(t, sys)
	wantCheck(t, got, "login", setupcheck.OK, "signed in as Anna (@anna)", "")
	wantCheck(t, got, "runner", setupcheck.Fail, "no runner registered", "hub daemon login")

	// Registered, but no daemon connected.
	if code, _, errOut := runAtTerminal(t, "yes\n", "daemon", "login", "--name", "anna's laptop"); code != ExitOK {
		t.Fatalf("daemon login: %q", errOut)
	}
	_, got, _, _ = doctorOn(t, sys)
	wantCheck(t, got, "runner", setupcheck.Fail, "registered but offline", "hub daemon logs")

	// Your agent's token isn't you.
	setenv(t, "HUB_TOKEN", mintAgentToken(t))
	_, got, out, _ := doctorOn(t, sys)
	wantCheck(t, got, "login", setupcheck.Fail, "holds your agent's token", "run hub doctor in a shell without HUB_TOKEN and HUB_TOKEN_FILE, signed in with hub login")
	if strings.Contains(out, "hubt_") {
		t.Errorf("a token in the output: %q", out)
	}
}

func TestDoctorSaysWhenThisCLIDoesntMatchTheHub(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HOME", t.TempDir())

	for _, tc := range []struct {
		name, detail string
		cli          cliVersions
	}{
		{"incompatible", "can't talk to the hub", cliVersions{version: "v9.0.0", apiVersion: "9.0.0"}},
		{"older", "older than the hub", cliVersions{version: "dev", apiVersion: "0.4.0"}},
	} {
		sys := testSystem(t, false)
		sys.versions = func() (cliVersions, error) { return tc.cli, nil }
		code, got, _, errOut := doctorOn(t, sys)
		if code != ExitConfig {
			t.Errorf("%s: exit code %d", tc.name, code)
		}
		// The test hub is a dev build, so the fix is to build the CLI from the same source.
		wantCheck(t, got, "hub", setupcheck.Fail, tc.detail, "make install (this hub isn't a release build: install the CLI from the same source)")
		wantCheck(t, got, "login", setupcheck.Skipped, "", "")
		if strings.Contains(errOut, "warning:") {
			t.Errorf("%s: the check says it, not a warning too: %q", tc.name, errOut)
		}
	}
}

func TestUpdateFixNamesTheHubsVersionWhenItIsARelease(t *testing.T) {
	t.Parallel()
	if got := updateFix("v0.3.0"); got != "hub update --version v0.3.0" {
		t.Errorf("%q", got)
	}
}

func TestRunnerResult(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		r      *daemonRunnerStatus
		status setupcheck.Status
		detail string
		fix    string
	}{
		{"none registered", nil, setupcheck.Fail, "no runner registered", "hub daemon login"},
		{"revoked", &daemonRunnerStatus{ID: "run_1", Error: "the hub doesn't list it (revoked?): register this machine again with hub daemon login"}, setupcheck.Fail, "isn't listed", "hub daemon login"},
		{"the hub can't be asked", &daemonRunnerStatus{ID: "run_1", Error: "boom"}, setupcheck.Fail, "can't ask the hub about runner run_1: boom", "hub daemon status"},
		{"offline", &daemonRunnerStatus{ID: "run_1", Presence: "offline"}, setupcheck.Fail, "offline", "hub daemon logs"},
		{"idle", &daemonRunnerStatus{ID: "run_1", Presence: "idle"}, setupcheck.OK, "runner run_1 is online (idle)", ""},
		{"working", &daemonRunnerStatus{ID: "run_1", Presence: "working"}, setupcheck.OK, "online (working)", ""},
	} {
		got := runnerResult(tc.r)
		if got.ID != "runner" || got.Status != tc.status || !strings.Contains(got.Detail, tc.detail) || got.Fix != tc.fix {
			t.Errorf("%s: %+v", tc.name, got)
		}
	}
}

// The machine checks, against a fake service manager, a fake PATH and a fake way to start a program.
func TestDoctorChecksTheMachine(t *testing.T) {
	t.Parallel()
	e := newDaemonEnv(t)
	setenv(t, "HUB_TOKEN", "")
	home := t.TempDir()
	setenv(t, "HOME", home)
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o700); err != nil {
		t.Fatal(err)
	}
	var started []string
	broken := false
	sys := e.system(false)
	sys.exec = func(_ context.Context, name string, args ...string) ([]byte, error) {
		started = append(started, filepath.Base(name)+" "+strings.Join(args, " "))
		if broken {
			return []byte("node: not found\n"), errors.New("exit status 127")
		}
		return []byte("pi 1.6.0\n"), nil
	}

	// A new machine: the skill isn't there, the daemon isn't installed. The harness is fine.
	code, got, _, _ := doctorOn(t, sys)
	if code != ExitConfig {
		t.Errorf("exit code %d", code)
	}
	wantCheck(t, got, "skill", setupcheck.Fail, "Claude Code: not installed", "hub skill install")
	wantCheck(t, got, "harness", setupcheck.OK, "pi starts: pi 1.6.0 (also found: claude-code)", "")
	wantCheck(t, got, "daemon", setupcheck.Fail, "isn't installed", "hub daemon start")
	if len(started) != 1 || started[0] != "pi --version" {
		t.Errorf("started %q", started)
	}

	// Set up: the skill, and the daemon in the background.
	if code, _, errOut := e.run("", "skill", "install", "--yes"); code != ExitOK {
		t.Fatalf("skill install: %q", errOut)
	}
	if code, _, errOut := e.run("\nyes\n", "daemon", "start"); code != ExitOK {
		t.Fatalf("daemon start: %q", errOut)
	}
	_, got, _, _ = doctorOn(t, sys)
	wantCheck(t, got, "skill", setupcheck.OK, "current for", "")
	wantCheck(t, got, "daemon", setupcheck.OK, "the background service runs (pid 4242)", "")

	// An older skill, a service that is stopped, a harness that is gone or breaks.
	stub := filepath.Join(home, ".claude", "skills", "hub", "SKILL.md")
	if err := os.WriteFile(stub, skills.Stub("v0.0.1"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := e.fake.Stop(context.Background()); err != nil {
		t.Fatal(err)
	}
	broken = true
	_, got, _, _ = doctorOn(t, sys)
	wantCheck(t, got, "skill", setupcheck.Fail, "Claude Code: stale (written by v0.0.1", "hub skill install")
	wantCheck(t, got, "daemon", setupcheck.Fail, "installed but stopped", "hub daemon start")
	wantCheck(t, got, "harness", setupcheck.Fail, "`pi --version` fails: exit status 127 (node: not found)", "run `pi --version` yourself and fix what it says, then run hub doctor again")

	if err := os.Remove(filepath.Join(e.bin, "pi")); err != nil {
		t.Fatal(err)
	}
	_, got, _, _ = doctorOn(t, sys)
	wantCheck(t, got, "harness", setupcheck.Fail, "pi isn't found", "hub daemon start --harness claude-code")
}

func TestDoctorChecksTheHarnessTheDaemonIsSetToRun(t *testing.T) {
	t.Parallel()
	e := newDaemonEnv(t)
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HOME", t.TempDir())
	var started []string
	sys := e.system(false)
	sys.exec = func(_ context.Context, name string, args ...string) ([]byte, error) {
		started = append(started, filepath.Base(name))
		return []byte("2.1.0\n"), nil
	}
	if _, err := saveDaemonEnv(getenvFor(t), map[string]string{"HUB_DAEMON_HARNESS": "claude-code"}); err != nil {
		t.Fatal(err)
	}
	_, got, _, _ := doctorOn(t, sys)
	wantCheck(t, got, "harness", setupcheck.OK, "claude-code starts", "")
	if len(started) != 1 || started[0] != "claude" {
		t.Errorf("started %q", started)
	}
	if _, err := saveDaemonEnv(getenvFor(t), map[string]string{"HUB_DAEMON_HARNESS": "nope"}); err != nil {
		t.Fatal(err)
	}
	_, got, _, _ = doctorOn(t, sys)
	wantCheck(t, got, "harness", setupcheck.Fail, "unknown harness, nope", "hub daemon start --harness pi")
}

func TestDoctorPrintsOneLinePerCheckAndTheFix(t *testing.T) {
	t.Parallel()
	e := newDaemonEnv(t)
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HOME", t.TempDir())
	sys := e.system(false)
	sys.exec = func(context.Context, string, ...string) ([]byte, error) { return []byte("pi 1.6.0\n"), nil }
	var out, errOut bytes.Buffer
	code := runWith(context.Background(), sys, []string{"doctor"}, strings.NewReader(""), &out, &errOut)
	if code != ExitConfig || !strings.Contains(errOut.String(), "error: 2 of 6 checks failed") || !strings.Contains(errOut.String(), "hint: run the fix under each ✗") {
		t.Errorf("%d %q", code, errOut.String())
	}
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	want := []string{
		"✗ hub        cannot reach hub at " + e.server, "  fix: check the address",
		"– signed in  skipped: the hub check failed: cannot reach hub",
		"✓ hub skill  no harness folder found here",
		"✓ harness    pi starts: pi 1.6.0",
		"✗ daemon     the background service isn't installed", "  fix: hub daemon start",
		"– runner     skipped: the hub check failed",
	}
	if len(lines) != len(want) {
		t.Fatalf("%d lines: %q", len(lines), out.String())
	}
	for i, w := range want {
		if !strings.HasPrefix(lines[i], w) {
			t.Errorf("line %d is %q, want it to start with %q", i, lines[i], w)
		}
	}
}
