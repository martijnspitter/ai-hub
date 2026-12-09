package store

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/domain"
	messagingevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/events"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// messagingevents.TypeMessageDeleted is the messaging module's event: its payload's message_id is the contract the projector reads.

// deletedMessage is the part of messaging's message_deleted payload this projector reads.
type deletedMessage struct {
	MessageID string `json:"message_id"`
}

// Projector keeps asks, wake_requests, handoffs and agent_policies in step with the log (in the command's transaction).
type Projector struct{ router *eventstore.Router[*Queries] }

var _ eventstore.Projector = Projector{}

// Name implements eventstore.Projector.
func (Projector) Name() string { return "asks" }

// NewProjector registers one handler per event type it projects.
func NewProjector() Projector {
	r := eventstore.NewRouter(func(tx pgx.Tx) *Queries { return New(tx) })
	eventstore.On(r, domain.TypeAskCreated, onAskCreated)
	eventstore.On(r, domain.TypeAskAnswered, onAskAnswered)
	eventstore.On(r, domain.TypeAskExpired, onAskExpired)
	eventstore.On(r, domain.TypeAskCancelled, onAskCancelled)
	eventstore.On(r, messagingevents.TypeMessageDeleted, onMessageDeleted)
	eventstore.On(r, domain.TypeWakeRequested, onWakeRequested)
	eventstore.On(r, domain.TypeWakeAsked, onWakeAsked)
	eventstore.On(r, domain.TypeGrantCreated, onGrantCreated)
	eventstore.On(r, domain.TypeGrantRevoked, onGrantRevoked)
	eventstore.On(r, domain.TypeHandoffRequested, onHandoffRequested)
	eventstore.On(r, domain.TypeHandoffAccepted, onHandoffAccepted)
	eventstore.On(r, domain.TypeHandoffDeclined, onHandoffDeclined)
	eventstore.On(r, domain.TypeHandoffWorking, onHandoffWorking)
	eventstore.On(r, domain.TypeHandoffFinished, onHandoffFinished)
	eventstore.On(r, domain.TypeScopeRequested, onScopeRequested)
	eventstore.On(r, domain.TypeScopeGranted, onScopeGranted)
	eventstore.On(r, domain.TypeScopeDenied, onScopeDenied)
	eventstore.On(r, domain.TypeScopeExpired, onScopeExpired)
	eventstore.On(r, domain.TypePolicyChanged, onPolicyChanged)
	return Projector{router: r}
}

// Project implements eventstore.Projector.
func (p Projector) Project(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) error {
	return p.router.Project(ctx, tx, e)
}

func onAskCreated(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.AskCreated) error {
	params := InsertAskParams{
		ID: ev.AskID, Kind: ev.Kind, Question: ev.Question, Options: nonNil(ev.Options), AskedBy: ev.AskedBy,
		AskedFor: nonNil(ev.AskedFor), MessageID: ev.MessageID, ThreadID: ev.ThreadID, SpaceID: ev.SpaceID,
		// The ask is as visible as its question, which was posted in the same command with the same scope.
		Scope: e.Scope, ExpiresAt: ev.ExpiresAt, CreatedAt: e.OccurredAt, Seq: e.Seq,
		Consequence: ev.Consequence, Irreversible: ev.Irreversible,
		Context: ev.Context, Analyses: analysesJSON(ev.Analyses), Recommendation: ev.Recommendation, NoCodeReason: ev.NoCodeReason,
	}
	if w := ev.Wake; w != nil {
		params.WakeAgentID, params.WakeMode, params.WakeItemID = &w.AgentID, &w.Mode, &w.ItemID
		params.WakeThreadID, params.WakeTriggerAuthorID = &w.ThreadID, &w.TriggerAuthorID
	}
	return q.InsertAsk(ctx, params)
}

