package domain

import (
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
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
		return func(s Settings) ([]kernel.Event, error) { return UpdateSettings("agt_anna", s, c) }
	}
	set := SettingsUpdated{AgentID: "agt_anna", Model: "opus", SubAgentModel: "sonnet", MaxSubAgents: 2}
	kerneltest.Given(t, Settings{}, applySettings).When(update(SettingsChange{Model: str(" opus "), SubAgentModel: str("sonnet"), MaxSubAgents: num(2)})).Then(set)
	// What isn't passed stays; "" clears a model.
	kerneltest.Given(t, Settings{}, applySettings, set).When(update(SettingsChange{Model: str("")})).
		Then(SettingsUpdated{AgentID: "agt_anna", SubAgentModel: "sonnet", MaxSubAgents: 2})
	// No change, nothing recorded.
	kerneltest.Given(t, Settings{}, applySettings, set).When(update(SettingsChange{Model: str("opus")})).ThenNothing()
}

func TestSwarmSettingsAreChecked(t *testing.T) {
	update := func(c SettingsChange) func(Settings) ([]kernel.Event, error) {
		return func(s Settings) ([]kernel.Event, error) { return UpdateSettings("agt_anna", s, c) }
	}
	// A model name can't be a flag or carry whitespace or control characters.
	for _, bad := range []string{"--dangerously-skip-permissions", "-m", "a b", "a\nb", "a;rm", string(make([]byte, 101))} {
		kerneltest.Given(t, Settings{}, applySettings).When(update(SettingsChange{Model: str(bad)})).ThenError("invalid_model")
		kerneltest.Given(t, Settings{}, applySettings).When(update(SettingsChange{SubAgentModel: str(bad)})).ThenError("invalid_model")
	}
	// 0 and negatives are refused.
	kerneltest.Given(t, Settings{}, applySettings).When(update(SettingsChange{MaxSubAgents: num(0)})).ThenError("invalid_max_sub_agents")
	kerneltest.Given(t, Settings{}, applySettings).When(update(SettingsChange{MaxSubAgents: num(-1)})).ThenError("invalid_max_sub_agents")
}

// The hub sets no upper bound (#770): the owner knows their hardware.
func TestTheNumberOfSubAgentsHasNoUpperBound(t *testing.T) {
	update := func(n int) func(Settings) ([]kernel.Event, error) {
		return func(s Settings) ([]kernel.Event, error) {
			return UpdateSettings("agt_anna", s, SettingsChange{MaxSubAgents: num(n)})
		}
	}
	for _, n := range []int{1, 4, 6, 64, 1000} {
		kerneltest.Given(t, Settings{}, applySettings).When(update(n)).Then(SettingsUpdated{AgentID: "agt_anna", MaxSubAgents: n})
	}
}

func TestTheDefaultNumberOfSubAgentsIsFourUntilTheOwnerChoosesOne(t *testing.T) {
	if got := (Settings{}).EffectiveMaxSubAgents(); got != 4 {
		t.Fatalf("default = %d, want 4", got)
	}
	if got := (Settings{MaxSubAgents: 9}).EffectiveMaxSubAgents(); got != 9 {
		t.Fatalf("chosen = %d, want 9", got)
	}
}
