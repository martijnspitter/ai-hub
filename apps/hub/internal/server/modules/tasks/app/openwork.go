package app

import (
	"context"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/tasks/store"
)

// ThreadsWithOpenWork says which of the threads are an open or claimed task (#287): the messaging module's closing
// rules ask, through a port the server wires. db is a transaction or the pool.
func ThreadsWithOpenWork(ctx context.Context, db store.DBTX, threadIDs []string) ([]string, error) {
	return store.New(db).ThreadsWithOpenTask(ctx, threadIDs)
}
