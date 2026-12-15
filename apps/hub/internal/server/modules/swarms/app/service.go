// Package app implements the swarm use cases (#175): a personal agent starts a swarm with its swarm channel, adds
// sub-agents (sessions its runner runs on the owner's machine), and stops them.
package app

import (
	"context"
	"errors"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/swarms/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/swarms/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Channels is what the swarms module needs of swarm channels. The messaging module implements it.
type Channels interface {
	// OpenSwarmChannel opens a swarm channel for the agent a and returns its id.
	OpenSwarmChannel(ctx context.Context, a auth.Actor, idemKey, title string) (string, error)
	// ArchiveSwarmChannel archives it: the work is done.
	ArchiveSwarmChannel(ctx context.Context, a auth.Actor, idemKey, channelID string) error
	// PostBrief starts a thread in the swarm channel as a and returns the thread's id.
	PostBrief(ctx context.Context, a auth.Actor, idemKey, channelID, body string) (string, error)
}

// Service is the swarms module's application service.
type Service struct {
	events    *eventstore.Store
	q         *store.Queries
	directory auth.Directory
	channels  Channels
}

// New creates the service. directory resolves agents and units (identity). The hub sets no limit on the sub-agents a
// swarm has at work at once (#770): its own cap, else the owner's setting, read live, decides.
func New(events *eventstore.Store, pool *pgxpool.Pool, directory auth.Directory, channels Channels) *Service {
	return &Service{events: events, q: store.New(pool), directory: directory, channels: channels}
}

// SwarmView is a swarm with its agent and sub-agents.
type SwarmView struct {
	Swarm     store.Swarm
	Agent     auth.Profile
	SubAgents []store.SwarmSubAgent
	// Limit is how many sub-agents the swarm may have at work at once now: its own cap, else the owner's setting.
	Limit int
}

var (
	errInvalidCursor = kernel.Invalid("invalid_cursor", "the cursor is not valid", "Pass next_cursor from the previous page unchanged.")
	errInvalidState  = kernel.Invalid("invalid_swarm_state", "unknown swarm state", "Use working or stopped.")
	errNoAgent       = kernel.NotFound("agent_not_found", "you have no personal agent", "Every person gets one when they first sign in.")
)

// agentOf is the agent whose swarms a sees: itself with an agent token, a person's own agent otherwise.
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

// List returns the swarms of a's agent in any of states (working when empty), newest first. The cursor is a seq.
func (s *Service) List(ctx context.Context, a auth.Actor, states []string, after string, limit int) ([]SwarmView, string, error) {
	if len(states) == 0 {
		states = []string{domain.StateWorking}
	}
	for _, st := range states {
		if !slices.Contains(domain.SwarmStates, st) {
			return nil, "", errInvalidState
		}
	}
	before := int64(math.MaxInt64)
	if after != "" {
		var err error
		if before, err = strconv.ParseInt(after, 10, 64); err != nil {
			return nil, "", errInvalidCursor
		}
	}
	agentID, err := s.agentOf(ctx, a)
	if err != nil {
		return nil, "", err
	}
	rows, err := s.q.ListSwarms(ctx, store.ListSwarmsParams{AgentID: agentID, States: states, BeforeSeq: before, MaxRows: int32(limit + 1)})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = strconv.FormatInt(rows[len(rows)-1].Seq, 10)
	}
	views, err := s.views(ctx, agentID, rows)
	return views, next, err
}

// Swarm returns one of the swarms of a's agent; others don't exist for a.
func (s *Service) Swarm(ctx context.Context, a auth.Actor, id string) (SwarmView, error) {
	agentID, err := s.agentOf(ctx, a)
	if err != nil {
		return SwarmView{}, err
	}
	row, err := s.q.SwarmByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && row.AgentID != agentID) {
		return SwarmView{}, domain.ErrNotFound
	}
	if err != nil {
		return SwarmView{}, err
	}
	views, err := s.views(ctx, agentID, []store.Swarm{row})
	if err != nil {
		return SwarmView{}, err
	}
	return views[0], nil
}

