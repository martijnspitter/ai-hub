// Package store keeps the push module's read model: the browsers that may be pushed to.
package store

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/push/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// Projector keeps push_subscriptions in step with the log, in the command's transaction.
type Projector struct{}

var _ eventstore.Projector = Projector{}

// Name implements eventstore.Projector.
func (Projector) Name() string { return "push" }

// Project implements eventstore.Projector.
func (Projector) Project(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) error {
	q := New(tx)
	switch e.Type {
	case domain.TypeSubscriptionAdded:
		var ev domain.SubscriptionAdded
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.InsertSubscription(ctx, InsertSubscriptionParams{
			ID: ev.SubscriptionID, UserID: ev.UserID, Endpoint: ev.Endpoint, P256dh: ev.P256dh, Auth: ev.Auth, CreatedAt: e.OccurredAt,
		})
	case domain.TypeSubscriptionRemoved:
		var ev domain.SubscriptionRemoved
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.DeleteSubscription(ctx, ev.SubscriptionID)
	}
	return nil
}

// Reset implements eventstore.Projector.
func (Projector) Reset(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `DELETE FROM push_subscriptions`)
	return err
}

// Projectors is everything this module projects.
func Projectors() []eventstore.Projector { return []eventstore.Projector{Projector{}} }
