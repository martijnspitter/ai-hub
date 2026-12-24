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
	messagingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/extmanifest"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/references"
)

// Placer resolves a thread ref (any message id of it) an actor names to the thread's id and the scope of its events, for an actor
// who may read it; a thread they can't read is not found (messaging decides).
type Placer func(ctx context.Context, a auth.Actor, ref string) (threadID, scope string, err error)

// ThreadReferences reads the pull requests and issues of the thread ref names (any message id of it), as its Overview shows them,
// for an actor who may read it (overview decides): what a `reference` argument is resolved against (#732).
type ThreadReferences func(ctx context.Context, a auth.Actor, ref string) (domain.ThreadReferences, error)

// Runners says whether an agent has a runner connected, and whether a runner was removed, inside the command's transaction
// (identity implements it).
type Runners interface {
	HasOnlineRunner(ctx context.Context, tx pgx.Tx, agentID string) (bool, error)
	RunnerRemoved(ctx context.Context, tx pgx.Tx, runnerID string) (bool, error)
}

// Admins says who may change the hub's extensions (identity implements it).
type Admins interface {
	RequireAdmin(ctx context.Context, a auth.Actor) error
}

// Service is the extensions module's application service.
type Service struct {
	events     *eventstore.Store
	q          *store.Queries
	directory  auth.Directory
	admins     Admins
	place      Placer
	runners    Runners
	hub        domain.HubExtension
	refs       ThreadReferences
	threads    Threads
	mentionsTx MentionsTx
	repos      messagingapp.KnownRepos
}

// MentionsTx resolves the handles mentioned in a body to actor ids, through the command's transaction (messaging).
type MentionsTx func(ctx context.Context, tx pgx.Tx, body string) ([]string, error)

// Deps are the ports of the service. Directory resolves the invoker's agent and the actors of an invocation (identity); Admins
// says who may offer, withdraw and turn off the hub's commands (identity); Place resolves a thread (messaging); Runners says
// whether the agent's runner is connected (identity); Hub is the default set, the commands every member has (hub-server embeds
// it, internal/server/hubcommands); Refs reads a thread's pull requests and issues (overview).
type Deps struct {
	Directory auth.Directory
	Admins    Admins
	Place     Placer
	Runners   Runners
	Hub       domain.HubExtension
	Refs      ThreadReferences
	// Threads posts a command's result as its agent's message, and replaces it (messaging, #752), and starts the thread of a command
	// run from a channel (#769); nil: no results, no thread started.
	Threads Threads
	// MentionsTx resolves the mentions of the root such a thread starts with (messaging).
	MentionsTx MentionsTx
	// Repos says which repos are on the org's list, for the repo a command starts its thread in (identity); nil: only the form is checked.
	Repos messagingapp.KnownRepos
}

// New creates the service.
func New(events *eventstore.Store, pool *pgxpool.Pool, d Deps) *Service {
	return &Service{
		events: events, q: store.New(pool), directory: d.Directory, admins: d.Admins, place: d.Place, runners: d.Runners, hub: d.Hub, refs: d.Refs,
		threads: d.Threads, mentionsTx: d.MentionsTx, repos: d.Repos,
	}
}

var errNoAgent = kernel.NotFound("agent_not_found", "you have no personal agent", "Every person gets one when they first sign in.")

// Extension is a linked extension with its declared commands.
type Extension struct {
	Row      store.Extension
	Commands []domain.Command
}

// Command is a command the caller can run, with the name of its extension: one of the hub's, the default set's or an offered
// one's (Source domain.SourceHub, with its Prompt), or of their catalog (domain.SourceLinked, never a prompt).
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
	Output     *domain.Output // what its answer must hold, as recorded (#752)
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

