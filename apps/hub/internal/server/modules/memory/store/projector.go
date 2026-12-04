package store

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/memory/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// Projector keeps agent_memory_entries in step with the log (in the command's transaction).
type Projector struct{}

var _ eventstore.Projector = Projector{}

// Name implements eventstore.Projector.
func (Projector) Name() string { return "memory" }

// Project implements eventstore.Projector.
func (Projector) Project(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) error {
	q := New(tx)
	switch e.Type {
	case domain.TypeEntryAdded:
		var ev domain.EntryAdded
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.InsertEntry(ctx, InsertEntryParams{ID: ev.EntryID, AgentID: ev.AgentID, Text: ev.Text, AuthorID: e.ActorID, CreatedAt: e.OccurredAt})
	case domain.TypeEntryEdited:
		var ev domain.EntryEdited
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.UpdateEntry(ctx, UpdateEntryParams{ID: ev.EntryID, Text: ev.Text, Version: int32(ev.Version), UpdatedAt: e.OccurredAt})
	case domain.TypeEntryDeleted:
		var ev domain.EntryDeleted
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.RemoveEntry(ctx, ev.EntryID)
	}
	return nil
}

// Reset implements eventstore.Projector.
func (Projector) Reset(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `DELETE FROM agent_memory_entries`)
	return err
}

// Projectors is everything this module projects.
func Projectors() []eventstore.Projector { return []eventstore.Projector{Projector{}} }
