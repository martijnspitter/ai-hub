package eventstore

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// Reactor handles committed events asynchronously (side effects outside the database).
// Delivery is at least once and in seq order: Handle must be idempotent.
type Reactor interface {
	Name() string
	Handle(ctx context.Context, e Recorded) error
}

// DefaultMaxAttempts is how often a reactor tries one event before dead-lettering it. With the default backoff
// (50ms doubling to 30s) that is about six minutes: long enough to ride out a database or network blip, short enough
// that one poisoned event doesn't stop its reactor for good (#495).
const DefaultMaxAttempts = 20

// RunnerOptions tune a Runner.
type RunnerOptions struct {
	PollInterval time.Duration // fallback when no notification arrives (default 2s)
	BatchSize    int           // events read per round (default 100)
	MaxBackoff   time.Duration // cap for retrying a failing event (default 30s)
	MaxAttempts  int           // attempts at one event before it is dead-lettered and skipped (default DefaultMaxAttempts)
	Wake         *Listener     // optional; wakes reactors right after commits
	Logger       *slog.Logger
}

// Runner drives reactors from their checkpoints.
type Runner struct {
	store    *Store
	reactors []Reactor
	opts     RunnerOptions
}

// NewRunner creates a Runner for the given reactors.
func NewRunner(store *Store, reactors []Reactor, opts RunnerOptions) *Runner {
	if opts.PollInterval <= 0 {
		opts.PollInterval = 2 * time.Second
	}
	if opts.BatchSize <= 0 {
		opts.BatchSize = 100
	}
	if opts.MaxBackoff <= 0 {
		opts.MaxBackoff = 30 * time.Second
	}
	if opts.MaxAttempts <= 0 {
		opts.MaxAttempts = DefaultMaxAttempts
	}
	if opts.Logger == nil {
		opts.Logger = slog.New(slog.DiscardHandler)
	}
	return &Runner{store: store, reactors: reactors, opts: opts}
}

// Run runs every reactor until ctx is cancelled. One Runner per hub process (single instance).
func (r *Runner) Run(ctx context.Context) error {
	var wg sync.WaitGroup
	errs := make(chan error, len(r.reactors))
	for _, re := range r.reactors {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := r.runOne(ctx, re); err != nil && !errors.Is(err, context.Canceled) {
				errs <- fmt.Errorf("reactor %s: %w", re.Name(), err)
			}
		}()
	}
	wg.Wait()
	close(errs)
	return errors.Join(collect(errs)...)
}

func collect(ch <-chan error) []error {
	var out []error
	for err := range ch {
		out = append(out, err)
	}
	return out
}

func (r *Runner) runOne(ctx context.Context, re Reactor) error {
	pool := r.store.pool
	if _, err := pool.Exec(ctx, `INSERT INTO reactor_checkpoints (name) VALUES ($1) ON CONFLICT DO NOTHING`, re.Name()); err != nil {
		return err
	}
	var seq int64
	if err := pool.QueryRow(ctx, `SELECT seq FROM reactor_checkpoints WHERE name = $1`, re.Name()).Scan(&seq); err != nil {
		return err
	}

	var wake <-chan struct{}
	if r.opts.Wake != nil {
		ch, cancel := r.opts.Wake.Subscribe()
		defer cancel()
		wake = ch
	}
	ticker := time.NewTicker(r.opts.PollInterval)
	defer ticker.Stop()

	for {
		events, err := r.store.ReadAfter(ctx, seq, r.opts.BatchSize)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			r.opts.Logger.WarnContext(ctx, "reactor read failed", "reactor", re.Name(), "error", err)
			events = nil
		}
		for _, e := range events {
			if ctx.Err() != nil {
				return ctx.Err() // stopping: hand the reactor no further event
			}
			if err := r.handle(ctx, re, e); err != nil {
				return err // ctx cancellation, or the dead letter couldn't be recorded
			}
			if err := r.saveCheckpoint(ctx, re, e.Seq); err != nil {
				return err
			}
			seq = e.Seq
		}
		if len(events) == r.opts.BatchSize {
			continue // more waiting
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-wake:
		case <-ticker.C:
		}
	}
}

// checkpointSaveTimeout bounds saving a checkpoint once the runner is stopping.
const checkpointSaveTimeout = 5 * time.Second

// saveCheckpoint records that re handled the event at seq. It runs even when ctx was cancelled while the event was
// handled (the hub stopping), so a handled event isn't delivered again after a restart (#764); a bounded timeout
// keeps a stuck database from holding up shutdown.
func (r *Runner) saveCheckpoint(ctx context.Context, re Reactor, seq int64) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), checkpointSaveTimeout)
	defer cancel()
	_, err := r.store.pool.Exec(ctx, `UPDATE reactor_checkpoints SET seq = $2, updated_at = now() WHERE name = $1`, re.Name(), seq)
	return err
}

// handle retries e with exponential backoff until it succeeds, ctx ends, or MaxAttempts is reached: then the event is
// dead-lettered (logged at Error and recorded in reactor_dead_letters) and handle returns nil so the reactor moves on.
func (r *Runner) handle(ctx context.Context, re Reactor, e Recorded) error {
	backoff := 50 * time.Millisecond
	for attempt := 1; ; attempt++ {
		err := re.Handle(ctx, e)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if attempt >= r.opts.MaxAttempts {
			r.opts.Logger.ErrorContext(ctx, "reactor dead-lettered event; skipping it",
				"reactor", re.Name(), "seq", e.Seq, "type", e.Type, "attempts", attempt, "error", err)
			_, derr := r.store.pool.Exec(ctx, `INSERT INTO reactor_dead_letters (reactor, seq, type, attempts, error)
				VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING`, re.Name(), e.Seq, e.Type, attempt, err.Error())
			return derr
		}
		r.opts.Logger.WarnContext(ctx, "reactor failed; retrying",
			"reactor", re.Name(), "seq", e.Seq, "type", e.Type, "attempt", attempt, "error", err, "in", backoff)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, r.opts.MaxBackoff)
	}
}
