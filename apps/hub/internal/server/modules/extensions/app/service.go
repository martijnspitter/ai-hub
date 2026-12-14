// Package app implements the extension use cases (ADR-0038, #430): linking an extension's declared catalog, listing it with the
// hub's own commands (amendment 1, #737), and recording the invocation of one of them for an agent. Of a linked extension the hub
// keeps only what the manifest declares; the hub extension's prompts are the hub's, handed to the daemon that takes an invocation.
// It never runs code; an invocation stays queued until a runner picks it up.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/extmanifest"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Placer resolves a thread ref (any message id of it) an actor names to the thread's id and the scope of its events, for an actor
// who may read it; a thread they can't read is not found (messaging decides).
type Placer func(ctx context.Context, a auth.Actor, ref string) (threadID, scope string, err error)

// ThreadReferences reads the pull requests and issues of the thread ref names (any message id of it), as its Overview shows them,
// for an actor who may read it (overview decides): what a `reference` argument is resolved against (#732).
type ThreadReferences func(ctx context.Context, a auth.Actor, ref string) (domain.ThreadReferences, error)

// Runners says whether an agent has a runner connected, inside the command's transaction (identity implements it).
type Runners interface {
	HasOnlineRunner(ctx context.Context, tx pgx.Tx, agentID string) (bool, error)
}

// Service is the extensions module's application service.
type Service struct {
	events    *eventstore.Store
	q         *store.Queries
	directory auth.Directory
	place     Placer
	runners   Runners
	hub       domain.HubExtension
	refs      ThreadReferences
}

// New creates the service. directory resolves the invoker's agent and the actors of an invocation (identity); place resolves a
// thread (messaging); runners says whether the agent's runner is connected (identity); hub is the hub's own extension, the
// commands every member has (hub-server embeds it, internal/server/hubcommands); refs reads a thread's pull requests and issues
// (overview).
func New(events *eventstore.Store, pool *pgxpool.Pool, directory auth.Directory, place Placer, runners Runners, hub domain.HubExtension, refs ThreadReferences) *Service {
	return &Service{events: events, q: store.New(pool), directory: directory, place: place, runners: runners, hub: hub, refs: refs}
}

var errNoAgent = kernel.NotFound("agent_not_found", "you have no personal agent", "Every person gets one when they first sign in.")

// Extension is a linked extension with its declared commands.
type Extension struct {
	Row      store.Extension
	Commands []domain.Command
}

// Command is a command the caller can run, with the name of its extension: one of the hub's (Source domain.SourceHub, with its
// Prompt) or of their catalog (domain.SourceLinked, never a prompt).
type Command struct {
	ExtensionID   string
	ExtensionName string
	Source        string
	Command       domain.Command
	Prompt        string
}

// Invocation is a recorded invocation with its actors resolved. Prompt is set only when the daemon of its agent takes a hub
// command (Start). References are the items its reference arguments name, as resolved when it was recorded (#732).
type Invocation struct {
	Row        store.CommandInvocation
	Args       map[string]string
	References map[string]domain.Reference
	Agent      auth.Profile
	Invoker    auth.Profile
	Prompt     string
}

// installerOf is whose catalog a request reads: a person's own, or, for an agent, its owner's. Nobody names another one.
func installerOf(a auth.Actor) string {
	if a.Kind == auth.KindAgent {
		return a.UserID
	}
	return a.ID
}

// agentOf is the agent a command runs for: the agent itself, or a person's own agent.
func (s *Service) agentOf(ctx context.Context, a auth.Actor) (string, error) {
	if a.Kind == auth.KindAgent {
		return a.ID, nil
	}
	unit, err := s.directory.Unit(ctx, a.ID)
	if err != nil {
		return "", err
	}
	i := slices.IndexFunc(unit, func(id string) bool { return id != a.ID })
	if i < 0 {
		return "", errNoAgent
	}
	return unit[i], nil
}

// Register links an extension's declared catalog for a, replacing the one linked under the same id.
func (s *Service) Register(ctx context.Context, a auth.Actor, idemKey string, m extmanifest.Manifest) (Extension, error) {
	user := installerOf(a)
	_, err := eventstore.Execute(ctx, s.events, a.Command("register_extension", idemKey, eventstore.HashRequest(m)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			q := store.New(tx)
			count, err := q.CountExtensions(ctx, user)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			exists, err := q.HasExtension(ctx, store.HasExtensionParams{UserID: user, ID: m.ID})
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.Register(user, m, int(count), exists)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			return eventstore.Decision[string]{Events: toEvents(user, events), Result: m.ID}, nil
		})
	if err != nil {
		return Extension{}, err
	}
	all, err := s.Extensions(ctx, a)
	if err != nil {
		return Extension{}, err
	}
	for _, e := range all {
		if e.Row.ID == m.ID {
			return e, nil
		}
	}
	return Extension{}, domain.ErrExtensionNotFound
}

