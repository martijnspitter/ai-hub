// Package domain holds the extension catalog rules (ADR-0038, #430, glossary: Extension, Command, Command invocation): what a
// person declared by linking an extension from their machine, the hub's own extension every member has (hub.go, amendment 1),
// and the invocation of one of their commands. Pure: no IO.
//
// For a linked extension the hub sees only the declared catalog (ids, titles, argument forms, effects): it never reads its
// prompts, which stay on the runner. The hub extension's prompts are the hub's own. It never runs code (ADR-0006): an
// invocation carries the command's id and its arguments, and the invoker's agent runs it on its runner.
package domain

import (
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/extmanifest"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeExtensionRegistered = "extension.registered"
	TypeExtensionUnlinked   = "extension.unlinked"
	TypeCommandInvoked      = "command.invoked"
	TypeCommandStarted      = "command.started"
	TypeCommandFinished     = "command.finished"
)

// Limits.
const MaxExtensions = 20

// Invocation states: queued until the daemon on the agent's runner takes it, running while its turn runs, then done or failed.
const (
	StateQueued  = "queued"
	StateRunning = "running"
	StateDone    = "done"
	StateFailed  = "failed"
)

// ReasonRunnerRemoved is how a run ends whose runner was removed: it never comes back to end it itself (#877).
const ReasonRunnerRemoved = "the runner that ran this was removed; run it again"

// MaxReasonRunes bounds the reason a failed invocation carries.
const MaxReasonRunes = 300

// Arg is one declared argument of a command.
type Arg struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description,omitempty"`
	Type        string   `json:"type"`
	Required    bool     `json:"required"`
	Default     string   `json:"default,omitempty"`
	Options     []string `json:"options,omitempty"`
	// Kinds: what a reference argument takes (pull_request, issue); none listed is both.
	Kinds []string `json:"kinds,omitempty"`
}

// Command is one declared command. A prompt's file path is not here: it stays on the machine.
type Command struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Effects     string `json:"effects"`
	Args        []Arg  `json:"args,omitempty"`
	// Output is what its answer must hold ([commands.output], ADR-0038 amendment 2); nil, it answers with a message. Optional,
	// so version 1 stays.
	Output *Output `json:"output,omitempty"`
}

// Output is a command's declared answer shape: a layout, its outcomes and its sections (extmanifest checks it).
type Output = extmanifest.Output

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
	// RunnerOffline: none of the agent's runners was connected as the invocation was recorded, so it waits for one (the thread
	// says so, as for a message, #279). Optional, so version 1 stays.
	RunnerOffline bool `json:"runner_offline,omitempty"`
	// Args are the checked argument values, defaults filled in.
	Args map[string]string `json:"args,omitempty"`
	// Source is SourceHub for a hub command, empty for a linked one (version 1 stays). ExtensionVersion is the version of the hub
	// extension it was recorded against: its prompt runs in that version or not at all.
	Source           string `json:"source,omitempty"`
	ExtensionVersion string `json:"extension_version,omitempty"`
	// References are the items the reference arguments name, by argument id, as resolved now (#732); their values in Args are
	// the items' short forms. Optional, so version 1 stays.
	References map[string]Reference `json:"references,omitempty"`
	// Output is what the answer must hold, as the command declared it now: a result is checked against it (#752). Optional, so
	// version 1 stays.
	Output *Output `json:"output,omitempty"`
}

// EventType implements kernel.Event.
func (CommandInvoked) EventType() string { return TypeCommandInvoked }

// CommandStarted records that the daemon on the agent's runner took a queued invocation: its turn starts.
type CommandStarted struct {
	InvocationID string `json:"invocation_id"`
	AgentID      string `json:"agent_id"`
	RunnerID     string `json:"runner_id,omitempty"`
	ThreadID     string `json:"thread_id,omitempty"`
}

// EventType implements kernel.Event.
func (CommandStarted) EventType() string { return TypeCommandStarted }

// CommandFinished records how an invocation ended: done, or failed with the daemon's own short reason (never a prompt's text, a
// path or the turn's output).
type CommandFinished struct {
	InvocationID string `json:"invocation_id"`
	AgentID      string `json:"agent_id"`
	State        string `json:"state"`
	Reason       string `json:"reason,omitempty"`
	ThreadID     string `json:"thread_id,omitempty"`
}

// EventType implements kernel.Event.
func (CommandFinished) EventType() string { return TypeCommandFinished }

