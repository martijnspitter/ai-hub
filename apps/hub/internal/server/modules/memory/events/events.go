// Package events is the read-only vocabulary of memory's events (ADR-0015, #487): the event type constants and the payload
// structs, for the modules, the projectors and the tests that read them. memory/domain owns and emits them (this package
// only re-exports, so the shape has one definition); read them from here instead of keeping a private copy.
// The same payloads are described in packages/api/openapi.yaml (EventPayloads), and a test of this package fails when
// the two drift.
package events

import (
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/memory/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeEntryAdded   = domain.TypeEntryAdded   // memory.entry_added
	TypeEntryDeleted = domain.TypeEntryDeleted // memory.entry_deleted
	TypeEntryEdited  = domain.TypeEntryEdited  // memory.entry_edited
)

// Payloads.
type (
	// EntryAdded is memory.entry_added: records a new memory entry of an agent.
	EntryAdded = domain.EntryAdded
	// EntryDeleted is memory.entry_deleted: records that an entry was removed (the event's actor is who removed it).
	EntryDeleted = domain.EntryDeleted
	// EntryEdited is memory.entry_edited: records the new text of an entry and its new version.
	EntryEdited = domain.EntryEdited
)

// All has one zero value of every event this module emits, in a stable order.
var All = []kernel.Event{
	EntryAdded{},
	EntryDeleted{},
	EntryEdited{},
}
