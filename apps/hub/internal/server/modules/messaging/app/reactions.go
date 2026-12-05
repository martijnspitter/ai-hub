package app

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// AddReaction puts the actor's reaction on a message (#300) and returns the message with its reactions. Anyone who
// can read the message may; see domain.AddReaction. Reactions are events about the message's thread, scoped like its
// posts, and they never reach the inbox or wake anyone: only inbox's ❓ policy reads them.
func (s *Service) AddReaction(ctx context.Context, a auth.Actor, idemKey, messageID, emoji string) (MessageView, error) {
	return s.react(ctx, a, "add_reaction", idemKey, messageID, emoji, domain.AddReaction)
}

// RemoveReaction takes the actor's reaction back and returns the message with its reactions.
func (s *Service) RemoveReaction(ctx context.Context, a auth.Actor, idemKey, messageID, emoji string) (MessageView, error) {
	return s.react(ctx, a, "remove_reaction", idemKey, messageID, emoji, domain.RemoveReaction)
}

func (s *Service) react(ctx context.Context, a auth.Actor, operation, idemKey, messageID, emoji string,
	decide func(domain.Message, bool, string) ([]kernel.Event, error),
) (MessageView, error) {
	// Whose agent the author is never changes: look it up before the command's transaction.
	owner := ""
	if m, err := s.q.MessageByID(ctx, messageID); err == nil {
		if owner, err = s.ownerOf(ctx, m.AuthorID); err != nil {
			return MessageView{}, err
		}
	}
	unit, err := s.unit(ctx, a)
	if err != nil {
		return MessageView{}, err
	}
	normalized, _ := domain.NormalizeReaction(emoji)
	out, err := eventstore.Execute(ctx, s.events, a.Command(operation, idemKey, eventstore.HashRequest(messageID, emoji)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			q := store.New(tx)
			locked, sp, state, err := lockMessage(ctx, q, messageID, unit)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			state.AuthorOwnerID = owner
			reacted, err := q.HasReacted(ctx, store.HasReactedParams{MessageID: messageID, Emoji: normalized, ActorID: a.ID})
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := decide(state, reacted, emoji)
			return decision(scopeOf(sp), events, err, locked.ID)
		})
	if err != nil {
		return MessageView{}, err
	}
	return s.Message(ctx, out.Result)
}
