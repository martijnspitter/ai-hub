package app

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// swarmOf is the swarm channel a space is: its agent opened it (created_by).
func swarmOf(sp store.Space) domain.SwarmChannel {
	return domain.SwarmChannel{Exists: true, ID: sp.ID, AgentID: sp.CreatedBy, Archived: sp.ArchivedAt != nil}
}

// swarmScope is who may see a swarm channel's events: its agent's unit, answered by CanSeeScope.
func swarmScope(c domain.SwarmChannel) string { return "space:" + c.ID }

// swarmByRef is the swarm channel with id ref (spc_…), if ref is one.
func swarmByRef(ctx context.Context, q *store.Queries, ref string) (domain.SwarmChannel, bool, error) {
	if !kernel.HasPrefix(ref, "spc") {
		return domain.SwarmChannel{}, false, nil
	}
	sp, err := q.SpaceByID(ctx, ref)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && sp.Kind != kindSwarm) {
		return domain.SwarmChannel{}, false, nil
	}
	if err != nil {
		return domain.SwarmChannel{}, false, err
	}
	return swarmOf(sp), true, nil
}

// OpenSwarmChannel opens a swarm channel for the agent a (#175) and returns its id. The swarms module calls it.
func (s *Service) OpenSwarmChannel(ctx context.Context, a auth.Actor, idemKey, title string) (string, error) {
	id := kernel.NewID("spc")
	out, err := eventstore.Execute(ctx, s.events, a.Command("open_swarm_channel", idemKey, requestHash(title, "", nil)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			events, err := domain.OpenSwarmChannel(id, a.ID, title)
			return decision("space:"+id, events, err, id)
		})
	return out.Result, err
}

// ArchiveSwarmChannel archives the swarm channel id: the swarm's work is done. The swarms module calls it.
func (s *Service) ArchiveSwarmChannel(ctx context.Context, a auth.Actor, idemKey, id string) error {
	unit, err := s.unit(ctx, a)
	if err != nil {
		return err
	}
	_, err = eventstore.Execute(ctx, s.events, a.Command("archive_swarm_channel", idemKey, requestHash(id, "", nil)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			sp, err := store.New(tx).SpaceByID(ctx, id)
			if errors.Is(err, pgx.ErrNoRows) || (err == nil && sp.Kind != kindSwarm) {
				return eventstore.Decision[string]{}, domain.ErrSwarmChannelNotFound
			}
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.ArchiveSwarmChannel(swarmOf(sp), unit)
			return decision(swarmScope(swarmOf(sp)), events, err, id)
		})
	return err
}
