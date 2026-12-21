// Package store holds the artifacts module's queries (sqlc) and its projector.
package store

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// Projector keeps artifacts in step with the log (in the command's transaction). The content is a blob, not a projection.
type Projector struct{ router *eventstore.Router[*Queries] }

var _ eventstore.Projector = Projector{}

// Name implements eventstore.Projector.
func (Projector) Name() string { return "artifacts" }

// NewProjector registers one handler per event type it projects.
func NewProjector() Projector {
	r := eventstore.NewRouter(func(tx pgx.Tx) *Queries { return New(tx) })
	eventstore.On(r, domain.TypeArtifactPosted, onPosted)
	eventstore.On(r, domain.TypeArtifactWithdrawn, onWithdrawn)
	return Projector{router: r}
}

// Project implements eventstore.Projector.
func (p Projector) Project(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) error {
	return p.router.Project(ctx, tx, e)
}

func onPosted(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.ArtifactPosted) error {
	var supersedes *string
	if ev.Supersedes != "" {
		supersedes = &ev.Supersedes
	}
	var compareFrom, compareTo *string
	if ev.CompareFrom != "" {
		compareFrom, compareTo = &ev.CompareFrom, &ev.CompareTo
	}
	return q.InsertArtifact(ctx, InsertArtifactParams{
		ID: ev.ArtifactID, Kind: ev.Kind, ThreadID: ev.ThreadID, AuthorID: e.ActorID, Name: ev.Name, Rationale: ev.Rationale,
		MediaType: ev.MediaType, Size: ev.Size, Sha256: ev.SHA256, Supersedes: supersedes, CreatedAt: e.OccurredAt, Source: ev.Source, Revision: ev.Revision,
		CompareFrom: compareFrom, CompareTo: compareTo,
	})
}

func onWithdrawn(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.ArtifactWithdrawn) error {
	return q.WithdrawArtifact(ctx, WithdrawArtifactParams{ID: ev.ArtifactID, WithdrawnAt: &e.OccurredAt})
}

// Reset implements eventstore.Projector.
func (Projector) Reset(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `DELETE FROM artifacts`)
	return err
}

// Projectors is everything this module projects.
func Projectors() []eventstore.Projector { return []eventstore.Projector{NewProjector()} }
