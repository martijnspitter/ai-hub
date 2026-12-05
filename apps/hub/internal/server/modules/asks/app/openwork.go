package app

import (
	"context"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/store"
)

// ThreadsWithOpenWork says which of the threads have an open ask or an unfinished handoff in them (#287): the
// messaging module's closing rules ask, through a port the server wires. db is a transaction or the pool.
func ThreadsWithOpenWork(ctx context.Context, db store.DBTX, threadIDs []string) ([]string, error) {
	q := store.New(db)
	asks, err := q.ThreadsWithOpenAsk(ctx, threadIDs)
	if err != nil {
		return nil, err
	}
	handoffs, err := q.ThreadsWithOpenHandoff(ctx, threadIDs)
	if err != nil {
		return nil, err
	}
	return append(asks, handoffs...), nil
}
