package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// Projector keeps the users, login identities and agents read models in step with the log (in the command's transaction).
type Projector struct{ router *eventstore.Router[*Queries] }

var _ eventstore.Projector = Projector{}

// Name implements eventstore.Projector.
func (Projector) Name() string { return "identity" }

// NewProjector registers one handler per event type it projects.
func NewProjector() Projector {
	r := eventstore.NewRouter(func(tx pgx.Tx) *Queries { return New(tx) })
	eventstore.On(r, domain.TypeUserJoined, onUserJoined)
	eventstore.On(r, domain.TypeLoginLinked, onLoginLinked)
	eventstore.On(r, domain.TypeAgentRegistered, onAgentRegistered)
	eventstore.On(r, domain.TypeAgentProfileUpdated, onAgentProfileUpdated)
	eventstore.On(r, domain.TypeUserProfileUpdated, onUserProfileUpdated)
	eventstore.On(r, domain.TypeUserDeactivated, onUserDeactivated)
	eventstore.On(r, domain.TypeUserReactivated, onUserReactivated)
	eventstore.On(r, domain.TypeUserRoleChanged, onUserRoleChanged)
	eventstore.On(r, domain.TypeOrgNamed, onOrgNamed)
	eventstore.On(r, domain.TypeOrgAllowListChanged, onOrgAllowListChanged)
	eventstore.On(r, domain.TypeTokensRevoked, onTokensRevoked)
	eventstore.On(r, domain.TypeRunnerRegistered, onRunnerRegistered)
	eventstore.On(r, domain.TypeRunnerPresenceChanged, onRunnerPresenceChanged)
	eventstore.On(r, domain.TypeRunnerInventoryReported, onRunnerInventoryReported)
	eventstore.On(r, domain.TypeRepoDiscovered, onRepoDiscovered)
	eventstore.On(r, domain.TypeRepoAdded, onRepoAdded)
	eventstore.On(r, domain.TypeRepoRemoved, onRepoRemoved)
	eventstore.On(r, domain.TypeRunnerRevoked, onRunnerRevoked)
	eventstore.On(r, domain.TypeRunnerKeepAwakeSet, onRunnerKeepAwakeSet)
	eventstore.On(r, domain.TypeRunnerKeepingAwake, onRunnerKeepingAwakeChanged)
	eventstore.On(r, domain.TypeRunnerRepoPlacementSet, onRunnerRepoPlacementSet)
	eventstore.On(r, domain.TypeRunnerRepoPlacementChecked, onRunnerRepoPlacementChecked)
	return Projector{router: r}
}

// Project implements eventstore.Projector.
func (p Projector) Project(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) error {
	return p.router.Project(ctx, tx, e)
}

func onUserJoined(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.UserJoined) error {
	if err := q.InsertUser(ctx, InsertUserParams{
		ID: ev.UserID, Handle: ev.Handle, Email: ev.Email, DisplayName: ev.DisplayName, AvatarUrl: ev.AvatarURL,
		Role: ev.Role, CreatedAt: e.OccurredAt,
	}); err != nil {
		return err
	}
	return q.InsertLoginIdentity(ctx, InsertLoginIdentityParams{
		Provider: ev.Provider, Subject: ev.Subject, UserID: ev.UserID, Email: ev.Email, CreatedAt: e.OccurredAt,
	})
}

func onLoginLinked(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.LoginLinked) error {
	return q.InsertLoginIdentity(ctx, InsertLoginIdentityParams{
		Provider: ev.Provider, Subject: ev.Subject, UserID: ev.UserID, Email: ev.Email, CreatedAt: e.OccurredAt,
	})
}

func onAgentRegistered(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.AgentRegistered) error {
	var owner *string
	if ev.OwnerUserID != "" {
		owner = &ev.OwnerUserID
	}
	return q.InsertAgent(ctx, InsertAgentParams{
		ID: ev.AgentID, Kind: ev.Kind, Handle: ev.Handle, DisplayName: ev.DisplayName, OwnerUserID: owner, CreatedAt: e.OccurredAt,
	})
}

func onAgentProfileUpdated(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.AgentProfileUpdated) error {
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
}

func onUserProfileUpdated(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.UserProfileUpdated) error {
	if err := q.SetUserDisplayName(ctx, SetUserDisplayNameParams{ID: ev.UserID, DisplayName: ev.DisplayName}); err != nil {
		return err
	}
	return q.SetDerivedAgentName(ctx, SetDerivedAgentNameParams{OwnerUserID: &ev.UserID, DisplayName: domain.AgentDisplayName(ev.DisplayName)})
}

func onUserDeactivated(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.UserDeactivated) error {
	return setDeactivatedAt(ctx, q, ev.UserID, &e.OccurredAt)
}

func onUserReactivated(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.UserReactivated) error {
	return setDeactivatedAt(ctx, q, ev.UserID, nil)
}

func onUserRoleChanged(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.UserRoleChanged) error {
	return q.SetUserRole(ctx, SetUserRoleParams{ID: ev.UserID, Role: ev.Role})
}

