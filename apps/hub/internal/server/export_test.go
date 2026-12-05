package server

import "context"

// ExpireAsks runs the sweep that expires asks and scope requests now, instead of at the next tick: tests of what
// happens when a turn ends use it.
func (s *Server) ExpireAsks(ctx context.Context) (int, error) { return s.asks.ExpireDue(ctx) }
