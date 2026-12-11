package app

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// Session tokens (ADR-0034, slice 2): the hub mints the token a session runs with, and decides its scope and mode
// from its own records of what triggered the turn, never from the request.

// grantedMode is the mode a session on the thread may run in. The hub decides it from the thread's approved wake or
// handoff (asks): a mode that is absent takes the wake's (work when it was approved for work, else talk), and a work
// session needs a work approval, or it is 403 mode_not_granted. Talk is read-only and always granted: asking for
// less than was approved narrows, never widens. A sub-agent's brief thread is work: the lead started the swarm in an
// owner work-mode turn, and the sub-agent runs while the hub's record says it does.
func (s *Service) grantedMode(ctx context.Context, agentID, threadID, asked string) (string, error) {
	var modes []string
	if s.subAgents != nil {
		isBrief, running, err := s.subAgents.BriefOfThread(ctx, agentID, threadID)
		if err != nil {
			return "", err
		}
		if isBrief {
			if !running {
				return "", domain.ErrModeNotGranted
			}
			modes = []string{domain.ModeTalk, domain.ModeWork}
		}
	}
	if modes == nil && s.triggers != nil {
		trigger, err := s.triggers.SessionTrigger(ctx, agentID, threadID)
		if err != nil {
			return "", err
		}
		modes = trigger.Modes
	}
	switch {
	case asked == "":
		if slices.Contains(modes, domain.ModeWork) {
			return domain.ModeWork, nil
		}
		return domain.ModeTalk, nil
	case asked == domain.ModeWork && !slices.Contains(modes, domain.ModeWork):
		return "", domain.ErrModeNotGranted
	}
	return asked, nil // talk, or work with a work approval; an unknown mode is the domain's to refuse
}

// Minted is a new session token with what the hub bound it to.
type Minted struct {
	Token      auth.IssuedSessionToken
	Scope      auth.SessionScope
	Mode       string
	SessionID  string
	ThreadID   string
	TriggerIDs []string
}

// MintRequest is what a runner says about a turn: the session, and what the turn is for. Never a scope: the hub derives
// it from its own records of each item, and of the swarm for a lead wake.
type MintRequest struct {
	SessionID string
	ItemIDs   []string // the agent's inbox items the turn runs for
	SwarmID   string   // a lead wake: the swarm whose sub-agent ended
	// InvocationID is a command run (ADR-0038): the invocation the turn runs for. The hub's record says who asked for it.
	InvocationID string
	Label        string // how the runner names the session (a short label, for `via`): the session itself can't set it
}

// MintSessionToken mints the token for a session of the runner a. Runner tokens only. The session must be one of a's
// agent that a started and someone holds, its repo (if any) one the runner reported, and its mode one that was granted.
// The scope is derived from the hub's records of what the turn is for (see scopeOf): a sub-agent's brief thread is
// `brief`; otherwise the narrowest scope across the turn's items, the owner's own words `agent`, anyone else's `thread`
// (every distinct trigger actor is copied into the token), and a lead wake `agent`. A new mint for the same session ends
// the previous token, and is refused when the previous token was narrower than this turn warrants.
func (s *Service) MintSessionToken(ctx context.Context, a auth.Actor, req MintRequest) (Minted, error) {
	if a.Kind != auth.KindAgent || a.RunnerID == "" || a.Session != nil {
		return Minted{}, auth.ErrRunnerOnly
	}
	if s.triggers == nil || s.tokens == nil || s.subAgents == nil {
		return Minted{}, errors.New("session tokens are not configured")
	}
	row, err := s.q.SessionByID(ctx, req.SessionID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && (row.AgentID != a.ID || row.RunnerID == nil || *row.RunnerID != a.RunnerID)) {
		return Minted{}, domain.ErrNotFound // not this runner's session
	}
	if err != nil {
		return Minted{}, err
	}
	if row.Repo != nil {
		if ok, err := s.runnerAccepts(ctx, a.RunnerID, *row.Repo); err != nil {
			return Minted{}, err
		} else if !ok {
			return Minted{}, errRepoNotReported
		}
	}
	spec := auth.SessionTokenSpec{
		UserID: a.UserID, AgentID: a.ID, RunnerID: a.RunnerID, Ref: auth.SessionRef{AgentID: a.ID, SessionID: row.ID},
		Mode: row.Mode, Harness: row.Harness, Label: req.Label, ThreadID: row.ThreadID, Name: "session " + row.ID,
	}
	if row.Repo != nil {
		spec.Repo = *row.Repo
	}
	if spec.Scope, spec.TriggerIDs, spec.SwarmID, err = s.scopeOf(ctx, a.ID, row, req); err != nil {
		return Minted{}, err
	}
	if prev, err := s.tokens.LatestSessionToken(ctx, spec.Ref); err != nil {
		return Minted{}, err
	} else if prev != nil && prev.Scope.Rank() < spec.Scope.Rank() {
		return Minted{}, domain.ErrScopeNarrower // a session's token never widens: a new session takes the wider turn
	}
	return s.mint(ctx, a, spec, row.ID)
}