func onOrgNamed(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.OrgNamed) error {
	return q.SetOrgName(ctx, ev.Name)
}

func onOrgAllowListChanged(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.OrgAllowListChanged) error {
	return q.SetOrgAllowList(ctx, SetOrgAllowListParams{Domains: nonNil(ev.Domains), Emails: nonNil(ev.Emails)})
}

func onTokensRevoked(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.TokensRevoked) error {
	return q.RevokeTokensByID(ctx, RevokeTokensByIDParams{RevokedAt: e.OccurredAt, Ids: ev.TokenIDs})
}

func onRunnerRegistered(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.RunnerRegistered) error {
	return q.InsertRunner(ctx, InsertRunnerParams{
		ID: ev.RunnerID, AgentID: ev.AgentID, UserID: ev.UserID, Name: ev.Name, PublicKey: ev.PublicKey, PresenceChangedAt: e.OccurredAt,
	})
}

func onRunnerPresenceChanged(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.RunnerPresenceChanged) error {
	return q.SetRunnerPresence(ctx, SetRunnerPresenceParams{ID: ev.RunnerID, Presence: ev.Presence, PresenceChangedAt: e.OccurredAt})
}

func onRunnerInventoryReported(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.RunnerInventoryReported) error {
	return q.SetRunnerInventory(ctx, SetRunnerInventoryParams{
		ID: ev.RunnerID, Harnesses: ev.Harnesses, Repos: ev.Repos,
		Isolation: orNone(ev.Isolation), IsolationVersion: ev.IsolationVersion,
		CanServe: nonNilStrings(ev.CanServe), ManagedClonesBytes: ev.ManagedClonesBytes, CanOpenViews: nonNilStrings(ev.CanOpenViews), Setup: setupJSON(ev.Setup),
	})
}

func onRepoDiscovered(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.RepoDiscovered) error {
	return q.InsertRepo(ctx, InsertRepoParams{ID: ev.RepoID, Remote: ev.Remote, DiscoveredAt: &e.OccurredAt, DiscoveredByAgentID: &ev.AgentID})
}

func onRepoAdded(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.RepoAdded) error {
	return q.AddOrgRepo(ctx, AddOrgRepoParams{
		ID: ev.RepoID, Remote: ev.Remote, Name: ev.Name, DefaultBranch: ev.DefaultBranch, AddedAt: &e.OccurredAt, AddedByUserID: &ev.AddedBy,
	})
}

func onRepoRemoved(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.RepoRemoved) error {
	return q.RemoveOrgRepo(ctx, RemoveOrgRepoParams{Remote: ev.Remote, RemovedAt: &e.OccurredAt})
}

func onRunnerKeepAwakeSet(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.RunnerKeepAwakeSet) error {
	return q.SetRunnerKeepAwake(ctx, SetRunnerKeepAwakeParams{ID: ev.RunnerID, KeepAwake: ev.KeepAwake})
}

func onRunnerKeepingAwakeChanged(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.RunnerKeepingAwakeChanged) error {
	return q.SetRunnerKeepingAwake(ctx, SetRunnerKeepingAwakeParams{ID: ev.RunnerID, KeepingAwake: ev.KeepingAwake})
}

func onRunnerRepoPlacementSet(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.RunnerRepoPlacementSet) error {
	return q.SetRunnerRepoPlacement(ctx, SetRunnerRepoPlacementParams{RunnerID: ev.RunnerID, RepoID: ev.RepoID, Mode: ev.Mode, Folder: ev.Folder})
}

func onRunnerRepoPlacementChecked(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.RunnerRepoPlacementChecked) error {
	return q.SetRunnerRepoPlacementCheck(ctx, SetRunnerRepoPlacementCheckParams{RunnerID: ev.RunnerID, RepoID: ev.RepoID, CheckResult: &ev.Check, CheckedAt: &e.OccurredAt})
}

// onRunnerRevoked also forgets the runner's folders: they leave the read model with the runner (the app redacts them
// from the log in the same transaction).
func onRunnerRevoked(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.RunnerRevoked) error {
	if err := q.DeleteRunnerRepoPlacements(ctx, ev.RunnerID); err != nil {
		return err
	}
	return q.SetRunnerRevoked(ctx, SetRunnerRevokedParams{ID: ev.RunnerID, RevokedAt: &e.OccurredAt})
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
		DELETE FROM runner_repo_placements;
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
func Projectors() []eventstore.Projector { return []eventstore.Projector{NewProjector()} }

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

// setupJSON is the setup column of an inventory event: the empty setup for one from before #798.
func setupJSON(s *domain.RunnerSetup) []byte {
	if s == nil {
		s = &domain.RunnerSetup{}
	}
	if s.Checks == nil {
		s.Checks = []domain.SetupCheck{}
	}
	b, err := json.Marshal(s)
	if err != nil {
		return []byte(`{"version":"","checks":[]}`)
	}
	return b
}

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
