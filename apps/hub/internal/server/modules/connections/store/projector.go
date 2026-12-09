// Package store holds connections' read models and their projector. The secrets table is not projected: the app writes
// it, and this projector only deletes a revoked connection's rows.
package store

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// Projector keeps connections and connection_deliveries in step with the log (in the command's transaction), and erases a
// revoked connection's secrets (ADR-0037 decision 8: revoking erases, it doesn't flag).
type Projector struct{ router *eventstore.Router[*Queries] }

var _ eventstore.Projector = Projector{}

// Name implements eventstore.Projector.
func (Projector) Name() string { return "connections" }

// NewProjector registers one handler per event type it projects.
func NewProjector() Projector {
	r := eventstore.NewRouter(func(tx pgx.Tx) *Queries { return New(tx) })
	eventstore.On(r, domain.TypeConnectionCreated, onCreated)
	eventstore.On(r, domain.TypeConnectionRevoked, onRevoked)
	eventstore.On(r, domain.TypeEventReceived, onReceived)
	return Projector{router: r}
}

// Project implements eventstore.Projector.
func (p Projector) Project(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) error {
	return p.router.Project(ctx, tx, e)
}

func onCreated(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.ConnectionCreated) error {
	return q.InsertConnection(ctx, InsertConnectionParams{
		ID: ev.ConnectionID, Kind: ev.Kind, AppID: ev.AppID, InstallationID: ev.InstallationID, CreatedBy: e.ActorID, CreatedAt: e.OccurredAt,
	})
}

func onRevoked(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.ConnectionRevoked) error {
	by := e.ActorID
	if err := q.RevokeConnection(ctx, RevokeConnectionParams{ID: ev.ConnectionID, RevokedBy: &by, RevokedAt: &e.OccurredAt}); err != nil {
		return err
	}
	return q.EraseSecrets(ctx, ev.ConnectionID)
}

func onReceived(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.EventReceived) error {
	return q.InsertDelivery(ctx, InsertDeliveryParams{DeliveryID: ev.DeliveryID, ConnectionID: ev.ConnectionID, Event: ev.Event, ReceivedAt: e.OccurredAt})
}

// Reset implements eventstore.Projector. connection_secrets stays: it isn't projected, and a replay of connection.revoked erases.
func (Projector) Reset(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `DELETE FROM connections`)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `DELETE FROM connection_deliveries`)
	return err
}

// Projectors is everything this module projects.
func Projectors() []eventstore.Projector { return []eventstore.Projector{NewProjector()} }