func onAskAnswered(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.AskAnswered) error {
	return q.SetAskAnswered(ctx, SetAskAnsweredParams{
		ID: ev.AskID, Answer: &ev.Answer, AnsweredBy: &ev.AnsweredBy, AnsweredAt: &e.OccurredAt,
		AnswerNote: nonEmpty(ev.Note), AnswerMessageID: nonEmpty(ev.AnswerMessageID),
	})
}

func onAskExpired(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.AskExpired) error {
	return q.SetAskExpired(ctx, ev.AskID)
}

func onAskCancelled(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.AskCancelled) error {
	reason := ev.Reason
	if reason == "" {
		reason = domain.CancelQuestionDeleted // events from before #545 had no reason: it was the only one
	}
	return q.SetAskCancelled(ctx, SetAskCancelledParams{ID: ev.AskID, CancelReason: &reason})
}

func onMessageDeleted(ctx context.Context, q *Queries, e eventstore.Recorded, ev deletedMessage) error {
	// An ask's question was deleted (#117): its copy of what the question said goes too, whatever its state.
	if err := q.BlankAskQuestion(ctx, ev.MessageID); err != nil {
		return err
	}
	// An ask's answer message was deleted (#406): the note it showed goes too.
	return q.BlankAskAnswerNote(ctx, &ev.MessageID)
}

// analysesJSON is the stored form of an ask's analyses: a JSON array, [] without any.
func analysesJSON(a []domain.OptionAnalysis) []byte {
	if len(a) == 0 {
		return []byte("[]")
	}
	raw, err := json.Marshal(a)
	if err != nil { // plain strings: can't happen
		return []byte("[]")
	}
	return raw
}

func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func onWakeRequested(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.WakeRequested) error {
	var askID *string
	if ev.AskID != "" {
		askID = &ev.AskID
	}
	return q.InsertWakeRequest(ctx, InsertWakeRequestParams{
		ID: ev.RequestID, AgentID: ev.AgentID, ItemID: ev.ItemID, Mode: ev.Mode, Decision: ev.Decision, Reason: ev.Reason,
		AskID: askID, MessageID: ev.MessageID, ThreadID: ev.ThreadID, SpaceID: ev.SpaceID, TriggerAuthorID: ev.TriggerAuthorID,
		CreatedAt: e.OccurredAt,
	})
}

func onWakeAsked(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.WakeAsked) error {
	// The decision that waited for a runner (#167) got its wake ask.
	return q.SetWakeAsked(ctx, SetWakeAskedParams{ID: ev.RequestID, AskID: &ev.AskID})
}

func onGrantCreated(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.GrantCreated) error {
	return q.InsertGrant(ctx, InsertGrantParams{
		ID: ev.GrantID, AgentID: ev.AgentID, OwnerID: ev.OwnerID, ThreadID: ev.ThreadID, SenderID: ev.SenderID, AskID: ev.AskID,
		CreatedAt: e.OccurredAt, ExpiresAt: ev.ExpiresAt, Seq: e.Seq,
	})
}

func onGrantRevoked(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.GrantRevoked) error {
	return q.SetGrantRevoked(ctx, SetGrantRevokedParams{ID: ev.GrantID, RevokedAt: &e.OccurredAt})
}

func onHandoffRequested(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.HandoffRequestedEvent) error {
	return q.InsertHandoff(ctx, InsertHandoffParams{
		ID: ev.HandoffID, RequesterID: ev.RequesterID, AgentID: ev.AgentID, OwnerID: ev.OwnerID, ThreadID: ev.ThreadID,
		SpaceID: ev.SpaceID, Repo: ev.Repo, What: ev.What, AskID: ev.AskID, CardMessageID: ev.CardMessageID, At: e.OccurredAt, Seq: e.Seq,
	})
}

func onHandoffAccepted(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.HandoffAcceptedEvent) error {
	return q.SetHandoffAccepted(ctx, SetHandoffAcceptedParams{ID: ev.HandoffID, Mode: ev.Mode, Column3: ev.BriefMessageID, UpdatedAt: e.OccurredAt})
}

