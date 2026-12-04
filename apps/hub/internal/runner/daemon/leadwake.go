package daemon

import (
	"context"
	"log/slog"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Waking the lead (#195, daemon only: no hub event, wake reason or inbox kind). When a sub-agent this daemon ran ends
// done or failed, the lead of its swarm gets a work-mode turn in its own thread, with the swarm's own key in a new
// window. Only swarms an owner work-mode turn of this daemon started are tracked (their raw key is kept, see
// swarmkeys.go), so a talk turn, a handoff's work, a sub-agent or a forged key can't cause one, and a stopped swarm
// wakes nobody. The turn goes through the lead thread's queue, so it never runs next to another turn of that thread.

const leadWakePrefix = "lead-wake:"

// leadWakeHash is the key hash of the swarm a queued item wakes the lead of. Hub inbox items never have this prefix.
func leadWakeHash(itemID string) (string, bool) { return strings.CutPrefix(itemID, leadWakePrefix) }

// wakeLead queues a lead wake for the swarm, unless it isn't at work, isn't one this daemon's owner work-mode turn
// started, or one is already waiting.
func (d *Daemon) wakeLead(ctx context.Context, swarmID, hash string, log *slog.Logger) {
	d.mu.Lock()
	e, ok := d.swarmKeys[hash]
	d.mu.Unlock()
	if !ok || e.Key == "" || e.LeadThread == "" {
		return
	}
	resp, err := d.cfg.API.GetSwarmWithResponse(ctx, swarmID, &client.GetSwarmParams{})
	if err != nil || resp.JSON200 == nil || resp.JSON200.State != client.SwarmStateWorking {
		return // stopped: nobody to wake
	}
	d.mu.Lock()
	waiting := d.leadWakes[hash]
	d.leadWakes[hash] = true
	d.mu.Unlock()
	if waiting {
		return
	}
	log.InfoContext(ctx, "waking the lead", "lead_thread", e.LeadThread)
	d.enqueue(ctx, client.InboxItem{Id: leadWakePrefix + hash, ThreadId: e.LeadThread, ChannelId: e.LeadSpace})
}

// leadWakeTurn runs the queued lead wakes of a thread as one turn. The wake isn't an inbox item: there is nothing to
// complete on the hub, and a failed or busy turn isn't retried (the next sub-agent to end wakes the lead again).
func (d *Daemon) leadWakeTurn(ctx context.Context, threadID string, items []client.InboxItem) {
	d.countTurn(1)
	res, err := d.runTurn(ctx, threadID, items[len(items)-1], client.WakeModeWork, false)
	d.countTurn(-1)
	if ctx.Err() == nil {
		d.cleanWorktrees(ctx)
		if res == turnFailed || res == turnBusy {
			d.log.WarnContext(ctx, "the lead wake didn't run; the next sub-agent that ends wakes the lead again", "thread", threadID, "error", err)
		}
	}
	for _, it := range items {
		d.settle(it.Id)
	}
}
