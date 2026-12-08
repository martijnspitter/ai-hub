// Package events is the read-only vocabulary of swarms's events (ADR-0015, #487): the event type constants and the payload
// structs, for the modules, the projectors and the tests that read them. swarms/domain owns and emits them (this package
// only re-exports, so the shape has one definition); read them from here instead of keeping a private copy.
// The same payloads are described in packages/api/openapi.yaml (EventPayloads), and a test of this package fails when
// the two drift.
package events

import (
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/swarms/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeSettingsUpdated       = domain.TypeSettingsUpdated       // swarm.settings_updated
	TypeSubAgentAdded         = domain.TypeSubAgentAdded         // swarm.sub_agent_added
	TypeSubAgentFinished      = domain.TypeSubAgentFinished      // swarm.sub_agent_finished
	TypeSubAgentStarted       = domain.TypeSubAgentStarted       // swarm.sub_agent_started
	TypeSubAgentStopRequested = domain.TypeSubAgentStopRequested // swarm.sub_agent_stop_requested
	TypeSwarmStarted          = domain.TypeSwarmStarted          // swarm.started
	TypeSwarmStopped          = domain.TypeSwarmStopped          // swarm.stopped
)

// Payloads.
type (
	// SettingsUpdated is swarm.settings_updated: records that the owner changed their agent's swarm settings.
	SettingsUpdated = domain.SettingsUpdated
	// SubAgentAdded is swarm.sub_agent_added: records a sub-agent the agent asks for.
	SubAgentAdded = domain.SubAgentAdded
	// SubAgentFinished is swarm.sub_agent_finished: records how a sub-agent ended, with what the harness reported it cost.
	SubAgentFinished = domain.SubAgentFinished
	// SubAgentStarted is swarm.sub_agent_started: records a runner taking a requested sub-agent.
	SubAgentStarted = domain.SubAgentStarted
	// SubAgentStopRequested is swarm.sub_agent_stop_requested: records that a running sub-agent must stop.
	SubAgentStopRequested = domain.SubAgentStopRequested
	// SwarmStarted is swarm.started: records a swarm a personal agent leads, with its swarm channel.
	SwarmStarted = domain.SwarmStarted
	// SwarmStopped is swarm.stopped: records that the swarm's work is done.
	SwarmStopped = domain.SwarmStopped
)

// All has one zero value of every event this module emits, in a stable order.
var All = []kernel.Event{
	SettingsUpdated{},
	SubAgentAdded{},
	SubAgentFinished{},
	SubAgentStarted{},
	SubAgentStopRequested{},
	SwarmStarted{},
	SwarmStopped{},
}
