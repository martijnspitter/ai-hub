package daemon_test

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Keeping the computer awake (#572): off by default, an assertion only while a harness runs, the owner's setting per
// runner followed live, and `--keep-awake` overriding it. The operating system's assertion is a fake here.

type fakeInhibitor struct {
	mu       sync.Mutex
	held     int // assertions held now
	acquires int
	fail     error
}

func (f *fakeInhibitor) Acquire() (func(), error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return nil, f.fail
	}
	f.held++
	f.acquires++
	var once sync.Once
	return func() { once.Do(func() { f.mu.Lock(); f.held--; f.mu.Unlock() }) }, nil
}

func (f *fakeInhibitor) state() (held, acquires int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.held, f.acquires
}

func setKeepAwake(t *testing.T, r rig, runnerID string, on bool) {
	t.Helper()
	resp, err := r.anna.SetRunnerSettingsWithResponse(context.Background(), runnerID, &client.SetRunnerSettingsParams{IdempotencyKey: "keep-awake-" + runnerID + "-" + time.Now().String()},
		client.SetRunnerSettingsRequest{KeepAwake: &on})
	if err != nil || resp.JSON200 == nil {
		t.Fatalf("set_runner_settings: %v %s", err, resp.Body)
	}
}

func runnerState(t *testing.T, r rig) client.Runner {
	t.Helper()
	list, err := r.anna.ListRunnersWithResponse(context.Background(), &client.ListRunnersParams{})
	if err != nil || list.JSON200 == nil || len(list.JSON200.Data) != 1 {
		t.Fatalf("list_runners: %v %s", err, list.Body)
	}
	return list.JSON200.Data[0]
}

// awakeRig is a runner daemon whose turns run until release is called, with a fake assertion.
func awakeRig(t *testing.T) (r rig, cfg daemon.Config, runnerID string, inh *fakeInhibitor, started string, release func()) {
	t.Helper()
	r = newRig(t)
	started = filepath.Join(t.TempDir(), "started")
	cfg, runnerID = runnerDaemon(t, r, "laptop")
	held, release := hold(t)
	cfg.Env = append(cfg.Env, held, "FAKE_HARNESS_STARTED="+started)
	inh = &fakeInhibitor{}
	cfg.Inhibitor, cfg.StatusEvery = inh, 100*time.Millisecond
	return r, cfg, runnerID, inh, started, release
}

func waitStarted(t *testing.T, started string) {
	t.Helper()
	eventually(t, "the harness runs", func() bool { _, err := os.Stat(started); return err == nil })
}

// With the setting off (the default) a turn takes no assertion.
func TestWithKeepAwakeOffNoAssertionIsTaken(t *testing.T) {
	t.Parallel()
	r, cfg, _, inh, started, release := awakeRig(t)
	run(t, cfg)
	msg := dm(t, r.anna, "anna/agent", "Port the billing tests")
	waitStarted(t, started)
	release()
	eventually(t, "the agent answered", func() bool { return len(agentReplies(t, r.anna, msg.ThreadId)) == 1 })
	if held, acquires := inh.state(); held != 0 || acquires != 0 {
		t.Fatalf("held %d, acquired %d times with the setting off", held, acquires)
	}
	if got := runnerState(t, r); got.KeepAwake || got.KeepingAwake {
		t.Fatalf("the runner: %+v", got)
	}
}

// With it on (read when the daemon starts) the assertion is held only while a turn runs, the runner says so, and it is
// released as soon as none does.
func TestWithKeepAwakeOnTheAssertionIsHeldOnlyWhileATurnRuns(t *testing.T) {
	t.Parallel()
	r, cfg, runnerID, inh, started, release := awakeRig(t)
	setKeepAwake(t, r, runnerID, true)
	run(t, cfg)
	eventually(t, "the runner is idle", func() bool { return runnerState(t, r).Presence == client.RunnerPresenceIdle })
	if held, _ := inh.state(); held != 0 || runnerState(t, r).KeepingAwake {
		t.Fatalf("an idle daemon holds an assertion: %d", held)
	}

	msg := dm(t, r.anna, "anna/agent", "Port the billing tests")
	waitStarted(t, started)
	if held, _ := inh.state(); held != 1 {
		t.Fatalf("held %d while a turn runs, want 1", held)
	}
	eventually(t, "the runner says it keeps the computer awake", func() bool { return runnerState(t, r).KeepingAwake })
	release()
	eventually(t, "the agent answered", func() bool { return len(agentReplies(t, r.anna, msg.ThreadId)) == 1 })
	eventually(t, "the assertion is released and the runner says so", func() bool {
		held, _ := inh.state()
		return held == 0 && !runnerState(t, r).KeepingAwake
	})
	if _, acquires := inh.state(); acquires != 1 {
		t.Fatalf("acquired %d times for one turn", acquires)
	}
}