// Unlink removes one of a's extensions.
func (s *Service) Unlink(ctx context.Context, a auth.Actor, idemKey, extensionID string) error {
	user := installerOf(a)
	_, err := eventstore.Execute(ctx, s.events, a.Command("unlink_extension", idemKey, eventstore.HashRequest(extensionID)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			exists, err := store.New(tx).HasExtension(ctx, store.HasExtensionParams{UserID: user, ID: extensionID})
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.Unlink(user, extensionID, exists)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			return eventstore.Decision[string]{Events: toEvents(user, events), Result: extensionID}, nil
		})
	return err
}

// Extensions lists the extensions in a's catalog, with their commands.
func (s *Service) Extensions(ctx context.Context, a auth.Actor) ([]Extension, error) {
	user := installerOf(a)
	rows, err := s.q.ListExtensions(ctx, user)
	if err != nil {
		return nil, err
	}
	cmds, err := s.q.ListCommands(ctx, user)
	if err != nil {
		return nil, err
	}
	out := make([]Extension, len(rows))
	byID := map[string]int{}
	for i, r := range rows {
		out[i] = Extension{Row: r, Commands: []domain.Command{}}
		byID[r.ID] = i
	}
	for _, c := range cmds {
		cmd, err := toCommand(c)
		if err != nil {
			return nil, err
		}
		i := byID[c.ExtensionID]
		out[i].Commands = append(out[i].Commands, cmd)
	}
	return out, nil
}

// Commands lists every command a can run: the hub's own first (the same for every member, with their prompts), then a's catalog.
func (s *Service) Commands(ctx context.Context, a auth.Actor) ([]Command, error) {
	exts, err := s.Extensions(ctx, a)
	if err != nil {
		return nil, err
	}
	out := []Command{}
	for _, c := range s.hub.Commands {
		out = append(out, Command{ExtensionID: s.hub.ID, ExtensionName: s.hub.Name, Source: domain.SourceHub, Command: c, Prompt: s.hub.Prompts[c.ID]})
	}
	for _, e := range exts {
		for _, c := range e.Commands {
			out = append(out, Command{ExtensionID: e.Row.ID, ExtensionName: e.Row.Name, Source: domain.SourceLinked, Command: c})
		}
	}
	return out, nil
}

// hubCommand is the hub extension's command by id, when extensionID names the hub extension.
func (s *Service) hubCommand(extensionID, commandID string) (*domain.Command, bool) {
	if extensionID != domain.HubExtensionID {
		return nil, false
	}
	return s.hub.Command(commandID), true
}

