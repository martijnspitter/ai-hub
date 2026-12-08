// Package events is the read-only vocabulary of push's events (ADR-0015, #487): the event type constants and the payload
// structs, for the modules, the projectors and the tests that read them. push/domain owns and emits them (this package
// only re-exports, so the shape has one definition); read them from here instead of keeping a private copy.
// The same payloads are described in packages/api/openapi.yaml (EventPayloads), and a test of this package fails when
// the two drift.
package events

import (
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/push/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeSubscriptionAdded   = domain.TypeSubscriptionAdded   // push.subscription_added
	TypeSubscriptionRemoved = domain.TypeSubscriptionRemoved // push.subscription_removed
)

// Payloads.
type (
	// SubscriptionAdded is push.subscription_added: records that a person's browser may be pushed to.
	SubscriptionAdded = domain.SubscriptionAdded
	// SubscriptionRemoved is push.subscription_removed: records that a browser is not pushed to any more.
	SubscriptionRemoved = domain.SubscriptionRemoved
)

// All has one zero value of every event this module emits, in a stable order.
var All = []kernel.Event{
	SubscriptionAdded{},
	SubscriptionRemoved{},
}
