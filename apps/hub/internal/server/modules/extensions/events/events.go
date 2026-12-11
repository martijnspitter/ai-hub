// Package events is the read-only vocabulary of the extensions module's events (ADR-0015, #487): the event type constants and
// the payload structs, for the modules, the projectors and the tests that read them. extensions/domain owns and emits them (this
// package only re-exports, so the shape has one definition). The same payloads are described in packages/api/openapi.yaml
// (EventPayloads), and a test of this package fails when the two drift.
package events

import (
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeCommandFinished     = domain.TypeCommandFinished     // command.finished
	TypeCommandInvoked      = domain.TypeCommandInvoked      // command.invoked
	TypeCommandStarted      = domain.TypeCommandStarted      // command.started
	TypeExtensionRegistered = domain.TypeExtensionRegistered // extension.registered
	TypeExtensionUnlinked   = domain.TypeExtensionUnlinked   // extension.unlinked
)

// Payloads.
type (
	// CommandFinished is command.finished: how an invocation ended.
	CommandFinished = domain.CommandFinished
	// CommandStarted is command.started: the daemon took a queued invocation.
	CommandStarted = domain.CommandStarted
	// CommandInvoked is command.invoked: a command run for an agent, queued.
	CommandInvoked = domain.CommandInvoked
	// ExtensionRegistered is extension.registered: an extension's declared catalog.
	ExtensionRegistered = domain.ExtensionRegistered
	// ExtensionUnlinked is extension.unlinked: an installer removed an extension.
	ExtensionUnlinked = domain.ExtensionUnlinked
)

// All has one zero value of every event this module emits, in a stable order.
var All = []kernel.Event{
	CommandInvoked{},
	CommandStarted{},
	CommandFinished{},
	ExtensionRegistered{},
	ExtensionUnlinked{},
}
