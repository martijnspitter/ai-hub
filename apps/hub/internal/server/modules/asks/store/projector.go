package store

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/domain"
	messagingevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/events"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// messagingevents.TypeMessageDeleted is the messaging module's event: its payload's message_id is the contract the projector reads.

// Projector keeps asks, wake_requests, handoffs and agent_policies in step with the log (in the command's transaction).
type Projector struct{}

var _ eventstore.Projector = Projector{}

// Name implements eventstore.Projector.
func (Projector) Name() string { return "asks" }

// Project implements eventstore.Projector.
func (Projector) Project(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) error {
	q := New(tx)
	switch e.Type {
	case domain.TypeAskCreated:
		var ev domain.AskCreated
		if err := e.Decode(&ev); err != nil {
			return err
		}
		params := InsertAskParams{
			ID: ev.AskID, Kind: ev.Kind, Question: ev.Question, Options: nonNil(ev.Options), AskedBy: ev.AskedBy,
			AskedFor: nonNil(ev.AskedFor), MessageID: ev.MessageID, ThreadID: ev.ThreadID, SpaceID: ev.SpaceID,
			// The ask is as visible as its question, which was posted in the same command with the same scope.
			Scope: e.Scope, ExpiresAt: ev.ExpiresAt, CreatedAt: e.OccurredAt, Seq: e.Seq,
			Consequence: ev.Consequence, Irreversible: ev.Irreversible,
		}
		if w := ev.Wake; w != nil {
			params.WakeAgentID, params.WakeMode, params.WakeItemID = &w.AgentID, &w.Mode, &w.ItemID
			params.WakeThreadID, params.WakeTriggerAuthorID = &w.ThreadID, &w.TriggerAuthorID
		}
		return q.InsertAsk(ctx, params)
	case domain.TypeAskAnswered:
		var ev domain.AskAnswered
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetAskAnswered(ctx, SetAskAnsweredParams{ID: ev.AskID, Answer: &ev.Answer, AnsweredBy: &ev.AnsweredBy, AnsweredAt: &e.OccurredAt})
	case domain.TypeAskExpired:
		var ev domain.AskExpired
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetAskExpired(ctx, ev.AskID)
	case domain.TypeAskCancelled:
		var ev domain.AskCancelled
		if err := e.Decode(&ev); err != nil {
			return err
		}
		reason := ev.Reason
		if reason == "" {
			reason = domain.CancelQuestionDeleted // events from before #545 had no reason: it was the only one
		}
		return q.SetAskCancelled(ctx, SetAskCancelledParams{ID: ev.AskID, CancelReason: &reason})
	case messagingevents.TypeMessageDeleted:
		// An ask's question was deleted (#117): its copy of what the question said goes too, whatever its state.
		var ev struct {
			MessageID string `json:"message_id"`
		}
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.BlankAskQuestion(ctx, ev.MessageID)
	case domain.TypeWakeRequested:
		var ev domain.WakeRequested
		if err := e.Decode(&ev); err != nil {
			return err
		}
		var askID *string
		if ev.AskID != "" {
			askID = &ev.AskID
		}
		return q.InsertWakeRequest(ctx, InsertWakeRequestParams{
			ID: ev.RequestID, AgentID: ev.AgentID, ItemID: ev.ItemID, Mode: ev.Mode, Decision: ev.Decision, Reason: ev.Reason,
			AskID: askID, MessageID: ev.MessageID, ThreadID: ev.ThreadID, SpaceID: ev.SpaceID, TriggerAuthorID: ev.TriggerAuthorID,
			CreatedAt: e.OccurredAt,
		})
	case domain.TypeWakeAsked:
		// The decision that waited for a runner (#167) got its wake ask.
		var ev domain.WakeAsked
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetWakeAsked(ctx, SetWakeAskedParams{ID: ev.RequestID, AskID: &ev.AskID})
	case domain.TypeGrantCreated:
		var ev domain.GrantCreated
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.InsertGrant(ctx, InsertGrantParams{
			ID: ev.GrantID, AgentID: ev.AgentID, OwnerID: ev.OwnerID, ThreadID: ev.ThreadID, SenderID: ev.SenderID, AskID: ev.AskID,
			CreatedAt: e.OccurredAt, ExpiresAt: ev.ExpiresAt, Seq: e.Seq,
		})
	case domain.TypeGrantRevoked:
		var ev domain.GrantRevoked
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetGrantRevoked(ctx, SetGrantRevokedParams{ID: ev.GrantID, RevokedAt: &e.OccurredAt})
	case domain.TypeHandoffRequested:
		var ev domain.HandoffRequestedEvent
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.InsertHandoff(ctx, InsertHandoffParams{
			ID: ev.HandoffID, RequesterID: ev.RequesterID, AgentID: ev.AgentID, OwnerID: ev.OwnerID, ThreadID: ev.ThreadID,
			SpaceID: ev.SpaceID, Repo: ev.Repo, What: ev.What, AskID: ev.AskID, CardMessageID: ev.CardMessageID, At: e.OccurredAt, Seq: e.Seq,
		})
	case domain.TypeHandoffAccepted:
		var ev domain.HandoffAcceptedEvent
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetHandoffAccepted(ctx, SetHandoffAcceptedParams{ID: ev.HandoffID, Mode: ev.Mode, Column3: ev.BriefMessageID, UpdatedAt: e.OccurredAt})
	case domain.TypeHandoffDeclined:
		var ev domain.HandoffDeclinedEvent
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetHandoffState(ctx, SetHandoffStateParams{ID: ev.HandoffID, State: domain.HandoffDeclined, UpdatedAt: e.OccurredAt})
	case domain.TypeHandoffWorking:
		var ev domain.HandoffWorkingEvent
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetHandoffState(ctx, SetHandoffStateParams{ID: ev.HandoffID, State: domain.HandoffWorking, UpdatedAt: e.OccurredAt})
	case domain.TypeHandoffFinished:
		var ev domain.HandoffFinishedEvent
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetHandoffFinished(ctx, SetHandoffFinishedParams{
			ID: ev.HandoffID, State: ev.Outcome, PrUrl: ev.PRURL, Summary: ev.Summary, UpdatedAt: e.OccurredAt,
		})
	case domain.TypeScopeRequested:
		var ev domain.ScopeRequested
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.InsertScopeRequest(ctx, InsertScopeRequestParams{
			ID: ev.RequestID, AgentID: ev.AgentID, OwnerID: ev.OwnerID, SessionID: ev.SessionID, RunnerID: ev.RunnerID,
			ThreadID: ev.ThreadID, HoldSeq: ev.HoldSeq, Kind: ev.Kind, Target: ev.Target, Duration: ev.Duration,
			TriggerActorIds: nonNil(ev.TriggerActorIDs), AskID: ev.AskID, At: e.OccurredAt, Seq: e.Seq,
		})
	case domain.TypeScopeGranted:
		var ev domain.ScopeGrantedEvent
		if err := e.Decode(&ev); err != nil {
			return err
		}
		if err := q.InsertScopeGrant(ctx, InsertScopeGrantParams{
			ID: ev.GrantID, RequestID: ev.RequestID, AgentID: ev.AgentID, OwnerID: ev.OwnerID, SessionID: ev.SessionID,
			RunnerID: ev.RunnerID, ThreadID: ev.ThreadID, HoldSeq: ev.HoldSeq, Kind: ev.Kind, Target: ev.Target, Duration: ev.Duration,
			CreatedAt: e.OccurredAt, ExpiresAt: ev.ExpiresAt, Seq: e.Seq,
		}); err != nil {
			return err
		}
		return q.SetScopeRequestState(ctx, SetScopeRequestStateParams{ID: ev.RequestID, State: domain.ScopeGranted, GrantedDuration: ev.Duration, UpdatedAt: e.OccurredAt})
	case domain.TypeScopeDenied:
		var ev domain.ScopeDeniedEvent
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetScopeRequestState(ctx, SetScopeRequestStateParams{ID: ev.RequestID, State: domain.ScopeDenied, UpdatedAt: e.OccurredAt})
	case domain.TypeScopeExpired:
		var ev domain.ScopeExpiredEvent
		if err := e.Decode(&ev); err != nil {
			return err
		}
		if err := q.RevokeScopeGrantOfRequest(ctx, RevokeScopeGrantOfRequestParams{RequestID: ev.RequestID, RevokedAt: &e.OccurredAt}); err != nil {
			return err
		}
		return q.SetScopeRequestStateKeepingGrant(ctx, SetScopeRequestStateKeepingGrantParams{ID: ev.RequestID, State: domain.ScopeExpired, UpdatedAt: e.OccurredAt})
	case domain.TypePolicyChanged:
		var ev domain.PolicyChanged
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.UpsertPolicy(ctx, UpsertPolicyParams{
			AgentID: ev.AgentID, AnyoneMayWake: ev.AnyoneMayWake, AllowedSenders: nonNil(ev.AllowedSenders),
			WakeTalk: ev.WakeTalk, WakeWork: ev.WakeWork, AwayCover: ev.AwayCover, UpdatedAt: e.OccurredAt,
			MaxAgentHops:      int32(orDefault(ev.MaxAgentHops, domain.DefaultMaxAgentHops)),
			AgentThreadBudget: int32(orDefault(ev.AgentThreadBudget, domain.DefaultAgentThreadBudget)),
		})
	}
	return nil
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// Reset implements eventstore.Projector.
func (Projector) Reset(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `
		DELETE FROM asks;
		DELETE FROM wake_requests;
		DELETE FROM agent_policies;
		DELETE FROM wake_grants;
		DELETE FROM handoffs;
		DELETE FROM scope_requests;
		DELETE FROM scope_grants`)
	return err
}

// Projectors is everything this module projects.
func Projectors() []eventstore.Projector { return []eventstore.Projector{Projector{}} }

// orDefault is n, or def for a field an older event doesn't have.
func orDefault(n, def int) int {
	if n == 0 {
		return def
	}
	return n
}
