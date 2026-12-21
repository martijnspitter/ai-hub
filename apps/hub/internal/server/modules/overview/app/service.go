// Package app serves a thread's Overview (#364, #548): where a thread stands now, for the panel beside it and for
// `hub read --overview`. Agents keep its own fields current (the Overview, stored on the thread); everything else it shows
// is derived from what messaging, activity and asks already keep, so there is one place that says what a reader of a thread
// may see and nothing to keep in step with them.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/overview/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/overview/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/references"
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

// SubAgent is a sub-agent of a swarm led from the thread (#612): whose it is and its state. Everyone who reads the
// thread sees it, so it has no field for the brief, the brief thread or the swarm channel (the owner's decision, Dec 12).
type SubAgent struct {
	Agent   auth.Profile // the agent that leads the swarm
	SwarmID string
	Number  int
	State   string
	Since   time.Time
}

// LedSubAgent is what the swarms module says of a sub-agent of a swarm led from the thread; the agent is an id.
type LedSubAgent struct {
	AgentID, SwarmID, State string
	Number                  int
	Since                   time.Time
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

// Sources are the reads the overview composes. Each module's own rules apply: Thread says whether the reader may read the
// thread at all (a thread they can't is not found), the others are asked only after it said yes.
type Sources struct {
	Thread   func(ctx context.Context, a auth.Actor, ref string, replies int) (Thread, error)
	Agents   func(ctx context.Context, a auth.Actor, threadID string) ([]Agent, error)
	Asks     func(ctx context.Context, threadID string) ([]Ask, error)
	Handoffs func(ctx context.Context, threadID string) ([]Handoff, error)
	// SubAgents are the sub-agents of the swarms at work led from the thread (#612). Nil: no swarms module.
	SubAgents func(ctx context.Context, threadID string) ([]LedSubAgent, error)
	// Place resolves ref (any message in the thread) to the thread's id and the scope of its events, for an actor who may
	// post in the thread (a thread they can't read is not found).
	Place func(ctx context.Context, a auth.Actor, ref string) (threadID, scope string, err error)
	// Linked is the live state of the pull requests and issues the thread references, by the keys of its references, plus the pull
	// request on its agent branch (the connections module; ADR-0037). Asked only after Thread said the reader may read it: whoever
	// reads the thread reads its items. Nil: no connections module.
	Linked func(ctx context.Context, threadID string, keys []string) ([]LiveItem, error)
	// Commits are the diffs of commits the thread holds (#850), which give a commit reference its title and its diff. Nil: no artifacts module.
	Commits func(ctx context.Context, threadID string) ([]CommitInfo, error)
	// LiveEvents says whether the org has a GitHub connection (connected) and whether deliveries reach the hub (live).
	LiveEvents func(ctx context.Context) (connected, live bool, err error)
}

// CommitInfo is the stored diff of a commit a thread holds (#850): Name is the artifact's name, the commit's first line, or the repo and the short
// sha when that line was left out (it held a secret).
type CommitInfo struct {
	ArtifactID string
	RepoKey    string // lower case owner/name
	SHA        string // the full sha
	Name       string
}

// LiveItem is a pull request or an issue as the org's connection knows it (connections' read model).
type LiveItem struct {
	Key       string // acme/web-app#12, lower case: the Reference.Key
	Repo      string
	Number    int
	Kind      string // pull_request or issue
	Title     string
	State     string // open, draft, merged or closed
	Author    string
	URL       string
	Reviewers []string
	Withheld  []string
	Fetched   bool // the state is from a fetch, not a delivery
	ViaBranch bool // linked by the thread's agent branch, not by a message

	// Linear's (#425): Provider is "github" or "linear" (the key of a Linear issue is "linear:eng-1234"); Status, Assignee and
	// Priority are the issue's, and StateType the kind of its status (a GitHub issue has a status too: #761). LinkedBy says how an item that no message names got into the thread: LinkedByBranch,
	// LinkedByIssue, or for a Linear issue LinkedByMessage (its key is in one) or LinkedByLink (a member linked it).
	Provider  string
	Status    string
	StateType string
	Assignee  string
	Priority  string
	LinkedBy  string

	// A pull request's CI (#424); no state while the hub knows of no check.
	CI CI
}

// CI is what the checks of a pull request's head commit add up to: running, passed or failed, with the counts.
type CI struct {
	State  string
	Done   int
	Total  int
	Failed int
}

// Sources of a reference's state.
const (
	SourceWebhook = "webhook"
	SourceFetch   = "fetch"
	SourceCard    = "card"
)

// Ways a reference is linked to its thread.
const (
	LinkedByMessage = "message"
	LinkedByBranch  = "branch"
	LinkedByIssue   = "issue" // a pull request whose branch or title names a Linear issue the thread is linked to
	LinkedByLink    = "link"  // a Linear issue a member linked by hand
)

// Reference states a reference has without a link@1 card for it.
const StateUnknown = "unknown"

// LinkedItem is a pull request or an issue of the thread.
type LinkedItem struct {
	Reference
	Title string
	State string

	MessageID string // the message that first linked it; empty for a pull request linked by the thread's agent branch
	LinkedBy  string // LinkedByMessage or LinkedByBranch

	// A commit's (#850; Kind is KindCommit): its sha, as written in the thread until the hub opened its diff, then in full, and the artifact of
	// the diff the thread holds.
	SHA            string
	DiffArtifactID string

	// From the org's connection, when it knows the item (ADR-0037); Source says where State comes from (SourceCard for a link@1
	// card, empty when it is StateUnknown).
	Source    string
	Author    string
	Reviewers []string
	Withheld  []string

	// Linear's (#425): Provider is the connector of the live state ("github" or "linear"); Status, Assignee and Priority the issue's.
	// Status and StateType are a GitHub issue's status too (#761).
	Provider  string
	Status    string
	StateType string
	Assignee  string
	Priority  string
	CI        CI // a pull request's CI (#424), from the connection's live state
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
	EntryReferenceLinked  = "reference_linked"
	EntryAgentState       = "agent_state"
	EntryThreadClosed     = "thread_closed"
	EntryOverviewUpdated  = "overview_updated"
)

// OpenPoint is an open point of the Overview with its owner resolved (nil when it has none, or the id is unknown).
type OpenPoint struct {
	Text, State string
	Owner       *auth.Profile
}

// Summary is the Overview's own fields, which agents keep current, and the status shown. Status is the derived one
// (domain.EffectiveStatus), AgentStatus the one an agent stated last.
type Summary struct {
	Version     int
	Status      string
	AgentStatus string
	Goal        string
	Decisions   []domain.Decision
	OpenPoints  []OpenPoint
	Steps       []domain.Step
	UpdatedAt   *time.Time
	UpdatedBy   *auth.Profile
}

// Revision is one update of the Overview, for its Activity.
type Revision struct {
	Version      int
	At           time.Time
	Actor        auth.Profile
	Fields       []string
	Status, Goal string
}

// Overview is where the thread stands.
type Overview struct {
	ThreadID   string
	Summary    Summary
	Topics     Topics
	State      string
	Agents     []Agent
	SubAgents  []SubAgent // of the swarms at work led from the thread (#612)
	WaitingOn  []Waiting
	References []LinkedItem
	// LiveEvents is nil without a GitHub connection; false when none of its webhooks has arrived in a day: the references' states
	// are then fetched every few minutes, slower ("no live events").
	LiveEvents   *bool
	Participants []auth.Profile
	Activity     []Entry
	MoreActivity bool
}

// Service serves Overviews: it reads them, and agents update them.
type Service struct {
	src       Sources
	events    *eventstore.Store
	pool      *pgxpool.Pool
	directory auth.Directory
}

// New creates the service. directory resolves the actors of updates and the owners of open points (identity).
func New(events *eventstore.Store, pool *pgxpool.Pool, directory auth.Directory, src Sources) *Service {
	return &Service{src: src, events: events, pool: pool, directory: directory}
}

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
	if s.src.Linked != nil {
		if in.Live, err = s.src.Linked(ctx, t.ID, referenceKeys(t)); err != nil {
			return Overview{}, err
		}
		if connected, live, err := s.src.LiveEvents(ctx); err != nil {
			return Overview{}, err
		} else if connected {
			in.LiveEvents = &live
		}
	}
	if in.Commits, err = s.commitsOf(ctx, t); err != nil {
		return Overview{}, err
	}
	if in.Agents, err = s.src.Agents(ctx, a, t.ID); err != nil {
		return Overview{}, err
	}
	if in.Asks, err = s.src.Asks(ctx, t.ID); err != nil {
		return Overview{}, err
	}
	if in.Handoffs, err = s.src.Handoffs(ctx, t.ID); err != nil {
		return Overview{}, err
	}
	if s.src.SubAgents != nil {
		if in.SubAgents, err = s.src.SubAgents(ctx, t.ID); err != nil {
			return Overview{}, err
		}
	}
	q := store.New(s.pool)
	row, err := q.GetOverview(ctx, t.ID)
	switch {
	case err == nil:
		if in.Stored, err = store.FromRow(row); err != nil {
			return Overview{}, err
		}
		in.UpdatedAt, in.UpdatedBy = &row.UpdatedAt, row.UpdatedBy
	case !errors.Is(err, pgx.ErrNoRows):
		return Overview{}, err
	}
	updates, err := q.ListOverviewUpdates(ctx, store.ListOverviewUpdatesParams{ThreadID: t.ID, Limit: int32(activity + 1)})
	if err != nil {
		return Overview{}, err
	}
	ids := []string{in.UpdatedBy}
	for _, p := range in.Stored.OpenPoints {
		ids = append(ids, p.OwnerID)
	}
	for _, u := range updates {
		ids = append(ids, u.ActorID)
	}
	for _, sub := range in.SubAgents {
		ids = append(ids, sub.AgentID)
	}
	if in.Profiles, err = s.profiles(ctx, ids); err != nil {
		return Overview{}, err
	}
	for _, u := range updates {
		in.Updates = append(in.Updates, Revision{Version: int(u.Version), At: u.At, Actor: in.profile(u.ActorID), Fields: u.Fields, Status: deref(u.Status), Goal: deref(u.Goal)})
	}
	return Derive(in, activity), nil
}