// Commands lists every command a can run: the hub's first (the same for every member, with their prompts: the default set, then
// the offered extensions, without the commands an admin turned off), then a's catalog. An offered extension whose id a linked
// (before or after it was offered) is left out for a: their own wins, until they unlink it.
func (s *Service) Commands(ctx context.Context, a auth.Actor) ([]Command, error) {
	exts, err := s.Extensions(ctx, a)
	if err != nil {
		return nil, err
	}
	hub, err := s.hubCatalog(ctx, s.q)
	if err != nil {
		return nil, err
	}
	mine := map[string]bool{}
	for _, e := range exts {
		mine[e.Row.ID] = true
	}
	out := []Command{}
	for _, h := range hub {
		if !h.Default && mine[h.ID] {
			continue
		}
		for _, c := range h.Commands {
			if c.Enabled {
				out = append(out, Command{ExtensionID: h.ID, ExtensionName: h.Name, Source: domain.SourceHub, Command: c.Command, Prompt: c.Prompt})
			}
		}
	}
	for _, e := range exts {
		for _, c := range e.Commands {
			out = append(out, Command{ExtensionID: e.Row.ID, ExtensionName: e.Row.Name, Source: domain.SourceLinked, Command: c})
		}
	}
	return out, nil
}

// resolved is the command a run names (nil when there is none for the caller), and for a hub command its source, its extension's
// version and whether an admin turned it off.
type resolved struct {
	cmd     *domain.Command
	source  string
	version string
	off     bool
}

// resolve finds the command a run names for user: the default set's (extension `hub`), else one of user's catalog, else an offered
// extension's, unless user linked an extension under that id (their own keeps it, as in Commands).
func (s *Service) resolve(ctx context.Context, q *store.Queries, user, extensionID, commandID string) (resolved, error) {
	if extensionID == domain.HubExtensionID {
		r := resolved{cmd: s.hub.Command(commandID), source: domain.SourceHub, version: s.hub.Version}
		if r.cmd == nil {
			return r, nil
		}
		off, err := q.IsCommandOff(ctx, store.IsCommandOffParams{ExtensionID: extensionID, CommandID: commandID})
		r.off = off
		return r, err
	}
	row, err := q.GetCommand(ctx, store.GetCommandParams{UserID: user, ExtensionID: extensionID, ID: commandID})
	switch {
	case err == nil:
		cmd, err := toCommand(row)
		return resolved{cmd: &cmd, source: domain.SourceLinked}, err
	case !errors.Is(err, pgx.ErrNoRows):
		return resolved{}, err
	}
	if mine, err := q.HasExtension(ctx, store.HasExtensionParams{UserID: user, ID: extensionID}); err != nil || mine {
		return resolved{}, err
	}
	offered, err := q.GetHubExtensionCommand(ctx, store.GetHubExtensionCommandParams{ExtensionID: extensionID, ID: commandID})
	if errors.Is(err, pgx.ErrNoRows) {
		return resolved{}, nil
	}
	if err != nil {
		return resolved{}, err
	}
	cmd, err := commandOf(offered.ID, offered.Kind, offered.Title, offered.Description, offered.Effects, offered.Args, offered.Output)
	if err != nil {
		return resolved{}, err
	}
	off, err := q.IsCommandOff(ctx, store.IsCommandOffParams{ExtensionID: extensionID, CommandID: commandID})
	return resolved{cmd: &cmd, source: domain.SourceHub, version: offered.Version, off: off}, err
}

// Target is where a run happens: the thread Thread names (any message id of it), or a new thread the hub starts in the channel
// Space names (an id or a name), with Title as the first line of its root (default: the command line as typed) and Repo the repo
// it works in (default: the channel's). Exactly one of Thread and Space (domain.CheckTarget).
type Target struct {
	Thread string
	Space  string
	Title  string
	Repo   string
}

