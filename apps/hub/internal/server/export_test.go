package server

import "context"

// ExpireAsks runs the sweep that expires asks and scope requests now, instead of at the next tick: tests of what
// happens when a turn ends use it.
func (s *Server) ExpireAsks(ctx context.Context) (int, error) { return s.asks.ExpireDue(ctx) }

// ReconcileLinkedItems runs the reconciliation of linked pull requests and issues now (#423), instead of at the next tick.
func (s *Server) ReconcileLinkedItems(ctx context.Context) (int, error) {
	return s.connections.Reconcile(ctx)
}
