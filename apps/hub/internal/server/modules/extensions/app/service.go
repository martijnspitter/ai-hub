// Package app implements the extension use cases (ADR-0038, #430): linking an extension's declared catalog, listing it, and
// recording the invocation of one of its commands for an agent. The hub keeps only what the manifest declares and never reads or
// runs code; an invocation stays queued until a runner picks it up (slice 2).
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

// Service is the extensions module's application service.
type Service struct {
	events    *eventstore.Store
	q         *store.Queries
	directory auth.Directory
	place     Placer
}

// New creates the service. directory resolves the invoker's agent and the actors of an invocation (identity); place resolves a
// thread (messaging).
func New(events *eventstore.Store, pool *pgxpool.Pool, directory auth.Directory, place Placer) *Service {
	return &Service{events: events, q: store.New(pool), directory: directory, place: place}
}

var errNoAgent = kernel.NotFound("agent_not_found", "you have no personal agent", "Every person gets one when they first sign in.")

// Extension is a linked extension with its declared commands.
type Extension struct {
	Row      store.Extension
	Commands []domain.Command
}

// Command is a command of the caller's catalog, with the name of its extension.
type Command struct {
	ExtensionID   string
	ExtensionName string
	Command       domain.Command
}

// Invocation is a recorded invocation with its actors resolved.
type Invocation struct {
	Row     store.CommandInvocation
	Args    map[string]string
	Agent   auth.Profile
	Invoker auth.Profile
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

// Commands lists every command in a's catalog.
func (s *Service) Commands(ctx context.Context, a auth.Actor) ([]Command, error) {
	exts, err := s.Extensions(ctx, a)
	if err != nil {
		return nil, err
	}
	out := []Command{}
	for _, e := range exts {
		for _, c := range e.Commands {
			out = append(out, Command{ExtensionID: e.Row.ID, ExtensionName: e.Row.Name, Command: c})
		}
	}
	return out, nil
}

// Run records the invocation of a command in a's catalog for a's agent, in the thread ref names (when it does). The
// arguments are checked against the command's schema; a write command needs an owner-trigger turn (a person, or an agent
// with an `agent` session token or no session). Nothing is woken: the invocation is queued.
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
	id := kernel.NewID("cmi")
	_, err = eventstore.Execute(ctx, s.events, a.Command("run_command", idemKey, eventstore.HashRequest(extensionID, commandID, ref, args)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			cmd, err := lockCommand(ctx, tx, user, extensionID, commandID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.Invoke(cmd, domain.Run{
				InvocationID: id, UserID: user, ExtensionID: extensionID, AgentID: agentID, InvokerID: a.ID, ThreadID: threadID, Args: args,
				OwnerTurn: a.Session == nil || a.Session.Scope == auth.ScopeAgent,
			})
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

func (s *Service) invocation(ctx context.Context, id string) (Invocation, error) {
	row, err := s.q.InvocationByID(ctx, id)
	if err != nil {
		return Invocation{}, err
	}
	var args map[string]string
	if err := json.Unmarshal(row.Args, &args); err != nil {
		return Invocation{}, err
	}
	profiles, err := s.directory.Profiles(ctx, []string{row.AgentID, row.InvokerID})
	if err != nil {
		return Invocation{}, err
	}
	return Invocation{Row: row, Args: args, Agent: profileOf(profiles, row.AgentID), Invoker: profileOf(profiles, row.InvokerID)}, nil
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
