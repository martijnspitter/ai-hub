// Package domain holds the extension catalog rules (ADR-0038, #430, glossary: Extension, Command, Command invocation): what a
// person declared by linking an extension from their machine, and the invocation of one of its commands. Pure: no IO.
//
// The hub sees only the declared catalog (ids, titles, argument forms, effects). It never reads a prompt's text and never runs
// code (ADR-0006): a prompt command's text stays on the runner, the invocation carries the command's id and its arguments.
package domain

import (
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/extmanifest"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeExtensionRegistered = "extension.registered"
	TypeExtensionUnlinked   = "extension.unlinked"
	TypeCommandInvoked      = "command.invoked"
)

// Limits.
const MaxExtensions = 20

// Invocation states. Only queued exists until a runner picks one up (slice 2 of #430).
const StateQueued = "queued"

// Arg is one declared argument of a command.
type Arg struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description,omitempty"`
	Type        string   `json:"type"`
	Required    bool     `json:"required"`
	Default     string   `json:"default,omitempty"`
	Options     []string `json:"options,omitempty"`
}

// Command is one declared command. A prompt's file path is not here: it stays on the machine.
type Command struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Effects     string `json:"effects"`
	Args        []Arg  `json:"args,omitempty"`
}

// ExtensionRegistered records an extension's declared catalog: it replaces what the same installer declared for that id before.
type ExtensionRegistered struct {
	UserID        string    `json:"user_id"`
	ExtensionID   string    `json:"extension_id"`
	Name          string    `json:"name"`
	Version       string    `json:"version"`
	MinHubVersion string    `json:"min_hub_version,omitempty"`
	Commands      []Command `json:"commands,omitempty"`
}

// EventType implements kernel.Event.
func (ExtensionRegistered) EventType() string { return TypeExtensionRegistered }

// ExtensionUnlinked records that an installer removed an extension and its catalog.
type ExtensionUnlinked struct {
	UserID      string `json:"user_id"`
	ExtensionID string `json:"extension_id"`
}

// EventType implements kernel.Event.
func (ExtensionUnlinked) EventType() string { return TypeExtensionUnlinked }

// CommandInvoked records a command run for an agent. The invocation is queued: nothing wakes the agent here. The prompt text is
// never in it.
type CommandInvoked struct {
	InvocationID string `json:"invocation_id"`
	UserID       string `json:"user_id"` // the installer, whose catalog holds the command
	ExtensionID  string `json:"extension_id"`
	CommandID    string `json:"command_id"`
	Kind         string `json:"kind"`
	Effects      string `json:"effects"`
	AgentID      string `json:"agent_id"`   // the agent that runs it: the invoker's own
	InvokerID    string `json:"invoker_id"` // who asked: the person, or the agent itself
	ThreadID     string `json:"thread_id,omitempty"`
	// Args are the checked argument values, defaults filled in.
	Args map[string]string `json:"args,omitempty"`
}

// EventType implements kernel.Event.
func (CommandInvoked) EventType() string { return TypeCommandInvoked }

// Errors.
var (
	ErrTooManyExtensions = kernel.Conflict("too_many_extensions", "you have linked 20 extensions already",
		"Unlink one you don't use (hub extension unlink <id>) before linking another.")
	ErrExtensionNotFound = kernel.NotFound("extension_not_found", "no such extension linked by you",
		"List yours with hub extension list; link one with hub extension link <folder>.")
	ErrCommandNotFound = kernel.NotFound("command_not_found", "no such command",
		"List the commands you can run with hub command list.")
	ErrWriteNeedsOwnerTurn = kernel.Forbidden("command_write_needs_owner_turn",
		"this command can change things, and this session was started by someone else's words (talk mode)",
		"Only read commands run in a turn someone else started. Ask your owner to run it, or ask them in the thread to start you.")
)