// Run records the invocation of a hub command, or of one in a's catalog, for a's agent, in the thread the target names, or in a new
// thread it starts in a channel: the root is a's own (a person's, or the agent's: ADR-0027), posted with the rules of post_message
// in the same command as the invocation (#769). The arguments are checked against the command's schema; a write command needs an
// owner-trigger turn (a person, or an agent with an `agent` session token or no session); a hub command an admin turned off doesn't
// run. Nothing is woken: the invocation is queued, for the daemon on the agent's runner to take (List, Start, Finish).
func (s *Service) Run(ctx context.Context, a auth.Actor, idemKey, extensionID, commandID string, target Target, args map[string]string) (Invocation, error) {
	if err := domain.CheckTarget(target.Thread, target.Space, target.Title, target.Repo); err != nil {
		return Invocation{}, err
	}
	agentID, err := s.agentOf(ctx, a)
	if err != nil {
		return Invocation{}, err
	}
	r := runRequest{a: a, user: installerOf(a), agentID: agentID, extensionID: extensionID, commandID: commandID, args: args, id: kernel.NewID("cmi")}
	var out eventstore.Outcome[string]
	if target.Space != "" {
		out, err = s.runInNewThread(ctx, r, idemKey, target)
	} else {
		out, err = s.runInThread(ctx, r, idemKey, target.Thread)
	}
	if err != nil {
		return Invocation{}, err
	}
	return s.invocation(ctx, out.Result) // a retry with the same key finds the one the first recorded
}

// runRequest is what a run knows before its transaction.
type runRequest struct {
	a           auth.Actor
	user        string // the installer, whose catalog holds the command
	agentID     string // the agent that runs it
	extensionID string
	commandID   string
	args        map[string]string
	id          string // the invocation's id
}

// runInThread records the invocation in the thread ref names (any message id of it), for an invoker who may read it.
func (s *Service) runInThread(ctx context.Context, r runRequest, idemKey, ref string) (eventstore.Outcome[string], error) {
	threadID, scope, err := s.place(ctx, r.a, ref)
	if err != nil {
		return eventstore.Outcome[string]{}, err
	}
	thread, err := s.threadReferences(ctx, r.a, r.user, r.extensionID, r.commandID, ref)
	if err != nil {
		return eventstore.Outcome[string]{}, err
	}
	cmd := r.a.Command("run_command", idemKey, eventstore.HashRequest(r.extensionID, r.commandID, ref, r.args))
	return eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		res, run, err := s.prepare(ctx, tx, r, threadID, thread)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		events, err := domain.Invoke(res.cmd, run)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		return eventstore.Decision[string]{Events: invoked(events, "thread:"+threadID, scope), Result: r.id}, nil
	})
}

// runInNewThread starts a thread in the channel the target names and records the invocation in it: the root's events and
// command.invoked are one write, so a refused run leaves no thread behind and a retry finds the one it made (#769).
func (s *Service) runInNewThread(ctx context.Context, r runRequest, idemKey string, t Target) (eventstore.Outcome[string], error) {
	if s.threads == nil || s.mentionsTx == nil {
		return eventstore.Outcome[string]{}, errors.New("extensions: starting a thread needs messaging")
	}
	unit, err := s.directory.Unit(ctx, r.a.ID)
	if err != nil {
		return eventstore.Outcome[string]{}, err
	}
	catalog, err := s.Commands(ctx, r.a) // before the transaction: it takes connections of its own
	if err != nil {
		return eventstore.Outcome[string]{}, err
	}
	listed := make([]domain.Listed, len(catalog))
	for i, c := range catalog {
		listed[i] = domain.Listed{ExtensionID: c.ExtensionID, ID: c.Command.ID, Source: c.Source}
	}
	rootID := kernel.NewID("msg") // the thread's id too
	cmd := r.a.Command("run_command", idemKey, eventstore.HashRequest(r.extensionID, r.commandID, "", r.args, t.Space, t.Title, t.Repo))
	return eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		res, run, err := s.prepare(ctx, tx, r, rootID, domain.ThreadReferences{})
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		if res.cmd == nil {
			return eventstore.Decision[string]{}, domain.ErrCommandNotFound
		}
		slash := domain.SlashID(domain.Listed{ExtensionID: r.extensionID, ID: res.cmd.ID, Source: res.source}, listed)
		body := domain.RootBody(t.Title, domain.CommandLine(slash, *res.cmd, r.args))
		mentions, err := s.mentionsTx(ctx, tx, body)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		repo, err := messagingapp.CheckKnownRepo(ctx, tx, s.repos, t.Repo)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		root, err := s.threads.PostRootAs(ctx, tx, r.a.ID, unit, t.Space, rootID, body, repo, mentions)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		run.Thread = domain.ThreadReferences{Repo: references.ThreadRepo(root.Repo)} // no item is the thread's yet; a bare #12 takes its repo: the one named, else the channel's
		events, err := domain.Invoke(res.cmd, run)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		return eventstore.Decision[string]{Events: append(root.Events, invoked(events, "thread:"+rootID, root.Scope)...), Result: r.id}, nil
	})
}

