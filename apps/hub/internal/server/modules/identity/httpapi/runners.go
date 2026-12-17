package httpapi

import (
	"context"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/setuphealth"
)

// Runners (#11): registering and revoking are owner-only (`x-person-only` in the spec); create_runner_token is
// public, the signed assertion is the credential.

// ListRunners implements list_runners.
func (h *Identity) ListRunners(ctx context.Context, req api.ListRunnersRequestObject) (api.ListRunnersResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	limit := 50
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	runners, next, err := h.svc.ListRunners(ctx, a, deref(req.Params.After), limit)
	if err != nil {
		return nil, err
	}
	out := api.ListRunners200JSONResponse{Data: make([]api.Runner, len(runners))}
	for i, r := range runners {
		out.Data[i] = toAPIRunner(r)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// RegisterRunner implements register_runner.
func (h *Identity) RegisterRunner(ctx context.Context, req api.RegisterRunnerRequestObject) (api.RegisterRunnerResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	r, err := h.svc.RegisterRunner(ctx, a, req.Params.IdempotencyKey, deref(req.Body.Name), req.Body.PublicKey)
	if err != nil {
		return nil, err
	}
	return api.RegisterRunner201JSONResponse(toAPIRunner(r)), nil
}

// RevokeRunner implements revoke_runner.
func (h *Identity) RevokeRunner(ctx context.Context, req api.RevokeRunnerRequestObject) (api.RevokeRunnerResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.svc.RevokeRunner(ctx, a, req.RunnerId); err != nil {
		return nil, err
	}
	return api.RevokeRunner204Response{}, nil
}

// CreateRunnerToken implements create_runner_token.
func (h *Identity) CreateRunnerToken(ctx context.Context, req api.CreateRunnerTokenRequestObject) (api.CreateRunnerTokenResponseObject, error) {
	issued, err := h.svc.IssueRunnerToken(ctx, req.Body.Assertion)
	if err != nil {
		return nil, err
	}
	return api.CreateRunnerToken201JSONResponse{
		Token: issued.Token, TokenType: api.Bearer, Id: issued.ID, Name: issued.Name, ExpiresAt: issued.ExpiresAt,
		Agent: agentActor(issued.Agent, issued.Owner),
	}, nil
}

// ReportRunnerStatus implements report_runner_status.
func (h *Identity) ReportRunnerStatus(ctx context.Context, req api.ReportRunnerStatusRequestObject) (api.ReportRunnerStatusResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	var inv domain.Inventory
	if req.Body.Harnesses != nil {
		inv.Harnesses = append([]string{}, *req.Body.Harnesses...)
	}
	if req.Body.Repos != nil {
		inv.Repos = append([]string{}, *req.Body.Repos...)
	}
	if req.Body.CanServe != nil {
		inv.CanServe = append([]string{}, *req.Body.CanServe...)
	}
	if req.Body.CanOpenViews != nil {
		inv.CanOpenViews = append([]string{}, *req.Body.CanOpenViews...)
	}
	inv.ManagedBytes = req.Body.ManagedClonesBytes
	if req.Body.Isolation != nil {
		inv.Isolation = string(req.Body.Isolation.Name)
		if req.Body.Isolation.Version != nil {
			inv.IsolationVersion = *req.Body.Isolation.Version
		}
	}
	if req.Body.Setup != nil {
		inv.Setup = &domain.RunnerSetup{Version: req.Body.Setup.Version, Checks: make([]domain.SetupCheck, len(req.Body.Setup.Checks))}
		for i, c := range req.Body.Setup.Checks {
			inv.Setup.Checks[i] = domain.SetupCheck{ID: c.Id, Status: string(c.Status), Fix: c.Fix}
		}
	}
	inv.KeepingAwake = req.Body.KeepingAwake
	r, err := h.svc.ReportRunnerStatus(ctx, a, string(req.Body.Presence), inv)
	if err != nil {
		return nil, err
	}
	return api.ReportRunnerStatus200JSONResponse(toAPIRunner(r)), nil
}

// SetRunnerSettings implements set_runner_settings.
func (h *Identity) SetRunnerSettings(ctx context.Context, req api.SetRunnerSettingsRequestObject) (api.SetRunnerSettingsResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	r, err := h.svc.SetRunnerSettings(ctx, a, req.Params.IdempotencyKey, req.RunnerId, req.Body.KeepAwake)
	if err != nil {
		return nil, err
	}
	return api.SetRunnerSettings200JSONResponse(toAPIRunner(r)), nil
}

// GetAgentPresence implements get_agent_presence.
func (h *Identity) GetAgentPresence(ctx context.Context, req api.GetAgentPresenceRequestObject) (api.GetAgentPresenceResponseObject, error) {
	if _, err := auth.Require(ctx); err != nil {
		return nil, err
	}
	presence, since, err := h.svc.AgentPresence(ctx, req.AgentId)
	if err != nil {
		return nil, err
	}
	return api.GetAgentPresence200JSONResponse{AgentId: req.AgentId, Presence: api.RunnerPresence(presence), Since: since}, nil
}

func toAPIRunner(v app.RunnerView) api.Runner {
	r := v.Runner
	return api.Runner{
		Id: r.ID, AgentId: r.AgentID, Name: r.Name, Presence: api.RunnerPresence(r.Presence), PresenceChangedAt: r.PresenceChangedAt,
		Harnesses: nonNil(r.Harnesses), Repos: nonNil(r.Repos), CanServe: nonNil(r.CanServe), CanOpenViews: nonNil(r.CanOpenViews), ManagedClonesBytes: r.ManagedClonesBytes, Isolation: api.RunnerIsolation{Name: api.RunnerIsolationName(r.Isolation), Version: &r.IsolationVersion}, Setup: toAPISetup(r.Setup), Health: toAPIHealth(v.Health), KeepAwake: r.KeepAwake, KeepingAwake: r.KeepingAwake, RegisteredAt: r.RegisteredAt, LastSeenAt: v.LastSeenAt,
	}
}

// toAPISetup is a runner's setup column; the empty setup for a runner that never reported one.
func toAPISetup(raw []byte) api.RunnerSetup {
	s := app.SetupOf(raw)
	out := api.RunnerSetup{Version: s.Version, Checks: make([]api.RunnerSetupCheck, len(s.Checks))}
	for i, c := range s.Checks {
		out.Checks[i] = api.RunnerSetupCheck{Id: c.ID, Status: api.RunnerSetupCheckStatus(c.Status), Fix: c.Fix}
	}
	return out
}

// toAPIHealth is the hub's verdict on a runner's setup; detail and fix are null when empty.
func toAPIHealth(h setuphealth.Health) api.RunnerHealth {
	out := api.RunnerHealth{Ok: h.OK, Checks: make([]api.RunnerHealthCheck, len(h.Checks))}
	for i, c := range h.Checks {
		out.Checks[i] = api.RunnerHealthCheck{Key: c.Key, Ok: c.OK, Detail: nilIfEmpty(c.Detail), Fix: nilIfEmpty(c.Fix)}
	}
	return out
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
