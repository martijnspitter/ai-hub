package app

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// People management (#97). Admins only, acting as themselves: the spec marks these operations `x-person-only`, and
// each one checks the admin role in its own transaction.

// DeactivateUser deactivates a person (by id or handle) and revokes every token they have, person and agent
// tokens alike, so their CLI, web sessions and agent stop working at once.
func (s *Service) DeactivateUser(ctx context.Context, a auth.Actor, idemKey, ref string) (store.User, error) {
	return s.managePerson(ctx, a, a.Command("deactivate_user", idemKey, eventstore.HashRequest(ref)), ref, decideWith(domain.Deactivate))
}

// ReactivateUser lets a deactivated person sign in again.
func (s *Service) ReactivateUser(ctx context.Context, a auth.Actor, idemKey, ref string) (store.User, error) {
	return s.managePerson(ctx, a, a.Command("reactivate_user", idemKey, eventstore.HashRequest(ref)), ref, decideWith(domain.Reactivate))
}

// SetUserRole makes a person an admin or a member.
func (s *Service) SetUserRole(ctx context.Context, a auth.Actor, idemKey, ref, role string) (store.User, error) {
	return s.managePerson(ctx, a, a.Command("set_user_role", idemKey, eventstore.HashRequest(ref, role)), ref,
		decideWith(func(p domain.Person) ([]kernel.Event, error) { return domain.ChangeRole(p, role) }))
}

// ErrUserTokenNotFound is returned when an admin names a token the person doesn't have.
var ErrUserTokenNotFound = kernel.NotFound("token_not_found", "this person has no token with this id",
	"List their tokens with `hub admin tokens <handle>` (GET /v1/admin/users/{user}/tokens).")

// RevokeUserToken revokes one of a person's tokens. Revoking a revoked token changes nothing.
func (s *Service) RevokeUserToken(ctx context.Context, a auth.Actor, ref, tokenID string) error {
	_, err := s.managePerson(ctx, a, a.Command("revoke_user_token", "", ""), ref,
		func(ctx context.Context, q *store.Queries, p domain.Person) ([]kernel.Event, error) {
			if !p.Exists {
				return nil, domain.ErrUserNotFound
			}
			t, err := q.TokenOfUser(ctx, store.TokenOfUserParams{ID: tokenID, UserID: p.ID})
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrUserTokenNotFound
			}
			if err != nil {
				return nil, err
			}
			var ids []string
			if t.RevokedAt == nil {
				ids = []string{t.ID}
			}
			return domain.RevokeTokens(p, ids)
		})
	return err
}

// RevokeUserTokens revokes all of a person's credentials: person tokens (CLI, web sessions), agent tokens and their
// agent's runners, so no runner can get new tokens either.
func (s *Service) RevokeUserTokens(ctx context.Context, a auth.Actor, ref string) error {
	_, err := s.managePerson(ctx, a, a.Command("revoke_user_tokens", "", ""), ref,
		decideWith(domain.RevokeCredentials))
	return err
}

// ListUserTokens returns a page of a person's active tokens, oldest first, for an admin.
func (s *Service) ListUserTokens(ctx context.Context, a auth.Actor, ref, after string, limit int) ([]store.ApiToken, string, error) {
	if err := s.RequireAdmin(ctx, a); err != nil {
		return nil, "", err
	}
	u, err := userByRef(ctx, s.q, ref)
	if err != nil {
		return nil, "", err
	}
	return s.ListTokens(ctx, auth.Actor{UserID: u.ID}, after, limit)
}

// personDecision decides on a person, reading more through the command's transaction if it needs to.
type personDecision func(ctx context.Context, q *store.Queries, p domain.Person) ([]kernel.Event, error)

func decideWith(decide func(domain.Person) ([]kernel.Event, error)) personDecision {
	return func(_ context.Context, _ *store.Queries, p domain.Person) ([]kernel.Event, error) { return decide(p) }
}

// managePerson runs a people-management decision on the person ref names, in one transaction: the actor must be
// an admin, and the hub's active admins are locked first, so concurrent changes can't remove the last one.
func (s *Service) managePerson(ctx context.Context, a auth.Actor, cmd eventstore.Command, ref string, decide personDecision) (store.User, error) {
	out, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		q := store.New(tx)
		admins, err := q.LockActiveAdmins(ctx)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		if err := requireAdmin(ctx, q, a); err != nil {
			return eventstore.Decision[string]{}, err
		}
		p := domain.Person{ActiveAdmins: len(admins)}
		u, err := userByRef(ctx, q, ref)
		switch {
		case err == nil:
			p.Exists, p.ID, p.Role, p.Deactivated = true, u.ID, u.Role, u.DeactivatedAt != nil
			if p.UnrevokedTokens, err = q.UnrevokedTokenIDsOfUser(ctx, u.ID); err != nil {
				return eventstore.Decision[string]{}, err
			}
			runners, err := q.ActiveRunnersOfUser(ctx, u.ID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			for _, r := range runners {
				p.ActiveRunners = append(p.ActiveRunners, toRunner(r))
			}
		case !errors.Is(err, domain.ErrUserNotFound):
			return eventstore.Decision[string]{}, err
		}
		events, err := decide(ctx, q, p)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		return eventstore.Decision[string]{Events: identityEvents(events), Redactions: revokedRunnerRedactions(events), Result: p.ID}, nil
	})
	if err != nil {
		return store.User{}, err
	}
	return s.q.UserByID(ctx, out.Result)
}

