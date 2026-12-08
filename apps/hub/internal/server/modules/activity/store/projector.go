// Package store keeps the activity read model (#279): what each agent is doing in each thread.
package store

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/activity/domain"
	asksevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/events"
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
type Projector struct{}

var _ eventstore.Projector = Projector{}

// Name implements eventstore.Projector.
func (Projector) Name() string { return "activity" }

// Project implements eventstore.Projector.
func (Projector) Project(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) error {
	q := New(tx)
	set := func(threadID, agentID, state string, offline bool, askID, requestID *string) error {
		return q.SetActivity(ctx, SetActivityParams{
			ThreadID: threadID, AgentID: agentID, State: state, RunnerOffline: offline, AskID: askID, RequestID: requestID,
			Since: e.OccurredAt, ChangedBy: e.ID,
		})
	}
	switch e.Type {
	case asksevents.TypeWakeRequested:
		var ev asksevents.WakeRequested
		if err := e.Decode(&ev); err != nil {
			return err
		}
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
			return set(ev.ThreadID, ev.AgentID, domain.StateQueued, ev.RunnerOffline, nil, &ev.RequestID)
		case ev.Decision == decisionAskOwner && ev.Reason == reasonNoRunner:
			// No runner to act on an ask yet (#167): it waits for one, and the owner isn't asked.
			return set(ev.ThreadID, ev.AgentID, domain.StateQueued, true, nil, &ev.RequestID)
		case ev.Decision == decisionAskOwner:
			return set(ev.ThreadID, ev.AgentID, domain.StateNeedsApproval, false, optional(ev.AskID), &ev.RequestID)
		}
		// Denied: the thread says so itself, with a notice.
		return nil
	case asksevents.TypeWakeAsked:
		var ev asksevents.WakeAsked
		if err := e.Decode(&ev); err != nil {
			return err
		}
		rows, err := q.ActivityOfRequest(ctx, &ev.RequestID)
		if err != nil {
			return err
		}
		for _, r := range rows {
			if err := set(r.ThreadID, r.AgentID, domain.StateNeedsApproval, false, &ev.AskID, r.RequestID); err != nil {
				return err
			}
		}
		return nil
	case asksevents.TypeAskAnswered, asksevents.TypeAskExpired, asksevents.TypeAskCancelled:
		var ev asksevents.AskAnswered // answered, expired and cancelled all carry ask_id
		if err := e.Decode(&ev); err != nil {
			return err
		}
		rows, err := q.ActivityOfAsk(ctx, &ev.AskID)
		if err != nil {
			return err
		}
		for _, r := range rows {
			if r.State != domain.StateNeedsApproval {
				continue
			}
			if e.Type == asksevents.TypeAskAnswered && domain.ApprovesWake(ev.Answer) {
				err = set(r.ThreadID, r.AgentID, domain.StateQueued, false, nil, r.RequestID)
			} else {
				err = set(r.ThreadID, r.AgentID, domain.StateIdle, false, nil, nil)
			}
			if err != nil {
				return err
			}
		}
		return nil
	case sessionsevents.TypeSessionStarted:
		var ev sessionsevents.SessionStarted
		if err := e.Decode(&ev); err != nil {
			return err
		}
		if err := q.BindSession(ctx, BindSessionParams{SessionID: ev.SessionID, ThreadID: ev.ThreadID, AgentID: ev.AgentID}); err != nil {
			return err
		}
		return set(ev.ThreadID, ev.AgentID, domain.StateStarting, false, nil, nil)
	case sessionsevents.TypeSessionHeld:
		var ev sessionsevents.SessionHeld
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return onSession(ctx, q, ev.SessionID, func(b ThreadActivitySession) error {
			return set(b.ThreadID, b.AgentID, domain.OfSession(ev.State), false, nil, nil)
		})
	case sessionsevents.TypeSessionReleased:
		var ev sessionsevents.SessionReleased
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return onSession(ctx, q, ev.SessionID, func(b ThreadActivitySession) error {
			state := domain.StateIdle
			if ev.Reason == domain.ReasonTurnFailed {
				state = domain.StateFailed
			}
			return set(b.ThreadID, b.AgentID, state, false, nil, nil)
		})
	case messagingevents.TypeMessagePosted:
		var ev messagingevents.MessagePosted
		if err := e.Decode(&ev); err != nil {
			return err
		}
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
			return set(row.ThreadID, row.AgentID, domain.StateIdle, false, nil, nil)
		}
		// A reply in a turn that goes on answers what waited for it (#367).
		if len(row.QueuedMessageIds) > 0 {
			return q.ClearQueued(ctx, ClearQueuedParams{ThreadID: row.ThreadID, AgentID: row.AgentID, ChangedBy: e.ID})
		}
	}
	return nil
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
func Projectors() []eventstore.Projector { return []eventstore.Projector{Projector{}} }

// optional is nil for "": a column that is null when the event didn't say.
func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