// Register decides the registration of a manifest by userID, who has count extensions linked; exists says that this id is one
// of them (linking again replaces the catalog).
func Register(userID string, m extmanifest.Manifest, count int, exists bool) ([]kernel.Event, error) {
	if err := extmanifest.CheckCatalog(m); err != nil {
		return nil, kernel.Invalid("invalid_manifest", err.Error(), "Fix hub-extension.toml and link the folder again.")
	}
	if !exists && count >= MaxExtensions {
		return nil, ErrTooManyExtensions
	}
	ev := ExtensionRegistered{UserID: userID, ExtensionID: m.ID, Name: m.Name, Version: m.Version, MinHubVersion: m.MinHubVersion}
	for _, c := range m.Commands {
		cmd := Command{ID: c.ID, Kind: c.Kind, Title: c.Title, Description: c.Description, Effects: c.Effects}
		for _, a := range c.Args {
			cmd.Args = append(cmd.Args, Arg(a))
		}
		ev.Commands = append(ev.Commands, cmd)
	}
	return []kernel.Event{ev}, nil
}

// Unlink decides removing a linked extension.
func Unlink(userID, extensionID string, exists bool) ([]kernel.Event, error) {
	if !exists {
		return nil, ErrExtensionNotFound
	}
	return []kernel.Event{ExtensionUnlinked{UserID: userID, ExtensionID: extensionID}}, nil
}

// Run is a request to run a command from userID's catalog.
type Run struct {
	InvocationID string
	UserID       string
	ExtensionID  string
	AgentID      string
	InvokerID    string
	ThreadID     string
	Args         map[string]string
	// OwnerTurn says the invoker may run commands that write: a person, or an agent in its owner's own turn. False for an agent
	// in a session someone else's words started (ADR-0038 decision 5).
	OwnerTurn bool
}

// Invoke decides running a command (cmd is nil when the catalog has none by that id): the arguments are checked against its
// schema, and a write command runs only in an owner-trigger turn.
func Invoke(cmd *Command, r Run) ([]kernel.Event, error) {
	if cmd == nil {
		return nil, ErrCommandNotFound
	}
	if cmd.Effects == extmanifest.EffectsWrite && !r.OwnerTurn {
		return nil, ErrWriteNeedsOwnerTurn
	}
	args, err := CheckArgs(*cmd, r.Args)
	if err != nil {
		return nil, err
	}
	return []kernel.Event{CommandInvoked{
		InvocationID: r.InvocationID, UserID: r.UserID, ExtensionID: r.ExtensionID, CommandID: cmd.ID, Kind: cmd.Kind,
		Effects: cmd.Effects, AgentID: r.AgentID, InvokerID: r.InvokerID, ThreadID: r.ThreadID, Args: args,
	}}, nil
}

// CheckArgs validates values against the command's argument schema: an undeclared argument, a missing required one and a value
// of the wrong type are refused. Defaults are filled in; an optional argument with none is left out.
func CheckArgs(cmd Command, given map[string]string) (map[string]string, error) {
	declared := map[string]Arg{}
	for _, a := range cmd.Args {
		declared[a.ID] = a
	}
	for name := range given {
		if _, ok := declared[name]; !ok {
			return nil, kernel.Invalid("unknown_argument", "the command "+cmd.ID+" has no argument "+quote(name),
				"Its arguments: "+argNames(cmd)+". See hub command list.")
		}
	}
	out := map[string]string{}
	for _, a := range cmd.Args {
		v, ok := given[a.ID]
		if !ok || v == "" {
			switch {
			case a.Required:
				return nil, kernel.Invalid("missing_argument", "the command "+cmd.ID+" needs the argument "+a.ID,
					"Pass it with --arg "+a.ID+"=<value>.")
			case a.Default != "":
				out[a.ID] = a.Default
			}
			continue
		}
		if err := extmanifest.CheckValue(extmanifest.Arg(a), v); err != nil {
			return nil, kernel.Invalid("invalid_argument", "the argument "+a.ID+" is not valid: "+err.Error(),
				"Fix the value and run the command again (hub command list shows each argument's type).")
		}
		out[a.ID] = v
	}
	return out, nil
}

func argNames(cmd Command) string {
	if len(cmd.Args) == 0 {
		return "none"
	}
	s := ""
	for i, a := range cmd.Args {
		if i > 0 {
			s += ", "
		}
		s += a.ID
	}
	return s
}

func quote(s string) string {
	if len(s) > 40 {
		s = s[:40] + "…"
	}
	return `"` + s + `"`
}
