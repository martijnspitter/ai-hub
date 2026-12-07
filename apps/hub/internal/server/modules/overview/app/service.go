// Package app derives the thread overview (#364): where a thread stands now, for its panel and for `hub read --overview`.
// It has no state and no tables of its own: it composes what messaging, activity, asks and tasks already keep, so
// there is one place that says what a reader of a thread may see and nothing to keep in step with them.
package app

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
)

// RepliesRead is how many of the newest replies are read for the references and participants.
const RepliesRead = 200

// Activity limits.
const (
	DefaultActivity = 20
	MaxActivity     = 100
)

// Message is what the overview needs of a message.
type Message struct {
	ID        string
	Author    auth.Profile
	Mentions  []auth.Profile
	Body      string
	Cards     []cards.Card
	CreatedAt time.Time
	EditedAt  *time.Time
	Deleted   bool
}

// Thread is a thread the reader may read, with the root and the newest replies.
type Thread struct {
	ID           string
	State        string
	Repo         string
	ClosedAt     *time.Time
	ClosedBy     string
	Participants []auth.Profile // direct conversations: everyone in them
	Messages     []Message
}

// Agent is what an agent is doing in the thread (activity's read model).
type Agent struct {
	Agent         auth.Profile
	State         string
	RunnerOffline bool
	AskID         string
	Since         time.Time
	QueuedIDs     []string // messages waiting for the agent's next turn (#367), oldest first
}

// Ask is an ask asked in the thread.
type Ask struct {
	ID, Question, State string
	MessageID           string // the ask's message in the thread
	AskedBy             auth.Profile
	AskedFor            []auth.Profile
	AnsweredBy          *auth.Profile
	CreatedAt           time.Time
	AnsweredAt          *time.Time
}

// Handoff is a handoff made in the thread.
type Handoff struct {
	ID, What, State         string
	MessageID               string // the handoff's card message in the thread
	Requester, Agent, Owner auth.Profile
	CreatedAt, UpdatedAt    time.Time
}

// Task is a task of the thread.
type Task struct {
	ID, Title, State     string
	Creator              auth.Profile
	Claimer              *auth.Profile
	CreatedAt, UpdatedAt time.Time
}

// Sources are the reads the overview composes. Each module's own rules apply: Thread says whether the reader may read the
// thread at all (a thread they can't is not found), the others are asked only after it said yes.
type Sources struct {
	Thread   func(ctx context.Context, a auth.Actor, ref string, replies int) (Thread, error)
	Agents   func(ctx context.Context, a auth.Actor, threadID string) ([]Agent, error)
	Asks     func(ctx context.Context, threadID string) ([]Ask, error)
	Handoffs func(ctx context.Context, threadID string) ([]Handoff, error)
	Tasks    func(ctx context.Context, threadID string) ([]Task, error)
}

// Reference states a reference has without a link@1 card for it.
const StateUnknown = "unknown"

// LinkedItem is a pull request or an issue of the thread.
type LinkedItem struct {
	Reference
	Title string
	State string

	MessageID string // the message that first linked it
}

// Waiting is something the thread waits on.
type Waiting struct {
	Kind, ID, Title, State string
	Who                    []auth.Profile
	Since                  time.Time
}

// Entry is one thing that happened in the thread.
type Entry struct {
	Type      string
	At        time.Time
	Actor     *auth.Profile
	SubjectID string
	Title     string
	State     string
}

// Entry types.
const (
	EntryAskAsked         = "ask_asked"
	EntryAskAnswered      = "ask_answered"
	EntryHandoffRequested = "handoff_requested"
	EntryHandoffUpdated   = "handoff_updated"
	EntryTaskCreated      = "task_created"
	EntryTaskUpdated      = "task_updated"
	EntryReferenceLinked  = "reference_linked"
	EntryAgentState       = "agent_state"
	EntryThreadClosed     = "thread_closed"
)

// Status is the thread's newest status@1 card (#302), the Summary of the thread panel.
type Status struct {
	MessageID string
	Data      json.RawMessage // the card's data, as stored
	UpdatedAt time.Time       // when its message was posted or last edited
}

// Overview is where the thread stands.
type Overview struct {
	ThreadID     string
	Status       *Status // nil when the thread has no status card
	Topics       Topics
	State        string
	Agents       []Agent
	WaitingOn    []Waiting
	References   []LinkedItem
	Participants []auth.Profile
	Activity     []Entry
	MoreActivity bool
}

// Service reads overviews.
type Service struct{ src Sources }

// New creates the service.
func New(src Sources) *Service { return &Service{src: src} }

