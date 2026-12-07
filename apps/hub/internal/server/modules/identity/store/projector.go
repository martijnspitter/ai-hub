package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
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
	case domain.TypeAgentProfileUpdated:
		var ev domain.AgentProfileUpdated
		if err := e.Decode(&ev); err != nil {
			return err
		}
		tags := ev.Tags
		if tags == nil {
			tags = []string{}
		}
		if err := q.SetAgentProfile(ctx, SetAgentProfileParams{ID: ev.AgentID, Description: ev.Description, Expertise: ev.Expertise, Tags: tags, PreferredRepo: ev.PreferredRepo}); err != nil {
			return err
		}
		if ev.DisplayName != "" { // the event renames the agent (#402); older ones leave its name alone
			return q.SetAgentName(ctx, SetAgentNameParams{ID: ev.AgentID, DisplayName: ev.DisplayName, CustomName: ev.Name})
		}
		return nil
	case domain.TypeUserProfileUpdated:
		var ev domain.UserProfileUpdated
		if err := e.Decode(&ev); err != nil {
			return err
		}
		if err := q.SetUserDisplayName(ctx, SetUserDisplayNameParams{ID: ev.UserID, DisplayName: ev.DisplayName}); err != nil {
			return err
		}
		return q.SetDerivedAgentName(ctx, SetDerivedAgentNameParams{OwnerUserID: &ev.UserID, DisplayName: domain.AgentDisplayName(ev.DisplayName)})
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
	case domain.TypeOrgNamed:
		var ev domain.OrgNamed
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetOrgName(ctx, ev.Name)
	case domain.TypeOrgAllowListChanged:
		var ev domain.OrgAllowListChanged
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetOrgAllowList(ctx, SetOrgAllowListParams{Domains: nonNil(ev.Domains), Emails: nonNil(ev.Emails)})
	case domain.TypeTokensRevoked:
		var ev domain.TokensRevoked
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.RevokeTokensByID(ctx, RevokeTokensByIDParams{RevokedAt: e.OccurredAt, Ids: ev.TokenIDs})
	case domain.TypeRunnerRegistered:
		var ev domain.RunnerRegistered
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.InsertRunner(ctx, InsertRunnerParams{
			ID: ev.RunnerID, AgentID: ev.AgentID, UserID: ev.UserID, Name: ev.Name, PublicKey: ev.PublicKey, PresenceChangedAt: e.OccurredAt,
		})
	case domain.TypeRunnerPresenceChanged:
		var ev domain.RunnerPresenceChanged
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetRunnerPresence(ctx, SetRunnerPresenceParams{ID: ev.RunnerID, Presence: ev.Presence, PresenceChangedAt: e.OccurredAt})
	case domain.TypeRunnerInventoryReported:
		var ev domain.RunnerInventoryReported
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetRunnerInventory(ctx, SetRunnerInventoryParams{
			ID: ev.RunnerID, Harnesses: ev.Harnesses, Repos: ev.Repos,
			Isolation: orNone(ev.Isolation), IsolationVersion: ev.IsolationVersion,
		})
	case domain.TypeRepoDiscovered:
		var ev domain.RepoDiscovered
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.InsertRepo(ctx, InsertRepoParams{ID: ev.RepoID, Remote: ev.Remote, DiscoveredAt: e.OccurredAt, DiscoveredByAgentID: ev.AgentID})
	case domain.TypeRunnerRevoked:
		var ev domain.RunnerRevoked
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetRunnerRevoked(ctx, SetRunnerRevokedParams{ID: ev.RunnerID, RevokedAt: &e.OccurredAt})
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

// Reset implements eventstore.Projector. API tokens and runner assertions are not projected but reference users,
// agents and runners: their foreign keys are deferred to commit (migrations 00009, 00020), so they survive a rebuild
// that brings the same rows back. Replaying user.tokens_revoked leaves them as they are: it names the tokens, which
// are already revoked.
func (Projector) Reset(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `
		SET CONSTRAINTS api_tokens_user_id_fkey, api_tokens_agent_id_fkey, api_tokens_runner_id_fkey, runner_assertions_runner_id_fkey DEFERRED;
		DELETE FROM repos;
		DELETE FROM runners;
		DELETE FROM login_identities;
		DELETE FROM agents;
		DELETE FROM users`)
	if err != nil {
		return err
	}
	return New(tx).ResetOrgSettings(ctx)
}

// Projectors is everything this module projects.
func Projectors() []eventstore.Projector { return []eventstore.Projector{Projector{}} }

// orNone is the isolation of an inventory event from before #152: none.
func orNone(isolation string) string {
	if isolation == "" {
		return "none"
	}
	return isolation
}

// nonNil is a list for a NOT NULL array column.
func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
