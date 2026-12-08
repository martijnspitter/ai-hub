package app

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
)

// TxThreads answers questions about spaces and threads through a transaction, for in-transaction policies (the
// inbox's). It has no state, so it can be wired before the event store exists.
type TxThreads struct{}

// DirectParticipants returns the participants of a direct conversation, or nil for a channel, read through tx.
func (TxThreads) DirectParticipants(ctx context.Context, tx pgx.Tx, spaceID string) ([]string, error) {
	q := store.New(tx)
	sp, err := q.SpaceByID(ctx, spaceID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && sp.Kind != kindDirect) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d, err := directState(ctx, q, sp)
	return d.Participants, err
}

// ThreadAuthors returns everyone who has posted in the thread, in order of their first message, read through tx.
func (TxThreads) ThreadAuthors(ctx context.Context, tx pgx.Tx, threadID string) ([]string, error) {
	return store.New(tx).ThreadAuthors(ctx, threadID)
}

// MessageSeqs returns where in the event log each message of the thread was posted, by message id, read through tx.
func (TxThreads) MessageSeqs(ctx context.Context, tx pgx.Tx, threadID string) (map[string]int64, error) {
	rows, err := store.New(tx).MessageSeqsInThread(ctx, threadID)
	if err != nil {
		return nil, err
	}
	out := make(map[string]int64, len(rows))
	for _, r := range rows {
		out[r.ID] = r.Seq
	}
	return out, nil
}
