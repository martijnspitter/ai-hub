// Package httpapi implements the onboarding operations of the generated API (ADR-0016).
package httpapi

import (
	"context"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/onboarding/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/onboarding/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// Onboarding serves the onboarding operations.
type Onboarding struct {
	svc *app.Service
}

// New creates the handlers.
func New(svc *app.Service) *Onboarding { return &Onboarding{svc: svc} }

// GetOnboarding implements get_onboarding (x-person-only): the caller's own checklist, nobody else's.
func (h *Onboarding) GetOnboarding(ctx context.Context, _ api.GetOnboardingRequestObject) (api.GetOnboardingResponseObject, error) {
	a, err := auth.RequirePerson(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.Get(ctx, a)
	if err != nil {
		return nil, err
	}
	return api.GetOnboarding200JSONResponse(toOnboarding(v)), nil
}

// GetOnboardingProof implements get_onboarding_proof (x-person-only): the proof steps of the caller's own checklist.
func (h *Onboarding) GetOnboardingProof(ctx context.Context, _ api.GetOnboardingProofRequestObject) (api.GetOnboardingProofResponseObject, error) {
	a, err := auth.RequirePerson(ctx)
	if err != nil {
		return nil, err
	}
	p, err := h.svc.Proof(ctx, a)
	if err != nil {
		return nil, err
	}
	return api.GetOnboardingProof200JSONResponse(toProof(p)), nil
}

// DismissOnboarding implements dismiss_onboarding (x-person-only).
func (h *Onboarding) DismissOnboarding(ctx context.Context, req api.DismissOnboardingRequestObject) (api.DismissOnboardingResponseObject, error) {
	a, err := auth.RequirePerson(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.Dismiss(ctx, a, req.Params.IdempotencyKey)
	if err != nil {
		return nil, err
	}
	return api.DismissOnboarding200JSONResponse(toOnboarding(v)), nil
}

func toOnboarding(v app.View) api.Onboarding {
	out := api.Onboarding{
		HubUrl: v.HubURL, ClientVersion: orDev(v.Version), Dismissed: v.Checklist.Dismissed, Done: v.Checklist.Done,
		Visible: v.Checklist.Visible, Items: make([]api.OnboardingItem, len(v.Checklist.Items)),
	}
	for i, it := range v.Checklist.Items {
		cmds := make([]api.OnboardingCommand, len(v.Commands[it.Key]))
		for j, c := range v.Commands[it.Key] {
			cmds[j] = api.OnboardingCommand{Key: c.Key, Command: c.Command}
		}
		out.Items[i] = api.OnboardingItem{Key: it.Key, Required: it.Required, Done: it.Done, DoneAt: it.DoneAt, Commands: cmds}
	}
	return out
}

func orDev(v string) string {
	if v == "" {
		return "dev"
	}
	return v
}

// toProof is the read model of the proof steps as the API says it: what is absent for the domain ("" , nil) is null or left out.
func toProof(p domain.Proof) api.OnboardingProof {
	out := api.OnboardingProof{
		Machine: api.OnboardingMachineProof{
			Done: p.Machine.Done, InstallCommand: orNil(p.Machine.InstallCommand),
			CliSignedIn: p.Machine.CLISignedIn, RunnerRegistered: p.Machine.RunnerRegistered,
		},
		Agent: api.OnboardingAgentProof{
			Done: p.Agent.Done, Runner: runnerRef(p.Agent.Runner), Presence: api.OnboardingAgentProofPresence(p.Agent.Presence),
			LastSeenAt: p.Agent.LastSeenAt, Harness: orNil(p.Agent.Harness), Checks: make([]api.OnboardingCheck, len(p.Agent.Checks)),
		},
		Test: api.OnboardingTestProof{
			Done: p.Test.Done, Stage: api.OnboardingTestProofStage(p.Test.Stage), SuggestedBody: p.Test.SuggestedBody,
			Runner: runnerRef(p.Test.Runner),
		},
	}
	for i, c := range p.Agent.Checks {
		out.Agent.Checks[i] = api.OnboardingCheck{Key: c.Key, Ok: c.OK, Detail: orNil(c.Detail), Fix: orNil(c.Fix)}
	}
	if p.Test.Done {
		seconds := p.Test.AnsweredInSeconds
		out.Test.AnsweredInSeconds = &seconds
	}
	if s := p.Test.Stall; s != nil {
		out.Test.Stall = &api.OnboardingTestStall{
			Reason: api.OnboardingTestStallReason(s.Reason), Stage: api.OnboardingTestStallStage(s.Stage),
			Error: orNil(s.Error), AskId: orNil(s.AskID),
		}
	}
	if a := p.AllSet; a != nil {
		out.AllSet = &api.OnboardingAllSet{HubVersion: a.HubVersion, RunnerName: a.RunnerName, Harness: orNil(a.Harness)}
	}
	return out
}

func runnerRef(m *domain.Machine) *api.OnboardingRunnerRef {
	if m == nil {
		return nil
	}
	return &api.OnboardingRunnerRef{Id: m.ID, Name: m.Name}
}

func orNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