// prepare reads, through the command's transaction, what the domain decides a run on: the command the run names and where it
// comes from, whether the invoker is in a turn their owner started, and whether the agent has a runner connected.
func (s *Service) prepare(ctx context.Context, tx pgx.Tx, r runRequest, threadID string, thread domain.ThreadReferences) (resolved, domain.Run, error) {
	run := domain.Run{
		InvocationID: r.id, UserID: r.user, ExtensionID: r.extensionID, AgentID: r.agentID, InvokerID: r.a.ID, ThreadID: threadID, Args: r.args,
		OwnerTurn: r.a.Session == nil || r.a.Session.Scope == auth.ScopeAgent, Thread: thread,
	}
	res, err := s.resolve(ctx, store.New(tx), r.user, r.extensionID, r.commandID)
	if err != nil {
		return res, run, err
	}
	if res.source == domain.SourceHub {
		run.Source, run.ExtensionVersion, run.TurnedOff = domain.SourceHub, res.version, res.off
	}
	online, err := s.runners.HasOnlineRunner(ctx, tx, r.agentID)
	run.RunnerOffline = !online
	return res, run, err
}

// invoked scopes the events of an invocation to the thread it runs in.
func invoked(events []kernel.Event, subject, scope string) []eventstore.NewEvent {
	out := make([]eventstore.NewEvent, len(events))
	for i, e := range events {
		out[i] = eventstore.NewEvent{Subject: subject, Scope: scope, Data: e}
	}
	return out
}

