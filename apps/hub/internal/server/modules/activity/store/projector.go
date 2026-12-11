// Package store keeps the activity read model (#279): what each agent is doing in each thread.
package store

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/activity/domain"
	asksevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/events"
	extensionsevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/events"
	messagingevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/events"
	sessionsevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/events"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// Constants of the wake decision and the session states the projector matches on.
const (
	modeTalk             = "talk"
	decisionAuto         = "auto"
	decisionAskOwner     = "ask_owner"
	reasonNoRunner       = "no_runner"
	agentIDPrefix        = "agt_"
	releasedStateEnded   = "ended"
	releasedStateIdleStr = "idle"
)

// Projector keeps thread_agent_activity in step with the log (in the command's transaction). Only a wake in talk
// mode shows: work mode is a handoff, which has its own card.
type Projector struct{ router *eventstore.Router[*Queries] }

var _ eventstore.Projector = Projector{}

// Name implements eventstore.Projector.
func (Projector) Name() string { return "activity" }

// NewProjector registers one handler per event type it projects.
func NewProjector() Projector {
	r := eventstore.NewRouter(func(tx pgx.Tx) *Queries { return New(tx) })
	eventstore.On(r, asksevents.TypeWakeRequested, onWakeRequested)
	eventstore.On(r, asksevents.TypeWakeAsked, onWakeAsked)
	// Answered, expired and cancelled all carry ask_id; only an answer can approve.
	eventstore.On(r, asksevents.TypeAskAnswered, onAskEnded)
	eventstore.On(r, asksevents.TypeAskExpired, onAskEnded)
	eventstore.On(r, asksevents.TypeAskCancelled, onAskEnded)
	eventstore.On(r, sessionsevents.TypeSessionStarted, onSessionStarted)
	eventstore.On(r, sessionsevents.TypeSessionHeld, onSessionHeld)
	eventstore.On(r, sessionsevents.TypeSessionReleased, onSessionReleased)
	eventstore.On(r, messagingevents.TypeMessagePosted, onMessagePosted)
	// A command run for the agent in a thread (ADR-0038): it waits for its runner like a wake, and a run that ended without
	// a session ever starting says so.
	eventstore.On(r, extensionsevents.TypeCommandInvoked, onCommandInvoked)
	eventstore.On(r, extensionsevents.TypeCommandFinished, onCommandFinished)
	return Projector{router: r}
}

// Project implements eventstore.Projector.
func (p Projector) Project(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) error {
	return p.router.Project(ctx, tx, e)
}

// set records what the agent is doing in the thread, as of this event.
func set(ctx context.Context, q *Queries, e eventstore.Recorded, threadID, agentID, state string, offline bool, askID, requestID *string) error {
	return q.SetActivity(ctx, SetActivityParams{
		ThreadID: threadID, AgentID: agentID, State: state, RunnerOffline: offline, AskID: askID, RequestID: requestID,
		Since: e.OccurredAt, ChangedBy: e.ID,
	})
}

func onWakeRequested(ctx context.Context, q *Queries, e eventstore.Recorded, ev asksevents.WakeRequested) error {
	if ev.Mode != modeTalk || ev.ThreadID == "" {
		return nil
	}
	if ev.Decision == decisionAuto && ev.MessageID != "" {
		// The agent's turn in this thread runs: the message waits for the next one, and the state stays (#367).
		row, err := q.ActivityOf(ctx, ActivityOfParams{ThreadID: ev.ThreadID, AgentID: ev.AgentID})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err == nil && domain.HoldsAWake(row.State) {
			_, err := q.QueueMessage(ctx, QueueMessageParams{ThreadID: ev.ThreadID, AgentID: ev.AgentID, MessageID: ev.MessageID, ChangedBy: e.ID})
			return err
		}
	}
	switch {
	case ev.Decision == decisionAuto:
		return set(ctx, q, e, ev.ThreadID, ev.AgentID, domain.StateQueued, ev.RunnerOffline, nil, &ev.RequestID)
	case ev.Decision == decisionAskOwner && ev.Reason == reasonNoRunner:
		// No runner to act on an ask yet (#167): it waits for one, and the owner isn't asked.
		return set(ctx, q, e, ev.ThreadID, ev.AgentID, domain.StateQueued, true, nil, &ev.RequestID)
	case ev.Decision == decisionAskOwner:
		return set(ctx, q, e, ev.ThreadID, ev.AgentID, domain.StateNeedsApproval, false, optional(ev.AskID), &ev.RequestID)
	}
	// Denied: the thread says so itself, with a notice.
	return nil
}

func onWakeAsked(ctx context.Context, q *Queries, e eventstore.Recorded, ev asksevents.WakeAsked) error {
	rows, err := q.ActivityOfRequest(ctx, &ev.RequestID)
	if err != nil {
		return err
	}
	for _, r := range rows {
		if err := set(ctx, q, e, r.ThreadID, r.AgentID, domain.StateNeedsApproval, false, &ev.AskID, r.RequestID); err != nil {
			return err
		}
	}
	return nil
}