// scopeOf is the scope of the token for session row, who triggered the turn, and the swarm of a lead wake. A
// sub-agent's brief thread is `brief` (and the sub-agent must run): it needs no items. Any other thread needs the items
// the turn runs for (each the agent's, in this thread, with an approved wake or handoff, from the hub's records) or a
// lead wake the hub's swarm record allows. `agent` for the owner's own words (and the lead wake), `thread` for anyone
// else's, including the agent's own (a session someone else steers can write a message that wakes its agent: that must
// not widen it): the narrowest across all of them. The mode must be one every item was granted.
func (s *Service) scopeOf(ctx context.Context, agentID string, row store.ThreadSession, req MintRequest) (auth.SessionScope, []string, string, error) {
	isBrief, running, err := s.subAgents.BriefOfThread(ctx, agentID, row.ThreadID)
	if err != nil {
		return "", nil, "", err
	}
	if isBrief {
		if !running {
			return "", nil, "", domain.ErrNotHeld
		}
		return auth.ScopeBrief, nil, "", nil
	}
	if len(req.ItemIDs) == 0 && req.SwarmID == "" && req.InvocationID == "" {
		return "", nil, "", domain.ErrTurnRequired
	}
	profiles, err := s.directory.Profiles(ctx, []string{agentID})
	if err != nil {
		return "", nil, "", err
	}
	owner := ""
	if p := profiles[agentID]; p.OnBehalfOf != nil {
		owner = p.OnBehalfOf.ID
	}
	var actors, modes []string
	if req.InvocationID != "" {
		invoker, err := s.commandInvoker(ctx, agentID, row.ThreadID, req.InvocationID)
		if err != nil {
			return "", nil, "", err
		}
		actors, modes = []string{invoker}, []string{domain.ModeTalk}
	}
	if len(req.ItemIDs) > 0 {
		trigger, err := s.triggers.TurnTrigger(ctx, agentID, row.ThreadID, req.ItemIDs)
		if err != nil {
			return "", nil, "", err
		}
		if !trigger.Found {
			return "", nil, "", domain.ErrTriggerUnknown
		}
		actors, modes = append(actors, trigger.ActorIDs...), append(modes, trigger.Modes...)
	}
	if req.SwarmID != "" {
		if actors, modes, err = s.leadWakeTrigger(ctx, agentID, owner, row.ThreadID, req.SwarmID, actors, modes); err != nil {
			return "", nil, "", err
		}
	}
	if row.Mode == domain.ModeWork && !slices.Contains(modes, domain.ModeWork) {
		return "", nil, "", domain.ErrModeNotGranted
	}
	scope := auth.ScopeAgent
	for _, actor := range actors {
		if actor != owner {
			scope = auth.ScopeThread // the narrowest across the turn's items
		}
	}
	return scope, actors, req.SwarmID, nil
}

// leadWakeTrigger adds a lead wake to the turn's trigger (#195): the swarm must be the agent's, working, started from this thread,
// with a sub-agent that ended since the previous lead-wake mint. The wake is the owner's own: its turn is work mode.
func (s *Service) leadWakeTrigger(ctx context.Context, agentID, owner, threadID, swarmID string, actors, modes []string) ([]string, []string, error) {
	since, err := s.tokens.LastLeadWakeMint(ctx, swarmID)
	if err != nil {
		return nil, nil, err
	}
	ok, err := s.subAgents.LeadWakeAllowed(ctx, agentID, swarmID, threadID, since)
	if err != nil {
		return nil, nil, err
	}
	if !ok || owner == "" {
		return nil, nil, domain.ErrTriggerUnknown
	}
	if !slices.Contains(actors, owner) {
		actors = append(actors, owner)
	}
	if modes == nil {
		modes = []string{domain.ModeWork} // the lead's wake turn is work mode: it started the swarm in the owner's work turn
	}
	return actors, modes, nil
}

// commandInvoker is who asked for the command run the turn is for (ADR-0038 decision 2): the invoker is the trigger, so the
// owner's own invocation is an owner-trigger turn (`agent`) and the agent's own (a session someone else steers can run a read
// command) stays `thread`. Talk mode only: no work mode is granted for a command, whatever its effects. The hub's record must
// have the invocation running for this agent in this thread.
func (s *Service) commandInvoker(ctx context.Context, agentID, threadID, invocationID string) (string, error) {
	if s.invocations == nil {
		return "", domain.ErrTriggerUnknown
	}
	invoker, found, err := s.invocations.CommandTrigger(ctx, agentID, threadID, invocationID)
	if err != nil {
		return "", err
	}
	if !found {
		return "", domain.ErrTriggerUnknown
	}
	return invoker, nil
}

