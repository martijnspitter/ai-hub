package httpapi

import (
	"context"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// Agent profiles (#172): everyone reads them; the owner writes their agent's (`x-person-only` in the spec).

// ListAgents implements list_agents.
func (h *Identity) ListAgents(ctx context.Context, req api.ListAgentsRequestObject) (api.ListAgentsResponseObject, error) {
	if _, err := auth.Require(ctx); err != nil {
		return nil, err
	}
	limit := 50
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	profiles, next, err := h.svc.FindAgents(ctx, app.AgentFilter{Expertise: deref(req.Params.Expertise), Repo: deref(req.Params.Repo)},
		deref(req.Params.After), limit)
	if err != nil {
		return nil, err
	}
	out := api.ListAgents200JSONResponse{Data: make([]api.AgentProfile, len(profiles))}
	for i, p := range profiles {
		out.Data[i] = toAgentProfile(p)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// GetAgentProfile implements get_agent_profile.
func (h *Identity) GetAgentProfile(ctx context.Context, req api.GetAgentProfileRequestObject) (api.GetAgentProfileResponseObject, error) {
	if _, err := auth.Require(ctx); err != nil {
		return nil, err
	}
	p, err := h.svc.AgentProfile(ctx, req.AgentId)
	if err != nil {
		return nil, err
	}
	return api.GetAgentProfile200JSONResponse(toAgentProfile(p)), nil
}

// SetAgentProfile implements set_agent_profile (x-person-only).
func (h *Identity) SetAgentProfile(ctx context.Context, req api.SetAgentProfileRequestObject) (api.SetAgentProfileResponseObject, error) {
	a, err := auth.RequirePerson(ctx)
	if err != nil {
		return nil, err
	}
	p, err := h.svc.UpdateAgentProfile(ctx, a, req.Params.IdempotencyKey,
		app.ProfileChange{Description: req.Body.Description, Expertise: req.Body.Expertise, Tags: req.Body.Tags, PreferredRepo: req.Body.PreferredRepo, Name: req.Body.Name})
	if err != nil {
		return nil, err
	}
	return api.SetAgentProfile200JSONResponse(toAgentProfile(p)), nil
}

func toAgentProfile(p app.AgentProfile) api.AgentProfile {
	out := api.AgentProfile{
		Agent: toAgent(p.Agent), Description: p.Agent.Description, Expertise: p.Agent.Expertise, Tags: p.Agent.Tags, Repos: p.Repos,
	}
	if p.Agent.PreferredRepo != "" {
		out.PreferredRepo = &p.Agent.PreferredRepo
	}
	if p.Owner != nil {
		owner := userActor(*p.Owner)
		out.OnBehalfOf = &owner
	}
	return out
}
