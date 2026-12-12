package app

import (
	"context"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Connection is a connection as an admin reads it: the read model and its health, when the hub last heard from the
// service's webhook and when and why it last refused a delivery (#651).
type Connection struct {
	store.Connection
	Health store.ConnectionHealth
}

// noteDelivery records that a delivery's signature was verified. Health is a side note of the delivery, never its outcome:
// a database that fails here is logged, and the delivery goes on. The query writes at most once a minute per connection.
func (s *Service) noteDelivery(ctx context.Context, connectionID string) {
	at := s.clock()
	if err := s.q.NoteDelivery(ctx, store.NoteDeliveryParams{ConnectionID: connectionID, At: &at}); err != nil {
		s.logger.WarnContext(ctx, "note a verified delivery", "connection", connectionID, "error", err)
	}
}

// noteRejection records that a delivery was refused, with the code the hub answered (refused). Nothing of the request is
// kept: an unauthenticated caller wrote it (ADR-0012).
func (s *Service) noteRejection(ctx context.Context, connectionID string, refused *kernel.Error) {
	at := s.clock()
	if err := s.q.NoteRejection(ctx, store.NoteRejectionParams{ConnectionID: connectionID, At: &at, Reason: refused.Code}); err != nil {
		s.logger.WarnContext(ctx, "note a refused delivery", "connection", connectionID, "error", err)
	}
}

// withHealth adds each connection's health; one with none yet has an empty one.
func (s *Service) withHealth(ctx context.Context, rows []store.Connection) ([]Connection, error) {
	out := make([]Connection, len(rows))
	if len(rows) == 0 {
		return out, nil
	}
	ids := make([]string, len(rows))
	for i, c := range rows {
		ids[i] = c.ID
	}
	health, err := s.q.HealthOfConnections(ctx, ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]store.ConnectionHealth, len(health))
	for _, h := range health {
		byID[h.ConnectionID] = h
	}
	for i, c := range rows {
		out[i] = Connection{Connection: c, Health: byID[c.ID]}
	}
	return out, nil
}

// oneWithHealth is withHealth for one connection.
func (s *Service) oneWithHealth(ctx context.Context, c store.Connection) (Connection, error) {
	out, err := s.withHealth(ctx, []store.Connection{c})
	if err != nil {
		return Connection{}, err
	}
	return out[0], nil
}
