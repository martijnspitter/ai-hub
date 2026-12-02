package store

import (
	"context"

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
	}
	return nil
}

// Reset implements eventstore.Projector. API tokens are not projected but reference users: their foreign key is
// deferred to commit (migration 00009), so they survive a rebuild that brings the same users back.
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
