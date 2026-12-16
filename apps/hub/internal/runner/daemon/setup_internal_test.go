package daemon

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/setupcheck"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// What a check says leaves the machine as id, status and fix only, cut to what the hub accepts (a refused status report
// would take the runner's presence down with it).
func TestSetupOfKeepsOnlyWhatTheHubTakes(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("x", 300)
	results := []setupcheck.Result{
		setupcheck.Failure("skill", "/Users/anna/.claude", "hub skill install\nand then \x1b[31mmore"),
		{ID: "harness", Status: setupcheck.Skipped, Detail: "/opt/pi", Fix: "ignored: a skipped check has no fix"},
		setupcheck.Failure("harness2", "x", "run `/Users/anna/tools/pi --version` yourself, then ~/bin/hub doctor"),
		setupcheck.Failure("Not An Id", "x", "x"),
		setupcheck.Failure("daemon", "x", long),
		setupcheck.Pass("ok", "/somewhere"),
	}
	got := setupOf("v1.2.3 (a b)\n", results)
	if got.Version != "v1.2.3ab" {
		t.Errorf("version: %q", got.Version)
	}
	want := []client.RunnerSetupCheck{
		{Id: "skill", Status: client.RunnerSetupFail, Fix: "hub skill install and then [31mmore"},
		{Id: "harness", Status: client.RunnerSetupSkipped},
		{Id: "harness2", Status: client.RunnerSetupFail, Fix: "run `pi --version` yourself, then hub doctor"},
		{Id: "daemon", Status: client.RunnerSetupFail, Fix: strings.Repeat("x", 199) + "…"},
		{Id: "ok", Status: client.RunnerSetupOk},
	}
	if len(got.Checks) != len(want) {
		t.Fatalf("checks: %+v", got.Checks)
	}
	for i := range want {
		if got.Checks[i] != want[i] {
			t.Errorf("check %d: %+v, want %+v", i, got.Checks[i], want[i])
		}
	}
	many := make([]setupcheck.Result, 30)
	for i := range many {
		many[i] = setupcheck.Pass("c"+strings.Repeat("a", i%5), "")
	}
	if n := len(setupOf("", many).Checks); n != maxSetupChecks {
		t.Errorf("%d checks", n)
	}
}

// A turn that failed makes the daemon look at its setup again, but not more than once a minute: a harness that doesn't
// start fails every turn, and each look starts it.
func TestAFailedTurnRechecksTheSetupAtMostOncePerMinute(t *testing.T) {
	t.Parallel()
	var (
		mu    sync.Mutex
		clock = time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
		runs  atomic.Int32
	)
	d := New(Config{
		SetupEvery: time.Hour, Version: "0.4.36",
		Now: func() time.Time { mu.Lock(); defer mu.Unlock(); return clock },
		Setup: func(context.Context) []setupcheck.Result {
			runs.Add(1)
			return []setupcheck.Result{setupcheck.Pass("harness", "")}
		},
	})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); d.watchSetup(ctx) }()
	t.Cleanup(func() { cancel(); <-done })
	waitRuns := func(n int32) {
		t.Helper()
		deadline := time.Now().Add(10 * time.Second)
		for runs.Load() < n {
			if time.Now().After(deadline) {
				t.Fatalf("setup ran %d times, want %d", runs.Load(), n)
			}
			time.Sleep(5 * time.Millisecond)
		}
	}
	waitRuns(1) // at the start

	d.recheckSetup() // 0s after the check: too soon, nothing runs
	time.Sleep(50 * time.Millisecond)
	if n := runs.Load(); n != 1 {
		t.Fatalf("a failed turn right after a check ran it again: %d", n)
	}
	mu.Lock()
	clock = clock.Add(2 * time.Minute)
	mu.Unlock()
	d.recheckSetup()
	waitRuns(2)
	if r := d.setupReport(client.RunnerPresenceIdle); r == nil || r.Version != "0.4.36" || len(r.Checks) != 1 {
		t.Fatalf("the report carries it: %+v", r)
	}
	if r := d.setupReport(client.RunnerPresenceOffline); r != nil {
		t.Fatalf("going offline says nothing about the setup: %+v", r)
	}
}
