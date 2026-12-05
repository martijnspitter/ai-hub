package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// SessionTokenTTL is how long a session token lives (ADR-0034 decision 7), like a runner token.
const SessionTokenTTL = time.Hour

// WithSessionLiveness says how the service asks whether the session  a session token is bound to is
// still alive (the sessions and swarms modules implement it). Without it, session tokens never authenticate.
func WithSessionLiveness(live auth.SessionLiveness) Option {
	return func(s *Service) { s.sessionLive = live }
}

var _ auth.SessionTokens = (*Service)(nil)

// IssueSessionToken mints a session token in the caller's transaction: it ends the tokens the session already has
// (a new mint for the same session revokes the previous one) and stores the new one, hashed. The caller decided
// everything in spec from the hub's own records; the secret is returned once and never stored.
func (s *Service) IssueSessionToken(ctx context.Context, tx pgx.Tx, spec auth.SessionTokenSpec) (auth.IssuedSessionToken, error) {
	if spec.Scope.Rank() == 0 || spec.UserID == "" || spec.AgentID == "" || spec.RunnerID == "" || spec.ThreadID == "" ||
		spec.Ref.SessionID == "" {
		return auth.IssuedSessionToken{}, fmt.Errorf("incomplete session token spec")
	}
	token, hash, err := newToken()
	if err != nil {
		return auth.IssuedSessionToken{}, err
	}
	ttl := spec.TTL
	if ttl <= 0 {
		ttl = SessionTokenTTL
	}
	out := auth.IssuedSessionToken{Token: token, ID: kernel.NewID("tok"), ExpiresAt: s.clock.Now().Add(ttl)}
	q := store.New(tx)
	if err := q.RevokeSessionTokens(ctx, &spec.Ref.SessionID); err != nil {
		return auth.IssuedSessionToken{}, err
	}
	scope, mode := string(spec.Scope), spec.Mode
	first := ""
	if len(spec.TriggerIDs) > 0 {
		first = spec.TriggerIDs[0]
	}
	err = q.InsertSessionToken(ctx, store.InsertSessionTokenParams{
		ID: out.ID, UserID: spec.UserID, AgentID: &spec.AgentID, RunnerID: &spec.RunnerID, TokenHash: hash, Name: spec.Name,
		ExpiresAt: out.ExpiresAt, Scope: &scope, ThreadID: &spec.ThreadID, TriggerActorID: optional(first), Mode: &mode,
		SessionID: &spec.Ref.SessionID, TriggerActorIds: spec.TriggerIDs, SwarmID: optional(spec.SwarmID), Harness: optional(spec.Harness), Repo: optional(spec.Repo), Label: optional(spec.Label), CreatedAt: s.clock.Now(),
	})
	if err != nil {
		return auth.IssuedSessionToken{}, fmt.Errorf("store session token: %w", err)
	}
	return out, nil
}

// LatestSessionToken is the latest token minted for the session , live or not; nil when there is none.
func (s *Service) LatestSessionToken(ctx context.Context, ref auth.SessionRef) (*auth.PreviousSessionToken, error) {
	row, err := s.q.LatestSessionToken(ctx, &ref.SessionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	scope, ok := auth.ParseSessionScope(deref(row.Scope))
	if !ok {
		return nil, fmt.Errorf("token %s has an invalid session scope", row.ID)
	}
	return &auth.PreviousSessionToken{Scope: scope, ThreadID: deref(row.ThreadID), TriggerIDs: triggerActors(row)}, nil
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// sessionRefOf is what a stored session token is bound to.
func sessionRefOf(t store.ApiToken) auth.SessionRef {
	ref := auth.SessionRef{SessionID: deref(t.SessionID)}
	if t.AgentID != nil {
		ref.AgentID = *t.AgentID
	}
	return ref
}

// sessionAlive reports whether what the session token t is bound to still lives. A token with no binding (a test
// fixture) is not tied to anything; one with a binding and no way to ask is dead.
func (s *Service) sessionAlive(ctx context.Context, t store.ApiToken) (bool, error) {
	ref := sessionRefOf(t)
	if ref.SessionID == "" {
		return true, nil
	}
	if s.sessionLive == nil {
		return false, nil
	}
	return s.sessionLive(ctx, ref)
}

// triggerActors are the actors that triggered the turn a token was minted for: the list column, or for a row minted
// before it existed the one actor it had.
func triggerActors(t store.ApiToken) []string {
	if len(t.TriggerActorIds) > 0 {
		return t.TriggerActorIds
	}
	if t.TriggerActorID != nil {
		return []string{*t.TriggerActorID}
	}
	return nil
}

// LastLeadWakeMint is when a lead wake's token was last minted for the swarm; nil when never.
func (s *Service) LastLeadWakeMint(ctx context.Context, swarmID string) (*time.Time, error) {
	at, err := s.q.LastLeadWakeMint(ctx, &swarmID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &at, err
}

// RevokeRunnersSessionToken ends a session token of a session of the runner, when the runner's turn ends.
func (s *Service) RevokeRunnersSessionToken(ctx context.Context, runnerID, tokenID string) (bool, error) {
	n, err := s.q.RevokeRunnersSessionToken(ctx, store.RevokeRunnersSessionTokenParams{ID: tokenID, RunnerID: &runnerID})
	return n > 0, err
}
