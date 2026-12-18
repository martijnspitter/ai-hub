package app

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
)

// ArtifactCards checks the artifacts that design@1 and diff@1 cards name (ADR-0039 decision 1, ADR-0036): a card may only name
// artifacts of its own thread, of the kind it shows (a design, a diff), not withdrawn. The artifacts module implements it (artifactsapp.TxArtifacts); it runs in the write's
// transaction and answers with the domain error to return (a 422 with a hint).
type ArtifactCards interface {
	CheckCards(ctx context.Context, tx pgx.Tx, threadID string, refs []cards.ArtifactRef) error
}

// WithArtifactCards makes a message with a design@1 or diff@1 card name only artifacts the card may show; without it the card's artifacts
// are not checked (a hub without the artifacts module).
func WithArtifactCards(a ArtifactCards) Option { return func(s *Service) { s.artifactCards = a } }

// checkArtifactCards checks the design@1 and diff@1 cards of the messages that events post or edit, in the thread of each message. A message
// that starts a thread has no artifacts yet: its card is refused.
func (s *Service) checkArtifactCards(ctx context.Context, tx pgx.Tx, events []eventstore.NewEvent) error {
	if s.artifactCards == nil {
		return nil
	}
	for _, e := range events {
		var threadID string
		var attached []cards.Card
		switch ev := e.Data.(type) {
		case domain.MessagePosted:
			threadID, attached = ev.ThreadID, ev.Cards
		case domain.MessageEdited:
			threadID, attached = ev.ThreadID, ev.Cards
		default:
			continue
		}
		if refs := cards.ArtifactRefs(attached); len(refs) > 0 {
			if err := s.artifactCards.CheckCards(ctx, tx, threadID, refs); err != nil {
				return err
			}
		}
	}
	return nil
}
