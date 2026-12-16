package app

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
)

// EditMessage edits the body and/or the cards of the actor's own message at the version they read (#87); nil
// leaves a part as it is. Mentions in a new body are resolved for display; an edit notifies nobody. See
// domain.EditMessage for who may. Other modules' copies of the message may forbid it (ContentCopies.CheckEdit): the
// question of an open ask can't be edited (#128).
func (s *Service) EditMessage(ctx context.Context, a auth.Actor, idemKey, messageID string, ifMatch int, body *string, attached *[]cards.Card) (MessageView, error) {
	edit := domain.Edit{Body: body, Cards: attached}
	unit, err := s.unit(ctx, a)
	if err != nil {
		return MessageView{}, err
	}
	hash := eventstore.HashRequest(messageID, ifMatch, body, attached)
	out, err := eventstore.Execute(ctx, s.events, a.Command("edit_message", idemKey, hash),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			// Copies first, as deleting does: an answer locks its ask before the question's message, so the same
			// order here can't deadlock with it. Their verdict counts only for an edit that may and would happen.
			var refused error
			if s.copies != nil {
				var err error
				if refused, err = s.copies.CheckEdit(ctx, tx, messageID); err != nil {
					return eventstore.Decision[string]{}, err
				}
			}
			message, sp, state, err := lockMessage(ctx, store.New(tx), messageID, unit)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			edit := edit
			if body != nil {
				if edit.Mentions, err = s.MentionsTx(ctx, tx, *body); err != nil {
					return eventstore.Decision[string]{}, err
				}
			}
			events, err := domain.EditMessage(state, a.ID, ifMatch, edit)
			if err == nil && len(events) > 0 && refused != nil {
				err = refused
			}
			d, err := decision(scopeOf(sp), events, err, message.ID)
			if err != nil {
				return d, err
			}
			// Only an edit of the cards is checked: a body-only edit of a message whose design was withdrawn since is fine.
			if attached != nil {
				if err := s.checkArtifactCards(ctx, tx, d.Events); err != nil {
					return eventstore.Decision[string]{}, err
				}
			}
			if d.Events, err = s.takeStatusCards(ctx, tx, a, d.Events); err != nil {
				return eventstore.Decision[string]{}, err
			}
			return d, nil
		})
	if err != nil {
		return MessageView{}, err
	}
	return s.Message(ctx, out.Result)
}

// VisibleMessage returns one message if the actor can see it: messages in direct conversations only for the units
// of their participants (ADR-0007).
func (s *Service) VisibleMessage(ctx context.Context, a auth.Actor, id string) (MessageView, error) {
	m, err := s.q.MessageByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return MessageView{}, domain.ErrThreadNotFound
	}
	if err != nil {
		return MessageView{}, err
	}
	sp, err := s.q.SpaceByID(ctx, m.SpaceID)
	if err != nil {
		return MessageView{}, err
	}
	if sp.Kind == kindDirect {
		if _, err := s.Direct(ctx, a, sp.ID); errors.Is(err, domain.ErrConversationNotFound) {
			return MessageView{}, domain.ErrThreadNotFound
		} else if err != nil {
			return MessageView{}, err
		}
	}
	if sp.Kind == kindSwarm {
		unit, err := s.unit(ctx, a)
		if err != nil {
			return MessageView{}, err
		}
		if !swarmOf(sp).VisibleTo(unit) {
			return MessageView{}, domain.ErrThreadNotFound
		}
	}
	views, err := s.messageViews(ctx, []store.Message{m})
	if err != nil {
		return MessageView{}, err
	}
	return views[0], nil
}
