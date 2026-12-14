package daemon_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The owner stops a running turn: the daemon sees the request, stops the harness, ends the session and doesn't run
// the item again (#191).
func TestTheDaemonStopsARunningTurnTheOwnerStopped(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	cfg := r.config(daemon.ClaudeCode, "FAKE_HARNESS_SLEEP=5m")
	cfg.StopPoll = 100 * time.Millisecond
	run(t, cfg)

	own := dm(t, r.anna, "anna/agent", "Refactor the whole thing")
	var session client.ThreadSession
	eventually(t, "a turn runs", func() bool {
		held := sessions(t, r.anna, own.ThreadId, client.ThreadSessionStateWorking)
		if len(held) != 1 || held[0].Holder == nil {
			return false
		}
		session = held[0]
		return true
	})
	resp, _ := r.anna.StopThreadSessionWithResponse(context.Background(), session.Id, &client.StopThreadSessionParams{IdempotencyKey: uuid.NewString()})
	if resp.JSON200 == nil || !resp.JSON200.StopRequested {
		t.Fatalf("stop_thread_session: %d %s", resp.StatusCode(), resp.Body)
	}
	eventually(t, "the session ended", func() bool { return len(sessions(t, r.anna, own.ThreadId, client.ThreadSessionStateEnded)) == 1 })
	eventually(t, "the item is done", func() bool { return itemState(t, r.agent, own.Id) == client.InboxItemStateDone })
	if got := agentReplies(t, r.anna, own.ThreadId); len(got) != 0 {
		t.Fatalf("the stopped turn answered: %q", got)
	}
}

// The models come from the owner's swarm settings in the web; the daemon's flags are the default (#191).
func TestTheOwnersSwarmSettingsChooseTheModel(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	cfg := r.config(daemon.ClaudeCode)
	cfg.Model = "flag-model"
	run(t, cfg)

	first := dm(t, r.anna, "anna/agent", "First, on the flag's model")
	eventually(t, "the first turn ran", func() bool { return len(r.turnsIn(t, first.ThreadId)) == 1 })
	if args := waitFirst(t, "turnsIn", func() []Turn { return r.turnsIn(t, first.ThreadId) }).Args; !slices.Contains(args, "flag-model") {
		t.Fatalf("without settings the flag's model runs: %q", args)
	}

	model := "owner-model"
	if resp, _ := r.anna.SetSwarmSettingsWithResponse(context.Background(), &client.SetSwarmSettingsParams{IdempotencyKey: uuid.NewString()},
		client.SetSwarmSettingsRequest{Model: &model}); resp.JSON200 == nil {
		t.Fatalf("set_swarm_settings: %s", resp.Body)
	}
	second := dm(t, r.anna, "anna/agent", "Then, on the owner's")
	eventually(t, "the second turn ran", func() bool { return len(r.turnsIn(t, second.ThreadId)) == 1 })
	if args := waitFirst(t, "turnsIn", func() []Turn { return r.turnsIn(t, second.ThreadId) }).Args; !slices.Contains(args, "owner-model") || slices.Contains(args, "flag-model") {
		t.Fatalf("the owner's setting wins: %q", args)
	}
}