func (s *Service) views(ctx context.Context, agentID string, rows []store.Swarm) ([]SwarmView, error) {
	profiles, err := s.directory.Profiles(ctx, []string{agentID})
	if err != nil {
		return nil, err
	}
	agent, ok := profiles[agentID]
	if !ok {
		agent = auth.Profile{Kind: "agent", ID: agentID, Handle: agentID, DisplayName: agentID}
	}
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	subs, err := s.q.SubAgentsOfSwarms(ctx, ids)
	if err != nil {
		return nil, err
	}
	owner, err := s.Settings(ctx, agentID)
	if err != nil {
		return nil, err
	}
	out := make([]SwarmView, len(rows))
	for i, r := range rows {
		out[i] = SwarmView{Swarm: r, Agent: agent, Limit: toSwarm(r, nil, owner).Limit()}
		for _, sub := range subs {
			if sub.SwarmID == r.ID {
				out[i].SubAgents = append(out[i].SubAgents, sub)
			}
		}
	}
	return out, nil
}

// Start starts a swarm for a's agent: it opens the swarm channel, then the swarm at work. Agent tokens only.
func (s *Service) Start(ctx context.Context, a auth.Actor, idemKey, key, title string, max int) (SwarmView, error) {
	if a.Kind != auth.KindAgent {
		return SwarmView{}, domain.ErrAgentsOnly
	}
	// A cap is stored only when the lead asked for one: without it the swarm follows the owner's setting live (#770).
	if _, err := domain.StartSwarm("", a.ID, title, "", key, max); err != nil {
		return SwarmView{}, err // checked before the channel is opened
	}
	channelID, err := s.channels.OpenSwarmChannel(ctx, a, idemKey+"/channel", title)
	if err != nil {
		return SwarmView{}, err
	}
	id := kernel.NewID("swm")
	out, err := eventstore.Execute(ctx, s.events, a.Command("start_swarm", idemKey, eventstore.HashRequest(title, max)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			events, err := domain.StartSwarm(id, a.ID, title, channelID, key, max)
			if a.Session != nil { // remember the thread it was started from (ADR-0034 decision 5)
				for i, ev := range events {
					if started, ok := ev.(domain.SwarmStarted); ok {
						started.ThreadID = a.Session.ThreadID
						events[i] = started
					}
				}
			}
			return decision(a.ID, id, events, err)
		})
	if err != nil {
		return SwarmView{}, err
	}
	return s.Swarm(ctx, a, out.Result)
}

// Add adds a sub-agent whose brief starts a thread in the swarm channel. Agent tokens only.
func (s *Service) Add(ctx context.Context, a auth.Actor, idemKey, key, swarmID, brief string) (SwarmView, error) {
	if a.Kind != auth.KindAgent {
		return SwarmView{}, domain.ErrAgentsOnly
	}
	cur, err := s.Swarm(ctx, a, swarmID)
	if err != nil {
		return SwarmView{}, err
	}
	owner, err := s.Settings(ctx, a.ID)
	if err != nil {
		return SwarmView{}, err
	}
	if err := domain.CheckKey(toSwarm(cur.Swarm, cur.SubAgents, owner), key); err != nil {
		return SwarmView{}, err // before the brief is posted
	}
	if brief, err = domain.CheckBrief(brief); err != nil {
		return SwarmView{}, err
	}
	if err := domain.CanAdd(toSwarm(cur.Swarm, cur.SubAgents, owner)); err != nil {
		return SwarmView{}, err // before the brief is posted
	}
	threadID, err := s.channels.PostBrief(ctx, a, idemKey+"/brief", cur.Swarm.ChannelID, "sub-agent "+strconv.Itoa(len(cur.SubAgents)+1)+": "+brief)
	if err != nil {
		return SwarmView{}, err
	}
	return s.change(ctx, a, "add_sub_agent", idemKey, eventstore.HashRequest(swarmID, brief), swarmID,
		func(sw domain.Swarm) ([]kernel.Event, error) { return domain.AddSubAgent(sw, key, threadID, brief) })
}

// Stop stops sub-agent number of the swarm, or the whole swarm when number is 0, and archives its channel then.
// Agent tokens only.
func (s *Service) Stop(ctx context.Context, a auth.Actor, idemKey, swarmID string, number int) (SwarmView, error) {
	if a.Credential == auth.CredentialPerson && number > 0 {
		// The owner stops a single sub-agent from the web (#191): the swarm itself, and its channel, are the agent's.
		return s.changeAs(ctx, a, s.ownerAgent, "stop_swarm", idemKey, eventstore.HashRequest(swarmID, number), swarmID,
			func(sw domain.Swarm) ([]kernel.Event, error) { return domain.StopSubAgent(sw, number) })
	}
	if a.Kind != auth.KindAgent {
		return SwarmView{}, domain.ErrAgentsOnly
	}
	v, err := s.change(ctx, a, "stop_swarm", idemKey, eventstore.HashRequest(swarmID, number), swarmID,
		func(sw domain.Swarm) ([]kernel.Event, error) {
			if number > 0 {
				return domain.StopSubAgent(sw, number)
			}
			return domain.StopSwarm(sw)
		})
	if err != nil || number > 0 {
		return v, err
	}
	return v, s.channels.ArchiveSwarmChannel(ctx, a, idemKey+"/archive", v.Swarm.ChannelID)
}