// Run records the invocation of a hub command, or of one in a's catalog, for a's agent, in the thread ref names (when it does). The
// arguments are checked against the command's schema; a write command needs an owner-trigger turn (a person, or an agent
// with an `agent` session token or no session). Nothing is woken: the invocation is queued, for the daemon on the agent's
// runner to take (List, Start, Finish).
func (s *Service) Run(ctx context.Context, a auth.Actor, idemKey, extensionID, commandID, ref string, args map[string]string) (Invocation, error) {
	user := installerOf(a)
	agentID, err := s.agentOf(ctx, a)
	if err != nil {
		return Invocation{}, err
	}
	threadID, scope := "", auth.ActorScope(agentID)
	if ref != "" {
		if threadID, scope, err = s.place(ctx, a, ref); err != nil {
			return Invocation{}, err
		}
	}
	thread, err := s.threadReferences(ctx, a, user, extensionID, commandID, ref)
	if err != nil {
		return Invocation{}, err
	}
	id := kernel.NewID("cmi")
	_, err = eventstore.Execute(ctx, s.events, a.Command("run_command", idemKey, eventstore.HashRequest(extensionID, commandID, ref, args)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			run := domain.Run{
				InvocationID: id, UserID: user, ExtensionID: extensionID, AgentID: agentID, InvokerID: a.ID, ThreadID: threadID, Args: args,
				OwnerTurn: a.Session == nil || a.Session.Scope == auth.ScopeAgent, Thread: thread,
			}
			cmd, isHub := s.hubCommand(extensionID, commandID)
			if isHub {
				run.Source, run.ExtensionVersion = domain.SourceHub, s.hub.Version
			} else {
				linked, err := lockCommand(ctx, tx, user, extensionID, commandID)
				if err != nil {
					return eventstore.Decision[string]{}, err
				}
				cmd = linked
			}
			online, err := s.runners.HasOnlineRunner(ctx, tx, agentID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			run.RunnerOffline = !online
			events, err := domain.Invoke(cmd, run)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			subject := "extension:" + user
			if threadID != "" {
				subject = "thread:" + threadID
			}
			out := make([]eventstore.NewEvent, len(events))
			for i, e := range events {
				out[i] = eventstore.NewEvent{Subject: subject, Scope: scope, Data: e}
			}
			return eventstore.Decision[string]{Events: out, Result: id}, nil
		})
	if err != nil {
		return Invocation{}, err
	}
	return s.invocation(ctx, id)
}

// threadReferences reads the thread's pull requests and issues when the command has a reference argument and runs in a thread
// (#732), before the command's transaction: the Overview's read takes connections of its own. The command is read again, locked, in
// the transaction; one that gained a reference argument in between resolves it against none, as typed.
func (s *Service) threadReferences(ctx context.Context, a auth.Actor, user, extensionID, commandID, ref string) (domain.ThreadReferences, error) {
	if ref == "" || s.refs == nil {
		return domain.ThreadReferences{}, nil
	}
	cmd, isHub := s.hubCommand(extensionID, commandID)
	if !isHub {
		row, err := s.q.GetCommand(ctx, store.GetCommandParams{UserID: user, ExtensionID: extensionID, ID: commandID})
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ThreadReferences{}, nil
		}
		if err != nil {
			return domain.ThreadReferences{}, err
		}
		linked, err := toCommand(row)
		if err != nil {
			return domain.ThreadReferences{}, err
		}
		cmd = &linked
	}
	if cmd == nil || !slices.ContainsFunc(cmd.Args, func(arg domain.Arg) bool { return arg.Type == extmanifest.ArgReference }) {
		return domain.ThreadReferences{}, nil
	}
	return s.refs(ctx, a, ref)
}

func (s *Service) invocation(ctx context.Context, id string) (Invocation, error) {
	row, err := s.q.InvocationByID(ctx, id)
	if err != nil {
		return Invocation{}, err
	}
	profiles, err := s.directory.Profiles(ctx, []string{row.AgentID, row.InvokerID})
	if err != nil {
		return Invocation{}, err
	}
	return toInvocation(row, profiles)
}

func profileOf(profiles map[string]auth.Profile, id string) auth.Profile {
	if p, ok := profiles[id]; ok {
		return p
	}
	return auth.Profile{Kind: "user", ID: id, Handle: id, DisplayName: id}
}

