package store

import (
	"context"
	"encoding/json"
	"reflect"

	"github.com/jackc/pgx/v5"

	asksevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/events"
	identityevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/events"
	messagingevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/events"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/onboarding/domain"
	sessionsevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/events"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// Projector keeps onboarding_progress in step with the log (in the command's transaction): a person's checklist
// facts come from events other modules already write, and the dismissal from onboarding.dismissed.
type Projector struct{ router *eventstore.Router[*Queries] }

var _ eventstore.Projector = Projector{}

// Name implements eventstore.Projector.
func (Projector) Name() string { return "onboarding" }

// NewProjector registers one handler per event type it projects.
func NewProjector() Projector {
	r := eventstore.NewRouter(func(tx pgx.Tx) *Queries { return New(tx) })
	eventstore.On(r, identityevents.TypeUserJoined, onUserJoined)
	eventstore.On(r, identityevents.TypeUserRoleChanged, onRoleChanged)
	eventstore.On(r, identityevents.TypeAgentRegistered, onAgentRegistered)
	eventstore.On(r, messagingevents.TypeDirectConversationCreated, onDirectCreated)
	eventstore.On(r, messagingevents.TypeMessagePosted, onMessagePosted)
	eventstore.On(r, identityevents.TypeRunnerRegistered, onRunnerRegistered)
	eventstore.On(r, identityevents.TypeAgentProfileUpdated, onProfileUpdated)
	eventstore.On(r, messagingevents.TypeMemberJoined, onMemberJoined)
	eventstore.On(r, domain.TypeDismissed, onDismissed)
	// The proof steps' test message (#800): how far the agent got with it.
	eventstore.On(r, sessionsevents.TypeSessionStarted, onSessionStarted)
	eventstore.On(r, sessionsevents.TypeSessionHeld, onSessionHeld)
	eventstore.On(r, sessionsevents.TypeSessionReleased, onSessionReleased)
	eventstore.On(r, asksevents.TypeAskCreated, onAskCreated)
	return Projector{router: r}
}

// Project implements eventstore.Projector.
func (p Projector) Project(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) error {
	return p.router.Project(ctx, tx, e)
}

func onUserJoined(ctx context.Context, q *Queries, e eventstore.Recorded, ev identityevents.UserJoined) error {
	return save(ctx, q, domain.Progress{UserID: ev.UserID, Admin: ev.Role == "admin", JoinedAt: e.OccurredAt})
}

func onRoleChanged(ctx context.Context, q *Queries, _ eventstore.Recorded, ev identityevents.UserRoleChanged) error {
	return applyToUsers(ctx, q, []string{ev.UserID}, domain.RoleChanged{Admin: ev.Role == "admin"})
}

func onAgentRegistered(ctx context.Context, q *Queries, _ eventstore.Recorded, ev identityevents.AgentRegistered) error {
	if ev.Kind != "personal" || ev.OwnerUserID == "" {
		return nil
	}
	return applyToUsers(ctx, q, []string{ev.OwnerUserID}, domain.AgentRegistered{AgentID: ev.AgentID})
}

func onDirectCreated(ctx context.Context, q *Queries, _ eventstore.Recorded, ev messagingevents.DirectConversationCreated) error {
	return applyToUsers(ctx, q, ev.Participants, domain.DirectCreated{SpaceID: ev.SpaceID, Participants: ev.Participants})
}

func onMessagePosted(ctx context.Context, q *Queries, e eventstore.Recorded, ev messagingevents.MessagePosted) error {
	rows, err := q.ProgressOfSpace(ctx, ev.SpaceID)
	if err != nil {
		return err
	}
	return applyToRows(ctx, q, rows, domain.MessagePosted{
		SpaceID: ev.SpaceID, ThreadID: ev.ThreadID, MessageID: ev.MessageID, AuthorID: ev.AuthorID, Body: ev.Body, At: e.OccurredAt,
	})
}

func onRunnerRegistered(ctx context.Context, q *Queries, e eventstore.Recorded, ev identityevents.RunnerRegistered) error {
	return applyToUsers(ctx, q, []string{ev.UserID}, domain.RunnerRegistered{At: e.OccurredAt})
}

func onProfileUpdated(ctx context.Context, q *Queries, e eventstore.Recorded, ev identityevents.AgentProfileUpdated) error {
	return applyToAgent(ctx, q, ev.AgentID, domain.ProfileUpdated{At: e.OccurredAt})
}

func onMemberJoined(ctx context.Context, q *Queries, e eventstore.Recorded, ev messagingevents.MemberJoined) error {
	return applyToUsers(ctx, q, []string{ev.ActorID}, domain.ChannelJoined{At: e.OccurredAt})
}

func onDismissed(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.Dismissed) error {
	return applyToUsers(ctx, q, []string{ev.UserID}, domain.DismissedAt{At: e.OccurredAt})
}

func onSessionStarted(ctx context.Context, q *Queries, e eventstore.Recorded, ev sessionsevents.SessionStarted) error {
	return applyToAgent(ctx, q, ev.AgentID, domain.SessionStarted{
		SessionID: ev.SessionID, AgentID: ev.AgentID, ThreadID: ev.ThreadID, RunnerID: ev.RunnerID, At: e.OccurredAt,
	})
}

func onSessionHeld(ctx context.Context, q *Queries, e eventstore.Recorded, ev sessionsevents.SessionHeld) error {
	return applyToAgent(ctx, q, ev.AgentID, domain.SessionHeld{
		SessionID: ev.SessionID, AgentID: ev.AgentID, State: ev.State, Note: ev.Note, At: e.OccurredAt,
	})
}

func onSessionReleased(ctx context.Context, q *Queries, _ eventstore.Recorded, ev sessionsevents.SessionReleased) error {
	return applyToAgent(ctx, q, ev.AgentID, domain.SessionReleased{SessionID: ev.SessionID, AgentID: ev.AgentID, Reason: ev.Reason})
}

func onAskCreated(ctx context.Context, q *Queries, _ eventstore.Recorded, ev asksevents.AskCreated) error {
	return applyToAgent(ctx, q, ev.AskedBy, domain.AskCreated{AskID: ev.AskID, AskedBy: ev.AskedBy, Kind: ev.Kind})
}

// Reset implements eventstore.Projector.
func (Projector) Reset(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `DELETE FROM onboarding_progress`)
	return err
}