// StartSubAgent lets a's runner take a requested sub-agent. Agent tokens only.
func (s *Service) StartSubAgent(ctx context.Context, a auth.Actor, idemKey, swarmID string, number int) (SwarmView, error) {
	if a.Kind != auth.KindAgent {
		return SwarmView{}, domain.ErrAgentsOnly
	}
	return s.change(ctx, a, "start_sub_agent", idemKey, eventstore.HashRequest(swarmID, number), swarmID,
		func(sw domain.Swarm) ([]kernel.Event, error) { return domain.StartSubAgent(sw, number, a.RunnerID) })
}

// Finish records how a sub-agent ended. Agent tokens only.
func (s *Service) Finish(ctx context.Context, a auth.Actor, idemKey, swarmID string, number int, state, reason string, cost *float64, in, out *int64) (SwarmView, error) {
	if a.Kind != auth.KindAgent {
		return SwarmView{}, domain.ErrAgentsOnly
	}
	return s.change(ctx, a, "finish_sub_agent", idemKey, eventstore.HashRequest(swarmID, number, state, reason, cost, in, out), swarmID,
		func(sw domain.Swarm) ([]kernel.Event, error) {
			return domain.FinishSubAgent(sw, number, state, reason, cost, in, out)
		})
}

// change locks the agent's swarm, decides and appends, and returns the swarm as it is then.
func (s *Service) change(ctx context.Context, a auth.Actor, op, idemKey, hash, swarmID string, decide func(domain.Swarm) ([]kernel.Event, error)) (SwarmView, error) {
	return s.changeAs(ctx, a, func(context.Context, auth.Actor) (string, error) { return a.ID, nil }, op, idemKey, hash, swarmID, decide)
}

// ownerAgent is a person's own agent.
func (s *Service) ownerAgent(ctx context.Context, a auth.Actor) (string, error) {
	return s.agentOf(ctx, a)
}

// changeAs is change for the swarm of the agent agentOf names: a's own, or the agent of the owner a is.
func (s *Service) changeAs(ctx context.Context, a auth.Actor, agentOf func(context.Context, auth.Actor) (string, error), op, idemKey, hash, swarmID string, decide func(domain.Swarm) ([]kernel.Event, error)) (SwarmView, error) {
	agentID, err := agentOf(ctx, a)
	if err != nil {
		return SwarmView{}, err
	}
	_, err = eventstore.Execute(ctx, s.events, a.Command(op, idemKey, hash),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			q := store.New(tx)
			row, err := q.LockSwarm(ctx, swarmID)
			if errors.Is(err, pgx.ErrNoRows) || (err == nil && row.AgentID != agentID) {
				return eventstore.Decision[string]{}, domain.ErrNotFound
			}
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			subs, err := q.SubAgentsOfSwarms(ctx, []string{swarmID})
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			owner, err := ownerSettings(ctx, q, agentID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := decide(toSwarm(row, subs, owner))
			return decision(agentID, swarmID, events, err)
		})
	if err != nil {
		return SwarmView{}, err
	}
	return s.Swarm(ctx, a, swarmID)
}

// toSwarm is the swarm as decisions see it: owner is the owner's swarm settings as they are now, which a swarm without
// a cap of its own follows (#770).
func toSwarm(row store.Swarm, subs []store.SwarmSubAgent, owner domain.Settings) domain.Swarm {
	sw := domain.Swarm{Exists: true, ID: row.ID, AgentID: row.AgentID, State: row.State, MaxSubAgents: int(row.MaxSubAgents), OwnerMax: owner.EffectiveMaxSubAgents(), KeyHash: row.KeyHash}
	for _, sub := range subs {
		sw.SubAgents = append(sw.SubAgents, domain.SubAgent{Number: int(sub.Number), State: sub.State})
	}
	return sw
}

func decision(agentID, swarmID string, events []kernel.Event, err error) (eventstore.Decision[string], error) {
	if err != nil {
		return eventstore.Decision[string]{}, err
	}
	out := make([]eventstore.NewEvent, len(events))
	for i, e := range events {
		out[i] = eventstore.NewEvent{Subject: "swarm:" + swarmID, Scope: auth.ActorScope(agentID), Data: e}
	}
	return eventstore.Decision[string]{Events: out, Result: swarmID}, nil
}

