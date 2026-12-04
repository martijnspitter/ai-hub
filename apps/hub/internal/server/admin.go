package server

import (
	"context"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	identityapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// adminHandlers serve running the hub. Every operation is for admins acting as themselves.
type adminHandlers struct {
	events   *eventstore.Store
	identity *identityapp.Service
}

// RebuildProjections replays the event log into fresh read models (eventstore.Store.Rebuild). It is idempotent,
// so the Idempotency-Key needs no replay.
func (h *adminHandlers) RebuildProjections(ctx context.Context, req api.RebuildProjectionsRequestObject) (api.RebuildProjectionsResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.identity.RequireAdmin(ctx, a); err != nil {
		return nil, err
	}
	out, err := h.events.Rebuild(ctx, req.Body.Projection)
	if err != nil {
		return nil, err
	}
	return api.RebuildProjections200JSONResponse{Projections: out.Projections, Events: int64(out.Events), Seq: out.Seq}, nil
}