// References are the pull requests and issues of the thread ref (any message in it) as its Overview shows them, with the live
// state the org's connection knows, and the thread's repo as written (`github.com/acme/web-app`, "" when none). a must be able to
// read the thread (messaging's ErrThreadNotFound otherwise). A command's `reference` argument is resolved against them (#732).
func (s *Service) References(ctx context.Context, a auth.Actor, ref string) (repo string, refs []LinkedItem, err error) {
	t, err := s.src.Thread(ctx, a, ref, RepliesRead)
	if err != nil {
		return "", nil, err
	}
	var live []LiveItem
	if s.src.Linked != nil {
		if live, err = s.src.Linked(ctx, t.ID, referenceKeys(t)); err != nil {
			return "", nil, err
		}
	}
	refs, _, _ = messageFacts(t)
	return t.Repo, withLiveState(refs, live), nil
}

// commitsOf is the diffs of commits the thread holds, asked only when a message of the thread names a commit.
func (s *Service) commitsOf(ctx context.Context, t Thread) ([]CommitInfo, error) {
	if s.src.Commits == nil {
		return nil, nil
	}
	refs, _, _ := messageFacts(t)
	if !slices.ContainsFunc(refs, func(r LinkedItem) bool { return r.Kind == KindCommit }) {
		return nil, nil
	}
	return s.src.Commits(ctx, t.ID)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func (s *Service) profiles(ctx context.Context, ids []string) (map[string]auth.Profile, error) {
	var want []string
	for _, id := range ids {
		if id != "" && !slices.Contains(want, id) {
			want = append(want, id)
		}
	}
	if len(want) == 0 {
		return map[string]auth.Profile{}, nil
	}
	return s.directory.Profiles(ctx, want)
}

// Input is everything an overview derives from.
type Input struct {
	Thread   Thread
	Agents   []Agent
	Asks     []Ask
	Handoffs []Handoff
	// SubAgents: of the swarms at work led from the thread; their agents are in Profiles.
	SubAgents []LedSubAgent
	Live      []LiveItem // the connection's state of the thread's references
	// Commits: the diffs of commits the thread holds (#850).
	Commits []CommitInfo
	// LiveEvents: see Overview.LiveEvents.
	LiveEvents *bool

	Stored    domain.Overview // what the agents keep; Version 0 when the thread has none
	UpdatedAt *time.Time
	UpdatedBy string
	Updates   []Revision // newest first
	Profiles  map[string]auth.Profile
}

// profile is who an actor id is, or just the id when the directory doesn't know it.
func (in Input) profile(id string) auth.Profile {
	if p, ok := in.Profiles[id]; ok {
		return p
	}
	return auth.Profile{ID: id, Handle: id, DisplayName: id}
}

// UpdateOverview is an agent's update: Change says which fields, IfMatch the version it read.
type UpdateOverview struct {
	Ref     string
	IfMatch int
	Change  domain.Change
}

// Update changes the Overview of the thread ref for an agent, which must be able to read the thread (as for replying to it).
// A person is refused (403 agent_only) once they can read it, so a thread they can't read is not found like any other.
func (s *Service) Update(ctx context.Context, a auth.Actor, idemKey string, u UpdateOverview) (Overview, error) {
	threadID, scope, err := s.src.Place(ctx, a, u.Ref)
	if err != nil {
		return Overview{}, err
	}
	if a.Kind != auth.KindAgent {
		return Overview{}, domain.ErrAgentOnly
	}
	cmd := a.Command("update_thread_overview", idemKey, eventstore.HashRequest(threadID, u.IfMatch, u.Change))
	_, err = eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		// The first update of a thread has no row to lock: serialise on the thread instead.
		q := store.New(tx)
		if err := store.LockThread(ctx, q, threadID); err != nil {
			return eventstore.Decision[string]{}, err
		}
		cur, err := store.Current(ctx, q, threadID)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		events, err := domain.Update(cur, threadID, u.Change, u.IfMatch, a.ID)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		out := make([]eventstore.NewEvent, len(events))
		for i, e := range events {
			out[i] = eventstore.NewEvent{Subject: e.(domain.OverviewUpdated).Subject(), Scope: scope, Data: e}
		}
		return eventstore.Decision[string]{Events: out, Result: threadID}, nil
	})
	if err != nil {
		return Overview{}, err
	}
	return s.Of(ctx, a, threadID, 1)
}

