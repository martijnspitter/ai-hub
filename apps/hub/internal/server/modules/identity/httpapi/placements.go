package httpapi

import (
	"context"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// Runner repo placements (#603, ADR-0013 amendment 2): the owner sets, the runner's daemon and the owner read, the
// daemon reports what it found. The folder is a local path and goes nowhere else.

// ListRunnerRepoPlacements implements list_runner_repo_placements.
func (h *Identity) ListRunnerRepoPlacements(ctx context.Context, req api.ListRunnerRepoPlacementsRequestObject) (api.ListRunnerRepoPlacementsResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	limit := 50
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	rows, next, err := h.svc.ListRunnerRepoPlacements(ctx, a, req.RunnerId, deref(req.Params.After), limit)
	if err != nil {
		return nil, err
	}
	out := api.ListRunnerRepoPlacements200JSONResponse{Data: make([]api.RunnerRepoPlacement, len(rows))}
	for i, r := range rows {
		out.Data[i] = toAPIPlacement(r)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// SetRunnerRepoPlacement implements set_runner_repo_placement.
func (h *Identity) SetRunnerRepoPlacement(ctx context.Context, req api.SetRunnerRepoPlacementRequestObject) (api.SetRunnerRepoPlacementResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	p, err := h.svc.SetRunnerRepoPlacement(ctx, a, req.Params.IdempotencyKey, req.RunnerId, req.RepoId, string(req.Body.Mode), deref(req.Body.Folder))
	if err != nil {
		return nil, err
	}
	return api.SetRunnerRepoPlacement200JSONResponse(toAPIPlacement(p)), nil
}

// ReportRunnerRepoPlacements implements report_runner_repo_placements.
func (h *Identity) ReportRunnerRepoPlacements(ctx context.Context, req api.ReportRunnerRepoPlacementsRequestObject) (api.ReportRunnerRepoPlacementsResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	checks := make([]app.PlacementCheck, len(req.Body.Checks))
	for i, c := range req.Body.Checks {
		checks[i] = app.PlacementCheck{RepoID: c.RepoId, Check: string(c.Check)}
	}
	if err := h.svc.ReportRunnerRepoPlacements(ctx, a, checks); err != nil {
		return nil, err
	}
	return api.ReportRunnerRepoPlacements204Response{}, nil
}

func toAPIPlacement(p app.PlacementView) api.RunnerRepoPlacement {
	out := api.RunnerRepoPlacement{RepoId: p.RepoID, Repo: p.Remote, Mode: api.RepoPlacementMode(p.Mode), Folder: p.Folder, CheckedAt: p.CheckedAt}
	if p.CheckResult != nil {
		c := api.RepoPlacementCheck(*p.CheckResult)
		out.Check = &c
	}
	return out
}
