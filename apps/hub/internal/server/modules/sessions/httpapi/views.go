package httpapi

import (
	"context"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// Watching a session live (#706): decode → app → encode.

// OpenSessionView implements open_session_view (x-person-only).
func (h *Sessions) OpenSessionView(ctx context.Context, req api.OpenSessionViewRequestObject) (api.OpenSessionViewResponseObject, error) {
	a, err := auth.RequirePerson(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.OpenView(ctx, a, req.Params.IdempotencyKey, req.SessionId)
	if err != nil {
		return nil, err
	}
	return api.OpenSessionView202JSONResponse(toViewRequest(v)), nil
}

// ListRunnerViewRequests implements list_runner_view_requests (x-runner-only).
func (h *Sessions) ListRunnerViewRequests(ctx context.Context, req api.ListRunnerViewRequestsRequestObject) (api.ListRunnerViewRequestsResponseObject, error) {
	a, err := auth.RequireRunner(ctx)
	if err != nil {
		return nil, err
	}
	limit := 20
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	rows, err := h.svc.WaitingViews(ctx, a, limit)
	if err != nil {
		return nil, err
	}
	out := api.ListRunnerViewRequests200JSONResponse{Data: make([]api.SessionViewRequest, len(rows))}
	for i, r := range rows {
		out.Data[i] = toViewRequest(r)
	}
	return out, nil
}

// AnswerRunnerViewRequest implements answer_runner_view_request (x-runner-only).
func (h *Sessions) AnswerRunnerViewRequest(ctx context.Context, req api.AnswerRunnerViewRequestRequestObject) (api.AnswerRunnerViewRequestResponseObject, error) {
	a, err := auth.RequireRunner(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.AnswerView(ctx, a, req.Params.IdempotencyKey, req.RequestId, string(req.Body.Result), deref(req.Body.Notice))
	if err != nil {
		return nil, err
	}
	return api.AnswerRunnerViewRequest200JSONResponse(toViewRequest(v)), nil
}

func toViewRequest(v store.SessionViewRequest) api.SessionViewRequest {
	out := api.SessionViewRequest{Id: v.ID, SessionId: v.SessionID, ThreadId: &v.ThreadID, Viewer: v.Viewer, State: api.SessionViewRequestState(v.State), RequestedAt: v.RequestedAt}
	if v.Notice != "" {
		out.Notice = &v.Notice
	}
	return out
}
