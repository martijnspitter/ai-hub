package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/blobstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/sweeper"
)

// OrphanAge is how old a blob nothing names must be before the sweep deletes it: a post that fails after its blob is written leaves
// one, and a post still in flight must not lose its blob (ADR-0039 decision 3).
const OrphanAge = time.Hour

// SweepInterval is how often the hub looks for orphans.
const SweepInterval = time.Hour

// Eraser is the reactor that erases the content of a withdrawn artifact (ADR-0039 decision 3): deleting is a side effect, so it
// runs after the commit, never in the transaction, and only once no other live artifact has the same content.
type Eraser struct{ svc *Service }

var _ eventstore.Reactor = Eraser{}

// Eraser returns the reactor.
func (s *Service) Eraser() Eraser { return Eraser{svc: s} }

// Name implements eventstore.Reactor.
func (Eraser) Name() string { return "artifacts.eraser" }

// Handle implements eventstore.Reactor. It is idempotent: a blob that is gone is already erased.
func (r Eraser) Handle(ctx context.Context, e eventstore.Recorded) error {
	if e.Type != domain.TypeArtifactWithdrawn {
		return nil
	}
	var ev domain.ArtifactWithdrawn
	if err := e.Decode(&ev); err != nil {
		return err
	}
	s := r.svc
	// Under the blob's lock, so a post of the same bytes that is between its write and its commit finishes first.
	defer s.locks.Lock(ev.SHA256)()
	live, err := s.q.LiveArtifactsWithBlob(ctx, ev.SHA256)
	if err != nil || live > 0 {
		return err
	}
	return s.blobs.Delete(ctx, ev.SHA256)
}

// Sweep deletes the blobs nothing names once, and returns how many (what a failed post left behind, and what a withdrawn
// artifact's reactor never got to erase).
func (s *Service) Sweep(ctx context.Context) (int, error) {
	return s.blobs.Sweep(ctx, blobstore.SweepOptions{
		MinAge: OrphanAge, Lock: s.locks.Lock,
		Referenced: func(ctx context.Context, shas []string) (map[string]bool, error) {
			live, err := s.q.LiveBlobs(ctx, shas)
			referenced := make(map[string]bool, len(live))
			for _, sha := range live {
				referenced[sha] = true
			}
			return referenced, err
		},
	})
}

// RunSweep sweeps now and every interval until ctx is cancelled (ADR-0039 decision 3).
func (s *Service) RunSweep(ctx context.Context, interval time.Duration, logger *slog.Logger) {
	sweeper.Every(ctx, interval, func(ctx context.Context) {
		n, err := s.Sweep(ctx)
		switch {
		case err != nil && ctx.Err() == nil:
			logger.ErrorContext(ctx, "sweeping the data directory failed", "error", err)
		case n > 0:
			logger.InfoContext(ctx, "deleted blobs nothing names", "count", n)
		}
	})
}
