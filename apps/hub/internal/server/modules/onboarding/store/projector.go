package store

import (
	"context"

	"github.com/jackc/pgx/v5"

	identityevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/events"
	messagingevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/events"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/onboarding/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// Projector keeps onboarding_progress in step with the log (in the command's transaction): a person's checklist
// facts come from events other modules already write, and the dismissal from onboarding.dismissed.
type Projector struct{}

var _ eventstore.Projector = Projector{}

// Name implements eventstore.Projector.
func (Projector) Name() string { return "onboarding" }

// Project implements eventstore.Projector.
func (Projector) Project(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) error {
	q := New(tx)
	switch e.Type {
	case identityevents.TypeUserJoined:
		var ev identityevents.UserJoined
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return save(ctx, q, domain.Progress{UserID: ev.UserID, Admin: ev.Role == "admin", JoinedAt: e.OccurredAt})
	case identityevents.TypeUserRoleChanged:
		var ev identityevents.UserRoleChanged
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return applyToUsers(ctx, q, []string{ev.UserID}, domain.RoleChanged{Admin: ev.Role == "admin"})
	case identityevents.TypeAgentRegistered:
		var ev identityevents.AgentRegistered
		if err := e.Decode(&ev); err != nil {
			return err
		}
		if ev.Kind != "personal" || ev.OwnerUserID == "" {
			return nil
		}
		return applyToUsers(ctx, q, []string{ev.OwnerUserID}, domain.AgentRegistered{AgentID: ev.AgentID})
	case messagingevents.TypeDirectConversationCreated:
		var ev messagingevents.DirectConversationCreated
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return applyToUsers(ctx, q, ev.Participants, domain.DirectCreated{SpaceID: ev.SpaceID, Participants: ev.Participants})
	case messagingevents.TypeMessagePosted:
		var ev messagingevents.MessagePosted
		if err := e.Decode(&ev); err != nil {
			return err
		}
		rows, err := q.ProgressOfSpace(ctx, ev.SpaceID)
		if err != nil {
			return err
		}
		return applyToRows(ctx, q, rows, domain.MessagePosted{SpaceID: ev.SpaceID, AuthorID: ev.AuthorID, At: e.OccurredAt})
	case identityevents.TypeRunnerRegistered:
		var ev identityevents.RunnerRegistered
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return applyToUsers(ctx, q, []string{ev.UserID}, domain.RunnerRegistered{At: e.OccurredAt})
	case identityevents.TypeAgentProfileUpdated:
		var ev identityevents.AgentProfileUpdated
		if err := e.Decode(&ev); err != nil {
			return err
		}
		rows, err := q.ProgressOfAgent(ctx, ev.AgentID)
		if err != nil {
			return err
		}
		return applyToRows(ctx, q, rows, domain.ProfileUpdated{At: e.OccurredAt})
	case messagingevents.TypeMemberJoined:
		var ev messagingevents.MemberJoined
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return applyToUsers(ctx, q, []string{ev.ActorID}, domain.ChannelJoined{At: e.OccurredAt})
	case domain.TypeDismissed:
		var ev domain.Dismissed
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return applyToUsers(ctx, q, []string{ev.UserID}, domain.DismissedAt{At: e.OccurredAt})
	}
	return nil
}

// Reset implements eventstore.Projector.
func (Projector) Reset(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `DELETE FROM onboarding_progress`)
	return err
}

// Projectors is everything this module projects.
func Projectors() []eventstore.Projector { return []eventstore.Projector{Projector{}} }

func applyToUsers(ctx context.Context, q *Queries, ids []string, fact any) error {
	rows, err := q.ProgressOfUsers(ctx, ids)
	if err != nil {
		return err
	}
	return applyToRows(ctx, q, rows, fact)
}

func applyToRows(ctx context.Context, q *Queries, rows []OnboardingProgress, fact any) error {
	for _, r := range rows {
		if err := save(ctx, q, ProgressOf(r).Apply(fact)); err != nil {
			return err
		}
	}
	return nil
}

func save(ctx context.Context, q *Queries, p domain.Progress) error {
	return q.SaveProgress(ctx, SaveProgressParams{
		UserID: p.UserID, Admin: p.Admin, JoinedAt: p.JoinedAt, AgentID: p.AgentID, AgentSpaceID: p.SpaceID,
		RunnerAt: p.RunnerAt, FirstMessageAt: p.FirstMessageAt, FirstAnswerAt: p.FirstAnswerAt,
		ProfileAt: p.ProfileAt, ChannelAt: p.ChannelAt, DismissedAt: p.DismissedAt,
	})
}

// ProgressOf converts a stored row to the domain's Progress.
func ProgressOf(r OnboardingProgress) domain.Progress {
	return domain.Progress{
		UserID: r.UserID, Admin: r.Admin, JoinedAt: r.JoinedAt, AgentID: r.AgentID, SpaceID: r.AgentSpaceID,
		RunnerAt: r.RunnerAt, FirstMessageAt: r.FirstMessageAt, FirstAnswerAt: r.FirstAnswerAt,
		ProfileAt: r.ProfileAt, ChannelAt: r.ChannelAt, DismissedAt: r.DismissedAt,
	}
}
