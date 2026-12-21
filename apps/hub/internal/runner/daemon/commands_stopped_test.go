package daemon_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// A daemon that stopped during a command's run (a crash, a laptop shut, a kill) leaves its invocation running. The next daemon
// on that runner ends it, failed, so the card offers Run again (#848).

const stoppedReason = "the daemon stopped during the run; run it again"

// took is a run the previous daemon process left behind: the invocation was taken (running) and nothing runs it.
func took(t *testing.T, api *client.ClientWithResponses, id string) {
	t.Helper()
	resp, err := api.StartCommandInvocationWithResponse(context.Background(), id, &client.StartCommandInvocationParams{IdempotencyKey: uuid.NewString()})
	if err != nil || resp.JSON200 == nil {
		t.Fatalf("start_command_invocation: %v %s", err, resp.Body)
	}
}

func runnerCommandConfig(t *testing.T, r rig, name string) daemon.Config {
	t.Helper()
	cfg, _ := runnerDaemon(t, r, name)
	cfg.SessionTokenDir = t.TempDir()
	cfg.CommandPoll = 50 * time.Millisecond
	dir := extensionFolderOnce(t)
	cfg.ExtensionDir = func(id string) (string, bool) { return dir, id == "acme-gate" }
	cfg.Home = r.workdir
	return cfg
}

func TestADaemonThatStoppedDuringARunEndsItFailedWhenItStartsAgain(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	createDev(t, r.anna)
	thread := channelThread(t, r.anna, "dev", "Is this needed?")
	linkGate(t, r.anna)
	laptop, desktop := runnerCommandConfig(t, r, "laptop"), runnerCommandConfig(t, r, "desktop")

	// Two runs were taken and never ended: one by this runner's previous process, one by the agent's other runner (still working).
	elsewhere := runCommandIn(t, r.anna, "gate", thread.ThreadId, map[string]string{"issue": "1"})
	took(t, desktop.API, elsewhere.Id)
	mine := runCommandIn(t, r.anna, "gate", thread.ThreadId, map[string]string{"issue": "2"})
	took(t, laptop.API, mine.Id)
	if got := invocationNow(t, r.agent, mine.Id); got.State != client.CommandInvocationStateRunning {
		t.Fatalf("before the daemon starts: %+v", got)
	}

	run(t, laptop)
	failed := waitInvocation(t, r.agent, mine.Id, client.CommandInvocationStateFailed)
	if failed.Reason == nil || *failed.Reason != stoppedReason {
		t.Fatalf("the reason: %+v", failed)
	}
	eventually(t, "the thread says so", func() bool {
		for _, b := range agentReplies(t, r.anna, thread.ThreadId) {
			if b == "I couldn't run `/acme-gate/gate`: "+stoppedReason+"." {
				return true
			}
		}
		return false
	})
	// The other runner's run is its own: it keeps running, and no turn ran for either.
	time.Sleep(300 * time.Millisecond)
	if got := invocationNow(t, r.agent, elsewhere.Id); got.State != client.CommandInvocationStateRunning {
		t.Fatalf("another runner's run: %+v", got)
	}
	if turns := turnsOf(t, r, laptop); len(turns) != 0 {
		t.Fatalf("turns: %+v", turns)
	}
}

// A run whose turn is still alive isn't ended: its session's hold is renewed by a process that is still working. Once the hold is
// gone nobody runs it, and the daemon ends it.
func TestADaemonLeavesARunWhoseTurnIsStillAlive(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	createDev(t, r.anna)
	thread := channelThread(t, r.anna, "dev", "Is this needed?")
	linkGate(t, r.anna)
	cfg := runnerCommandConfig(t, r, "laptop")
	inv := runCommandIn(t, r.anna, "gate", thread.ThreadId, map[string]string{"issue": "1"})
	took(t, cfg.API, inv.Id)
	hold := 300
	held, err := cfg.API.StartThreadSessionWithResponse(context.Background(), &client.StartThreadSessionParams{IdempotencyKey: uuid.NewString()},
		client.StartThreadSessionRequest{ThreadId: thread.ThreadId, Harness: "claude-code", ResumeId: uuid.NewString(), Holder: "hub-daemon@old/1-abcd", HoldSeconds: &hold})
	if err != nil || held.JSON201 == nil {
		t.Fatalf("start_thread_session: %v %s", err, held.Body)
	}

	run(t, cfg)
	time.Sleep(400 * time.Millisecond)
	if got := invocationNow(t, r.agent, inv.Id); got.State != client.CommandInvocationStateRunning {
		t.Fatalf("a run with a live turn: %+v", got)
	}
	released, err := cfg.API.ReleaseThreadSessionWithResponse(context.Background(), held.JSON201.Id, &client.ReleaseThreadSessionParams{IdempotencyKey: uuid.NewString()},
		client.ReleaseThreadSessionRequest{Holder: ptr("hub-daemon@old/1-abcd"), State: client.ReleaseThreadSessionStateEnded})
	if err != nil || released.JSON200 == nil {
		t.Fatalf("release_thread_session: %v %s", err, released.Body)
	}
	failed := waitInvocation(t, r.agent, inv.Id, client.CommandInvocationStateFailed)
	if failed.Reason == nil || !strings.Contains(*failed.Reason, "the daemon stopped during the run") {
		t.Fatalf("the reason: %+v", failed)
	}
}