// requireAdmin is RequireAdmin through the command's transaction.
func requireAdmin(ctx context.Context, q *store.Queries, a auth.Actor) error {
	if a.Kind != auth.KindUser {
		return ErrAdminRequired
	}
	u, err := q.UserByID(ctx, a.UserID)
	if err != nil {
		return err
	}
	if u.Role != domain.RoleAdmin || u.DeactivatedAt != nil {
		return ErrAdminRequired
	}
	return nil
}

// userByRef finds a person by id (usr_…) or handle (bob, @bob).
func userByRef(ctx context.Context, q *store.Queries, ref string) (store.User, error) {
	var u store.User
	var err error
	if kernel.HasPrefix(ref, "usr") {
		u, err = q.UserByID(ctx, ref)
	} else {
		u, err = q.UserByHandle(ctx, trimAt(ref))
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return store.User{}, domain.ErrUserNotFound
	}
	return u, err
}

func trimAt(handle string) string {
	if len(handle) > 0 && handle[0] == '@' {
		return handle[1:]
	}
	return handle
}

// TxActors answers questions about people and agents through a transaction, for in-transaction policies (the
// inbox's). It has no state, so it can be wired before the event store exists.
type TxActors struct{}

// Profiles resolves user and agent ids to how they are shown, read through tx. Unknown ids are left out.
func (TxActors) Profiles(ctx context.Context, tx pgx.Tx, ids []string) (map[string]auth.Profile, error) {
	return profiles(ctx, store.New(tx), ids)
}

// ProfilesByHandle resolves handles (anna, anna/agent) to profiles, read through tx so a command sees the people
// its own transaction created. Unknown handles are left out.
func (TxActors) ProfilesByHandle(ctx context.Context, tx pgx.Tx, handles []string) (map[string]auth.Profile, error) {
	return profilesByHandle(ctx, store.New(tx), handles)
}

// Unit returns the actor ids that form actorID's unit (ADR-0005), read through tx.
func (TxActors) Unit(ctx context.Context, tx pgx.Tx, actorID string) ([]string, error) {
	return unit(ctx, store.New(tx), actorID)
}

// HasRunner reports whether the agent has a runner that isn't revoked, read through tx (#167).
func (TxActors) HasRunner(ctx context.Context, tx pgx.Tx, agentID string) (bool, error) {
	return store.New(tx).AgentHasRunner(ctx, agentID)
}

// HasOnlineRunner reports whether the agent has a runner that isn't revoked and is connected (presence isn't
// offline), read through tx (#279).
func (TxActors) HasOnlineRunner(ctx context.Context, tx pgx.Tx, agentID string) (bool, error) {
	return store.New(tx).AgentHasOnlineRunner(ctx, agentID)
}

// RunnerRemoved reports whether the runner was revoked, read through tx: a command start checks it under the append lock (#877).
func (TxActors) RunnerRemoved(ctx context.Context, tx pgx.Tx, runnerID string) (bool, error) {
	r, err := store.New(tx).RunnerByID(ctx, runnerID)
	if err != nil {
		return false, err
	}
	return r.RevokedAt != nil, nil
}

// TxRepos answers whether a repo is on the org's list through a transaction (messaging's channels and threads, #291).
type TxRepos struct{}

// KnownRepo reports whether the repo (a normalised remote) is on the org's list, read through tx (#603).
func (TxRepos) KnownRepo(ctx context.Context, tx pgx.Tx, repo string) (bool, error) {
	known, err := store.New(tx).ActiveOrgRepos(ctx, []string{repo})
	return len(known) > 0, err
}

// Deactivated returns which of these people and agents are deactivated (a deactivated person's personal agent is
// too), read through tx.
func (TxActors) Deactivated(ctx context.Context, tx pgx.Tx, ids []string) (map[string]bool, error) {
	rows, err := store.New(tx).DeactivatedActors(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(rows))
	for _, id := range rows {
		out[id] = true
	}
	return out, nil
}
