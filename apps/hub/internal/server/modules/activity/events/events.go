// Package events is the read-only vocabulary of activity's events (ADR-0015, #487): the event type constants and the payload
// structs, for the modules, the projectors and the tests that read them. activity/domain owns and emits them (this package
// only re-exports, so the shape has one definition); read them from here instead of keeping a private copy.
// The same payloads are described in packages/api/openapi.yaml (EventPayloads), and a test of this package fails when
// the two drift.
package events

import (
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/activity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeChanged = domain.TypeChanged // thread.agent_activity_changed
)

// Payloads.
type (
	// AgentActivityChanged is thread.agent_activity_changed: tells the readers of a thread that an agent's activity in it changed, with what it is now.
	AgentActivityChanged = domain.Changed
)

// All has one zero value of every event this module emits, in a stable order.
var All = []kernel.Event{
	AgentActivityChanged{},
}
