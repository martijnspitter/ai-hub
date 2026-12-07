package eventstore

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Listener wakes subscribers when events are committed (Postgres LISTEN/NOTIFY).
// Wake-ups are hints only: subscribers always read from their own cursor, so a lost
// notification just means waiting for the next poll.
type Listener struct {
	pool   *pgxpool.Pool
	logger *slog.Logger

	mu   sync.Mutex
	subs map[chan struct{}]struct{}
}

// NewListener creates a Listener; call Run to start it.
func NewListener(pool *pgxpool.Pool, logger *slog.Logger) *Listener {
	return &Listener{pool: pool, logger: logger, subs: map[chan struct{}]struct{}{}}
}

// Subscribe returns a channel that receives (coalesced) wake-ups, and a cancel func.
func (l *Listener) Subscribe() (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	l.mu.Lock()
	l.subs[ch] = struct{}{}
	l.mu.Unlock()
	return ch, func() {
		l.mu.Lock()
		delete(l.subs, ch)
		l.mu.Unlock()
	}
}

func (l *Listener) broadcast() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for ch := range l.subs {
		select {
		case ch <- struct{}{}:
		default: // already has a pending wake-up
		}
	}
}

const (
	minBackoff = 100 * time.Millisecond
	maxBackoff = 10 * time.Second
)

// nextBackoff is the wait before the next reconnect: a connection that stayed up longer than maxBackoff was
// healthy, so the wait starts over; otherwise it doubles.
func nextBackoff(current, healthy time.Duration) time.Duration {
	if healthy > maxBackoff {
		return minBackoff
	}
	return min(current*2, maxBackoff)
}

// Run listens until ctx is cancelled, reconnecting with backoff.
func (l *Listener) Run(ctx context.Context) error {
	backoff := minBackoff
	for ctx.Err() == nil {
		var liveSince time.Time
		err := l.listen(ctx, func() { liveSince = time.Now() })
		if ctx.Err() != nil {
			return nil
		}
		var healthy time.Duration
		if !liveSince.IsZero() {
			healthy = time.Since(liveSince)
		}
		l.logger.WarnContext(ctx, "event listener disconnected; retrying", "error", err, "in", backoff)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(backoff):
		}
		backoff = nextBackoff(backoff, healthy)
	}
	return nil
}

// listen holds one connection. Once LISTEN has succeeded it wakes every subscriber: anything committed while
// no connection was listening was never notified, so they re-read from their cursors (waking earlier would
// race the LISTEN and could miss a commit in between). live is called right after that.
func (l *Listener) listen(ctx context.Context, live func()) error {
	conn, err := l.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, "LISTEN "+NotifyChannel); err != nil {
		return err
	}
	live()
	l.broadcast()
	for {
		if _, err := conn.Conn().WaitForNotification(ctx); err != nil {
			return err
		}
		l.broadcast()
	}
}
