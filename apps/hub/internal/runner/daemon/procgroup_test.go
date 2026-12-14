package daemon_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// alive says whether a process exists (a zombie that nobody waits for counts, as init reaps it soon).
func alive(pid int) bool { return syscall.Kill(pid, 0) == nil }

// harnessPids waits for a running fake harness with a child to say its pid and its child's.
func harnessPids(t *testing.T, file string) (harness, child int) {
	t.Helper()
	eventually(t, "the harness has a child", func() bool {
		raw, err := os.ReadFile(file)
		if err != nil {
			return false
		}
		n, _ := fmt.Sscanf(strings.TrimSpace(string(raw)), "%d %d", &harness, &child)
		return n == 2
	})
	if !alive(harness) || !alive(child) {
		t.Fatalf("harness %d and child %d should both run", harness, child)
	}
	return harness, child
}

func eventuallyGone(t *testing.T, pids ...int) {
	t.Helper()
	eventually(t, "the processes are gone", func() bool {
		for _, pid := range pids {
			if alive(pid) {
				return false
			}
		}
		return true
	})
}

// A stopped turn stops the harness and its children, not only the harness (#482).
func TestStoppingATurnStopsTheHarnessesChildrenToo(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	pids := filepath.Join(t.TempDir(), "pids")
	cfg := r.config(daemon.ClaudeCode, "FAKE_HARNESS_SLEEP=5m", "FAKE_HARNESS_CHILD="+pids)
	cfg.StopPoll = 100 * time.Millisecond
	run(t, cfg)

	own := dm(t, r.anna, "anna/agent", "Run the checks")
	harness, child := harnessPids(t, pids)
	var session client.ThreadSession
	eventually(t, "a turn runs", func() bool {
		held := sessions(t, r.anna, own.ThreadId, client.ThreadSessionStateWorking)
		if len(held) != 1 {
			return false
		}
		session = held[0]
		return true
	})
	resp, _ := r.anna.StopThreadSessionWithResponse(context.Background(), session.Id, &client.StopThreadSessionParams{IdempotencyKey: uuid.NewString()})
	if resp.JSON200 == nil {
		t.Fatalf("stop_thread_session: %d %s", resp.StatusCode(), resp.Body)
	}
	eventuallyGone(t, harness, child)
}

// The daemon exiting stops every running harness group (#482).
func TestTheDaemonExitingStopsTheHarnessGroups(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	pids := filepath.Join(t.TempDir(), "pids")
	stop := run(t, r.config(daemon.Pi, "FAKE_HARNESS_SLEEP=5m", "FAKE_HARNESS_CHILD="+pids))

	dm(t, r.anna, "anna/agent", "Start the dev server")
	harness, child := harnessPids(t, pids)
	stop()
	eventuallyGone(t, harness, child)
}

// A panic in a turn's goroutine fails that turn and releases its session; the daemon keeps running and the next
// wake works (#482).
func TestAPanicFailsTheTurnNotTheDaemon(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	var first atomic.Bool
	cfg := r.config(daemon.Pi)
	cfg.BeforeHarness = func(string) {
		if first.CompareAndSwap(false, true) {
			panic("boom")
		}
	}
	run(t, cfg)

	crashed := dm(t, r.anna, "anna/agent", "This turn panics")
	eventually(t, "the panicked turn's session is released", func() bool {
		return len(sessions(t, r.anna, crashed.ThreadId, client.ThreadSessionStateWorking)) == 0 && first.Load()
	})
	next := dm(t, r.anna, "anna/agent", "And this one works")
	eventually(t, "the next wake is answered", func() bool { return len(agentReplies(t, r.anna, next.ThreadId)) == 1 })
}