// SettingsView are an agent's swarm settings. MaxSubAgents is what the owner's setting allows (the default, 4, until
// they choose a number): there is no limit above it (#770).
type SettingsView struct {
	domain.Settings
}

// Settings returns agentID's swarm settings: none set when the owner never changed them.
func (s *Service) Settings(ctx context.Context, agentID string) (domain.Settings, error) {
	return ownerSettings(ctx, s.q, agentID)
}

func ownerSettings(ctx context.Context, q *store.Queries, agentID string) (domain.Settings, error) {
	row, err := q.SettingsOfAgent(ctx, agentID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Settings{}, nil
	}
	if err != nil {
		return domain.Settings{}, err
	}
	return domain.Settings{Model: row.Model, SubAgentModel: row.SubAgentModel, MaxSubAgents: int(row.MaxSubAgents)}, nil
}

// SettingsOf returns the swarm settings of a's agent: its own with an agent token, a person's own agent's otherwise.
func (s *Service) SettingsOf(ctx context.Context, a auth.Actor) (SettingsView, error) {
	agentID, err := s.agentOf(ctx, a)
	if err != nil {
		return SettingsView{}, err
	}
	cur, err := s.Settings(ctx, agentID)
	cur.MaxSubAgents = cur.EffectiveMaxSubAgents()
	return SettingsView{Settings: cur}, err
}

// ChangeSettings changes the swarm settings of the owner a's agent. Person tokens only: an agent never chooses the
// model it or its sub-agents run on (ADR-0027).
func (s *Service) ChangeSettings(ctx context.Context, a auth.Actor, idemKey string, change domain.SettingsChange) (SettingsView, error) {
	if a.Credential != auth.CredentialPerson {
		return SettingsView{}, auth.ErrPersonOnly
	}
	agentID, err := s.agentOf(ctx, a)
	if err != nil {
		return SettingsView{}, err
	}
	_, err = eventstore.Execute(ctx, s.events, a.Command("set_swarm_settings", idemKey, eventstore.HashRequest(change)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			cur := domain.Settings{}
			row, err := store.New(tx).LockSettingsOfAgent(ctx, agentID)
			if err == nil {
				cur = domain.Settings{Model: row.Model, SubAgentModel: row.SubAgentModel, MaxSubAgents: int(row.MaxSubAgents)}
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.UpdateSettings(agentID, cur, change)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			out := make([]eventstore.NewEvent, len(events))
			for i, e := range events {
				// Only the unit sees them, like its sessions and swarms.
				out[i] = eventstore.NewEvent{Subject: "agent:" + agentID, Scope: auth.ActorScope(agentID), Data: e}
			}
			return eventstore.Decision[string]{Events: out, Result: agentID}, nil
		})
	if err != nil {
		return SettingsView{}, err
	}
	return s.SettingsOf(ctx, a)
}

// BriefThreads returns the brief threads of the agent's swarms that were started from threadID (a session's thread):
// a `thread` session reads and replies there (ADR-0034 decision 5). It reads the hub's own records.
func (s *Service) BriefThreads(ctx context.Context, agentID, threadID string) ([]string, error) {
	return s.q.BriefThreadsStartedFrom(ctx, store.BriefThreadsStartedFromParams{AgentID: agentID, ThreadID: &threadID})
}

// LedSubAgent is a sub-agent of a swarm led from a thread, as everyone who reads that thread sees it (#612): whose it is
// and its state, never its brief or its brief thread.
type LedSubAgent struct {
	SwarmID string
	AgentID string
	Number  int
	State   string
	Since   time.Time
}

// SubAgentsLedFrom returns the sub-agents of the swarms at work that were started from threadID, oldest swarm first. It
// doesn't check who reads: the caller asks only after the reader was allowed to read the thread (the Overview).
func (s *Service) SubAgentsLedFrom(ctx context.Context, threadID string) ([]LedSubAgent, error) {
	rows, err := s.q.SubAgentsLedFrom(ctx, threadID)
	if err != nil {
		return nil, err
	}
	out := make([]LedSubAgent, len(rows))
	for i, r := range rows {
		out[i] = LedSubAgent{SwarmID: r.SwarmID, AgentID: r.AgentID, Number: int(r.Number), State: r.State, Since: r.UpdatedAt}
	}
	return out, nil
}
