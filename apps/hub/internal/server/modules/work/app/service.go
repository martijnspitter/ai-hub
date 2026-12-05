// Package app derives the work-in-progress overview (#176): a read-only view over other modules' data (sessions,
// asks, handoffs, thread summaries) that they give it through ports. It has no state and no events of its own.
package app

import (
	"context"
	"slices"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
)

// Sections of the overview, in the order they are shown.
const (
	SectionAgent        = "agent"
	SectionWaitingOn    = "waiting_on"
	SectionWaitingForMe = "waiting_for_me"
	SectionDone         = "done"
)

// States of an item.
const (
	StateWorking         = "working"
	StateWaitingOnPerson = "waiting_on_person"
	StateWaitingOnAgent  = "waiting_on_agent"
	StateIdle            = "idle"
	StateDone            = "done"
	StateFailed          = "failed"
)

// Kinds of an item: what it comes from.
const (
	KindSession = "session"
	KindAsk     = "ask"
	KindHandoff = "handoff"
)

// RecentlyDone is how long finished work stays in the overview.
const RecentlyDone = 24 * time.Hour

// Session is one of the agent's sessions, as the sessions module reports it.
type Session struct {
	ID, ThreadID, State, Mode, Harness, Repo string
	Held                                     bool
	StopRequested                            bool   // the owner asked the holder to stop the turn (#191)
	Note                                     string // why it waits, as its holder reported (#184)
	EndReason                                string // why it ended on its own, e.g. idle_timeout (#286)
	CreatedAt, UpdatedAt                     time.Time
}

// Ask is an open ask by or for the unit, as the asks module reports it.
type Ask struct {
	ID, ThreadID, Question string
	AskedBy                auth.Profile
	AskedFor               []auth.Profile
	CreatedAt              time.Time
}

// Handoff is a handoff by or for the unit, as the asks module reports it.
type Handoff struct {
	ID, ThreadID, What, State, Repo, Mode, AskID string
	Requester, Agent, Owner                      auth.Profile
	CreatedAt, UpdatedAt                         time.Time
}

// Thread is what the messaging module says about a thread.
type Thread struct {
	Title, ChannelID, ChannelName string
	Archived                      bool // an archived thread (#287) is gone from the overview
	Swarm                         bool // a thread in a swarm channel: a sub-agent's: the swarms section of the overview shows those (#191)
	Status                        *cards.Card
}

// Sources are the ports to the modules the overview reads. Each answers for the unit of the actor it is called with.
type Sources struct {
	// Unit is the actor's person and personal agent.
	Unit func(ctx context.Context, actorID string) (person, agent auth.Profile, err error)
	// Sessions are the agent's sessions: open ones, and those that ended since the cutoff.
	Sessions func(ctx context.Context, agent auth.Profile, endedSince time.Time) ([]Session, error)
	// Asks are the open asks asked by or for the person or the agent.
	Asks func(ctx context.Context, person, agent auth.Profile) ([]Ask, error)
	// Handoffs are the handoffs by or for the unit.
	Handoffs func(ctx context.Context, person, agent auth.Profile) ([]Handoff, error)
	// Threads summarises threads by id.
	Threads func(ctx context.Context, ids []string) (map[string]Thread, error)
}

// Item is one piece of work in progress.
type Item struct {
	ID, Kind, Section, State         string
	Title                            string
	ThreadID, ChannelID, ChannelName string
	Repo, Mode, Harness              string
	Since                            time.Time
	Who                              []auth.Profile
	AskID, SessionID                 string
	Stoppable                        bool
	StopRequested                    bool
	Note                             string
	EndReason                        string // for a session that ended on its own: idle_timeout (#286)
	Status                           *cards.Card
}

// Overview is the unit's work in progress.
type Overview struct {
	Agent auth.Profile
	Items []Item
}

// Service derives the overview.
type Service struct {
	src   Sources
	clock func() time.Time
}

// New creates the service; clock is time.Now when nil.
func New(src Sources, clock func() time.Time) *Service {
	if clock == nil {
		clock = time.Now
	}
	return &Service{src: src, clock: clock}
}

