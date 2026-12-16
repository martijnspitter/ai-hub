package server

import (
	"context"

	identityapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/app"
	onboardingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/onboarding/app"
)

// onboardingMachines gives the onboarding checklist the runners of a person's agent, from identity (#800): the checklist
// proves its steps from what the runners report, and never reads their table.
type onboardingMachines struct{ identity *identityapp.Service }

var _ onboardingapp.Machines = onboardingMachines{}

// ActiveRunners implements onboardingapp.Machines.
func (m onboardingMachines) ActiveRunners(ctx context.Context, agentID string) ([]onboardingapp.Machine, error) {
	runners, err := m.identity.ActiveRunners(ctx, agentID)
	if err != nil {
		return nil, err
	}
	out := make([]onboardingapp.Machine, len(runners))
	for i, v := range runners {
		setup := identityapp.SetupOf(v.Runner.Setup)
		machine := onboardingapp.Machine{
			ID: v.Runner.ID, Name: v.Runner.Name, Presence: v.Runner.Presence, LastSeenAt: v.LastSeenAt,
			Harnesses: v.Runner.Harnesses, SetupVersion: setup.Version, Checks: make([]onboardingapp.SetupCheck, len(setup.Checks)),
		}
		for j, c := range setup.Checks {
			machine.Checks[j] = onboardingapp.SetupCheck{ID: c.ID, Status: c.Status, Fix: c.Fix}
		}
		out[i] = machine
	}
	return out, nil
}
