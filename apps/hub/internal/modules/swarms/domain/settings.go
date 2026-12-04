package domain

import (
	"regexp"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel"
)

// Swarm settings (#191): what the owner decides about how their agent's swarms run. They replace the daemon's
// --model and --sub-agent-model flags and the hub's HUB_MAX_SUB_AGENTS as the agent's own choice: the flags and the
// variable stay as the defaults, and the hub's limit stays the ceiling.

// TypeSettingsUpdated is the event type of SettingsUpdated.
const TypeSettingsUpdated = "swarm.settings_updated"

// Settings are an agent's swarm settings. Empty and zero mean "not set": the daemon's flag and the hub's limit apply.
type Settings struct {
	Model         string // the model the agent's own turns run on
	SubAgentModel string // the model its sub-agents run on
	MaxSubAgents  int    // how many sub-agents a new swarm may have at work at once, at most the hub's limit
}

// SettingsChange is what the owner passes: nil fields stay as they are; "" or 0 clears one.
type SettingsChange struct {
	Model         *string
	SubAgentModel *string
	MaxSubAgents  *int
}

// SettingsUpdated records that the owner changed their agent's swarm settings. It carries all of them, so replaying
// it needs no earlier state.
type SettingsUpdated struct {
	AgentID       string `json:"agent_id"`
	Model         string `json:"model"`
	SubAgentModel string `json:"sub_agent_model"`
	MaxSubAgents  int    `json:"max_sub_agents"`
}

// EventType implements kernel.Event.
func (SettingsUpdated) EventType() string { return TypeSettingsUpdated }

// A model name is passed to the harness as an argument: it never starts with a dash, so it can't be taken for a flag.
var modelName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/@+-]{0,99}$`)

var (
	errModel = kernel.Invalid("invalid_model", "a model name is up to 100 letters, digits and . _ : / @ + -, not starting with a dash",
		"Use the harness's own name for it, e.g. claude-sonnet-4-5. An empty name clears it: the daemon's default applies.")
	errMaxSubAgents = kernel.Invalid("invalid_max_sub_agents", "a swarm may have 1 to the hub's limit of sub-agents at work at once",
		"Pass a smaller number, or 0 to use the hub's limit.")
)

// UpdateSettings applies the owner's change to the agent's settings against the hub's limit hubMax. A change that
// leaves them as they are records nothing.
func UpdateSettings(agentID string, current Settings, change SettingsChange, hubMax int) ([]kernel.Event, error) {
	next := current
	for _, f := range []struct {
		in  *string
		out *string
	}{{change.Model, &next.Model}, {change.SubAgentModel, &next.SubAgentModel}} {
		if f.in == nil {
			continue
		}
		name := strings.TrimSpace(*f.in)
		if name != "" && !modelName.MatchString(name) {
			return nil, errModel
		}
		*f.out = name
	}
	if change.MaxSubAgents != nil {
		n := *change.MaxSubAgents
		if n < 0 || n > hubMax {
			return nil, errMaxSubAgents
		}
		next.MaxSubAgents = n
	}
	if next == current {
		return nil, nil
	}
	return []kernel.Event{SettingsUpdated{AgentID: agentID, Model: next.Model, SubAgentModel: next.SubAgentModel, MaxSubAgents: next.MaxSubAgents}}, nil
}
