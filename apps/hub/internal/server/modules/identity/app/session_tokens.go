package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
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
	ended, err := q.RevokeSessionTokens(ctx, &spec.Ref.SessionID)
	if err != nil {
		return auth.IssuedSessionToken{}, err
	}
	for _, t := range ended {
		out.Audit = append(out.Audit, tokenEvent(tokenRevokedOf(t, domain.RevokedReplaced)))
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
	out.Audit = append(out.Audit, tokenEvent(domain.TokenIssued{
		TokenID: out.ID, Kind: domain.TokenKindSession, UserID: spec.UserID, AgentID: spec.AgentID, RunnerID: spec.RunnerID,
		SessionID: spec.Ref.SessionID, Name: spec.Name, Scope: scope, Mode: mode, ExpiresAt: out.ExpiresAt,
	}))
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
// The command is the runner's agent's, and token.revoked is appended unless it ended already.
func (s *Service) RevokeRunnersSessionToken(ctx context.Context, a auth.Actor, tokenID string) (bool, error) {
	runnerID := a.RunnerID
	found, err := s.q.HasRunnersSessionToken(ctx, store.HasRunnersSessionTokenParams{ID: tokenID, RunnerID: &runnerID})
	if err != nil || !found {
		return false, err
	}
	err = s.revokeToken(ctx, a.Command("revoke_session_token", "", ""), domain.RevokedTurnEnded,
		func(ctx context.Context, q *store.Queries) (store.ApiToken, error) {
			return q.RevokeRunnersSessionToken(ctx, store.RevokeRunnersSessionTokenParams{ID: tokenID, RunnerID: &runnerID})
		})
	return err == nil, err
}

// tokenEvent wraps a token event for the log: about the token, scoped to its owner's unit (actor:<user id>: the
// person and their agent, as for the inbox), so nobody else's stream carries it. The admin audit log reads the
// events table by type, not by stream scope, so admins still see it there.
func tokenEvent(e kernel.Event) eventstore.NewEvent {
	id, owner := "", ""
	switch ev := e.(type) {
	case domain.TokenIssued:
		id, owner = ev.TokenID, ev.UserID
	case domain.TokenRevoked:
		id, owner = ev.TokenID, ev.UserID
	}
	return eventstore.NewEvent{Subject: "token:" + id, Scope: auth.ActorScope(owner), Data: e}
}

// tokenKindOf is the ledger kind of a stored token.
func tokenKindOf(t store.ApiToken) string {
	switch {
	case t.SessionID != nil:
		return domain.TokenKindSession
	case t.RunnerID != nil:
		return domain.TokenKindRunner
	case t.Kind == tokenKindAgent:
		return domain.TokenKindAgent
	}
	return domain.TokenKindPerson
}

func tokenRevokedOf(t store.ApiToken, reason string) domain.TokenRevoked {
	return domain.TokenRevoked{
		TokenID: t.ID, Kind: tokenKindOf(t), UserID: t.UserID, AgentID: deref(t.AgentID), RunnerID: deref(t.RunnerID),
		SessionID: deref(t.SessionID), Reason: reason,
	}
}
