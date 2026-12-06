// Package store keeps the activity read model (#279): what each agent is doing in each thread.
package store

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/activity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// Other modules' events; their payloads are the contract read here.
const (
	typeWakeRequested    = "wake.requested"
	typeWakeAsked        = "wake.asked"
	typeAskAnswered      = "ask.answered"
	typeAskExpired       = "ask.expired"
	typeAskCancelled     = "ask.cancelled"
	typeSessionStarted   = "thread_session.started"
	typeSessionHeld      = "thread_session.held"
	typeSessionReleased  = "thread_session.released"
	typeMessagePosted    = "message.posted"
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
	case typeWakeRequested:
		var ev struct {
			RequestID     string `json:"request_id"`
			AgentID       string `json:"agent_id"`
			Mode          string `json:"mode"`
			Decision      string `json:"decision"`
			Reason        string `json:"reason"`
			AskID         string `json:"ask_id"`
			ThreadID      string `json:"thread_id"`
			RunnerOffline bool   `json:"runner_offline"`
			MessageID     string `json:"message_id"`
		}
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
	case typeWakeAsked:
		var ev struct {
			RequestID string `json:"request_id"`
			AskID     string `json:"ask_id"`
		}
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
	case typeAskAnswered, typeAskExpired, typeAskCancelled:
		var ev struct {
			AskID  string `json:"ask_id"`
			Answer string `json:"answer"`
		}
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
			if e.Type == typeAskAnswered && domain.ApprovesWake(ev.Answer) {
				err = set(r.ThreadID, r.AgentID, domain.StateQueued, false, nil, r.RequestID)
			} else {
				err = set(r.ThreadID, r.AgentID, domain.StateIdle, false, nil, nil)
			}
			if err != nil {
				return err
			}
		}
		return nil
	case typeSessionStarted:
		var ev struct {
			SessionID string `json:"session_id"`
			AgentID   string `json:"agent_id"`
			ThreadID  string `json:"thread_id"`
		}
		if err := e.Decode(&ev); err != nil {
			return err
		}
		if err := q.BindSession(ctx, BindSessionParams{SessionID: ev.SessionID, ThreadID: ev.ThreadID, AgentID: ev.AgentID}); err != nil {
			return err
		}
		return set(ev.ThreadID, ev.AgentID, domain.StateStarting, false, nil, nil)
	case typeSessionHeld:
		var ev struct {
			SessionID string `json:"session_id"`
			State     string `json:"state"`
		}
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return onSession(ctx, q, ev.SessionID, func(b ThreadActivitySession) error {
			return set(b.ThreadID, b.AgentID, domain.OfSession(ev.State), false, nil, nil)
		})
	case typeSessionReleased:
		var ev struct {
			SessionID string `json:"session_id"`
			Reason    string `json:"reason"`
		}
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
	case typeMessagePosted:
		var ev struct {
			ThreadID string `json:"thread_id"`
			AuthorID string `json:"author_id"`
		}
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