// Projectors is everything this module projects.
func Projectors() []eventstore.Projector { return []eventstore.Projector{NewProjector()} }

func applyToUsers(ctx context.Context, q *Queries, ids []string, fact any) error {
	rows, err := q.ProgressOfUsers(ctx, ids)
	if err != nil {
		return err
	}
	return applyToRows(ctx, q, rows, fact)
}

// applyToAgent applies a fact about an agent to the person it is the personal agent of (none, for any other agent).
func applyToAgent(ctx context.Context, q *Queries, agentID string, fact any) error {
	rows, err := q.ProgressOfAgent(ctx, agentID)
	if err != nil {
		return err
	}
	return applyToRows(ctx, q, rows, fact)
}

// applyToRows applies fact to each row and saves the ones it changed: a session reports every few minutes, and most of
// those reports (and most agents' sessions) change nothing here.
func applyToRows(ctx context.Context, q *Queries, rows []OnboardingProgress, fact any) error {
	for _, r := range rows {
		before := ProgressOf(r)
		after := before.Apply(fact)
		if reflect.DeepEqual(before, after) {
			continue
		}
		if err := save(ctx, q, after); err != nil {
			return err
		}
	}
	return nil
}

func save(ctx context.Context, q *Queries, p domain.Progress) error {
	test, err := json.Marshal(p.Test)
	if err != nil {
		return err
	}
	return q.SaveProgress(ctx, SaveProgressParams{
		UserID: p.UserID, Admin: p.Admin, JoinedAt: p.JoinedAt, AgentID: p.AgentID, AgentSpaceID: p.SpaceID,
		RunnerAt: p.RunnerAt, FirstMessageAt: p.FirstMessageAt, FirstAnswerAt: p.FirstAnswerAt,
		ProfileAt: p.ProfileAt, ChannelAt: p.ChannelAt, DismissedAt: p.DismissedAt, Test: testColumn(test),
	})
}

// testColumn is the test's document for the column: SQL NULL, not the JSON null, when there is no test message yet.
func testColumn(doc []byte) []byte {
	if string(doc) == "null" {
		return nil
	}
	return doc
}

// ProgressOf converts a stored row to the domain's Progress. A test document that can't be read counts as no test message
// (the projection of the next message of the person starts a new one).
func ProgressOf(r OnboardingProgress) domain.Progress {
	var test *domain.Attempt
	if len(r.Test) > 0 {
		var a domain.Attempt
		if json.Unmarshal(r.Test, &a) == nil {
			test = &a
		}
	}
	return domain.Progress{
		Test:   test,
		UserID: r.UserID, Admin: r.Admin, JoinedAt: r.JoinedAt, AgentID: r.AgentID, SpaceID: r.AgentSpaceID,
		RunnerAt: r.RunnerAt, FirstMessageAt: r.FirstMessageAt, FirstAnswerAt: r.FirstAnswerAt,
		ProfileAt: r.ProfileAt, ChannelAt: r.ChannelAt, DismissedAt: r.DismissedAt,
	}
}
