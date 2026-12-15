package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// Projector keeps inbox_items and notify_settings in step with the log (in the command's transaction).
type Projector struct{}

var _ eventstore.Projector = Projector{}

// Name implements eventstore.Projector.
func (Projector) Name() string { return "inbox" }

// stateAfter is the state each item event moves an item to.
var stateAfter = map[string]string{
	domain.TypeItemDelivered: domain.StateDelivered,
	domain.TypeItemAcked:     domain.StateAcked,
	domain.TypeItemDone:      domain.StateDone,
	domain.TypeItemDismissed: domain.StateDismissed,
}

// Project implements eventstore.Projector.
func (Projector) Project(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) error {
	q := New(tx)
	switch e.Type {
	case domain.TypeSpaceNotifySet:
		var ev domain.SpaceNotifySet
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return setNotify(ctx, q, ev.ActorID, ev.SpaceID, "space", ev.Mode, e)
	case domain.TypeThreadNotifySet:
		var ev domain.ThreadNotifySet
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return setNotify(ctx, q, ev.ActorID, ev.ThreadID, "thread", ev.Mode, e)
	}
	if e.Type == domain.TypeItemCreated {
		var ev domain.ItemCreated
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.InsertItem(ctx, InsertItemParams{
			ID: ev.ItemID, RecipientID: ev.RecipientID, Kind: ev.Kind, MessageID: ev.MessageID, ThreadID: ev.ThreadID,
			SpaceID: ev.SpaceID, CreatedAt: e.OccurredAt, Seq: e.Seq, ScheduledID: ev.ScheduledID,
		})
	}
	state, ok := stateAfter[e.Type]
	if !ok {
		return nil
	}
	var ev struct {
		ItemID         string    `json:"item_id"`
		LeaseExpiresAt time.Time `json:"lease_expires_at"` // inbox.item_delivered only; zero before leases (version 1)
	}
	if err := e.Decode(&ev); err != nil {
		return err
	}
	params := SetItemStateParams{ID: ev.ItemID, State: state, UpdatedAt: e.OccurredAt}
	if !ev.LeaseExpiresAt.IsZero() {
		params.LeaseExpiresAt = &ev.LeaseExpiresAt
	}
	return q.SetItemState(ctx, params)
}

// setNotify keeps one actor's setting for a target: normal is no row.
func setNotify(ctx context.Context, q *Queries, actorID, targetID, kind, mode string, e eventstore.Recorded) error {
	if mode == domain.ModeNormal {
		return q.DeleteNotify(ctx, DeleteNotifyParams{ActorID: actorID, TargetID: targetID})
	}
	return q.UpsertNotify(ctx, UpsertNotifyParams{ActorID: actorID, TargetID: targetID, Kind: kind, Mode: mode, UpdatedAt: e.OccurredAt})
}

// Reset implements eventstore.Projector.
func (Projector) Reset(ctx context.Context, tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, `DELETE FROM notify_settings`); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `DELETE FROM inbox_items`)
	return err
}

// Projectors is everything this module projects.
func Projectors() []eventstore.Projector { return []eventstore.Projector{Projector{}} }

// Upcasters bring this module's older event versions to their current one; pass them in eventstore.Options.
func Upcasters() []eventstore.Upcaster {
	return []eventstore.Upcaster{{Type: domain.TypeItemDelivered, From: 1, Upcast: domain.UpcastItemDeliveredV1}}
}
