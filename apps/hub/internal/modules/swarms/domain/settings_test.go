package domain

import (
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel/kerneltest"
)

func applySettings(s Settings, e kernel.Event) Settings {
	if ev, ok := e.(SettingsUpdated); ok {
		return Settings{Model: ev.Model, SubAgentModel: ev.SubAgentModel, MaxSubAgents: ev.MaxSubAgents}
	}
	return s
}

func str(s string) *string { return &s }
func num(n int) *int       { return &n }

func TestTheOwnerChangesSwarmSettings(t *testing.T) {
	update := func(c SettingsChange) func(Settings) ([]kernel.Event, error) {
		return func(s Settings) ([]kernel.Event, error) { return UpdateSettings("agt_anna", s, c, 4) }
	}
	set := SettingsUpdated{AgentID: "agt_anna", Model: "opus", SubAgentModel: "sonnet", MaxSubAgents: 2}
	kerneltest.Given(t, Settings{}, applySettings).When(update(SettingsChange{Model: str(" opus "), SubAgentModel: str("sonnet"), MaxSubAgents: num(2)})).Then(set)
	// What isn't passed stays; "" and 0 clear.
	kerneltest.Given(t, Settings{}, applySettings, set).When(update(SettingsChange{Model: str("")})).
		Then(SettingsUpdated{AgentID: "agt_anna", SubAgentModel: "sonnet", MaxSubAgents: 2})
	kerneltest.Given(t, Settings{}, applySettings, set).When(update(SettingsChange{MaxSubAgents: num(0)})).
		Then(SettingsUpdated{AgentID: "agt_anna", Model: "opus", SubAgentModel: "sonnet"})
	// No change, nothing recorded.
	kerneltest.Given(t, Settings{}, applySettings, set).When(update(SettingsChange{Model: str("opus")})).ThenNothing()
}

func TestSwarmSettingsAreChecked(t *testing.T) {
	update := func(c SettingsChange) func(Settings) ([]kernel.Event, error) {
		return func(s Settings) ([]kernel.Event, error) { return UpdateSettings("agt_anna", s, c, 4) }
	}
	// A model name can't be a flag or carry whitespace or control characters.
	for _, bad := range []string{"--dangerously-skip-permissions", "-m", "a b", "a\nb", "a;rm", string(make([]byte, 101))} {
		kerneltest.Given(t, Settings{}, applySettings).When(update(SettingsChange{Model: str(bad)})).ThenError("invalid_model")
		kerneltest.Given(t, Settings{}, applySettings).When(update(SettingsChange{SubAgentModel: str(bad)})).ThenError("invalid_model")
	}
	// At most the hub's limit.
	kerneltest.Given(t, Settings{}, applySettings).When(update(SettingsChange{MaxSubAgents: num(5)})).ThenError("invalid_max_sub_agents")
	kerneltest.Given(t, Settings{}, applySettings).When(update(SettingsChange{MaxSubAgents: num(-1)})).ThenError("invalid_max_sub_agents")
}
