package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/setupcheck"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// hub runners shows what each runner's daemon found about its machine's setup (#798): a summary in the table, then ✓ or ✗
// per check with the fix under a ✗, and nothing for a runner that reported none.
func TestRunnersShowTheSetupTheirDaemonsFound(t *testing.T) {
	t.Parallel()
	version := "0.83.0"
	runner := func(id, name string, setup client.RunnerSetup) client.Runner {
		return client.Runner{Id: id, Name: name, Presence: client.RunnerPresenceIdle, Isolation: client.RunnerIsolation{Name: client.IsolationNone, Version: &version}, Setup: setup}
	}
	broken := client.RunnerSetup{Version: "v0.4.36", Checks: []client.RunnerSetupCheck{
		{Id: "skill", Status: client.RunnerSetupOk},
		{Id: "harness", Status: client.RunnerSetupFail, Fix: "hub daemon start --harness claude-code"},
		{Id: "daemon", Status: client.RunnerSetupSkipped},
		{Id: "future", Status: client.RunnerSetupOk},
	}}
	healthy := client.RunnerSetup{Version: "0.4.36", Checks: []client.RunnerSetupCheck{{Id: "skill", Status: client.RunnerSetupOk}}}
	var out bytes.Buffer
	err := renderRunners(&out, []client.Runner{
		runner("run_broken", "laptop", broken), runner("run_fine", "desktop", healthy), runner("run_old", "old box", client.RunnerSetup{}),
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	text := out.String()
	for _, want := range []string{
		"SETUP",
		"Setup of run_broken (laptop), daemon 0.4.36:",
		"  ✓ hub skill\n",
		"  ✗ harness\n      fix: hub daemon start --harness claude-code\n",
		"  – daemon\n",
		"  ✓ future\n", // an id this CLI doesn't know is shown as it is
		"Setup of run_fine (desktop), daemon 0.4.36:",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Setup of run_old") {
		t.Errorf("a runner that reported no setup has no block:\n%s", text)
	}
	rows := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		for _, id := range []string{"run_broken", "run_fine", "run_old"} {
			if strings.HasPrefix(strings.TrimSpace(line), id) {
				rows[id] = line
			}
		}
	}
	for id, cell := range map[string]string{"run_broken": "1 ✗", "run_fine": "ok", "run_old": "-"} {
		if !strings.Contains(rows[id], "  "+cell+"  ") {
			t.Errorf("%s's row has no SETUP cell %q: %q", id, cell, rows[id])
		}
	}
}

// The daemon reports the same machine checks as hub doctor, for the harness it actually runs: ids and results, with the
// fix, on this machine's own environment.
func TestTheDaemonsSetupChecksAreDoctorsMachineChecks(t *testing.T) {
	t.Parallel()
	e := newDaemonEnv(t)
	setenv(t, "HUB_TOKEN", "")
	home := t.TempDir()
	setenv(t, "HOME", home)
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o700); err != nil {
		t.Fatal(err)
	}
	sys := e.system(false)
	sys.exec = func(context.Context, string, ...string) ([]byte, error) { return []byte("pi 1.6.0\n"), nil }
	checks := daemonSetupChecks(&options{sys: sys, server: e.server}, daemon.Pi)

	got := checks(context.Background())
	if len(got) != 3 || got[0].ID != setupcheck.IDSkill || got[1].ID != setupcheck.IDHarness || got[2].ID != setupcheck.IDDaemon {
		t.Fatalf("checks: %+v", got)
	}
	if got[0].Status != setupcheck.Fail || got[0].Fix != "hub skill install" || got[1].Status != setupcheck.OK || got[2].Status != setupcheck.Fail || got[2].Fix != "hub daemon start" {
		t.Errorf("on a new machine: %+v", got)
	}
	if code, _, errOut := e.run("", "skill", "install", "--yes"); code != ExitOK {
		t.Fatalf("skill install: %q", errOut)
	}
	if got := checks(context.Background()); got[0].Status != setupcheck.OK || got[0].Fix != "" {
		t.Errorf("after the skill was installed: %+v", got[0])
	}
}

// hub runners says what the hub decided about a daemon that doesn't match it, with the fix (#813), and nothing for one that does.
func TestRunnersShowTheHubsVersionVerdict(t *testing.T) {
	t.Parallel()
	version := "0.83.0"
	detail, fix := "Your daemon is version 0.4.35 and this hub is 0.4.36.", "hub update --version v0.4.36"
	runner := func(id string, c client.RunnerHealthCheck) client.Runner {
		return client.Runner{
			Id: id, Name: id + "-box", Presence: client.RunnerPresenceIdle, Isolation: client.RunnerIsolation{Name: client.IsolationNone, Version: &version},
			Health: client.RunnerHealth{Ok: c.Ok, Checks: []client.RunnerHealthCheck{c}},
		}
	}
	var out bytes.Buffer
	err := renderRunners(&out, []client.Runner{
		runner("run_old", client.RunnerHealthCheck{Key: "versions", Detail: &detail, Fix: &fix}),
		runner("run_fine", client.RunnerHealthCheck{Key: "versions", Ok: true}),
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	text := out.String()
	if want := "✗ run_old (run_old-box): " + detail + "\n      fix: " + fix + "\n"; !strings.Contains(text, want) {
		t.Errorf("missing %q in:\n%s", want, text)
	}
	if strings.Contains(text, "✗ run_fine") {
		t.Errorf("a daemon that matches has no verdict line:\n%s", text)
	}
}

// A harness that starts but whose recipe can't run hub in some mode is a failed harness check, with its fix (#819); the real recipes pass.
func TestTheHarnessCheckFailsARecipeThatCantRunHub(t *testing.T) {
	t.Parallel()
	e := newDaemonEnv(t)
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HOME", t.TempDir())
	sys := e.system(false)
	sys.exec = func(context.Context, string, ...string) ([]byte, error) { return []byte("2.1.0\n"), nil }
	opts := &options{sys: sys, server: e.server}

	harness := func(recipe daemon.Recipe) map[string]setupcheck.Result {
		return map[string]setupcheck.Result{"harness": daemonSetupChecks(opts, recipe)(context.Background())[1]}
	}
	wantCheck(t, harness(daemon.ClaudeCode), "harness", setupcheck.OK, "claude-code starts", "")

	broken := daemon.ClaudeCode // the work-mode flags of before #819: nothing allows hub unless the owner's own rules do
	broken.WorkStart = []string{"-p", "{prompt}", "--session-id", "{session}", "--permission-mode", "{permission_mode}", "--output-format", "json"}
	broken.WorkResume = []string{"-p", "{prompt}", "--resume", "{session}", "--permission-mode", "{permission_mode}", "--output-format", "json"}
	got := harness(broken)
	wantCheck(t, got, "harness", setupcheck.Fail, "recipe can't run `hub` in work mode, work mode (resumed)", "hub update, then hub daemon restart (this hub binary's recipe for claude-code doesn't allow `Bash(hub *)`)")
	if strings.Contains(got["harness"].Detail, "talk mode") {
		t.Errorf("talk mode is fine: %q", got["harness"].Detail)
	}
	// pi can't restrict its shell (ADR-0029): nothing to check.
	wantCheck(t, harness(daemon.Pi), "harness", setupcheck.OK, "pi starts", "")
}