// Of returns the overview of the thread ref (any message in it) for a, which must be able to read the thread
// (messaging's ErrThreadNotFound otherwise). activity is how many activity entries at most (DefaultActivity when 0).
func (s *Service) Of(ctx context.Context, a auth.Actor, ref string, activity int) (Overview, error) {
	if activity <= 0 || activity > MaxActivity {
		activity = DefaultActivity
	}
	t, err := s.src.Thread(ctx, a, ref, RepliesRead)
	if err != nil {
		return Overview{}, err
	}
	in := Input{Thread: t}
	if in.Agents, err = s.src.Agents(ctx, a, t.ID); err != nil {
		return Overview{}, err
	}
	if in.Asks, err = s.src.Asks(ctx, t.ID); err != nil {
		return Overview{}, err
	}
	if in.Handoffs, err = s.src.Handoffs(ctx, t.ID); err != nil {
		return Overview{}, err
	}
	if in.Tasks, err = s.src.Tasks(ctx, t.ID); err != nil {
		return Overview{}, err
	}
	return Derive(in, activity), nil
}

// Input is everything an overview derives from.
type Input struct {
	Thread   Thread
	Agents   []Agent
	Asks     []Ask
	Handoffs []Handoff
	Tasks    []Task
}

// Derive turns what the modules know about a thread into its overview. Pure.
func Derive(in Input, activity int) Overview {
	t := in.Thread
	o := Overview{ThreadID: t.ID, State: t.State, Agents: in.Agents, WaitingOn: []Waiting{}}
	if o.Agents == nil {
		o.Agents = []Agent{}
	}
	var entries []Entry

	// Waiting on: what is open, with who it waits on.
	for _, ak := range in.Asks {
		entries = append(entries, Entry{Type: EntryAskAsked, At: ak.CreatedAt, Actor: &ak.AskedBy, SubjectID: ak.ID, Title: ak.Question})
		if ak.State == "open" {
			o.WaitingOn = append(o.WaitingOn, Waiting{Kind: "ask", ID: ak.ID, Title: ak.Question, State: ak.State, Who: ak.AskedFor, Since: ak.CreatedAt})
		}
		if ak.State == "answered" && ak.AnsweredAt != nil {
			entries = append(entries, Entry{Type: EntryAskAnswered, At: *ak.AnsweredAt, Actor: ak.AnsweredBy, SubjectID: ak.ID, Title: ak.Question})
		}
	}
	for _, h := range in.Handoffs {
		entries = append(entries, Entry{Type: EntryHandoffRequested, At: h.CreatedAt, Actor: &h.Requester, SubjectID: h.ID, Title: h.What})
		switch h.State {
		case "requested":
			o.WaitingOn = append(o.WaitingOn, Waiting{Kind: "handoff", ID: h.ID, Title: h.What, State: h.State, Who: []auth.Profile{h.Owner}, Since: h.CreatedAt})
		case "accepted", "working":
			o.WaitingOn = append(o.WaitingOn, Waiting{Kind: "handoff", ID: h.ID, Title: h.What, State: h.State, Who: []auth.Profile{h.Agent}, Since: h.CreatedAt})
		}
		if h.State != "requested" {
			entries = append(entries, Entry{Type: EntryHandoffUpdated, At: h.UpdatedAt, Actor: &h.Agent, SubjectID: h.ID, Title: h.What, State: h.State})
		}
	}
	for _, tk := range in.Tasks {
		entries = append(entries, Entry{Type: EntryTaskCreated, At: tk.CreatedAt, Actor: &tk.Creator, SubjectID: tk.ID, Title: tk.Title})
		switch tk.State {
		case "open", "claimed", "held":
			w := Waiting{Kind: "task", ID: tk.ID, Title: tk.Title, State: tk.State, Who: []auth.Profile{}, Since: tk.CreatedAt}
			if tk.Claimer != nil {
				w.Who = []auth.Profile{*tk.Claimer}
			}
			o.WaitingOn = append(o.WaitingOn, w)
		}
		if tk.State != "open" && tk.UpdatedAt.After(tk.CreatedAt) {
			entries = append(entries, Entry{Type: EntryTaskUpdated, At: tk.UpdatedAt, Actor: tk.Claimer, SubjectID: tk.ID, Title: tk.Title, State: tk.State})
		}
	}
	slices.SortStableFunc(o.WaitingOn, func(a, b Waiting) int { return a.Since.Compare(b.Since) })

	for _, ag := range in.Agents {
		entries = append(entries, Entry{Type: EntryAgentState, At: ag.Since, Actor: &ag.Agent, SubjectID: ag.Agent.ID, Title: ag.Agent.DisplayName, State: ag.State})
	}
	if t.ClosedAt != nil && (t.State == "closed" || t.State == "archived") {
		entries = append(entries, Entry{Type: EntryThreadClosed, At: *t.ClosedAt, SubjectID: t.ID, Title: t.State})
	}

	o.Status = newestStatus(t)
	refs, linked, people := messageFacts(t)
	o.References, o.Participants = refs, people
	known := slices.Clone(people)
	for _, ak := range in.Asks {
		known = append(known, ak.AskedBy)
		known = append(known, ak.AskedFor...)
	}
	for _, h := range in.Handoffs {
		known = append(known, h.Requester, h.Agent, h.Owner)
	}
	for _, tk := range in.Tasks {
		known = append(known, tk.Creator)
		if tk.Claimer != nil {
			known = append(known, *tk.Claimer)
		}
	}
	o.Topics = DeriveTopics(o.Status, in.Asks, in.Handoffs, in.Tasks, o.References, known)
	entries = append(entries, linked...)

	slices.SortStableFunc(entries, func(a, b Entry) int { return b.At.Compare(a.At) })
	if len(entries) > activity {
		entries, o.MoreActivity = entries[:activity], true
	}
	o.Activity = entries
	if o.Activity == nil {
		o.Activity = []Entry{}
	}
	return o
}

