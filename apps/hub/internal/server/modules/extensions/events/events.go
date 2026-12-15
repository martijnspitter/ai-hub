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
	TypeCommandResultPosted = domain.TypeCommandResultPosted // command.result_posted
	TypeCommandStarted      = domain.TypeCommandStarted      // command.started
	TypeCommandTurnedOff    = domain.TypeCommandTurnedOff    // command.turned_off
	TypeCommandTurnedOn     = domain.TypeCommandTurnedOn     // command.turned_on
	TypeExtensionOffered    = domain.TypeExtensionOffered    // extension.offered
	TypeExtensionRegistered = domain.TypeExtensionRegistered // extension.registered
	TypeExtensionUnlinked   = domain.TypeExtensionUnlinked   // extension.unlinked
	TypeExtensionWithdrawn  = domain.TypeExtensionWithdrawn  // extension.withdrawn
)

// Payloads.
type (
	// CommandFinished is command.finished: how an invocation ended.
	CommandFinished = domain.CommandFinished
	// CommandStarted is command.started: the daemon took a queued invocation.
	CommandStarted = domain.CommandStarted
	// CommandInvoked is command.invoked: a command run for an agent, queued.
	CommandInvoked = domain.CommandInvoked
	// CommandResultPosted is command.result_posted: the invocation's agent posted (or replaced) its result card.
	CommandResultPosted = domain.CommandResultPosted
	// ExtensionRegistered is extension.registered: an extension's declared catalog.
	ExtensionRegistered = domain.ExtensionRegistered
	// ExtensionUnlinked is extension.unlinked: an installer removed an extension.
	ExtensionUnlinked = domain.ExtensionUnlinked
	// ExtensionOffered is extension.offered: an admin offered a prompt extension to the org, with its prompts.
	ExtensionOffered = domain.ExtensionOffered
	// ExtensionWithdrawn is extension.withdrawn: an admin took an offered extension off the hub.
	ExtensionWithdrawn = domain.ExtensionWithdrawn
	// CommandTurnedOff is command.turned_off: an admin turned one of the hub's commands off.
	CommandTurnedOff = domain.CommandTurnedOff
	// CommandTurnedOn is command.turned_on: an admin turned one of the hub's commands on again.
	CommandTurnedOn = domain.CommandTurnedOn
)

// All has one zero value of every event this module emits, in a stable order.
var All = []kernel.Event{
	CommandInvoked{},
	CommandStarted{},
	CommandFinished{},
	CommandResultPosted{},
	ExtensionRegistered{},
	ExtensionUnlinked{},
	ExtensionOffered{},
	ExtensionWithdrawn{},
	CommandTurnedOff{},
	CommandTurnedOn{},
}
