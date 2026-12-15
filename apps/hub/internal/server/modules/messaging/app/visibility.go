package app

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// CanSeeScope reports whether a may see events with this scope; the event stream (#9) filters with it.
// "org" events are for everyone; "space:<id>" events for whoever can see that space: everyone for a
// channel, the participants' units for a direct conversation (ADR-0005, ADR-0007). Other scopes are not visible.
func (s *Service) CanSeeScope(ctx context.Context, a auth.Actor, scope string) (bool, error) {
	if scope == orgScope {
		return true, nil
	}
	// A scheduled message's events (#309) are their author's alone, not their unit's.
	if author, ok := strings.CutPrefix(scope, "scheduled:"); ok {
		return a.ID == author, nil
	}
	id, ok := strings.CutPrefix(scope, "space:")
	if !ok {
		return false, nil
	}
	sp, err := s.q.SpaceByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return s.visibleTo(ctx, sp, a.ID)
}

// visibleTo is the one visibility predicate (ADR-0007): whether the actor (and so their unit) may see a space. A
// channel is visible to everyone, a swarm channel to its agent's unit, a direct conversation to its participants'
// units. Reads, listings, the event stream and a session token's read intersection (ADR-0034 Amendment 1) all ask it.
func (s *Service) visibleTo(ctx context.Context, sp store.Space, actorID string) (bool, error) {
	if sp.Kind == kindChannel {
		return true, nil
	}
	unit, err := s.directory.Unit(ctx, actorID)
	if err != nil {
		return false, err
	}
	if sp.Kind == kindSwarm {
		return swarmOf(sp).VisibleTo(unit), nil
	}
	d, err := directState(ctx, s.q, sp)
	if err != nil {
		return false, err
	}
	return d.VisibleTo(unit), nil
}