// Errors.
var (
	ErrInvocationNotFound = kernel.NotFound("invocation_not_found", "no such command invocation for this agent",
		"The daemon takes only the invocations of its own agent (hub command run records them).")
	ErrInvocationTaken = kernel.Conflict("invocation_taken", "another process took this invocation first, or it isn't queued any more",
		"Nothing to do: the process that took it runs it.")
	ErrInvocationNotRunning = kernel.Conflict("invocation_not_running", "this invocation isn't running",
		"Take it first (start_command_invocation); only a running one is finished.")
	ErrInvalidFinish = kernel.Invalid("invalid_finish_state", "an invocation ends done or failed",
		"Send state done, or failed with a short reason.")
	ErrInvocationOfAnotherRunner = kernel.Forbidden("invocation_of_another_runner", "another runner took this invocation, and only that runner ends it",
		"Each daemon ends the invocations it took itself; see CommandInvocation.runner_id.")
	ErrRunnerRemoved = kernel.Forbidden("runner_removed", "this runner was removed, so it takes no more invocations",
		"Register the machine again with hub daemon login; a queued invocation waits for another runner of the agent.")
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
// of them (linking again replaces the catalog). An id the hub offers can be linked, at any time: for userID their own wins over the
// offer (ADR-0038 amendment 1, point 4); only `hub` is refused.
func Register(userID string, m extmanifest.Manifest, count int, exists bool) ([]kernel.Event, error) {
	if err := extmanifest.CheckCatalog(m); err != nil {
		return nil, kernel.Invalid("invalid_manifest", err.Error(), "Fix hub-extension.toml and link the folder again.")
	}
	if m.ID == HubExtensionID {
		return nil, kernel.Invalid("invalid_manifest", `the id "hub" is the hub's own extension`,
			"Give your extension another id in hub-extension.toml and link the folder again.")
	}
	if !exists && count >= MaxExtensions {
		return nil, ErrTooManyExtensions
	}
	ev := ExtensionRegistered{UserID: userID, ExtensionID: m.ID, Name: m.Name, Version: m.Version, MinHubVersion: m.MinHubVersion}
	for _, c := range m.Commands {
		ev.Commands = append(ev.Commands, toDomainCommand(c))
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

// Run is a request to run a command from userID's catalog, or the hub's (Source SourceHub, at ExtensionVersion).
type Run struct {
	InvocationID string
	UserID       string
	ExtensionID  string
	AgentID      string
	InvokerID    string
	ThreadID     string
	Args         map[string]string
	// RunnerOffline: none of the agent's runners is connected now.
	RunnerOffline bool
	// OwnerTurn says the invoker may run commands that write: a person, or an agent in its owner's own turn. False for an agent
	// in a session someone else's words started (ADR-0038 decision 5).
	OwnerTurn bool
	// Source and ExtensionVersion: set for a hub command (SourceHub and the hub extension's version), empty for a linked one.
	Source           string
	ExtensionVersion string
	// TurnedOff: an admin turned this hub command off (#738).
	TurnedOff bool
	// Thread: the pull requests and issues of the thread, which a reference argument is resolved against (#732). Empty outside
	// a thread, or when the command has no reference argument.
	Thread ThreadReferences
}

// Invoke decides running a command (cmd is nil when the catalog has none by that id): the arguments are checked against its
// schema, a write command runs only in an owner-trigger turn, and a hub command an admin turned off doesn't run.
func Invoke(cmd *Command, r Run) ([]kernel.Event, error) {
	if cmd == nil {
		return nil, ErrCommandNotFound
	}
	if r.TurnedOff {
		return nil, ErrCommandTurnedOff
	}
	if cmd.Effects == extmanifest.EffectsWrite && !r.OwnerTurn {
		return nil, ErrWriteNeedsOwnerTurn
	}
	args, err := CheckArgs(*cmd, r.Args)
	if err != nil {
		return nil, err
	}
	refs, err := resolveReferences(*cmd, args, r.Thread)
	if err != nil {
		return nil, err
	}
	return []kernel.Event{CommandInvoked{
		InvocationID: r.InvocationID, UserID: r.UserID, ExtensionID: r.ExtensionID, CommandID: cmd.ID, Kind: cmd.Kind,
		Effects: cmd.Effects, AgentID: r.AgentID, InvokerID: r.InvokerID, ThreadID: r.ThreadID, RunnerOffline: r.RunnerOffline, Args: args,
		Source: r.Source, ExtensionVersion: r.ExtensionVersion, References: refs, Output: cmd.Output,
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
			return nil, argError(kernel.Invalid("unknown_argument", "the command "+cmd.ID+" has no argument "+quote(name),
				"Its arguments: "+argNames(cmd)+". See hub command list."), name, "not an argument of "+cmd.ID)
		}
	}
	out := map[string]string{}
	for _, a := range cmd.Args {
		v, ok := given[a.ID]
		if !ok || v == "" {
			switch {
			case a.Required:
				return nil, argError(kernel.Invalid("missing_argument", "the command "+cmd.ID+" needs the argument "+a.ID,
					"Pass it with --arg "+a.ID+"=<value>."), a.ID, "required")
			case a.Default != "":
				out[a.ID] = a.Default
			}
			continue
		}
		if err := extmanifest.CheckValue(extmanifest.Arg(a), v); err != nil {
			return nil, argError(kernel.Invalid("invalid_argument", "the argument "+a.ID+" is not valid: "+err.Error(),
				"Fix the value and run the command again (hub command list shows each argument's type)."), a.ID, err.Error())
		}
		out[a.ID] = v
	}
	return out, nil
}

// argError names the argument an error is about (#680): one field error with the error's code, the JSON pointer of the
// argument in the request (`/args/<id>`) and a short detail, so a client puts it on its field without reading the message.
func argError(e *kernel.Error, id, detail string) *kernel.Error {
	e.Fields = []kernel.FieldError{{Field: argPointer(id), Code: e.Code, Detail: detail}}
	return e
}

// argPointer is the JSON pointer (RFC 6901) of argument id in a run_command request: `/args/<id>`, `~` and `/` escaped.
func argPointer(id string) string {
	return "/args/" + strings.NewReplacer("~", "~0", "/", "~1").Replace(id)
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

// Invocation is what the decisions below need of a recorded invocation.
type Invocation struct {
	ID          string
	ExtensionID string
	AgentID     string
	ThreadID    string
	State       string
	// Source and ExtensionVersion as the invocation recorded them (SourceHub and a version for a hub command).
	Source           string
	ExtensionVersion string
	// RunnerID is the runner that took it (command.started), "" while queued and when the token had no runner.
	RunnerID string
	// Output is what its answer must hold, as recorded (nil: a message); ResultMessageID the message with its result, once posted.
	Output          *Output
	ResultMessageID string
}

// Start decides taking a queued invocation: only a queued one is taken, by one process. runnerID is the runner's, when it is one.
// hub is what the hub holds now of a hub command's extension: an invocation of one recorded against another version (an upgrade,
// or an admin offered a newer one, between run and start), of a withdrawn extension or of a command an admin turned off since is
// taken and ends failed at once, with the reason, since its agent would follow words the hub no longer offers.
func Start(inv Invocation, runnerID string, hub HubNow) ([]kernel.Event, error) {
	if inv.State != StateQueued {
		return nil, ErrInvocationTaken
	}
	started := CommandStarted{InvocationID: inv.ID, AgentID: inv.AgentID, RunnerID: runnerID, ThreadID: inv.ThreadID}
	if inv.Source != SourceHub {
		return []kernel.Event{started}, nil
	}
	if reason := hubEnd(inv, hub); reason != "" {
		return []kernel.Event{started, CommandFinished{
			InvocationID: inv.ID, AgentID: inv.AgentID, State: StateFailed, Reason: reason, ThreadID: inv.ThreadID,
		}}, nil
	}
	return []kernel.Event{started}, nil
}

// Finish decides ending a running invocation as done, or failed with a reason, by the daemon of runnerID ("" for a token of no
// runner): only the runner that took it (when one did) ends it (#848), so a daemon that starts again ends its own runs and no other machine's. Reporting the state it already has changes nothing
// (a retry is safe); a queued invocation isn't finished, it is taken first, and one that ended differently stays as it ended. A
// run of a command that declares an output, in a thread, that ends done without a result ends failed (ReasonNoResult), so
// "required" holds (ADR-0038 amendment 2, point 5).
func Finish(inv Invocation, runnerID, state, reason string) ([]kernel.Event, error) {
	if inv.RunnerID != "" && inv.RunnerID != runnerID {
		return nil, ErrInvocationOfAnotherRunner
	}
	if state != StateDone && state != StateFailed {
		return nil, ErrInvalidFinish
	}
	if state == StateDone && inv.State == StateRunning && inv.Output != nil && inv.ThreadID != "" && inv.ResultMessageID == "" {
		state, reason = StateFailed, ReasonNoResult
	}
	switch inv.State {
	case state:
		return nil, nil
	case StateRunning:
	default:
		return nil, ErrInvocationNotRunning
	}
	if state == StateDone {
		reason = ""
	}
	if r := []rune(reason); len(r) > MaxReasonRunes {
		reason = string(r[:MaxReasonRunes-1]) + "…"
	}
	return []kernel.Event{CommandFinished{InvocationID: inv.ID, AgentID: inv.AgentID, State: state, Reason: reason, ThreadID: inv.ThreadID}}, nil
}

// CheckTaker refuses a runner that was removed, so it takes nothing that nobody would end (EndOfRemovedRunner ran or will).
func CheckTaker(runnerRemoved bool) error {
	if runnerRemoved {
		return ErrRunnerRemoved
	}
	return nil
}

// EndOfRemovedRunner decides what the removal of runnerID means for an invocation: a running one that runner took ends failed
// (ReasonRunnerRemoved), by the same decision as any end (Finish). Anything else is left: a queued one waits for another runner,
// a run another runner took is that runner's to end (#848), and one that ended stays as it ended, so deciding twice ends once.
// A run taken with a token of no runner isn't a removed runner's.
func EndOfRemovedRunner(inv Invocation, runnerID string) ([]kernel.Event, error) {
	if runnerID == "" || inv.RunnerID != runnerID || inv.State != StateRunning {
		return nil, nil
	}
	return Finish(inv, runnerID, StateFailed, ReasonRunnerRemoved)
}
