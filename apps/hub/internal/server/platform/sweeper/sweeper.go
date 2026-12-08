// Package sweeper runs a periodic job: the one loop every timer in the server shares.
package sweeper

import (
	"context"
	"time"
)

// Every calls fn now and then every interval until ctx is cancelled. fn logs its own errors.
func Every(ctx context.Context, interval time.Duration, fn func(ctx context.Context)) {
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for {
		fn(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
