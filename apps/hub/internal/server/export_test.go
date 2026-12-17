package server

import (
	"context"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// ExpireAsks runs the sweep that expires asks and scope requests now, instead of at the next tick: tests of what
// happens when a turn ends use it.
func (s *Server) ExpireAsks(ctx context.Context) (int, error) { return s.asks.ExpireDue(ctx) }

// ReconcileLinkedItems runs the reconciliation of linked pull requests and issues now (#423), instead of at the next tick.
func (s *Server) ReconcileLinkedItems(ctx context.Context) (int, error) {
	return s.connections.Reconcile(ctx)
}

// WithMaxReconciled caps how many linked items one reconciliation pass fetches, so that a test needs no hundred references.
func WithMaxReconciled(n int) Option { return func(o *options) { o.maxReconciled = n } }

// WithoutReconcileLoop leaves the background reconciliation loop off: the test servers use it, so that a test that
// reconciles by hand (ReconcileLinkedItems) is the only reconciler and can't race the loop's tick (#745).
func WithoutReconcileLoop() Option { return func(o *options) { o.noReconcileLoop = true } }

// ReconcilesInBackground says whether Serve starts the background reconciliation loop.
func (s *Server) ReconcilesInBackground() bool { return s.reconcileInBackground }

// WithClock makes the event store (the time events are stamped with) and messaging's timers read c, so that a test moves time.
func WithClock(c kernel.Clock) Option { return func(o *options) { o.clock = c } }

// WithoutScheduledTimer leaves the timer that posts scheduled messages off: a test that posts them by hand (PostDueScheduled)
// is the only one that does.
func WithoutScheduledTimer() Option { return func(o *options) { o.noScheduledTimer = true } }

// PostDueScheduled runs the timer that posts scheduled messages (send later, #309) now, instead of at the next tick.
func (s *Server) PostDueScheduled(ctx context.Context) (int, error) {
	return s.messaging.SendDueScheduled(ctx, s.logger)
}

// SweepBlobs runs the sweep of the data directory (artifact blobs nothing names) now, instead of at the next tick.
func (s *Server) SweepBlobs(ctx context.Context) (int, error) { return s.artifacts.Sweep(ctx) }

// WithRelease makes the hub a release build of version (X.Y.Z): a test binary has none, so a hub of a test is a dev build.
func WithRelease(version string) Option { return func(o *options) { o.release = version } }