// newestStatus is the status@1 card of the message posted or edited last among those the overview read (the root and the
// newest replies); a deleted message has none. A message's card is its current one, so an edit moves it up.
func newestStatus(t Thread) *Status {
	var out *Status
	for _, m := range t.Messages {
		if m.Deleted {
			continue
		}
		for _, c := range m.Cards {
			if c.Key() != "status@1" {
				continue
			}
			at := m.CreatedAt
			if m.EditedAt != nil && m.EditedAt.After(at) {
				at = *m.EditedAt
			}
			if out == nil || !at.Before(out.UpdatedAt) {
				out = &Status{MessageID: m.ID, Data: c.Data, UpdatedAt: at}
			}
		}
	}
	return out
}

// messageFacts reads the thread's messages: the references (a link@1 card gives a state and a title, the newest card
// for an item wins; a mention gives neither), who took part, and when each reference was first linked.
func messageFacts(t Thread) (refs []LinkedItem, linked []Entry, people []auth.Profile) {
	seenPeople := map[string]bool{}
	addPerson := func(p auth.Profile) {
		if p.ID != "" && !seenPeople[p.ID] {
			seenPeople[p.ID] = true
			people = append(people, p)
		}
	}
	for _, p := range t.Participants {
		addPerson(p)
	}
	index := map[string]int{}
	add := func(m Message, r Reference, title, state string) {
		if i, ok := index[r.Key]; ok {
			if state != "" { // a card: the newest one's state is the latest known
				if state == StateUnknown {
					state = refs[i].State
				}
				refs[i].State = state
				if title != "" {
					refs[i].Title = title
				}
			}
			return
		}
		index[r.Key] = len(refs)
		if state == "" {
			state = StateUnknown
		}
		refs = append(refs, LinkedItem{Reference: r, Title: title, State: state, MessageID: m.ID})
		author := m.Author
		linked = append(linked, Entry{Type: EntryReferenceLinked, At: m.CreatedAt, Actor: &author, SubjectID: m.ID, Title: r.Label})
	}
	for _, m := range t.Messages {
		if m.Deleted {
			continue
		}
		addPerson(m.Author)
		for _, p := range m.Mentions {
			addPerson(p)
		}
		for _, c := range m.Cards {
			if c.Key() != "link@1" {
				continue
			}
			var l cards.LinkV1
			if json.Unmarshal(c.Data, &l) != nil || l.Kind != "pull_request" && l.Kind != "issue" {
				continue
			}
			r, ok := ReferenceOfURL(l.URL)
			if !ok {
				r = Reference{Kind: l.Kind, Repo: l.Repo, Number: l.Number, URL: l.URL, Label: l.Title, Key: strings.ToLower(l.URL)}
				if l.Repo != "" && l.Number > 0 {
					r.Label = l.Repo + "#" + strconv.Itoa(l.Number)
				}
			} else {
				r.Kind = l.Kind
			}
			state := l.State
			if state == "" {
				state = StateUnknown
			}
			add(m, r, l.Title, state)
		}
		for _, r := range ExtractReferences(m.Body, t.Repo) {
			add(m, r, "", "")
		}
	}
	return refs, linked, people
}
