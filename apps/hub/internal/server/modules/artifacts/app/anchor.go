package app

import (
	"context"
	"encoding/json"
	"errors"
	"io"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/blobstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/diffanchor"
)

// ResolveAnchor checks an anchor a message carries against the stored diff it names and returns it normalised, with the quote the
// message keeps (#444, docs/design/diff-view.md §6): the quote is derived here from the hub's own copy, never from the client.
// The diff has to be one a may read (ADR-0037 decision 3: whoever reads its thread sees it; a session token reads what ADR-0034 allows),
// of kind diff, not withdrawn and not the comparison of two versions (#849: comments stay on the version they were made on); for any other case the answer is the same `anchor_diff_not_found`, so an anchor can't be used to find
// out what exists elsewhere. A diff is immutable, so asking before the message's transaction opens is safe, and the file is read
// outside it. Messaging asks it through its own port (DiffAnchors).
func (s *Service) ResolveAnchor(ctx context.Context, a auth.Actor, anchor diffanchor.Anchor) (diffanchor.Resolved, error) {
	anchor, err := anchor.Check()
	if err != nil {
		return diffanchor.Resolved{}, err
	}
	row, err := s.readable(ctx, a, anchor.DiffID)
	switch {
	case errors.Is(err, domain.ErrNotFound), err == nil && (row.Kind != domain.KindDiff || row.WithdrawnAt != nil || row.CompareFrom != nil):
		return diffanchor.Resolved{}, domain.ErrAnchorDiffNotFound
	case err != nil:
		return diffanchor.Resolved{}, err
	}
	body, _, err := s.blobs.Open(ctx, row.Sha256)
	if errors.Is(err, blobstore.ErrNotFound) {
		s.logger.WarnContext(ctx, "a diff's content is missing from the data directory", "artifact", row.ID, "sha256", row.Sha256)
		return diffanchor.Resolved{}, domain.ErrContentMissing
	}
	if err != nil {
		return diffanchor.Resolved{}, err
	}
	defer func() { _ = body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(body, domain.MaxDiffBytes+1))
	if err != nil {
		return diffanchor.Resolved{}, err
	}
	var content domain.DiffContent
	if err := json.Unmarshal(raw, &content); err != nil {
		return diffanchor.Resolved{}, err
	}
	anchor, quote, err := domain.ResolveAnchor(content, anchor, scanDiff)
	if err != nil {
		return diffanchor.Resolved{}, err
	}
	return diffanchor.Resolved{Anchor: anchor, Quote: quote, ThreadID: row.ThreadID}, nil
}
