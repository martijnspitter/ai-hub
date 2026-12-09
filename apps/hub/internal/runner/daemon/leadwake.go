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

// pendingWake is what the lead of a swarm hasn't been told yet: the sub-agents of its swarm that ended.
type pendingWake struct {
	Swarm string
	Ended []EndedSubAgent
}

// wakeLead queues a lead wake for the swarm, unless it isn't at work, isn't one this daemon's owner work-mode turn
// started, or one is already waiting. The sub-agent that ended is remembered either way, so the wake can name it.
func (d *Daemon) wakeLead(ctx context.Context, swarmID, hash string, end EndedSubAgent, log *slog.Logger) {
	e, ok := d.keys.entry(hash)
	if !ok || e.Key == "" || e.LeadThread == "" {
		return
	}
	resp, err := d.cfg.API.GetSwarmWithResponse(ctx, swarmID, &client.GetSwarmParams{})
	if err != nil || resp.JSON200 == nil || resp.JSON200.State != client.SwarmStateWorking {
		return // stopped: nobody to wake
	}
	d.mu.Lock()
	p := d.leadEnded[hash]
	p.Swarm = swarmID
	p.Ended = append(p.Ended, end)
	d.leadEnded[hash] = p
	waiting := d.leadWakes[hash]
	d.leadWakes[hash] = true
	d.mu.Unlock()
	if waiting {
		return
	}
	log.InfoContext(ctx, "waking the lead", "lead_thread", e.LeadThread)
	d.enqueue(ctx, client.InboxItem{Id: leadWakePrefix + hash, ThreadId: e.LeadThread, ChannelId: e.LeadSpace})
}

// howEnded is how a sub-agent that ended done or failed ended, for the lead's wake: "asked" when it ended its turn on
// a question (the last message of its thread ends with a question mark), which is how it asks its lead for an answer.
func (d *Daemon) howEnded(ctx context.Context, threadID string, state client.SubAgentEndState) string {
	if state != client.SubAgentEndStateDone {
		return string(state)
	}
	var last string
	var after *client.After
	for page := 0; page < 10; page++ {
		limit := 100
		resp, err := d.cfg.API.GetThreadWithResponse(ctx, threadID, &client.GetThreadParams{After: after, Limit: &limit})
		if err != nil || resp.JSON200 == nil {
			break
		}
		if n := len(resp.JSON200.Messages); n > 0 {
			last = resp.JSON200.Messages[n-1].Body
		}
		if resp.JSON200.NextCursor == nil {
			break
		}
		after = resp.JSON200.NextCursor
	}
	if strings.HasSuffix(strings.TrimSpace(last), "?") {
		return "asked"
	}
	return string(state)
}

// leadWakeTurn runs the queued lead wakes of a thread as one turn. The wake isn't an inbox item: there is nothing to
// complete on the hub. A turn that fails, or finds the session held elsewhere, is tried again (at most MaxAttempts
// times in a row, with a growing pause), so a crash on the last wake can't stall a swarm.
func (d *Daemon) leadWakeTurn(ctx context.Context, threadID string, items []client.InboxItem) {
	hash, _ := leadWakeHash(items[len(items)-1].Id)
	d.mu.Lock()
	p := d.leadEnded[hash]
	delete(d.leadEnded, hash)
	d.wakeTold[threadID] = p
	d.mu.Unlock()
	d.countTurn(1)
	res, err := d.runTurn(ctx, threadID, items, client.WakeModeWork, false)
	for res == turnFailed && d.lostConnection(ctx, err) {
		// The hub went away: the wake is kept until it is back, and not a failed attempt (#572, as in #340).
		d.log.WarnContext(ctx, "the lead wake failed because the hub is unreachable; waiting for it", "thread", threadID, "error", err)
		if d.connWait(ctx, classLead, nil) != nil {
			break
		}
		res, err = d.runTurn(ctx, threadID, items, client.WakeModeWork, false)
	}
	d.countTurn(-1)
	d.mu.Lock()
	delete(d.wakeTold, threadID)
	d.mu.Unlock()
	if ctx.Err() == nil {
		d.cleanWorktrees(ctx)
		if res == turnFailed || res == turnBusy {
			d.retryLeadWake(ctx, threadID, hash, p, err)
		} else {
			d.mu.Lock()
			delete(d.leadFails, hash)
			d.mu.Unlock()
		}
	}
	for _, it := range items {
		d.settle(it.Id)
	}
}

// retryLeadWake keeps what the lead wasn't told and wakes it again after a pause, up to MaxAttempts failed wakes in a
// row; after that the next sub-agent that ends wakes it (with all that is still untold).
func (d *Daemon) retryLeadWake(ctx context.Context, threadID, hash string, told pendingWake, cause error) {
	d.mu.Lock()
	cur := d.leadEnded[hash]
	cur.Swarm = told.Swarm
	cur.Ended = append(append([]EndedSubAgent{}, told.Ended...), cur.Ended...)
	d.leadEnded[hash] = cur
	d.leadFails[hash]++
	n := d.leadFails[hash]
	if n >= d.cfg.MaxAttempts {
		delete(d.leadFails, hash)
		d.mu.Unlock()
		d.log.ErrorContext(ctx, "giving up on waking the lead after failed turns; the next sub-agent that ends wakes it again", "thread", threadID, "attempts", n, "error", cause)
		return
	}
	d.mu.Unlock()
	pause := d.cfg.LeadWakeBackoff << (n - 1)
	d.log.WarnContext(ctx, "the lead wake didn't run; trying again", "thread", threadID, "attempt", n, "in", pause, "error", cause)
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		sleep(ctx, pause)
		if ctx.Err() != nil {
			return
		}
		e, ok := d.keys.entry(hash)
		d.mu.Lock()
		again := ok && e.Key != "" && e.LeadThread == threadID && len(d.leadEnded[hash].Ended) > 0 && !d.leadWakes[hash]
		if again {
			d.leadWakes[hash] = true
		}
		d.mu.Unlock()
		if again {
			d.enqueue(ctx, client.InboxItem{Id: leadWakePrefix + hash, ThreadId: threadID, ChannelId: e.LeadSpace})
		}
	}()
}