// Status returns the work in progress of a's unit.
func (s *Service) Status(ctx context.Context, a auth.Actor) (Overview, error) {
	person, agent, err := s.src.Unit(ctx, a.ID)
	if err != nil {
		return Overview{}, err
	}
	cutoff := s.clock().Add(-RecentlyDone)
	sessions, err := s.src.Sessions(ctx, agent, cutoff)
	if err != nil {
		return Overview{}, err
	}
	asks, err := s.src.Asks(ctx, person, agent)
	if err != nil {
		return Overview{}, err
	}
	handoffs, err := s.src.Handoffs(ctx, person, agent)
	if err != nil {
		return Overview{}, err
	}
	items := Derive(person, agent, sessions, asks, handoffs, cutoff)
	ids := make([]string, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.ThreadID)
	}
	threads, err := s.src.Threads(ctx, ids)
	if err != nil {
		return Overview{}, err
	}
	items = slices.DeleteFunc(items, func(it Item) bool { return threads[it.ThreadID].Swarm || threads[it.ThreadID].Archived })
	for i, it := range items {
		t := threads[it.ThreadID]
		items[i].ChannelID, items[i].ChannelName, items[i].Status = t.ChannelID, t.ChannelName, t.Status
		if items[i].Title == "" {
			items[i].Title = t.Title
		}
	}
	return Overview{Agent: agent, Items: items}, nil
}

var sectionOrder = []string{SectionAgent, SectionWaitingOn, SectionWaitingForMe, SectionDone}

// Derive turns the unit's sessions, asks and handoffs into items, grouped by section. Pure: cutoff is when finished
// work stops being recent.
func Derive(person, agent auth.Profile, sessions []Session, asks []Ask, handoffs []Handoff, cutoff time.Time) []Item {
	mine := func(p auth.Profile) bool { return p.ID == person.ID || p.ID == agent.ID }
	var items []Item
	for _, ss := range sessions {
		it := Item{
			ID: ss.ID, Kind: KindSession, Section: SectionAgent, ThreadID: ss.ThreadID, Repo: ss.Repo, Mode: ss.Mode, Harness: ss.Harness,
			Since: ss.UpdatedAt, SessionID: ss.ID, Stoppable: true, StopRequested: ss.StopRequested, Note: ss.Note,
		}
		switch ss.State {
		case "starting", "working":
			it.State = StateWorking
		case "waiting":
			it.State, it.Who = StateWaitingOnPerson, []auth.Profile{person}
		case "idle":
			it.State = StateIdle
		default: // ended
			if ss.UpdatedAt.Before(cutoff) {
				continue
			}
			it.Section, it.State, it.Stoppable, it.StopRequested = SectionDone, StateDone, false, false
			it.EndReason = ss.EndReason
		}
		items = append(items, it)
	}
	seenAsks := map[string]bool{}
	for _, ak := range asks {
		if seenAsks[ak.ID] {
			continue
		}
		seenAsks[ak.ID] = true
		it := Item{ID: ak.ID, Kind: KindAsk, ThreadID: ak.ThreadID, Title: ak.Question, Since: ak.CreatedAt, AskID: ak.ID}
		switch {
		case slices.ContainsFunc(ak.AskedFor, func(p auth.Profile) bool { return p.ID == person.ID }):
			it.Section, it.State, it.Who = SectionWaitingForMe, StateWaitingOnPerson, []auth.Profile{ak.AskedBy}
		case mine(ak.AskedBy):
			it.Section, it.State, it.Who = SectionWaitingOn, StateWaitingOnPerson, ak.AskedFor
		default:
			continue
		}
		items = append(items, it)
	}
	approvals := map[string]bool{} // handoffs whose approval card is an ask the unit is waiting for or answers
	for _, ak := range asks {
		approvals[ak.ID] = true
	}
	for _, h := range handoffs {
		it := Item{ID: h.ID, Kind: KindHandoff, ThreadID: h.ThreadID, Title: h.What, Repo: h.Repo, Mode: h.Mode, Since: h.UpdatedAt, Who: []auth.Profile{h.Agent}}
		switch h.State {
		case "requested":
			if approvals[h.AskID] || !mine(h.Requester) {
				continue // its approval card is the ask for its owner
			}
			it.Section, it.State, it.Who = SectionWaitingOn, StateWaitingOnPerson, []auth.Profile{h.Owner}
		case "accepted", "working":
			if mine(h.Agent) || !mine(h.Requester) {
				continue // your agent's own work shows as its session
			}
			it.Section, it.State = SectionWaitingOn, StateWaitingOnAgent
		case "done", "failed", "declined":
			if h.UpdatedAt.Before(cutoff) {
				continue
			}
			it.Section, it.State = SectionDone, StateDone
			if h.State != "done" {
				it.State = StateFailed
			}
		default:
			continue
		}
		items = append(items, it)
	}
	slices.SortStableFunc(items, func(a, b Item) int {
		if x, y := slices.Index(sectionOrder, a.Section), slices.Index(sectionOrder, b.Section); x != y {
			return x - y
		}
		if a.Section == SectionWaitingForMe { // who has waited longest first
			return a.Since.Compare(b.Since)
		}
		return b.Since.Compare(a.Since)
	})
	return items
}
