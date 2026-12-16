package app

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// TxArtifacts checks, in the transaction of a message write, the artifacts the message's design@1 cards name (ADR-0039): messaging
// asks it through its own port.
type TxArtifacts struct{}

// CheckCards fails when one of the artifacts isn't in the thread, isn't a design or was withdrawn. The cards of a message that
// starts a thread name artifacts in a thread that doesn't exist yet, so they fail the first check. An artifact in another
// thread is answered as an unknown one, so a card can't be used to find out what exists elsewhere.
func (TxArtifacts) CheckCards(ctx context.Context, tx pgx.Tx, threadID string, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	rows, err := store.New(tx).ArtifactsByIDs(ctx, ids)
	if err != nil {
		return err
	}
	byID := make(map[string]store.Artifact, len(rows))
	for _, r := range rows {
		byID[r.ID] = r
	}
	for _, id := range ids {
		row, ok := byID[id]
		switch {
		case !ok || row.ThreadID != threadID:
			return named(domain.ErrCardArtifactNotInThread, id)
		case row.Kind != domain.KindDesign:
			return named(domain.ErrCardArtifactWrongKind, id)
		case row.WithdrawnAt != nil:
			return named(domain.ErrCardArtifactWithdrawn, id)
		}
	}
	return nil
}

// named is the domain error with the artifact it is about in its message.
func named(e *kernel.Error, id string) *kernel.Error {
	c := *e
	c.Message = fmt.Sprintf("%s (%s)", e.Message, id)
	return &c
}