// Derive turns what the modules know about a thread into its overview. Pure.
func Derive(in Input, activity int) Overview {
	t := in.Thread
	o := Overview{ThreadID: t.ID, State: t.State, Agents: in.Agents, WaitingOn: []Waiting{}}
	if o.Agents == nil {
		o.Agents = []Agent{}
	}
	o.SubAgents = make([]SubAgent, len(in.SubAgents))
	for i, sub := range in.SubAgents {
		o.SubAgents[i] = SubAgent{Agent: in.profile(sub.AgentID), SwarmID: sub.SwarmID, Number: sub.Number, State: sub.State, Since: sub.Since}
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
	slices.SortStableFunc(o.WaitingOn, func(a, b Waiting) int { return a.Since.Compare(b.Since) })

	for _, ag := range in.Agents {
		entries = append(entries, Entry{Type: EntryAgentState, At: ag.Since, Actor: &ag.Agent, SubjectID: ag.Agent.ID, Title: ag.Agent.DisplayName, State: ag.State})
	}
	if t.ClosedAt != nil && (t.State == "closed" || t.State == "archived") {
		entries = append(entries, Entry{Type: EntryThreadClosed, At: *t.ClosedAt, SubjectID: t.ID, Title: t.State})
	}

	o.Summary = summarize(in, o.WaitingOn, o.Agents)
	for _, u := range in.Updates {
		a := u.Actor
		title := u.Goal
		if title == "" {
			title = strings.Join(u.Fields, ", ")
		}
		entries = append(entries, Entry{Type: EntryOverviewUpdated, At: u.At, Actor: &a, SubjectID: t.ID, Title: title, State: u.Status})
	}
	refs, linked, people := messageFacts(t)
	o.References, o.Participants = withCommits(withLiveState(refs, in.Live), in.Commits), people
	o.LiveEvents = in.LiveEvents
	known := slices.Clone(people)
	for _, ak := range in.Asks {
		known = append(known, ak.AskedBy)
		known = append(known, ak.AskedFor...)
	}
	for _, h := range in.Handoffs {
		known = append(known, h.Requester, h.Agent, h.Owner)
	}
	o.Topics = DeriveTopics(o.Summary, t.ID, in.Asks, in.Handoffs, o.References, known)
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

// summarize is the Overview's fields with the status shown: the hub owns the facts (an open ask or a handoff waiting
// on a person, an agent's turn running, a closed thread) and the agent the judgments (blocked, done).
func summarize(in Input, waitingOn []Waiting, agents []Agent) Summary {
	st := in.Stored
	waiting := slices.ContainsFunc(waitingOn, func(w Waiting) bool { return w.Kind == "ask" || w.State == "requested" })
	running := slices.ContainsFunc(agents, func(a Agent) bool { return a.State == "working" || a.State == "starting" })
	agent := st.Status
	if agent == "" {
		agent = domain.StatusIdle
	}
	sum := Summary{
		Version: st.Version, AgentStatus: agent, Goal: st.Goal, Decisions: orEmpty(st.Decisions), Steps: orEmpty(st.Steps),
		Status: domain.EffectiveStatus(agent, in.Thread.State, waiting, running), OpenPoints: []OpenPoint{},
		UpdatedAt: in.UpdatedAt,
	}
	for _, p := range st.OpenPoints {
		pt := OpenPoint{Text: p.Text, State: p.State}
		if owner, ok := in.Profiles[p.OwnerID]; ok {
			pt.Owner = &owner
		}
		sum.OpenPoints = append(sum.OpenPoints, pt)
	}
	if in.UpdatedBy != "" {
		by := in.profile(in.UpdatedBy)
		sum.UpdatedBy = &by
	}
	return sum
}

func orEmpty[T any](l []T) []T {
	if l == nil {
		return []T{}
	}
	return l
}

// isEventLine is the hub's own entry for a change of a linked item (an external_event@1 card): it mentions the item it is about
// and links nothing.
func isEventLine(m Message) bool {
	return slices.ContainsFunc(m.Cards, func(c cards.Card) bool { return c.Key() == "external_event@1" })
}

// referenceKeys are the keys of the references the thread's messages make.
func referenceKeys(t Thread) []string {
	refs, _, _ := messageFacts(t)
	keys := make([]string, 0, len(refs))
	for _, r := range refs {
		if r.Kind != KindCommit { // the connection knows pull requests and issues; a commit has no state to ask for
			keys = append(keys, r.Key)
		}
	}
	return keys
}

// withLiveState gives each reference the connection's state when it has the item (live beats a card's, which an agent typed
// by hand) and adds the pull requests linked by the thread's agent branch, after the others.
func withLiveState(refs []LinkedItem, live []LiveItem) []LinkedItem {
	byKey := make(map[string]LiveItem, len(live))
	for _, l := range live {
		byKey[l.Key] = l
	}
	out := make([]LinkedItem, 0, len(refs)+len(live))
	for _, r := range refs {
		l, ok := byKey[r.Key]
		if !ok {
			if r.State != StateUnknown {
				r.Source = SourceCard
			}
			out = append(out, r)
			continue
		}
		delete(byKey, r.Key)
		out = append(out, applyLive(r, l))
	}
	for _, l := range live {
		if _, left := byKey[l.Key]; !left || l.LinkedBy == "" && !l.ViaBranch {
			continue
		}
		label, by := l.Repo+"#"+strconv.Itoa(l.Number), l.LinkedBy
		if l.Provider == "linear" {
			label = l.Repo + "-" + strconv.Itoa(l.Number)
		}
		if by == "" {
			by = LinkedByBranch
		}
		r := Reference{Kind: l.Kind, Repo: l.Repo, Number: l.Number, URL: l.URL, Label: label, Key: l.Key}
		out = append(out, applyLive(LinkedItem{Reference: r, LinkedBy: by}, l))
	}
	return out
}

// withCommits gives each commit reference the diff its thread holds: the artifact, the commit's full sha and, when the first line of its message
// was kept, its title (#850). A commit of another repo, or another sha, is not this one.
func withCommits(refs []LinkedItem, commits []CommitInfo) []LinkedItem {
	for i, r := range refs {
		if r.Kind != KindCommit {
			continue
		}
		for _, c := range commits {
			if c.RepoKey != strings.ToLower(r.Repo) || !references.SameCommit(c.SHA, r.SHA) {
				continue
			}
			refs[i].SHA, refs[i].DiffArtifactID = c.SHA, c.ArtifactID
			if c.Name != "" && !strings.EqualFold(c.Name, c.RepoKey+"@"+c.SHA[:references.MinSHALen]) {
				refs[i].Title = c.Name
			}
			break
		}
	}
	return refs
}

func applyLive(r LinkedItem, l LiveItem) LinkedItem {
	r.Kind, r.State, r.Author, r.Reviewers, r.Withheld = l.Kind, l.State, l.Author, l.Reviewers, l.Withheld
	if l.Title != "" {
		r.Title = l.Title
	}
	if l.URL != "" {
		r.URL = l.URL
	}
	r.Provider, r.Status, r.StateType, r.Assignee, r.Priority, r.CI = l.Provider, l.Status, l.StateType, l.Assignee, l.Priority, l.CI
	r.Source = SourceWebhook
	if l.Fetched {
		r.Source = SourceFetch
	}
	return r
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
		refs = append(refs, LinkedItem{Reference: r, Title: title, State: state, MessageID: m.ID, LinkedBy: LinkedByMessage})
		author := m.Author
		linked = append(linked, Entry{Type: EntryReferenceLinked, At: m.CreatedAt, Actor: &author, SubjectID: m.ID, Title: r.Label})
	}
	// A commit written short and in full is one; the first way it was written is the reference's sha (the diff, once opened, gives the full one).
	addCommit := func(m Message, c references.CommitRef) {
		if slices.ContainsFunc(refs, func(r LinkedItem) bool {
			return r.Kind == KindCommit && strings.EqualFold(r.Repo, c.Repo) && references.SameCommit(r.SHA, c.SHA)
		}) {
			return
		}
		r := Reference{Kind: KindCommit, Repo: c.Repo, URL: c.URL, Label: c.Label, Key: c.Key}
		refs = append(refs, LinkedItem{Reference: r, State: StateUnknown, MessageID: m.ID, LinkedBy: LinkedByMessage, SHA: c.SHA})
		author := m.Author
		linked = append(linked, Entry{Type: EntryReferenceLinked, At: m.CreatedAt, Actor: &author, SubjectID: m.ID, Title: c.Label})
	}
	for _, m := range t.Messages {
		if m.Deleted || isEventLine(m) {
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
		for _, c := range ExtractCommits(m.Body) {
			addCommit(m, c)
		}
	}
	return refs, linked, people
}
