package eventstore

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel"
)

// AllProjections names every projector in a Rebuild.
const AllProjections = "all"

// rebuildBatch is how many events a Rebuild reads at a time.
const rebuildBatch = 500

// Rebuilt is what a Rebuild did.
type Rebuilt struct {
	Projections []string // the projectors rebuilt, in registration order
	Events      int      // events replayed
	Seq         int64    // seq of the last event replayed: the read models now reflect the log up to here
}

// Projections returns the names of the registered projectors, in registration order.
func (s *Store) Projections() []string {
	names := make([]string, len(s.projectors))
	for i, p := range s.projectors {
		names[i] = p.Name()
	}
	return names
}

// Rebuild empties a projector's read models (or every projector's, with AllProjections) and replays the whole log
// into them, upcast, in seq order: the way to bring read models up to date after a projector changes.
//
// It runs in one transaction under the append lock: writes wait until it is done, and readers see the old read
// models until it commits. Policies and reactors don't run; their effects are already in the log.
func (s *Store) Rebuild(ctx context.Context, projection string) (Rebuilt, error) {
	var selected []Projector
	for _, p := range s.projectors {
		if projection == AllProjections || p.Name() == projection {
			selected = append(selected, p)
		}
	}
	if len(selected) == 0 {
		return Rebuilt{}, kernel.NotFound("projection_not_found", fmt.Sprintf("no projection called %q", projection),
			"Rebuild one of "+strings.Join(s.Projections(), ", ")+", or "+AllProjections+".")
	}
	out := Rebuilt{}
	for _, p := range selected {
		out.Projections = append(out.Projections, p.Name())
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", int64(appendLockKey)); err != nil {
			return fmt.Errorf("acquire append lock: %w", err)
		}
		for _, p := range selected {
			if err := p.Reset(ctx, tx); err != nil {
				return fmt.Errorf("reset projection %s: %w", p.Name(), err)
			}
		}
		for {
			batch, err := s.readAfter(ctx, tx, out.Seq, rebuildBatch)
			if err != nil {
				return err
			}
			for _, rec := range batch {
				for _, p := range selected {
					if err := p.Project(ctx, tx, rec); err != nil {
						return fmt.Errorf("projector %s on %s (seq %d): %w", p.Name(), rec.Type, rec.Seq, err)
					}
				}
				out.Seq = rec.Seq
			}
			out.Events += len(batch)
			if len(batch) < rebuildBatch {
				return nil
			}
		}
	})
	if err != nil {
		return Rebuilt{}, err
	}
	s.logger.InfoContext(ctx, "projections rebuilt", "projections", out.Projections, "events", out.Events, "seq", out.Seq)
	return out, nil
}
