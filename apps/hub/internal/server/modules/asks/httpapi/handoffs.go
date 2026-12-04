package httpapi

import (
	"context"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// ListHandoffs implements list_handoffs.
func (h *Asks) ListHandoffs(ctx context.Context, req api.ListHandoffsRequestObject) (api.ListHandoffsResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	limit, after := 50, ""
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	if req.Params.After != nil {
		after = *req.Params.After
	}
	views, next, err := h.svc.Handoffs(ctx, a, after, limit)
	if err != nil {
		return nil, err
	}
	out := api.ListHandoffs200JSONResponse{Data: make([]api.Handoff, len(views))}
	for i, v := range views {
		out.Data[i] = toHandoff(v)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// CreateHandoff implements create_handoff.
func (h *Asks) CreateHandoff(ctx context.Context, req api.CreateHandoffRequestObject) (api.CreateHandoffResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	in := app.RequestHandoff{Agent: req.Body.Agent, ThreadRef: req.Body.ThreadId, What: req.Body.What}
	if req.Body.Repo != nil {
		in.Repo = *req.Body.Repo
	}
	v, err := h.svc.RequestHandoff(ctx, a, req.Params.IdempotencyKey, in)
	if err != nil {
		return nil, err
	}
	return api.CreateHandoff201JSONResponse(toHandoff(v)), nil
}

// GetHandoff implements get_handoff.
func (h *Asks) GetHandoff(ctx context.Context, req api.GetHandoffRequestObject) (api.GetHandoffResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.Handoff(ctx, a, req.HandoffId)
	if err != nil {
		return nil, err
	}
	return api.GetHandoff200JSONResponse(toHandoff(v)), nil
}

// GoAheadHandoff implements go_ahead_handoff (x-person-only: the middleware refused agent tokens).
func (h *Asks) GoAheadHandoff(ctx context.Context, req api.GoAheadHandoffRequestObject) (api.GoAheadHandoffResponseObject, error) {
	a, err := auth.RequirePerson(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.GoAheadHandoff(ctx, a, req.Params.IdempotencyKey, req.HandoffId)
	if err != nil {
		return nil, err
	}
	return api.GoAheadHandoff200JSONResponse(toHandoff(v)), nil
}

// FinishHandoff implements finish_handoff.
func (h *Asks) FinishHandoff(ctx context.Context, req api.FinishHandoffRequestObject) (api.FinishHandoffResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	var prURL, summary string
	if req.Body.PrUrl != nil {
		prURL = *req.Body.PrUrl
	}
	if req.Body.Summary != nil {
		summary = *req.Body.Summary
	}
	v, err := h.svc.FinishHandoff(ctx, a, req.Params.IdempotencyKey, req.HandoffId, string(req.Body.Outcome), prURL, summary)
	if err != nil {
		return nil, err
	}
	return api.FinishHandoff200JSONResponse(toHandoff(v)), nil
}

func toHandoff(v app.HandoffView) api.Handoff {
	r := v.Handoff
	out := api.Handoff{
		Id: r.ID, Requester: toActor(v.Requester), Agent: toActor(v.Agent), Owner: toActor(v.Owner), ThreadId: r.ThreadID,
		ChannelId: r.SpaceID, What: r.What, State: api.HandoffState(v.State), AskId: r.AskID, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
	if r.Repo != "" {
		out.Repo = &r.Repo
	}
	if r.Mode != "" {
		mode := api.WakeMode(r.Mode)
		out.Mode = &mode
	}
	if r.PrUrl != "" {
		out.PrUrl = &r.PrUrl
	}
	if r.Summary != "" {
		out.Summary = &r.Summary
	}
	return out
}
