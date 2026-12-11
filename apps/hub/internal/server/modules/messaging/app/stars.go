package app

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// Stars (#654): a person's own pin of a channel or direct conversation. Like a notification mode the star is the
// person's alone: only their unit sees its event (ADR-0005), and what they can't see doesn't exist for them (ADR-0007).
// Stars are person-only (the spec's x-person-only): an agent never stars on behalf of its owner (ADR-0027).

// SetChannelStar stars or unstars the channel (id or name) for the actor and returns the channel as they see it.
func (s *Service) SetChannelStar(ctx context.Context, a auth.Actor, idemKey, ref string, starred bool) (ChannelView, error) {
	out, err := eventstore.Execute(ctx, s.events, a.Command("set_channel_star", idemKey, eventstore.HashRequest(ref, starred)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			q := store.New(tx)
			sp, err := resolveChannel(ctx, q, ref)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			return s.decideStar(ctx, q, a, sp.ID, starred)
		})
	if err != nil {
		return ChannelView{}, err
	}
	return s.Channel(ctx, a, out.Result)
}

// SetDirectConversationStar stars or unstars the direct conversation for the actor. A conversation the actor can't
// see is not found.
func (s *Service) SetDirectConversationStar(ctx context.Context, a auth.Actor, idemKey, id string, starred bool) (DirectView, error) {
	unit, err := s.unit(ctx, a)
	if err != nil {
		return DirectView{}, err
	}
	out, err := eventstore.Execute(ctx, s.events, a.Command("set_direct_conversation_star", idemKey, eventstore.HashRequest(id, starred)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			q := store.New(tx)
			sp, err := resolveDirect(ctx, q, id)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			d, err := directState(ctx, q, sp)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			if !d.VisibleTo(unit) {
				return eventstore.Decision[string]{}, domain.ErrConversationNotFound
			}
			return s.decideStar(ctx, q, a, sp.ID, starred)
		})
	if err != nil {
		return DirectView{}, err
	}
	return s.Direct(ctx, a, out.Result)
}

func (s *Service) decideStar(ctx context.Context, q *store.Queries, a auth.Actor, spaceID string, starred bool) (eventstore.Decision[string], error) {
	current, err := q.IsSpaceStarred(ctx, store.IsSpaceStarredParams{ActorID: a.ID, SpaceID: spaceID})
	if err != nil {
		return eventstore.Decision[string]{}, err
	}
	events := domain.SetStar(spaceID, current, starred)
	out := make([]eventstore.NewEvent, len(events))
	for i, e := range events {
		out[i] = eventstore.NewEvent{Subject: "star:" + a.ID, Scope: auth.ActorScope(a.ID), Data: e}
	}
	return eventstore.Decision[string]{Events: out, Result: spaceID}, nil
}

// starred returns which of the spaces the actor starred.
func (s *Service) starred(ctx context.Context, a auth.Actor, ids []string) (map[string]bool, error) {
	out := make(map[string]bool)
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.q.StarredSpaces(ctx, store.StarredSpacesParams{ActorID: a.ID, SpaceIds: ids})
	if err != nil {
		return nil, err
	}
	for _, id := range rows {
		out[id] = true
	}
	return out, nil
}
