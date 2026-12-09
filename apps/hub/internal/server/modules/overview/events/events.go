// Package events is the read-only vocabulary of the overview module's events (ADR-0015, #487): the event type constants and the
// payload structs, for the modules, the projectors and the tests that read them. overview/domain owns and emits them (this
// package only re-exports, so the shape has one definition). The same payloads are described in packages/api/openapi.yaml
// (EventPayloads), and a test of this package fails when the two drift.
package events

import (
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/overview/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeOverviewUpdated = domain.TypeOverviewUpdated // thread.overview_updated
)

// Payloads.
type (
	// OverviewUpdated is thread.overview_updated: an agent changed fields of a thread's Overview.
	OverviewUpdated = domain.OverviewUpdated
)

// All has one zero value of every event this module emits, in a stable order.
var All = []kernel.Event{
	OverviewUpdated{},
}
