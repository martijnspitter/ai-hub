package httpapi

import (
	"context"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// RequestScope implements request_scope (a session token's ask for a wider scope, ADR-0034).
func (h *Asks) RequestScope(ctx context.Context, req api.RequestScopeRequestObject) (api.RequestScopeResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	in := app.RequestScope{Kind: req.Body.Kind, Target: req.Body.Target, Reason: req.Body.Reason}
	if req.Body.Duration != nil {
		in.Duration = string(*req.Body.Duration)
	}
	v, err := h.svc.RequestScope(ctx, a, req.Params.IdempotencyKey, in)
	if err != nil {
		return nil, err
	}
	return api.RequestScope201JSONResponse(toScopeRequest(v)), nil
}

// ListScopeRequests implements list_scope_requests.
func (h *Asks) ListScopeRequests(ctx context.Context, req api.ListScopeRequestsRequestObject) (api.ListScopeRequestsResponseObject, error) {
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
	views, next, err := h.svc.ScopeRequests(ctx, a, after, limit)
	if err != nil {
		return nil, err
	}
	out := api.ListScopeRequests200JSONResponse{Data: make([]api.ScopeRequest, len(views))}
	for i, v := range views {
		out.Data[i] = toScopeRequest(v)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// GetScopeRequest implements get_scope_request.
func (h *Asks) GetScopeRequest(ctx context.Context, req api.GetScopeRequestRequestObject) (api.GetScopeRequestResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.ScopeRequest(ctx, a, req.ScopeRequestId)
	if err != nil {
		return nil, err
	}
	return api.GetScopeRequest200JSONResponse(toScopeRequest(v)), nil
}

// AnswerScopeRequest implements answer_scope_request (x-person-only: the middleware refused agent tokens).
func (h *Asks) AnswerScopeRequest(ctx context.Context, req api.AnswerScopeRequestRequestObject) (api.AnswerScopeRequestResponseObject, error) {
	a, err := auth.RequirePerson(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.AnswerScopeRequest(ctx, a, req.Params.IdempotencyKey, req.ScopeRequestId, string(req.Body.Answer))
	if err != nil {
		return nil, err
	}
	return api.AnswerScopeRequest200JSONResponse(toScopeRequest(v)), nil
}

func toScopeRequest(v app.ScopeView) api.ScopeRequest {
	r := v.Request
	out := api.ScopeRequest{
		Id: r.ID, Kind: api.ScopeRequestKind(r.Kind), Target: r.Target, Duration: api.ScopeDuration(r.Duration),
		State: api.ScopeRequestState(v.State), SessionId: r.SessionID, ThreadId: r.ThreadID, Owner: toActor(v.Owner), AskId: r.AskID,
		TriggerActors: make([]api.Actor, len(v.Triggers)), CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
	for i, p := range v.Triggers {
		out.TriggerActors[i] = toActor(p)
	}
	if v.TargetLabel != "" {
		out.TargetLabel = &v.TargetLabel
	}
	if r.GrantedDuration != "" {
		d := api.ScopeDuration(r.GrantedDuration)
		out.GrantedDuration = &d
	}
	out.GrantExpiresAt = v.GrantExpiresAt
	return out
}
