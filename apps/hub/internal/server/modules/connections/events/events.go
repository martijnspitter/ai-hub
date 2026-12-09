// Package events is the read-only vocabulary of connections' events (ADR-0015, #487): the event type constants and the
// payload structs, for the modules, the projectors and the tests that read them. connections/domain owns and emits them
// (this package only re-exports, so the shape has one definition); read them from here instead of keeping a private copy.
// The same payloads are described in packages/api/openapi.yaml (EventPayloads), and a test of this package fails when
// the two drift.
package events

import (
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeConnectionCreated   = domain.TypeConnectionCreated   // connection.created
	TypeConnectionRevoked   = domain.TypeConnectionRevoked   // connection.revoked
	TypeEventReceived       = domain.TypeEventReceived       // connection.event_received
	TypeLinkedItemChanged   = domain.TypeLinkedItemChanged   // thread.linked_item_changed
	TypeThreadIssueLinked   = domain.TypeThreadIssueLinked   // thread.issue_linked
	TypeThreadIssueUnlinked = domain.TypeThreadIssueUnlinked // thread.issue_unlinked
)

// CIChanges are the changes (of an external_event@1 card) that tell a pull request's CI finished: the hub's own entries whose
// mention may wake the agent whose pull request it is (#424).
var CIChanges = []string{domain.CIChange(domain.CI{State: domain.CIFailed}), domain.CIChange(domain.CI{State: domain.CIPassed})}

// Payloads.
type (
	// ConnectionCreated is connection.created: an admin set up a connection (no secret in it).
	ConnectionCreated = domain.ConnectionCreated
	// ConnectionRevoked is connection.revoked: an admin revoked a connection and its stored secrets were erased.
	ConnectionRevoked = domain.ConnectionRevoked
	// EventReceived is connection.event_received: a verified delivery of an outside system, trimmed and secret-guarded.
	EventReceived = domain.EventReceived
	// LinkedItemChanged is thread.linked_item_changed: a pull request or an issue a thread references changed, announced to the thread's readers.
	LinkedItemChanged = domain.LinkedItemChanged
	// ThreadIssueLinked is thread.issue_linked: a member linked a thread to a Linear issue by hand.
	ThreadIssueLinked = domain.ThreadIssueLinked
	// ThreadIssueUnlinked is thread.issue_unlinked: a member removed a thread's link to a Linear issue.
	ThreadIssueUnlinked = domain.ThreadIssueUnlinked
)

// All has one zero value of every event this module emits, in a stable order.
var All = []kernel.Event{
	ConnectionCreated{},
	ConnectionRevoked{},
	EventReceived{},
	LinkedItemChanged{},
	ThreadIssueLinked{},
	ThreadIssueUnlinked{},
}