// onAskEnded handles an ask answered, expired or cancelled; all three payloads carry ask_id.
func onAskEnded(ctx context.Context, q *Queries, e eventstore.Recorded, ev asksevents.AskAnswered) error {
	rows, err := q.ActivityOfAsk(ctx, &ev.AskID)
	if err != nil {
		return err
	}
	for _, r := range rows {
		if r.State != domain.StateNeedsApproval {
			continue
		}
		if e.Type == asksevents.TypeAskAnswered && domain.ApprovesWake(ev.Answer) {
			err = set(ctx, q, e, r.ThreadID, r.AgentID, domain.StateQueued, false, nil, r.RequestID)
		} else {
			err = set(ctx, q, e, r.ThreadID, r.AgentID, domain.StateIdle, false, nil, nil)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func onSessionStarted(ctx context.Context, q *Queries, e eventstore.Recorded, ev sessionsevents.SessionStarted) error {
	if err := q.BindSession(ctx, BindSessionParams{SessionID: ev.SessionID, ThreadID: ev.ThreadID, AgentID: ev.AgentID}); err != nil {
		return err
	}
	return set(ctx, q, e, ev.ThreadID, ev.AgentID, domain.StateStarting, false, nil, nil)
}

func onSessionHeld(ctx context.Context, q *Queries, e eventstore.Recorded, ev sessionsevents.SessionHeld) error {
	return onSession(ctx, q, ev.SessionID, func(b ThreadActivitySession) error {
		return set(ctx, q, e, b.ThreadID, b.AgentID, domain.OfSession(ev.State), false, nil, nil)
	})
}

func onSessionReleased(ctx context.Context, q *Queries, e eventstore.Recorded, ev sessionsevents.SessionReleased) error {
	return onSession(ctx, q, ev.SessionID, func(b ThreadActivitySession) error {
		state := domain.StateIdle
		if ev.Reason == domain.ReasonTurnFailed {
			state = domain.StateFailed
		}
		return set(ctx, q, e, b.ThreadID, b.AgentID, state, false, nil, nil)
	})
}

func onMessagePosted(ctx context.Context, q *Queries, e eventstore.Recorded, ev messagingevents.MessagePosted) error {
	if !strings.HasPrefix(ev.AuthorID, agentIDPrefix) {
		return nil
	}
	row, err := q.ActivityOf(ctx, ActivityOfParams{ThreadID: ev.ThreadID, AgentID: ev.AuthorID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if domain.ClearedByReply(row.State) {
		return set(ctx, q, e, row.ThreadID, row.AgentID, domain.StateIdle, false, nil, nil)
	}
	// A reply in a turn that goes on answers what waited for it (#367).
	if len(row.QueuedMessageIds) > 0 {
		return q.ClearQueued(ctx, ClearQueuedParams{ThreadID: row.ThreadID, AgentID: row.AgentID, ChangedBy: e.ID})
	}
	return nil
}

// onCommandInvoked queues the agent in the thread the command runs in, unless a turn of it runs: the command waits behind it.
func onCommandInvoked(ctx context.Context, q *Queries, e eventstore.Recorded, ev extensionsevents.CommandInvoked) error {
	if ev.ThreadID == "" {
		return nil
	}
	row, err := q.ActivityOf(ctx, ActivityOfParams{ThreadID: ev.ThreadID, AgentID: ev.AgentID})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if err == nil && domain.HoldsAWake(row.State) {
		return nil
	}
	return set(ctx, q, e, ev.ThreadID, ev.AgentID, domain.StateQueued, ev.RunnerOffline, nil, nil)
}

// onCommandFinished ends the queued state of a command that never got a session (its prompt was missing, say): failed says so,
// done leaves nothing going on. A run that had a session is ended by the session's own release.
func onCommandFinished(ctx context.Context, q *Queries, e eventstore.Recorded, ev extensionsevents.CommandFinished) error {
	if ev.ThreadID == "" {
		return nil
	}
	row, err := q.ActivityOf(ctx, ActivityOfParams{ThreadID: ev.ThreadID, AgentID: ev.AgentID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if row.State != domain.StateQueued {
		return nil
	}
	state := domain.StateIdle
	if ev.State == "failed" {
		state = domain.StateFailed
	}
	return set(ctx, q, e, ev.ThreadID, ev.AgentID, state, false, nil, nil)
}

// onSession runs f for the thread a session answers; a session from before the activity read model is skipped.
func onSession(ctx context.Context, q *Queries, sessionID string, f func(ThreadActivitySession) error) error {
	b, err := q.SessionBinding(ctx, sessionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return f(b)
}

// Reset implements eventstore.Projector.
func (Projector) Reset(ctx context.Context, tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, `DELETE FROM thread_agent_activity`); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `DELETE FROM thread_activity_sessions`)
	return err
}

// Projectors is everything this module projects.
func Projectors() []eventstore.Projector { return []eventstore.Projector{NewProjector()} }

// optional is nil for "": a column that is null when the event didn't say.
func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