// threadReferences reads the thread's pull requests and issues when the command has a reference argument and runs in a thread
// (#732), before the command's transaction: the Overview's read takes connections of its own. The command is read again in the
// transaction; one that gained a reference argument in between resolves it against none, as typed.
func (s *Service) threadReferences(ctx context.Context, a auth.Actor, user, extensionID, commandID, ref string) (domain.ThreadReferences, error) {
	if ref == "" || s.refs == nil {
		return domain.ThreadReferences{}, nil
	}
	res, err := s.resolve(ctx, s.q, user, extensionID, commandID)
	if err != nil {
		return domain.ThreadReferences{}, err
	}
	if res.cmd == nil || !slices.ContainsFunc(res.cmd.Args, func(arg domain.Arg) bool { return arg.Type == extmanifest.ArgReference }) {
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

func toCommand(r store.ExtensionCommand) (domain.Command, error) {
	return commandOf(r.ID, r.Kind, r.Title, r.Description, r.Effects, r.Args, r.Output)
}

// commandOf is a declared command from its read-model columns (args and output as JSON; no output is NULL).
func commandOf(id, kind, title, description, effects string, args, output []byte) (domain.Command, error) {
	cmd := domain.Command{ID: id, Kind: kind, Title: title, Description: description, Effects: effects}
	if err := json.Unmarshal(args, &cmd.Args); err != nil {
		return domain.Command{}, err
	}
	var err error
	cmd.Output, err = outputOf(output)
	return cmd, err
}

// outputOf is a declared output from its read-model column: nil when the command declares none (NULL).
func outputOf(raw []byte) (*domain.Output, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var out domain.Output
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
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
	output, err := outputOf(row.Output)
	if err != nil {
		return Invocation{}, err
	}
	return Invocation{
		Row: row, Args: args, References: refs, Output: output, Agent: profileOf(profiles, row.AgentID), Invoker: profileOf(profiles, row.InvokerID),
	}, nil
}

// Start takes a queued invocation of the caller's agent: it becomes running, once, for one process. Not the agent's: not found.
// A hub command's invocation comes back with the prompt its agent follows, in the version it was recorded against; one recorded
// against another version, of an extension withdrawn since or of a command turned off since ends failed instead (domain.Start).
func (s *Service) Start(ctx context.Context, a auth.Actor, idemKey, invocationID string) (Invocation, error) {
	prompt := ""
	inv, err := s.advance(ctx, a, "start_command_invocation", idemKey, invocationID, "",
		func(ctx context.Context, tx pgx.Tx, q *store.Queries, row store.CommandInvocation, inv domain.Invocation) ([]kernel.Event, []eventstore.NewEvent, error) {
			if err := s.checkTaker(ctx, tx, a.RunnerID); err != nil {
				return nil, nil, err
			}
			now, text, err := s.hubNow(ctx, q, row)
			if err != nil {
				return nil, nil, err
			}
			events, err := domain.Start(inv, a.RunnerID, now)
			if len(events) == 1 {
				prompt = text
			}
			return events, nil, err
		})
	if err != nil {
		return Invocation{}, err
	}
	row := inv.Row
	if row.Source != domain.SourceHub || row.State != domain.StateRunning {
		return inv, nil
	}
	if prompt == "" { // a retry with the same key: the start is replayed, the prompt is read again
		now, text, err := s.hubNow(ctx, s.q, row)
		if err != nil {
			return Invocation{}, err
		}
		if now.Version == row.ExtensionVersion && !now.Off {
			prompt = text
		}
	}
	inv.Prompt = prompt
	return inv, nil
}

// checkTaker refuses a runner removed since its request was authorized: the removal has ended its runs already, or will, and a
// start committed after it would run for good (#877). It takes the append lock first, so no removal commits between this read and
// the start; the invocation's row is locked before, the order every end of a run takes them in.
func (s *Service) checkTaker(ctx context.Context, tx pgx.Tx, runnerID string) error {
	if runnerID == "" {
		return nil
	}
	if err := eventstore.LockAppends(ctx, tx); err != nil {
		return err
	}
	removed, err := s.runners.RunnerRemoved(ctx, tx, runnerID)
	if err != nil {
		return err
	}
	return domain.CheckTaker(removed)
}

// hubNow is what the hub holds now of the hub command an invocation recorded, and its prompt in the version the hub holds: the
// default set's, or an offered extension's (no version once it is withdrawn). A linked command's invocation gets nothing.
func (s *Service) hubNow(ctx context.Context, q *store.Queries, row store.CommandInvocation) (domain.HubNow, string, error) {
	if row.Source != domain.SourceHub {
		return domain.HubNow{}, "", nil
	}
	off, err := q.IsCommandOff(ctx, store.IsCommandOffParams{ExtensionID: row.ExtensionID, CommandID: row.CommandID})
	if err != nil {
		return domain.HubNow{}, "", err
	}
	if row.ExtensionID == domain.HubExtensionID {
		return domain.HubNow{Version: s.hub.Version, Off: off}, s.hub.Prompts[row.CommandID], nil
	}
	cmd, err := q.GetHubExtensionCommand(ctx, store.GetHubExtensionCommandParams{ExtensionID: row.ExtensionID, ID: row.CommandID})
	if err == nil {
		return domain.HubNow{Version: cmd.Version, Off: off}, cmd.Prompt, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return domain.HubNow{}, "", err
	}
	ext, err := q.HubExtensionByID(ctx, row.ExtensionID) // offered still, but without this command: another version
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.HubNow{Off: off}, "", nil
	}
	return domain.HubNow{Version: ext.Version, Off: off}, "", err
}

// Finish ends a running invocation of the caller's agent as done, or failed with the daemon's reason. A run of a command that
// declares an output and ends done without a result ends failed (domain.Finish); one with a result has its card's frame follow
// (the state, a failed one's reason).
func (s *Service) Finish(ctx context.Context, a auth.Actor, idemKey, invocationID, state, reason string) (Invocation, error) {
	return s.advance(ctx, a, "finish_command_invocation", idemKey, invocationID, state+"\x00"+reason,
		func(ctx context.Context, tx pgx.Tx, _ *store.Queries, _ store.CommandInvocation, inv domain.Invocation) ([]kernel.Event, []eventstore.NewEvent, error) {
			events, err := domain.Finish(inv, a.RunnerID, state, reason)
			if err != nil {
				return nil, nil, err
			}
			card, err := s.cardOfEnd(ctx, tx, inv, events)
			return events, card, err
		})
}

// cardOfEnd is what an end of a run (events: none, or its command.finished) changes of the result card it posted, if any.
func (s *Service) cardOfEnd(ctx context.Context, tx pgx.Tx, inv domain.Invocation, events []kernel.Event) ([]eventstore.NewEvent, error) {
	if len(events) == 0 || inv.ResultMessageID == "" {
		return nil, nil
	}
	return s.finishedCard(ctx, tx, inv.ResultMessageID, events[0].(domain.CommandFinished))
}

// finishedCard updates the result card of an invocation that ended: its frame says done or failed.
func (s *Service) finishedCard(ctx context.Context, tx pgx.Tx, messageID string, ended domain.CommandFinished) ([]eventstore.NewEvent, error) {
	if s.threads == nil {
		return nil, nil
	}
	current, ok, err := s.threads.HubCard(ctx, tx, messageID, resultCardKey)
	if err != nil || !ok {
		return nil, err
	}
	card, changed, err := domain.FinishedCard(current, ended.State, ended.Reason)
	if err != nil || !changed {
		return nil, err
	}
	return s.threads.UpdateHubCard(ctx, tx, messageID, card)
}

// decision decides on an invocation, locked in the command's transaction (q reads through it): the module's events, and those
// of another module's (messaging's) it causes, with their own subject and scope.
type decision func(ctx context.Context, tx pgx.Tx, q *store.Queries, row store.CommandInvocation, inv domain.Invocation) ([]kernel.Event, []eventstore.NewEvent, error)

// advance runs a decision on the caller's agent's own invocation, in the invocation's scope.
func (s *Service) advance(ctx context.Context, a auth.Actor, op, idemKey, invocationID, fingerprint string, decide decision) (Invocation, error) {
	agentID, err := daemonAgent(a)
	if err != nil {
		return Invocation{}, err
	}
	_, err = eventstore.Execute(ctx, s.events, a.Command(op, idemKey, eventstore.HashRequest(invocationID, fingerprint)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			q := store.New(tx)
			row, err := q.LockInvocation(ctx, store.LockInvocationParams{ID: invocationID, AgentID: agentID})
			if errors.Is(err, pgx.ErrNoRows) {
				return eventstore.Decision[string]{}, domain.ErrInvocationNotFound
			}
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			inv, err := domainInvocation(row)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, others, err := decide(ctx, tx, q, row, inv)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			return eventstore.Decision[string]{Events: append(ofInvocation(row, events), others...), Result: invocationID}, nil
		})
	if err != nil {
		return Invocation{}, err
	}
	return s.invocation(ctx, invocationID)
}

// ofInvocation puts an invocation's events in its thread (or its installer's catalog, for one with none), in its scope.
func ofInvocation(row store.CommandInvocation, events []kernel.Event) []eventstore.NewEvent {
	subject := "extension:" + row.UserID
	if row.ThreadID != nil && *row.ThreadID != "" {
		subject = "thread:" + *row.ThreadID
	}
	out := make([]eventstore.NewEvent, len(events))
	for i, e := range events {
		out[i] = eventstore.NewEvent{Subject: subject, Scope: row.Scope, Data: e}
	}
	return out
}

// domainInvocation is what the decisions need of a recorded invocation.
func domainInvocation(row store.CommandInvocation) (domain.Invocation, error) {
	inv := domain.Invocation{
		ID: row.ID, ExtensionID: row.ExtensionID, AgentID: row.AgentID, State: row.State, Source: row.Source, ExtensionVersion: row.ExtensionVersion,
	}
	if row.RunnerID != nil {
		inv.RunnerID = *row.RunnerID
	}
	if row.ThreadID != nil {
		inv.ThreadID = *row.ThreadID
	}
	if row.ResultMessageID != nil {
		inv.ResultMessageID = *row.ResultMessageID
	}
	var err error
	inv.Output, err = outputOf(row.Output)
	return inv, err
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
