package daemon_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/setupcheck"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The daemon checks the machine's setup at its start, reports ids, statuses and fixes with its inventory and never the
// details (they can hold a path of the machine), and reports a change when the next check finds one (#798).
func TestTheDaemonReportsItsSetupChecksWithoutTheirDetails(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	cfg, runnerID := runnerDaemon(t, r, "laptop")
	var mu sync.Mutex
	skill := setupcheck.Failure(setupcheck.IDSkill, "claude: stale, /Users/anna/.claude/skills/hub", "hub skill install")
	cfg.Setup = func(context.Context) []setupcheck.Result {
		mu.Lock()
		defer mu.Unlock()
		return []setupcheck.Result{skill, setupcheck.Pass(setupcheck.IDHarness, "pi starts: /opt/homebrew/bin/pi"), setupcheck.Pass(setupcheck.IDDaemon, "pid 4711")}
	}
	cfg.Version, cfg.StatusEvery, cfg.SetupEvery = "v0.4.36 (dirty)", 50*time.Millisecond, 100*time.Millisecond
	run(t, cfg)

	setupOf := func() client.RunnerSetup {
		list, _ := r.anna.ListRunnersWithResponse(context.Background(), &client.ListRunnersParams{})
		if list.JSON200 == nil {
			t.Fatalf("list_runners: %s", list.Body)
		}
		for _, rn := range list.JSON200.Data {
			if rn.Id == runnerID {
				return rn.Setup
			}
		}
		t.Fatalf("no runner %s", runnerID)
		return client.RunnerSetup{}
	}
	var got client.RunnerSetup
	eventually(t, "the runner reports its setup", func() bool { got = setupOf(); return len(got.Checks) == 3 })
	if got.Version != "v0.4.36dirty" {
		t.Errorf("the version is cut to what the hub takes: %q", got.Version)
	}
	want := []client.RunnerSetupCheck{
		{Id: "skill", Status: client.RunnerSetupFail, Fix: "hub skill install"},
		{Id: "harness", Status: client.RunnerSetupOk},
		{Id: "daemon", Status: client.RunnerSetupOk},
	}
	for i, c := range want {
		if got.Checks[i] != c {
			t.Errorf("check %d: %+v, want %+v", i, got.Checks[i], c)
		}
	}

	// The owner fixed it: the next check says so.
	mu.Lock()
	skill = setupcheck.Pass(setupcheck.IDSkill, "claude: current")
	mu.Unlock()
	eventually(t, "the fixed check is reported", func() bool { return setupOf().Checks[0].Status == client.RunnerSetupOk })
	if c := setupOf().Checks[0]; c.Fix != "" {
		t.Errorf("a check that passes names no fix: %+v", c)
	}
}