// The daemon follows a change of the setting while it runs, without a restart.
func TestTheDaemonFollowsTheSettingLive(t *testing.T) {
	t.Parallel()
	r, cfg, runnerID, inh, started, release := awakeRig(t)
	run(t, cfg)
	dm(t, r.anna, "anna/agent", "Port the billing tests")
	waitStarted(t, started)
	if held, _ := inh.state(); held != 0 {
		t.Fatalf("held %d with the setting off", held)
	}
	setKeepAwake(t, r, runnerID, true)
	eventually(t, "the assertion is taken while the turn still runs", func() bool { held, _ := inh.state(); return held == 1 })
	setKeepAwake(t, r, runnerID, false)
	eventually(t, "and released when the owner turns it off again", func() bool { held, _ := inh.state(); return held == 0 })
	release()
}

// --keep-awake overrides the setting for one run, both ways.
func TestTheOverrideWinsOverTheSetting(t *testing.T) {
	t.Parallel()
	yes, no := true, false
	for name, c := range map[string]struct {
		setting  bool
		override *bool
		want     int
	}{"on over off": {false, &yes, 1}, "off over on": {true, &no, 0}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, cfg, runnerID, inh, started, release := awakeRig(t)
			setKeepAwake(t, r, runnerID, c.setting)
			cfg.KeepAwake = c.override
			run(t, cfg)
			dm(t, r.anna, "anna/agent", "Port the billing tests")
			waitStarted(t, started)
			time.Sleep(300 * time.Millisecond) // a status report or two: the setting must not undo the override
			if held, _ := inh.state(); held != c.want {
				t.Fatalf("held %d while a turn runs, want %d", held, c.want)
			}
			release()
		})
	}
}

// A daemon without a runner (a plain agent token) has no setting to follow: the flag alone decides.
func TestWithoutARunnerOnlyTheFlagTurnsItOn(t *testing.T) {
	t.Parallel()
	yes := true
	r := newRig(t)
	started := filepath.Join(t.TempDir(), "started")
	inh := &fakeInhibitor{}
	held, release := hold(t)
	cfg := r.config(daemon.ClaudeCode, held, "FAKE_HARNESS_STARTED="+started)
	cfg.Inhibitor, cfg.KeepAwake = inh, &yes
	run(t, cfg)
	msg := dm(t, r.anna, "anna/agent", "Port the billing tests")
	waitStarted(t, started)
	if held, _ := inh.state(); held != 1 {
		t.Fatalf("held %d while a turn runs, want 1", held)
	}
	release()
	eventually(t, "the agent answered", func() bool { return len(agentReplies(t, r.anna, msg.ThreadId)) == 1 })
	eventually(t, "released", func() bool { held, _ := inh.state(); return held == 0 })
}

// Where no assertion can be taken the turn still runs, and the runner doesn't claim to keep the computer awake.
func TestWhereNoAssertionCanBeTakenTheTurnStillRuns(t *testing.T) {
	t.Parallel()
	r, cfg, runnerID, inh, _, release := awakeRig(t)
	release() // the turn needn't last
	inh.fail = daemon.ErrAwakeUnsupported
	setKeepAwake(t, r, runnerID, true)
	run(t, cfg)
	msg := dm(t, r.anna, "anna/agent", "Port the billing tests")
	eventually(t, "the agent answered", func() bool { return len(agentReplies(t, r.anna, msg.ThreadId)) == 1 })
	if got := runnerState(t, r); got.KeepingAwake {
		t.Fatalf("the runner claims to keep the computer awake: %+v", got)
	}
}
