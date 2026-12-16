package app

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// ThreadOf resolves a message id (any message in a thread, or its root) to the id of its thread, as the server
// records it: the scope check of a session token uses this, never a thread id the client names. A message that
// doesn't exist is ErrThreadNotFound.
func (s *Service) ThreadOf(ctx context.Context, messageID string) (string, error) {
	m, err := s.q.MessageByID(ctx, messageID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrThreadNotFound
	}
	return m.ThreadID, err
}

// ThreadScope resolves a message id (any message in a thread, or its root) to the id of its thread and the scope of
// the events that happen in it (#279): "org" for a channel, "space:<id>" for the rest. ErrThreadNotFound for none.
func (s *Service) ThreadScope(ctx context.Context, messageID string) (threadID, scope string, err error) {
	m, err := s.q.MessageByID(ctx, messageID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", domain.ErrThreadNotFound
	}
	if err != nil {
		return "", "", err
	}
	sp, err := s.q.SpaceByID(ctx, m.SpaceID)
	if err != nil {
		return "", "", err
	}
	return m.ThreadID, scopeOf(sp), nil
}

// ThreadPlace resolves a message id (any message in a thread, or its root) to the id of its thread and the scope of the events
// that happen in it, for an actor who may read it: ErrThreadNotFound for an unknown thread and for one the actor can't see
// (ADR-0007), as every read of a thread answers. A session token reads only what SessionMayRead allows. Artifacts (ADR-0039)
// are as visible as their thread, and this is the cheap check: two lookups, no messages.
func (s *Service) ThreadPlace(ctx context.Context, a auth.Actor, ref string) (threadID, scope string, err error) {
	m, err := s.q.MessageByID(ctx, ref)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", domain.ErrThreadNotFound
	}
	if err != nil {
		return "", "", err
	}
	sp, err := s.q.SpaceByID(ctx, m.SpaceID)
	if err != nil {
		return "", "", err
	}
	if ok, err := s.visibleTo(ctx, sp, a.ID); err != nil {
		return "", "", err
	} else if !ok {
		return "", "", domain.ErrThreadNotFound
	}
	if ok, err := s.SessionMayRead(ctx, a, m.ID); err != nil {
		return "", "", err
	} else if !ok {
		return "", "", domain.ErrThreadNotFound
	}
	return m.ThreadID, scopeOf(sp), nil
}

// ScopeOfThread is the scope of the events of a thread, read through tx (#279); ok is false for an unknown thread.
func (TxThreads) ScopeOfThread(ctx context.Context, tx pgx.Tx, threadID string) (scope string, ok bool, err error) {
	q := store.New(tx)
	m, err := q.MessageByID(ctx, threadID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	sp, err := q.SpaceByID(ctx, m.SpaceID)
	if err != nil {
		return "", false, err
	}
	return scopeOf(sp), true, nil
}

// SessionMayRead reports whether a session token a may read the thread of a message, or the direct conversation
// spc_…: it is in the token's own threads, or the space is visible to the agent and to every trigger of the turn
// (ADR-0034 Amendment 1: visible(agent) ∩ visible(trigger), for each trigger actor of the turn's items). Everything else, such as the owner's other direct
// conversations, is closed. An `agent` token has no filter. A ref that names nothing is true: the operation then
// answers not found, and nothing was read.
func (s *Service) SessionMayRead(ctx context.Context, a auth.Actor, ref string) (bool, error) {
	if a.Session == nil || a.Session.Scope == auth.ScopeAgent {
		return true, nil
	}
	var sp store.Space
	if kernel.HasPrefix(ref, "spc") {
		var err error
		if sp, err = s.q.SpaceByID(ctx, ref); errors.Is(err, pgx.ErrNoRows) {
			return true, nil
		} else if err != nil {
			return false, err
		}
	} else {
		m, err := s.q.MessageByID(ctx, ref)
		if errors.Is(err, pgx.ErrNoRows) {
			return true, nil
		}
		if err != nil {
			return false, err
		}
		if a.Session.InThreads(m.ThreadID) {
			return true, nil
		}
		if sp, err = s.q.SpaceByID(ctx, m.SpaceID); err != nil {
			return false, err
		}
	}
	return s.visibleToAgentAndTrigger(ctx, sp, a)
}

// visibleToAgentAndTrigger is the read intersection of a `thread` token. A `brief` token has no trigger and reads
// nothing beyond its own threads.
func (s *Service) visibleToAgentAndTrigger(ctx context.Context, sp store.Space, a auth.Actor) (bool, error) {
	if a.Session.Scope != auth.ScopeThread || len(a.Session.TriggerIDs) == 0 {
		return false, nil
	}
	for _, id := range append([]string{a.ID}, a.Session.TriggerIDs...) {
		if ok, err := s.visibleTo(ctx, sp, id); err != nil || !ok {
			return false, err
		}
	}
	return true, nil
}

// ThreadReadableBy resolves a message id (any message in a thread) to its thread when every one of the actors may
// see the space it is in (ADR-0007): a scope ask can only name what the owner and the agent can open. A message that
// doesn't exist, or a thread one of them can't see, is ErrThreadNotFound, so a scope ask is no way to probe for threads.
// The title is the root message's first line, for the card.
func (s *Service) ThreadReadableBy(ctx context.Context, messageID string, actorIDs ...string) (threadID, title string, err error) {
	m, err := s.q.MessageByID(ctx, messageID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", domain.ErrThreadNotFound
	}
	if err != nil {
		return "", "", err
	}
	sp, err := s.q.SpaceByID(ctx, m.SpaceID)
	if err != nil {
		return "", "", err
	}
	for _, id := range actorIDs {
		if ok, err := s.visibleTo(ctx, sp, id); err != nil {
			return "", "", err
		} else if !ok {
			return "", "", domain.ErrThreadNotFound
		}
	}
	root, err := s.q.MessageByID(ctx, m.ThreadID)
	if err != nil {
		return m.ThreadID, "", nil
	}
	return m.ThreadID, titleOf(root.Body), nil
}

// ChannelOf resolves a channel's name or id to its id and name. Swarm and direct spaces aren't channels
// (ErrChannelNotFound).
func (s *Service) ChannelOf(ctx context.Context, ref string) (id, name string, err error) {
	sp, err := resolveChannel(ctx, s.q, ref)
	if err != nil {
		return "", "", err
	}
	return sp.ID, deref(sp.Name), nil
}

// SpaceOf is the space (channel or conversation) a message is in, as the server records it; ErrThreadNotFound for none.
func (s *Service) SpaceOf(ctx context.Context, messageID string) (string, error) {
	m, err := s.q.MessageByID(ctx, messageID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrThreadNotFound
	}
	return m.SpaceID, err
}
