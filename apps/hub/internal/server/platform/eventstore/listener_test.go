package eventstore_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

func listenerPID(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var pid int
	err := pool.QueryRow(context.Background(),
		`SELECT pid FROM pg_stat_activity WHERE query LIKE 'LISTEN %' AND pid <> pg_backend_pid() ORDER BY backend_start DESC LIMIT 1`).Scan(&pid)
	if err != nil {
		return 0
	}
	return pid
}

func waitWake(t *testing.T, ch <-chan struct{}, d time.Duration) bool {
	t.Helper()
	select {
	case <-ch:
		return true
	case <-time.After(d):
		return false
	}
}

func TestListenerCatchesUpAfterItsConnectionDrops(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	pool := newPool(t)
	s := eventstore.New(pool, eventstore.Options{})
	l := eventstore.NewListener(pool, slog.New(slog.NewTextHandler(io.Discard, nil)))
	done := make(chan struct{})
	go func() { _ = l.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })

	wake, unsubscribe := l.Subscribe()
	defer unsubscribe()

	var old int
	for deadline := time.Now().Add(10 * time.Second); old == 0; old = listenerPID(t, pool) {
		if time.Now().After(deadline) {
			t.Fatal("the listener never started listening")
		}
		time.Sleep(20 * time.Millisecond)
	}
	waitWake(t, wake, time.Second) // the wake-up of the first LISTEN
	for len(wake) > 0 {
		<-wake
	}

	if _, err := pool.Exec(ctx, `SELECT pg_terminate_backend($1)`, old); err != nil {
		t.Fatal(err)
	}
	// Committed while the listener is down or reconnecting: its NOTIFY may be missed.
	if _, err := write(ctx, s, eventstore.Command{ActorID: actor}, note("during the outage")); err != nil {
		t.Fatal(err)
	}

	// The subscriber wakes without any further commit, and only once the listener is live again.
	if !waitWake(t, wake, 10*time.Second) {
		t.Fatal("the subscriber was never woken after the reconnect")
	}
	if pid := listenerPID(t, pool); pid == 0 || pid == old {
		t.Fatalf("woken before the listener was listening again (pid %d, old %d)", pid, old)
	}
	got, err := s.ReadAfter(ctx, 0, 10)
	if err != nil || len(got) != 1 {
		t.Fatalf("read after the wake-up: %v, %d events", err, len(got))
	}

	// And it is live: a later commit wakes the subscriber.
	for len(wake) > 0 {
		<-wake
	}
	if _, err := write(ctx, s, eventstore.Command{ActorID: actor}, note("after")); err != nil {
		t.Fatal(err)
	}
	if !waitWake(t, wake, 5*time.Second) {
		t.Fatal("no wake-up for a commit after the reconnect")
	}
}