// RevokeSessionToken ends a session token of a session of the runner a when its turn ends. Runner tokens only; a token
// of another runner's session, or one that isn't a session token, is not found.
func (s *Service) RevokeSessionToken(ctx context.Context, a auth.Actor, tokenID string) error {
	if a.Kind != auth.KindAgent || a.RunnerID == "" || a.Session != nil {
		return auth.ErrRunnerOnly
	}
	ok, err := s.tokens.RevokeRunnersSessionToken(ctx, a, tokenID)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrNotFound
	}
	return nil
}

// mint stores the token and the session.token_issued event in one transaction, with the session locked and held. No
// Idempotency-Key: a replay would have to store the token, so a retry mints a new one, which ends the first.
func (s *Service) mint(ctx context.Context, a auth.Actor, spec auth.SessionTokenSpec, sessionID string) (Minted, error) {
	var issued auth.IssuedSessionToken
	_, err := eventstore.Execute(ctx, s.events, a.Command("create_session_token", "", ""),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			locked, err := store.New(tx).LockSession(ctx, sessionID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			switch {
			case locked.State == domain.StateEnded:
				return eventstore.Decision[string]{}, domain.ErrEnded
			case toSession(locked).HeldBy(s.clock.Now()) == "":
				return eventstore.Decision[string]{}, domain.ErrNotHeld
			}
			if issued, err = s.tokens.IssueSessionToken(ctx, tx, spec); err != nil {
				return eventstore.Decision[string]{}, err
			}
			ev := domain.SessionTokenIssued{
				TokenID: issued.ID, AgentID: spec.AgentID, RunnerID: spec.RunnerID, SessionID: sessionID, ThreadID: spec.ThreadID,
				Scope: string(spec.Scope), Mode: spec.Mode, TriggerID: first(spec.TriggerIDs), TriggerIDs: spec.TriggerIDs, SwarmID: spec.SwarmID, ExpiresAt: issued.ExpiresAt,
			}
			// The token ledger's events (token.issued, token.revoked for the replaced tokens) come with the token.
			events := append([]eventstore.NewEvent{{Subject: "thread_session:" + sessionID, Scope: auth.ActorScope(spec.AgentID), Data: ev}}, issued.Audit...)
			return eventstore.Decision[string]{Events: events, Result: issued.ID}, nil
		})
	if err != nil {
		return Minted{}, err
	}
	return Minted{Token: issued, Scope: spec.Scope, Mode: spec.Mode, SessionID: sessionID, ThreadID: spec.ThreadID, TriggerIDs: spec.TriggerIDs}, nil
}

// TokenLive reports whether what a session token is bound to still lives: a thread session of the agent that isn't
// ended and that someone holds (release, stop, an expired hold and the end of a session all end its token); for a
// sub-agent's session also a sub-agent that still runs (ADR-0034 decision 8). The identity module asks on every
// request with a session token.
func (s *Service) TokenLive(ctx context.Context, ref auth.SessionRef) (bool, error) {
	row, err := s.q.SessionByID(ctx, ref.SessionID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && row.AgentID != ref.AgentID) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if row.State == domain.StateEnded || toSession(row).HeldBy(s.clock.Now()) == "" {
		return false, nil
	}
	if s.subAgents == nil {
		return true, nil
	}
	isBrief, running, err := s.subAgents.BriefOfThread(ctx, ref.AgentID, row.ThreadID)
	return !isBrief || running, err
}

func first(ids []string) string {
	if len(ids) == 0 {
		return ""
	}
	return ids[0]
}

// HoldOf says whether an agent's session is held now and which hold it is: the seq of the event that took the hold
// (thread_session.started, or a hold after the previous one ended or lapsed). A scope grant "for this turn" is bound
// to the hold it was asked in (ADR-0034 Scope asks), so a session that is held again, idle and resumed, doesn't get
// it back. A session that doesn't exist, belongs to another agent, is ended or isn't held is not held.
func (s *Service) HoldOf(ctx context.Context, agentID, sessionID string) (holdSeq int64, held bool, err error) {
	row, err := s.q.SessionByID(ctx, sessionID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && row.AgentID != agentID) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	if row.State == domain.StateEnded || toSession(row).HeldBy(s.clock.Now()) == "" {
		return row.HoldSeq, false, nil
	}
	return row.HoldSeq, true, nil
}
