package httpapi

import (
	"context"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// Org repos (#603): reading is for any caller, adding and removing for admins (the spec marks them x-person-only,
// the app checks the role).

// ListRepos implements list_repos.
func (h *Identity) ListRepos(ctx context.Context, req api.ListReposRequestObject) (api.ListReposResponseObject, error) {
	if _, err := auth.Require(ctx); err != nil {
		return nil, err
	}
	limit := 50
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	rows, next, err := h.svc.ListRepos(ctx, deref(req.Params.After), limit, req.Params.IncludeRemoved != nil && *req.Params.IncludeRemoved)
	if err != nil {
		return nil, err
	}
	out := api.ListRepos200JSONResponse{Data: make([]api.OrgRepo, len(rows))}
	for i, r := range rows {
		out.Data[i] = toOrgRepo(r)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// ListRepoSuggestions implements list_repo_suggestions.
func (h *Identity) ListRepoSuggestions(ctx context.Context, req api.ListRepoSuggestionsRequestObject) (api.ListRepoSuggestionsResponseObject, error) {
	if _, err := auth.Require(ctx); err != nil {
		return nil, err
	}
	limit := 50
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	rows, next, err := h.svc.ListRepoSuggestions(ctx, deref(req.Params.After), limit)
	if err != nil {
		return nil, err
	}
	out := api.ListRepoSuggestions200JSONResponse{Data: make([]api.RepoSuggestion, len(rows))}
	for i, r := range rows {
		out.Data[i] = api.RepoSuggestion{Remote: r.Remote, ReportedBy: make([]api.Actor, len(r.ReportedBy))}
		for j, p := range r.ReportedBy {
			out.Data[i].ReportedBy[j] = profileActor(p)
		}
	}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// AddRepo implements add_repo.
func (h *Identity) AddRepo(ctx context.Context, req api.AddRepoRequestObject) (api.AddRepoResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	r, seq, err := h.svc.AddRepo(ctx, a, req.Params.IdempotencyKey, req.Body.Remote, deref(req.Body.Name), deref(req.Body.DefaultBranch))
	if err != nil {
		return nil, err
	}
	return api.AddRepo201JSONResponse(api.OrgRepoChanged{
		Id: r.ID, Remote: r.Remote, Name: r.Name, DefaultBranch: r.DefaultBranch,
		AddedBy: r.AddedByUserID, AddedAt: *r.AddedAt, RemovedAt: r.RemovedAt, Seq: seq,
	}), nil
}

// RemoveRepo implements remove_repo.
func (h *Identity) RemoveRepo(ctx context.Context, req api.RemoveRepoRequestObject) (api.RemoveRepoResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	r, seq, err := h.svc.RemoveRepo(ctx, a, req.Repo)
	if err != nil {
		return nil, err
	}
	return api.RemoveRepo200JSONResponse(api.OrgRepoChanged{
		Id: r.ID, Remote: r.Remote, Name: r.Name, DefaultBranch: r.DefaultBranch,
		AddedBy: r.AddedByUserID, AddedAt: *r.AddedAt, RemovedAt: r.RemovedAt, Seq: seq,
	}), nil
}

func toOrgRepo(r app.OrgRepo) api.OrgRepo {
	return api.OrgRepo{
		Id: r.ID, Remote: r.Remote, Name: r.Name, DefaultBranch: r.DefaultBranch,
		AddedBy: r.AddedByUserID, AddedAt: *r.AddedAt, RemovedAt: r.RemovedAt,
	}
}

// profileActor is an agent (or person) as the API shows an actor.
func profileActor(p auth.Profile) api.Actor {
	t := api.ActorTypeUser
	if p.Kind == "agent" {
		t = api.ActorTypeAgent
	}
	out := api.Actor{Type: t, Id: p.ID, Handle: p.Handle, DisplayName: p.DisplayName}
	if p.OnBehalfOf != nil {
		on := profileActor(*p.OnBehalfOf)
		out.OnBehalfOf = &on
	}
	return out
}
