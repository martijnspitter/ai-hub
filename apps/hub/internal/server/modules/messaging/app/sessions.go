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
