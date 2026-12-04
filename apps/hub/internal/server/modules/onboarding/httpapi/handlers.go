// Package httpapi implements the onboarding operations of the generated API (ADR-0016).
package httpapi

import (
	"context"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/onboarding/app"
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