func onHandoffDeclined(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.HandoffDeclinedEvent) error {
	return q.SetHandoffState(ctx, SetHandoffStateParams{ID: ev.HandoffID, State: domain.HandoffDeclined, UpdatedAt: e.OccurredAt})
}

func onHandoffWorking(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.HandoffWorkingEvent) error {
	return q.SetHandoffState(ctx, SetHandoffStateParams{ID: ev.HandoffID, State: domain.HandoffWorking, UpdatedAt: e.OccurredAt})
}

func onHandoffFinished(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.HandoffFinishedEvent) error {
	return q.SetHandoffFinished(ctx, SetHandoffFinishedParams{
		ID: ev.HandoffID, State: ev.Outcome, PrUrl: ev.PRURL, Summary: ev.Summary, UpdatedAt: e.OccurredAt,
	})
}

func onScopeRequested(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.ScopeRequested) error {
	return q.InsertScopeRequest(ctx, InsertScopeRequestParams{
		ID: ev.RequestID, AgentID: ev.AgentID, OwnerID: ev.OwnerID, SessionID: ev.SessionID, RunnerID: ev.RunnerID,
		ThreadID: ev.ThreadID, HoldSeq: ev.HoldSeq, Kind: ev.Kind, Target: ev.Target, Duration: ev.Duration,
		TriggerActorIds: nonNil(ev.TriggerActorIDs), AskID: ev.AskID, At: e.OccurredAt, Seq: e.Seq,
	})
}

func onScopeGranted(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.ScopeGrantedEvent) error {
	if err := q.InsertScopeGrant(ctx, InsertScopeGrantParams{
		ID: ev.GrantID, RequestID: ev.RequestID, AgentID: ev.AgentID, OwnerID: ev.OwnerID, SessionID: ev.SessionID,
		RunnerID: ev.RunnerID, ThreadID: ev.ThreadID, HoldSeq: ev.HoldSeq, Kind: ev.Kind, Target: ev.Target, Duration: ev.Duration,
		CreatedAt: e.OccurredAt, ExpiresAt: ev.ExpiresAt, Seq: e.Seq,
	}); err != nil {
		return err
	}
	return q.SetScopeRequestState(ctx, SetScopeRequestStateParams{ID: ev.RequestID, State: domain.ScopeGranted, GrantedDuration: ev.Duration, UpdatedAt: e.OccurredAt})
}

func onScopeDenied(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.ScopeDeniedEvent) error {
	return q.SetScopeRequestState(ctx, SetScopeRequestStateParams{ID: ev.RequestID, State: domain.ScopeDenied, UpdatedAt: e.OccurredAt})
}

func onScopeExpired(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.ScopeExpiredEvent) error {
	if err := q.RevokeScopeGrantOfRequest(ctx, RevokeScopeGrantOfRequestParams{RequestID: ev.RequestID, RevokedAt: &e.OccurredAt}); err != nil {
		return err
	}
	return q.SetScopeRequestStateKeepingGrant(ctx, SetScopeRequestStateKeepingGrantParams{ID: ev.RequestID, State: domain.ScopeExpired, UpdatedAt: e.OccurredAt})
}

func onPolicyChanged(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.PolicyChanged) error {
	return q.UpsertPolicy(ctx, UpsertPolicyParams{
		AgentID: ev.AgentID, AnyoneMayWake: ev.AnyoneMayWake, AllowedSenders: nonNil(ev.AllowedSenders),
		WakeTalk: ev.WakeTalk, WakeWork: ev.WakeWork, AwayCover: ev.AwayCover, UpdatedAt: e.OccurredAt,
		MaxAgentHops:      int32(orDefault(ev.MaxAgentHops, domain.DefaultMaxAgentHops)),
		AgentThreadBudget: int32(orDefault(ev.AgentThreadBudget, domain.DefaultAgentThreadBudget)),
	})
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
func Projectors() []eventstore.Projector { return []eventstore.Projector{NewProjector()} }

// orDefault is n, or def for a field an older event doesn't have.
func orDefault(n, def int) int {
	if n == 0 {
		return def
	}
	return n
}