func lockCommand(ctx context.Context, tx pgx.Tx, user, extensionID, commandID string) (*domain.Command, error) {
	row, err := store.New(tx).GetCommand(ctx, store.GetCommandParams{UserID: user, ExtensionID: extensionID, ID: commandID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	cmd, err := toCommand(row)
	return &cmd, err
}

func toCommand(r store.ExtensionCommand) (domain.Command, error) {
	cmd := domain.Command{ID: r.ID, Kind: r.Kind, Title: r.Title, Description: r.Description, Effects: r.Effects}
	if err := json.Unmarshal(r.Args, &cmd.Args); err != nil {
		return domain.Command{}, err
	}
	return cmd, nil
}

// toEvents scopes a person's catalog changes to the person's unit: nobody else hears of what someone linked.
func toEvents(user string, events []kernel.Event) []eventstore.NewEvent {
	out := make([]eventstore.NewEvent, len(events))
	for i, e := range events {
		out[i] = eventstore.NewEvent{Subject: "extension:" + user, Scope: auth.ActorScope(user), Data: e}
	}
	return out
}

var errNotAgent = kernel.Forbidden("agent_only", "this operation is for an agent's daemon: use the agent's token",
	"The daemon of your agent's runner takes command invocations; a person asks for one with hub command run.")

// daemonAgent is the agent whose invocations the caller handles: the agent behind an agent token that isn't a session's (a
// harness session can't take an invocation, only the daemon can).
func daemonAgent(a auth.Actor) (string, error) {
	if a.Kind != auth.KindAgent || a.Session != nil {
		return "", errNotAgent
	}
	return a.ID, nil
}

// Invocations lists the caller's agent's invocations in a state (queued, when empty), oldest first: what its daemon picks up.
func (s *Service) Invocations(ctx context.Context, a auth.Actor, state string, limit int) ([]Invocation, error) {
	agentID, err := daemonAgent(a)
	if err != nil {
		return nil, err
	}
	if state == "" {
		state = domain.StateQueued
	}
	rows, err := s.q.ListInvocations(ctx, store.ListInvocationsParams{AgentID: agentID, State: state, Limit: int32(limit)})
	if err != nil {
		return nil, err
	}
	profiles, err := s.directory.Profiles(ctx, invocationActors(rows))
	if err != nil {
		return nil, err
	}
	out := make([]Invocation, len(rows))
	for i, r := range rows {
		if out[i], err = toInvocation(r, profiles); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func invocationActors(rows []store.CommandInvocation) []string {
	var ids []string
	for _, r := range rows {
		ids = append(ids, r.AgentID, r.InvokerID)
	}
	return ids
}

func toInvocation(row store.CommandInvocation, profiles map[string]auth.Profile) (Invocation, error) {
	var args map[string]string
	if err := json.Unmarshal(row.Args, &args); err != nil {
		return Invocation{}, err
	}
	var refs map[string]domain.Reference
	if err := json.Unmarshal(row.Refs, &refs); err != nil {
		return Invocation{}, err
	}
	return Invocation{Row: row, Args: args, References: refs, Agent: profileOf(profiles, row.AgentID), Invoker: profileOf(profiles, row.InvokerID)}, nil
}

// Start takes a queued invocation of the caller's agent: it becomes running, once, for one process. Not the agent's: not found.
// A hub command's invocation comes back with the prompt its agent follows, in the version it was recorded against (one recorded
// against another version ends failed instead: domain.Start).
func (s *Service) Start(ctx context.Context, a auth.Actor, idemKey, invocationID string) (Invocation, error) {
	inv, err := s.advance(ctx, a, "start_command_invocation", idemKey, invocationID, "", func(inv domain.Invocation) ([]kernel.Event, error) {
		return domain.Start(inv, a.RunnerID, s.hub.Version)
	})
	if err != nil {
		return Invocation{}, err
	}
	row := inv.Row
	if row.Source == domain.SourceHub && row.State == domain.StateRunning && row.ExtensionVersion == s.hub.Version {
		inv.Prompt = s.hub.Prompts[row.CommandID]
	}
	return inv, nil
}

// Finish ends a running invocation of the caller's agent as done, or failed with the daemon's reason.
func (s *Service) Finish(ctx context.Context, a auth.Actor, idemKey, invocationID, state, reason string) (Invocation, error) {
	return s.advance(ctx, a, "finish_command_invocation", idemKey, invocationID, state+"\x00"+reason, func(inv domain.Invocation) ([]kernel.Event, error) {
		return domain.Finish(inv, state, reason)
	})
}

// advance runs a decision on the caller's agent's own invocation, in the invocation's scope.
func (s *Service) advance(ctx context.Context, a auth.Actor, op, idemKey, invocationID, fingerprint string, decide func(domain.Invocation) ([]kernel.Event, error)) (Invocation, error) {
	agentID, err := daemonAgent(a)
	if err != nil {
		return Invocation{}, err
	}
	_, err = eventstore.Execute(ctx, s.events, a.Command(op, idemKey, eventstore.HashRequest(invocationID, fingerprint)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			row, err := store.New(tx).LockInvocation(ctx, store.LockInvocationParams{ID: invocationID, AgentID: agentID})
			if errors.Is(err, pgx.ErrNoRows) {
				return eventstore.Decision[string]{}, domain.ErrInvocationNotFound
			}
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			thread := ""
			if row.ThreadID != nil {
				thread = *row.ThreadID
			}
			events, err := decide(domain.Invocation{
				ID: row.ID, AgentID: row.AgentID, ThreadID: thread, State: row.State, Source: row.Source, ExtensionVersion: row.ExtensionVersion,
			})
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			subject := "extension:" + row.UserID
			if thread != "" {
				subject = "thread:" + thread
			}
			out := make([]eventstore.NewEvent, len(events))
			for i, e := range events {
				out[i] = eventstore.NewEvent{Subject: subject, Scope: row.Scope, Data: e}
			}
			return eventstore.Decision[string]{Events: out, Result: invocationID}, nil
		})
	if err != nil {
		return Invocation{}, err
	}
	return s.invocation(ctx, invocationID)
}

// CommandTrigger says who asked for the invocation, when it is the agent's, running, and in this thread: the sessions module
// binds a command run's session token to it (ADR-0034, ADR-0038).
func (s *Service) CommandTrigger(ctx context.Context, agentID, threadID, invocationID string) (string, bool, error) {
	row, err := s.q.InvocationByID(ctx, invocationID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	ok := row.AgentID == agentID && row.State == domain.StateRunning && row.ThreadID != nil && *row.ThreadID == threadID
	return row.InvokerID, ok, nil
}
