package app

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
)

// StatusCards turns the status@1 cards an agent posts into updates of the thread's Overview (#548). The overview module
// implements it; Apply returns the events that record them, read through tx, in the scope of the message's events.
type StatusCards interface {
	Apply(ctx context.Context, tx pgx.Tx, actorID, threadID, scope string, cs []cards.Card) ([]eventstore.NewEvent, error)
}

// WithStatusCards makes an agent's status@1 card (deprecated) an update of its thread's Overview, not a card in the
// thread: the message is stored without it, and the Overview's own event records the update. A person's card stays.
func WithStatusCards(c StatusCards) Option { return func(s *Service) { s.statusCards = c } }

const statusCardKey = "status@1"

// takeStatusCards moves the status@1 cards of the messages that events post or edit, written by an agent, out of those
// events and into the Overview's updates, which it adds after them.
func (s *Service) takeStatusCards(ctx context.Context, tx pgx.Tx, a auth.Actor, events []eventstore.NewEvent) ([]eventstore.NewEvent, error) {
	if s.statusCards == nil || a.Kind != auth.KindAgent {
		return events, nil
	}
	out := make([]eventstore.NewEvent, 0, len(events))
	var more []eventstore.NewEvent
	for _, e := range events {
		var threadID string
		var taken, rest []cards.Card
		switch ev := e.Data.(type) {
		case domain.MessagePosted:
			if taken, rest = splitStatus(ev.Cards); len(taken) > 0 {
				threadID, ev.Cards = ev.ThreadID, rest
				e.Data = ev
			}
		case domain.MessageEdited:
			if taken, rest = splitStatus(ev.Cards); len(taken) > 0 {
				threadID, ev.Cards = ev.ThreadID, rest
				e.Data = ev
			}
		}
		out = append(out, e)
		if len(taken) == 0 {
			continue
		}
		updates, err := s.statusCards.Apply(ctx, tx, a.ID, threadID, e.Scope, taken)
		if err != nil {
			return nil, err
		}
		more = append(more, updates...)
	}
	return append(out, more...), nil
}

func splitStatus(cs []cards.Card) (taken, rest []cards.Card) {
	for _, c := range cs {
		if c.Key() == statusCardKey {
			taken = append(taken, c)
		} else {
			rest = append(rest, c)
		}
	}
	return taken, rest
}
