package store

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// Projector keeps thread_sessions in step with the log (in the command's transaction).
type Projector struct{}

var _ eventstore.Projector = Projector{}

// Name implements eventstore.Projector.
func (Projector) Name() string { return "sessions" }

// Project implements eventstore.Projector.
func (Projector) Project(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) error {
	q := New(tx)
	switch e.Type {
	case domain.TypeSessionStarted:
		var ev domain.SessionStarted
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.InsertSession(ctx, InsertSessionParams{
			ID: ev.SessionID, AgentID: ev.AgentID, ThreadID: ev.ThreadID, Harness: ev.Harness, ResumeID: ev.ResumeID,
			Mode: ev.Mode, Holder: &ev.Holder, HeldUntil: &ev.HeldUntil, CreatedAt: e.OccurredAt, Seq: e.Seq,
			Repo: optional(ev.Repo), RunnerID: optional(ev.RunnerID),
		})
	case domain.TypeSessionHeld:
		var ev domain.SessionHeld
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetHeld(ctx, SetHeldParams{ID: ev.SessionID, Holder: &ev.Holder, HeldUntil: &ev.HeldUntil, State: ev.State, Note: optional(ev.Note), UpdatedAt: e.OccurredAt, HoldSeq: e.Seq})
	case domain.TypeSessionReleased:
		var ev domain.SessionReleased
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetReleased(ctx, SetReleasedParams{ID: ev.SessionID, State: ev.State, UpdatedAt: e.OccurredAt, EndReason: optional(ev.Reason)})
	case domain.TypeSessionUsageReported:
		var ev domain.SessionUsageReported
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.InsertUsage(ctx, InsertUsageParams{
			Seq: e.Seq, SessionID: ev.SessionID, AgentID: ev.AgentID, ThreadID: ev.ThreadID, Harness: ev.Harness,
			SwarmID: optional(ev.SwarmID), Model: optional(ev.Model), InputTokens: ev.InputTokens, OutputTokens: ev.OutputTokens,
			CacheReadTokens: ev.CacheReadTokens, CacheWriteTokens: ev.CacheWriteTokens, CostUsd: ev.CostUSD, At: e.OccurredAt,
		})
	case domain.TypeSessionActedBeforeSaying:
		var ev domain.SessionActedBeforeSaying
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.NoteActedBeforeSaying(ctx, NoteActedBeforeSayingParams{ID: ev.SessionID, ActedBeforeSayingTool: &ev.Tool})
	case domain.TypeRunnerViewRequested:
		var ev domain.RunnerViewRequested
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.InsertViewRequest(ctx, InsertViewRequestParams{
			ID: ev.RequestID, SessionID: ev.SessionID, ThreadID: ev.ThreadID, AgentID: ev.AgentID, RunnerID: ev.RunnerID,
			OwnerID: ev.OwnerID, Viewer: ev.Viewer, RequestedAt: e.OccurredAt, Seq: e.Seq,
		})
	case domain.TypeRunnerViewAnswered:
		var ev domain.RunnerViewAnswered
		if err := e.Decode(&ev); err != nil {
			return err
		}
		state := domain.ViewOpened
		if ev.Result == domain.AnswerFailed {
			state = domain.ViewFailed
		}
		return q.SetViewAnswered(ctx, SetViewAnsweredParams{ID: ev.RequestID, State: state, Notice: ev.Notice, AnsweredAt: &e.OccurredAt})
	case domain.TypeSessionStopRequested:
		var ev domain.SessionStopRequested
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetStopRequested(ctx, SetStopRequestedParams{ID: ev.SessionID, StopRequestedAt: &e.OccurredAt})
	}
	return nil
}

// Reset implements eventstore.Projector.
func (Projector) Reset(ctx context.Context, tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, `DELETE FROM session_usage`); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM session_view_requests`); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `DELETE FROM thread_sessions`)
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
