// Package events is the read-only vocabulary of onboarding's events (ADR-0015, #487): the event type constants and the payload
// structs, for the modules, the projectors and the tests that read them. onboarding/domain owns and emits them (this package
// only re-exports, so the shape has one definition); read them from here instead of keeping a private copy.
// The same payloads are described in packages/api/openapi.yaml (EventPayloads), and a test of this package fails when
// the two drift.
package events

import (
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/onboarding/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeDismissed = domain.TypeDismissed // onboarding.dismissed
)

// Payloads.
type (
	// Dismissed is onboarding.dismissed: records that a person hid their checklist for good.
	Dismissed = domain.Dismissed
)

// All has one zero value of every event this module emits, in a stable order.
var All = []kernel.Event{
	Dismissed{},
}
