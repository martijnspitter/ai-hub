package daemon

import (
	"context"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// endIdleSessions ends the sessions this daemon's runner started that have sat idle past FreshFor (#286): it will never
// resume them (the next turn of their thread starts a new session), so the hub shouldn't show them as resumable. It is
// the same point at which worktree clean-up treats them as no longer live (liveThreads). Only sessions of this runner,
// since its harness holds the session on its own disk; the hub's own timer covers runners that are off or gone. Sessions
// someone holds, and any session within FreshFor, are left alone. Failures are logged and retried at the next sweep.
func (d *Daemon) endIdleSessions(ctx context.Context) {
	reason := client.ThreadSessionEndReasonIdleTimeout
	limit := 100
	var after *string
	var ended int
	for ctx.Err() == nil {
		resp, err := d.cfg.API.ListThreadSessionsWithResponse(ctx, &client.ListThreadSessionsParams{Limit: &limit, After: after})
		if err != nil {
			d.log.WarnContext(ctx, "couldn't list sessions to end the idle ones", "error", err)
			return
		}
		if resp.JSON200 == nil {
			d.log.WarnContext(ctx, "couldn't list sessions to end the idle ones", "error", problemError("list_thread_sessions", resp.StatusCode(), resp.ApplicationproblemJSONDefault))
			return
		}
		for _, s := range resp.JSON200.Data {
			if !d.endsIdle(s) {
				continue
			}
			d.log.InfoContext(ctx, "ending a session that sat idle past the point it would be resumed", "session", s.Id, "thread", s.ThreadId,
				"idle_for", d.now().Sub(s.UpdatedAt).Round(time.Minute).String(), "fresh_for", d.cfg.FreshFor.String())
			d.releaseWithReason(s.Id, client.ReleaseThreadSessionStateEnded, &reason)
			ended++
		}
		if resp.JSON200.NextCursor == nil || *resp.JSON200.NextCursor == "" {
			break
		}
		after = resp.JSON200.NextCursor
	}
	if ended > 0 {
		d.log.InfoContext(ctx, "ended idle sessions", "count", ended)
	}
}

// endsIdle reports whether this daemon ends s: idle past FreshFor, nobody holds it, and its own runner started it (a
// daemon on a plain agent token only the sessions that no runner started).
func (d *Daemon) endsIdle(s client.ThreadSession) bool {
	if s.State != client.ThreadSessionStateIdle || s.Holder != nil || d.now().Sub(s.UpdatedAt) < d.cfg.FreshFor {
		return false
	}
	if s.RunnerId == nil {
		return d.cfg.RunnerID == ""
	}
	return *s.RunnerId == d.cfg.RunnerID
}

// sweepIdleSessions ends idle sessions every IdleSweep until ctx is cancelled.
func (d *Daemon) sweepIdleSessions(ctx context.Context) {
	tick := time.NewTicker(d.cfg.IdleSweep)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			d.endIdleSessions(ctx)
		}
	}
}
