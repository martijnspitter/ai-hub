// Package httpapi implements the swarm operations of the generated API (ADR-0016).
package httpapi

import (
	"context"
	"strconv"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/swarms/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/swarms/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// Swarms serves the swarm operations.
type Swarms struct {
	svc *app.Service
}

// New creates the handlers.
func New(svc *app.Service) *Swarms { return &Swarms{svc: svc} }

// ListSwarms implements list_swarms.
func (h *Swarms) ListSwarms(ctx context.Context, req api.ListSwarmsRequestObject) (api.ListSwarmsResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	var states []string
	if req.Params.State != nil {
		for _, s := range *req.Params.State {
			states = append(states, string(s))
		}
	}
	limit, after := 50, ""
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	if req.Params.After != nil {
		after = *req.Params.After
	}
	views, next, err := h.svc.List(ctx, a, states, after, limit)
	if err != nil {
		return nil, err
	}
	out := api.ListSwarms200JSONResponse{Data: make([]api.Swarm, len(views))}
	for i, v := range views {
		out.Data[i] = toSwarm(v)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// StartSwarm implements start_swarm.
func (h *Swarms) StartSwarm(ctx context.Context, req api.StartSwarmRequestObject) (api.StartSwarmResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	max := 0
	if req.Body.MaxSubAgents != nil {
		max = *req.Body.MaxSubAgents
	}
	v, err := h.svc.Start(ctx, a, req.Params.IdempotencyKey, deref(req.Params.HubSwarmKey), req.Body.Title, max)
	if err != nil {
		return nil, err
	}
	return api.StartSwarm201JSONResponse(toSwarm(v)), nil
}

// GetSwarm implements get_swarm.
func (h *Swarms) GetSwarm(ctx context.Context, req api.GetSwarmRequestObject) (api.GetSwarmResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.Swarm(ctx, a, req.SwarmId)
	if err != nil {
		return nil, err
	}
	return api.GetSwarm200JSONResponse(toSwarm(v)), nil
}

// AddSubAgent implements add_sub_agent.
func (h *Swarms) AddSubAgent(ctx context.Context, req api.AddSubAgentRequestObject) (api.AddSubAgentResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.Add(ctx, a, req.Params.IdempotencyKey, deref(req.Params.HubSwarmKey), req.SwarmId, req.Body.Brief)
	if err != nil {
		return nil, err
	}
	return api.AddSubAgent201JSONResponse(toSwarm(v)), nil
}

// StopSwarm implements stop_swarm.
func (h *Swarms) StopSwarm(ctx context.Context, req api.StopSwarmRequestObject) (api.StopSwarmResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	number := 0
	if req.Body != nil && req.Body.SubAgent != nil {
		number = *req.Body.SubAgent
	}
	v, err := h.svc.Stop(ctx, a, req.Params.IdempotencyKey, req.SwarmId, number)
	if err != nil {
		return nil, err
	}
	return api.StopSwarm200JSONResponse(toSwarm(v)), nil
}

// StartSubAgent implements start_sub_agent.
func (h *Swarms) StartSubAgent(ctx context.Context, req api.StartSubAgentRequestObject) (api.StartSubAgentResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.StartSubAgent(ctx, a, req.Params.IdempotencyKey, req.SwarmId, req.Number)
	if err != nil {
		return nil, err
	}
	return api.StartSubAgent200JSONResponse(toSwarm(v)), nil
}

// FinishSubAgent implements finish_sub_agent.
func (h *Swarms) FinishSubAgent(ctx context.Context, req api.FinishSubAgentRequestObject) (api.FinishSubAgentResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	var in, out *int64
	if b.InputTokens != nil {
		n := int64(*b.InputTokens)
		in = &n
	}
	if b.OutputTokens != nil {
		n := int64(*b.OutputTokens)
		out = &n
	}
	v, err := h.svc.Finish(ctx, a, req.Params.IdempotencyKey, req.SwarmId, req.Number, string(b.State), deref(b.Reason), b.CostUsd, in, out)
	if err != nil {
		return nil, err
	}
	return api.FinishSubAgent200JSONResponse(toSwarm(v)), nil
}

func toSwarm(v app.SwarmView) api.Swarm {
	s := v.Swarm
	agent := toActor(v.Agent)
	out := api.Swarm{
		Id: s.ID, Agent: agent, Title: s.Title, ChannelId: s.ChannelID, State: api.SwarmState(s.State), MaxSubAgents: int(s.MaxSubAgents), KeyHash: s.KeyHash, LeadThreadId: s.ThreadID,
		SubAgents: make([]api.SubAgent, len(v.SubAgents)), CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt,
	}
	for i, sub := range v.SubAgents {
		a := api.SubAgent{
			Number: int(sub.Number), Label: agent.DisplayName + " › sub-agent " + strconv.Itoa(int(sub.Number)), ThreadId: sub.ThreadID,
			Brief: sub.Brief, State: api.SubAgentState(sub.State), Reason: sub.Reason, RunnerId: sub.RunnerID, CostUsd: sub.CostUsd,
			CreatedAt: sub.CreatedAt, UpdatedAt: sub.UpdatedAt,
		}
		if sub.InputTokens != nil {
			n := int(*sub.InputTokens)
			a.InputTokens = &n
		}
		if sub.OutputTokens != nil {
			n := int(*sub.OutputTokens)
			a.OutputTokens = &n
		}
		out.SubAgents[i] = a
	}
	return out
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func toActor(p auth.Profile) api.Actor {
	a := api.Actor{Type: api.ActorType(p.Kind), Id: p.ID, Handle: p.Handle, DisplayName: p.DisplayName}
	if p.OnBehalfOf != nil {
		owner := toActor(*p.OnBehalfOf)
		a.OnBehalfOf = &owner
	}
	return a
}

// GetSwarmSettings implements get_swarm_settings.
func (h *Swarms) GetSwarmSettings(ctx context.Context, _ api.GetSwarmSettingsRequestObject) (api.GetSwarmSettingsResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.SettingsOf(ctx, a)
	if err != nil {
		return nil, err
	}
	return api.GetSwarmSettings200JSONResponse(toSettings(v)), nil
}

// SetSwarmSettings implements set_swarm_settings (x-person-only).
func (h *Swarms) SetSwarmSettings(ctx context.Context, req api.SetSwarmSettingsRequestObject) (api.SetSwarmSettingsResponseObject, error) {
	a, err := auth.RequirePerson(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.ChangeSettings(ctx, a, req.Params.IdempotencyKey,
		domain.SettingsChange{Model: req.Body.Model, SubAgentModel: req.Body.SubAgentModel, MaxSubAgents: req.Body.MaxSubAgents})
	if err != nil {
		return nil, err
	}
	return api.SetSwarmSettings200JSONResponse(toSettings(v)), nil
}

func toSettings(v app.SettingsView) api.SwarmSettings {
	return api.SwarmSettings{Model: v.Model, SubAgentModel: v.SubAgentModel, MaxSubAgents: v.MaxSubAgents, HubMaxSubAgents: v.HubMaxSubAgents}
}
