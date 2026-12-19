package app

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/diffanchor"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// DiffAnchors checks the anchor of a message against the stored diff it names and derives its quote (#444): a diff is an artifact, so
// the artifacts module holds it (artifactsapp.Service.ResolveAnchor). It answers for what a may read (ADR-0037 decision 3), and
// asks before the message's transaction opens: a diff is immutable, so nothing can change between the check and the write.
type DiffAnchors interface {
	ResolveAnchor(ctx context.Context, a auth.Actor, anchor diffanchor.Anchor) (diffanchor.Resolved, error)
}

// WithDiffAnchors lets messages carry an anchor on a diff; without it an anchor is refused (a hub without the artifacts module).
func WithDiffAnchors(d DiffAnchors) Option { return func(s *Service) { s.diffAnchors = d } }

var errNoAnchors = kernel.Invalid("invalid_anchor", "this hub keeps no diffs to anchor a message to", "Post the message without an anchor.")

// Anchored is an anchor the hub has checked, with the quote it derived from the diff and the thread that keeps the diff.
type Anchored = diffanchor.Resolved

// resolveAnchor checks the anchor of a write by a; nil for no anchor.
func (s *Service) resolveAnchor(ctx context.Context, a auth.Actor, anchor *diffanchor.Anchor) (*Anchored, error) {
	if anchor == nil {
		return nil, nil
	}
	if s.diffAnchors == nil {
		return nil, errNoAnchors
	}
	r, err := s.diffAnchors.ResolveAnchor(ctx, a, *anchor)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// anchorExtra is the part of a request's hash that names the anchor: nothing without one, so messages without it keep the hash they
// always had. It is the anchor as sent, so a replay with the same key is the same request.
func anchorExtra(anchor *diffanchor.Anchor) []string {
	if anchor == nil {
		return nil
	}
	b, _ := json.Marshal(anchor)
	return []string{"anchor:" + string(b)}
}

// anchorEvents puts the anchor on the message messageID that events post (all of them untouched without one).
func anchorEvents(events []eventstore.NewEvent, messageID string, at *Anchored) ([]eventstore.NewEvent, error) {
	if at == nil {
		return events, nil
	}
	data := make([]kernel.Event, len(events))
	for i, e := range events {
		data[i] = e.Data
	}
	data, err := domain.WithAnchor(data, messageID, at.Anchor, at.Quote)
	if err != nil {
		return nil, err
	}
	out := slices.Clone(events)
	for i, e := range data {
		out[i].Data = e
	}
	return out, nil
}
