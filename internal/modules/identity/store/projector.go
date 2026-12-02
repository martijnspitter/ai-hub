package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/internal/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/internal/platform/eventstore"
)

// Projector keeps the users, login identities and agents read models in step with the log (in the command's transaction).
type Projector struct{}

var _ eventstore.Projector = Projector{}

// Name implements eventstore.Projector.
func (Projector) Name() string { return "identity" }

// Project implements eventstore.Projector.
func (Projector) Project(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) error {
	q := New(tx)
	switch e.Type {
	case domain.TypeUserJoined:
		var ev domain.UserJoined
		if err := e.Decode(&ev); err != nil {
			return err
		}
		if err := q.InsertUser(ctx, InsertUserParams{
			ID: ev.UserID, Handle: ev.Handle, Email: ev.Email, DisplayName: ev.DisplayName, AvatarUrl: ev.AvatarURL,
			Role: ev.Role, CreatedAt: e.OccurredAt,
		}); err != nil {
			return err
		}
		return q.InsertLoginIdentity(ctx, InsertLoginIdentityParams{
			Provider: ev.Provider, Subject: ev.Subject, UserID: ev.UserID, Email: ev.Email, CreatedAt: e.OccurredAt,
		})
	case domain.TypeLoginLinked:
		var ev domain.LoginLinked
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.InsertLoginIdentity(ctx, InsertLoginIdentityParams{
			Provider: ev.Provider, Subject: ev.Subject, UserID: ev.UserID, Email: ev.Email, CreatedAt: e.OccurredAt,
		})
	case domain.TypeAgentRegistered:
		var ev domain.AgentRegistered
		if err := e.Decode(&ev); err != nil {
			return err
		}
		var owner *string
		if ev.OwnerUserID != "" {
			owner = &ev.OwnerUserID
		}
		return q.InsertAgent(ctx, InsertAgentParams{
			ID: ev.AgentID, Kind: ev.Kind, Handle: ev.Handle, DisplayName: ev.DisplayName, OwnerUserID: owner, CreatedAt: e.OccurredAt,
		})
	case domain.TypeUserDeactivated:
		var ev domain.UserDeactivated
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return setDeactivatedAt(ctx, q, ev.UserID, &e.OccurredAt)
	case domain.TypeUserReactivated:
		var ev domain.UserReactivated
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return setDeactivatedAt(ctx, q, ev.UserID, nil)
	case domain.TypeUserRoleChanged:
		var ev domain.UserRoleChanged
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetUserRole(ctx, SetUserRoleParams{ID: ev.UserID, Role: ev.Role})
	case domain.TypeTokensRevoked:
		var ev domain.TokensRevoked
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.RevokeTokensByID(ctx, RevokeTokensByIDParams{RevokedAt: e.OccurredAt, Ids: ev.TokenIDs})
	}
	return nil
}

// setDeactivatedAt deactivates (at) or reactivates (nil) a person and their personal agent.
func setDeactivatedAt(ctx context.Context, q *Queries, userID string, at *time.Time) error {
	if err := q.SetUserDeactivatedAt(ctx, SetUserDeactivatedAtParams{ID: userID, DeactivatedAt: at}); err != nil {
		return err
	}
	return q.SetPersonalAgentDeactivatedAt(ctx, SetPersonalAgentDeactivatedAtParams{OwnerUserID: &userID, DeactivatedAt: at})
}

// Reset implements eventstore.Projector. API tokens are not projected but reference users: their foreign key is
// deferred to commit (migration 00009), so they survive a rebuild that brings the same users back. Replaying
// user.tokens_revoked leaves them as they are: it names the tokens, which are already revoked.
func (Projector) Reset(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `
		SET CONSTRAINTS api_tokens_user_id_fkey, api_tokens_agent_id_fkey DEFERRED;
		DELETE FROM login_identities;
		DELETE FROM agents;
		DELETE FROM users`)
	return err
}

// Projectors is everything this module projects.
func Projectors() []eventstore.Projector { return []eventstore.Projector{Projector{}} }
