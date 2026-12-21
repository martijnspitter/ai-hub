// Package app implements the asks use cases: asking people a question and answering it, an agent's wake requests
// decided by its owner's policy (ADR-0008), the policy itself, and expiring asks whose deadline passed.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/store"
	inboxapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/app"
	messagingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/sweeper"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Threads posts the messages asks need (the question, the answer, a notice) inside the ask's command, and reads who
// wrote a message. The messaging module implements it (messagingapp.TxThreads).
type Threads interface {
	ReplyAs(ctx context.Context, tx pgx.Tx, actorID string, unit []string, ref, messageID, body string, mentions []string, hubCards []cards.Card, answers *messagingapp.AnswerRef) (messagingapp.Placed, error)
	PostDirectAs(ctx context.Context, tx pgx.Tx, actorID string, others []string, owners map[string]string, newSpaceID, messageID, body string, mentions []string, hubCards []cards.Card) (messagingapp.Placed, error)
	// UpdateHubCard updates the hub's card on a message in place: an ask's approval card (#90).
	UpdateHubCard(ctx context.Context, tx pgx.Tx, messageID string, card cards.Card) ([]eventstore.NewEvent, error)
	PostNotice(ctx context.Context, tx pgx.Tx, threadID, messageID, body string, mentions []string) (messagingapp.Placed, error)
	// PostNoticeWithCards is PostNotice with the hub's own cards on it: a handoff's handoff@1 card (#187).
	PostNoticeWithCards(ctx context.Context, tx pgx.Tx, threadID, messageID, body string, mentions []string, hubCards []cards.Card) (messagingapp.Placed, error)
	MessageAuthor(ctx context.Context, tx pgx.Tx, messageID string) (authorID string, ok bool, err error)
	// HasCardChange says whether a message carries a card of the type whose change is one of changes: the hub's own entries.
	HasCardChange(ctx context.Context, tx pgx.Tx, messageID, cardType string, changes []string) (bool, error)
	// ReplyLimit is the loop guard's verdict (#95) on agentID's reply to trigger in threadID: "" or a reason.
	ReplyLimit(ctx context.Context, tx pgx.Tx, agentID, threadID, trigger string, maxAgentHops, agentThreadBudget int) (string, error)
	// LimitAgents are the agents whose owners the loop guard's notice tells when it stops agents in threadID.
	LimitAgents(ctx context.Context, tx pgx.Tx, threadID string, agentIDs ...string) ([]string, error)
	// PostLimitNotice tells the owners that the loop guard stopped their agents in threadID.
	PostLimitNotice(ctx context.Context, tx pgx.Tx, threadID, noticeID, code string, owners, agents []auth.Profile, maxAgentHops, agentThreadBudget int) (messagingapp.Placed, error)
}

// Actors reads people and agents through the command's transaction, for wake decisions. The identity module
// implements it (identityapp.TxActors).
type Actors interface {
	Profiles(ctx context.Context, tx pgx.Tx, ids []string) (map[string]auth.Profile, error)
	Unit(ctx context.Context, tx pgx.Tx, actorID string) ([]string, error)
	// HasRunner reports whether the agent has a runner that isn't revoked (#167): only then can a wake ask be acted on.
	HasRunner(ctx context.Context, tx pgx.Tx, agentID string) (bool, error)
	// HasOnlineRunner reports whether one of the agent's runners is connected (#279).
	HasOnlineRunner(ctx context.Context, tx pgx.Tx, agentID string) (bool, error)
}

// Items reads the inbox item a wake request is about. The inbox module implements it (inboxapp.TxItems).
type Items interface {
	Item(ctx context.Context, tx pgx.Tx, id string) (inboxapp.ItemRef, bool, error)
}

// Deps are what the service needs from other modules.
type Deps struct {
	Directory  auth.Directory  // people and agents, units (identity)
	Visibility auth.Visibility // whether an actor can see an ask's thread (messaging)
	Threads    Threads
	Items      Items
	Actors     Actors
	// Mentions resolves the handles mentioned in a question (messaging).
	Mentions func(ctx context.Context, body string) ([]string, error)
	Wake     *eventstore.Listener // wakes waiting Get calls when events are committed
	// ThreadOf and Isolation are for handoffs (#173, #182): the thread a handoff is made in, and the guard that
	// work for someone else needs a connected isolated runner.
	ThreadOf  ThreadOf
	Isolation Isolation
	// Holds and ScopeTargets are for scope asks (ADR-0034, #277): which hold of a session is current, and what a scope
	// ask names (a thread both the agent and its owner can see, a channel).
	Holds        Holds
	ScopeTargets ScopeTargets
	Clock        kernel.Clock
}

// Service is the asks module's application service.
type Service struct {
	Deps
	events *eventstore.Store
	pool   *pgxpool.Pool
	q      *store.Queries
}

// New creates the service.
func New(events *eventstore.Store, pool *pgxpool.Pool, deps Deps) *Service {
	if deps.Clock == nil {
		deps.Clock = kernel.SystemClock{}
	}
	return &Service{Deps: deps, events: events, pool: pool, q: store.New(pool)}
}

// WakeAskExpiry is how long the owner has to answer a wake ask: a wake-up nobody approved within a day is stale.
const WakeAskExpiry = 24 * time.Hour

// recheck is how often a waiting Get looks again without a commit notification, in case one was lost.
const recheck = 10 * time.Second

// AskView is an ask with the actors it names resolved.
type AskView struct {
	Ask               store.Ask
	AskedBy           auth.Profile
	AskedFor          []auth.Profile
	AnsweredBy        *auth.Profile
	WakeAgent         *auth.Profile
	WakeTriggerAuthor *auth.Profile
}

// WakeView is a wake request with its agent and, when the owner was asked, the wake ask.
type WakeView struct {
	Request store.WakeRequest
	Agent   auth.Profile
	Ask     *AskView
}

// PolicyView is an agent's policy as its owner sees it.
type PolicyView struct {
	Agent          auth.Profile
	Policy         domain.Policy
	AllowedSenders []auth.Profile
	UpdatedAt      *time.Time // nil while the agent has the defaults
}

var (
	errInvalidCursor = kernel.Invalid("invalid_cursor", "the cursor is not valid", "Pass next_cursor from the previous page unchanged.")
	errInvalidState  = kernel.Invalid("invalid_ask_state", "unknown ask state", "Use open, answered or expired.")
)

// askEvent gives an ask's events the scope of its question's space (messagingapp.Placed.Scope): an ask is as
// visible as the thread it is asked in.
func askEvent(askID, scope string, e kernel.Event) eventstore.NewEvent {
	return eventstore.NewEvent{Subject: "ask:" + askID, Scope: scope, Data: e}
}

// OwnerScope is the visibility scope of events only a person sees, never their agent: their agent's policy.
func OwnerScope(userID string) string { return "owner:" + userID }

// CanSeeScope reports whether a may see events with an "owner:<id>" scope: only that person, with a person token
// (ADR-0027). It says no to every other scope; the event stream combines it with the other modules' hooks.
func (s *Service) CanSeeScope(_ context.Context, a auth.Actor, scope string) (bool, error) {
	id, ok := strings.CutPrefix(scope, "owner:")
	return ok && a.ID == id && a.Credential == auth.CredentialPerson, nil
}

// agentEvent gives an agent's events (its wake requests, its policy) the agent's unit as scope (ADR-0005).
func agentEvent(agentID string, e kernel.Event) eventstore.NewEvent {
	return eventstore.NewEvent{Subject: "agent:" + agentID, Scope: auth.ActorScope(agentID), Data: e}
}

// CreateAsk is what someone asks.
type CreateAsk struct {
	Kind      string
	Question  string
	For       []string // handles of the people asked
	ThreadRef string   // any message in the thread to ask in; empty: the direct conversation with the people asked
	Options   []string
	ExpiresIn time.Duration // 0: no deadline
	// Consequence and Irreversible (approve and choice asks) are shown on the approval card (#90).
	Consequence  string
	Irreversible bool
	// Context, Analyses, Recommendation and NoCodeReason (#609): what an agent hands over to a person (required), optional
	// from people.
	Context        string
	Analyses       []domain.OptionAnalysis
	Recommendation string
	NoCodeReason   string
}

// Create asks people a question: it is posted as a message (a reply in the thread, or a new thread in the direct
// conversation between the asker and the people asked), and they get an `ask` item in their inbox.
func (s *Service) Create(ctx context.Context, a auth.Actor, idemKey string, in CreateAsk) (AskView, error) {
	askedFor, err := s.resolveHandles(ctx, in.For)
	if err != nil {
		return AskView{}, err
	}
	now := s.Clock.Now()
	n := domain.NewAsk{
		ID: kernel.NewID("ask"), Kind: in.Kind, Question: in.Question, Options: in.Options, AskedBy: a.ID, AskedFor: askedFor,
		Consequence: in.Consequence, Irreversible: in.Irreversible,
		Context: in.Context, Analyses: in.Analyses, Recommendation: in.Recommendation, NoCodeReason: in.NoCodeReason,
	}
	if in.ExpiresIn > 0 {
		deadline := now.Add(in.ExpiresIn)
		n.ExpiresAt = &deadline
	}
	if n, err = n.ValidateShape(now); err != nil {
		return AskView{}, err
	}
	mentions, err := s.Mentions(ctx, n.Question)
	if err != nil {
		return AskView{}, err
	}
	// The question addresses the people it asks.
	for _, id := range askedFor {
		if !slices.Contains(mentions, id) {
			mentions = append(mentions, id)
		}
	}
	unit, err := s.Directory.Unit(ctx, a.ID)
	if err != nil {
		return AskView{}, err
	}
	profiles, err := s.resolve(ctx, append([]string{a.ID}, mentions...))
	if err != nil {
		return AskView{}, err
	}
	hubCards, err := openCard(n, profiles)
	if err != nil {
		return AskView{}, err
	}
	messageID, spaceID := kernel.NewID("msg"), kernel.NewID("spc")
	hash := eventstore.HashRequest(in.Kind, in.Question, in.For, in.ThreadRef, in.Options, in.ExpiresIn.Seconds(), in.Consequence, in.Irreversible,
		in.Context, in.Analyses, in.Recommendation, in.NoCodeReason)
	out, err := eventstore.Execute(ctx, s.events, a.Command("create_ask", idemKey, hash),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			var placed messagingapp.Placed
			var err error
			if in.ThreadRef != "" {
				placed, err = s.Threads.ReplyAs(ctx, tx, a.ID, unit, in.ThreadRef, messageID, n.Question, mentions, hubCards, nil)
			} else {
				placed, err = s.Threads.PostDirectAs(ctx, tx, a.ID, askedFor, ownersOf(profiles), spaceID, messageID, n.Question, mentions, hubCards)
			}
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			// After the thread is found: a thread the asker can't see is 404 before anything is said about the ask.
			if err := n.RequireContext(); err != nil {
				return eventstore.Decision[string]{}, err
			}
			created := n.Created(placed.MessageID, placed.ThreadID, placed.SpaceID, nil)
			return eventstore.Decision[string]{Events: append(placed.Events, askEvent(n.ID, placed.Scope, created)), Result: n.ID}, nil
		})
	if err != nil {
		return AskView{}, err
	}
	return s.Ask(ctx, a, out.Result)
}

// resolveHandles turns handles (anna, @anna) into actor ids; naming nobody known is an error.
func (s *Service) resolveHandles(ctx context.Context, handles []string) ([]string, error) {
	normalized := make([]string, len(handles))
	for i, h := range handles {
		normalized[i] = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(h), "@"))
	}
	found, err := s.Directory.ProfilesByHandle(ctx, normalized)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, h := range normalized {
		p, ok := found[h]
		if !ok {
			return nil, kernel.NotFound("actor_not_found", "nobody has the handle @"+h,
				"People are @<handle>; list them with GET /v1/users.")
		}
		if !slices.Contains(out, p.ID) {
			out = append(out, p.ID)
		}
	}
	return out, nil
}

// Answer records the answer of one of the people asked (owner-only: the caller checked the person token). The
// answer of a text, choice or approve ask is posted as their reply in the ask's thread, so the asker gets it in
// their inbox. A denied wake-up is reported in the thread that would have woken the agent.
func (s *Service) Answer(ctx context.Context, a auth.Actor, idemKey, askID, answer string) (AskView, error) {
	return s.AnswerWithNote(ctx, a, idemKey, askID, answer, "")
}

// AnswerWithNote is Answer with the note a choice or approve answer may carry (#406). A handoff's approval card and a
// scope request take none: they are decided by an explicit yes or no.
func (s *Service) AnswerWithNote(ctx context.Context, a auth.Actor, idemKey, askID, answer, note string) (AskView, error) {
	view, err := s.Ask(ctx, a, askID)
	if err != nil {
		return AskView{}, err
	}
	answerer, err := s.resolve(ctx, []string{a.ID})
	if err != nil {
		return AskView{}, err
	}
	now := s.Clock.Now()
	res, err := s.resolutionOf(ctx, view, answering{actor: a, now: now})
	if err != nil {
		return AskView{}, err
	}
	if _, plain := res.(*plainResolution); !plain && strings.TrimSpace(note) != "" {
		return AskView{}, domain.ErrNoteNotAllowed
	}
	if err := res.PrepareAnswer(ctx); err != nil {
		return AskView{}, err
	}
	_, err = eventstore.Execute(ctx, s.events, a.Command("answer_ask", idemKey, eventstore.HashRequest(askID, answer, note)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			row, err := store.New(tx).LockAsk(ctx, askID)
			if errors.Is(err, pgx.ErrNoRows) {
				return eventstore.Decision[string]{}, domain.ErrAskNotFound
			}
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			answered, err := domain.Answer(toAsk(row), a.ID, answer, note, now)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			answered.AnswerMessageID = res.answerMessageID()
			events := []eventstore.NewEvent{askEvent(row.ID, row.Scope, answered)}
			decided, err := res.Answered(ctx, tx, row, answered)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events = append(events, decided...)
			// The approval card shows the answer (#90): the hub's update, after the ask's lock, as deleting does.
			facts := approvalFacts(view, row)
			facts.State, facts.Answer, facts.AnsweredAt = domain.StateAnswered, answered.Answer, &now
			by := cardActor(answerer[a.ID])
			facts.AnsweredBy = &by
			updated, err := s.updateCard(ctx, tx, row.MessageID, facts)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events = append(events, updated...)
			followed, err := res.Followed(ctx, tx, row, answered)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			return eventstore.Decision[string]{Events: append(events, followed...), Result: row.ID}, nil
		})
	if err != nil {
		return AskView{}, err
	}
	return s.Ask(ctx, a, askID)
}

// answerRef is what the answer message says about the ask it answers (#341).
func answerRef(row store.Ask, answer, note string) *messagingapp.AnswerRef {
	return &messagingapp.AnswerRef{
		AskID: row.ID, QuestionMessageID: row.MessageID, Question: row.Question, Kind: row.Kind,
		Answer: answer, AnswerLabel: domain.AnswerLabel(row.Kind, answer), Note: note,
	}
}

// Ask returns an ask if the actor can see it: they asked it, it is for them, or they can see its thread.
func (s *Service) Ask(ctx context.Context, a auth.Actor, id string) (AskView, error) {
	row, err := s.q.AskByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return AskView{}, domain.ErrAskNotFound
	}
	if err != nil {
		return AskView{}, err
	}
	if row.AskedBy != a.ID && !slices.Contains(row.AskedFor, a.ID) {
		visible, err := s.Visibility.Visible(ctx, a, row.Scope)
		if err != nil {
			return AskView{}, err
		}
		if !visible {
			return AskView{}, domain.ErrAskNotFound
		}
	}
	views, err := s.views(ctx, []store.Ask{row})
	if err != nil {
		return AskView{}, err
	}
	return views[0], nil
}

// Wait returns the ask like Ask; while it is open it waits up to wait for an answer (or its expiry), or until stop
// closes. The daemon waits on a wake ask this way.
func (s *Service) Wait(ctx context.Context, a auth.Actor, id string, wait time.Duration, stop <-chan struct{}) (AskView, error) {
	var wake <-chan struct{}
	if s.Wake != nil && wait > 0 {
		ch, unsubscribe := s.Wake.Subscribe() // before the first look, so no commit goes unnoticed
		defer unsubscribe()
		wake = ch
	}
	deadline := time.NewTimer(wait)
	defer deadline.Stop()
	tick := time.NewTicker(recheck)
	defer tick.Stop()
	for {
		view, err := s.Ask(ctx, a, id)
		if err != nil || view.Ask.State != domain.StateOpen || wait <= 0 {
			return view, err
		}
		select {
		case <-wake:
		case <-tick.C:
		case <-deadline.C:
			return view, nil
		case <-stop:
			return view, nil
		case <-ctx.Done():
			return view, nil
		}
	}
}

// List returns the asks for the actor or by the actor in any of states (open asks when empty), newest first. The
// cursor is a seq.
func (s *Service) List(ctx context.Context, a auth.Actor, states []string, after string, limit int) ([]AskView, string, error) {
	if len(states) == 0 {
		states = []string{domain.StateOpen}
	}
	for _, st := range states {
		if !slices.Contains(domain.AllStates, st) {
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
	rows, err := s.q.ListAsks(ctx, store.ListAsksParams{ActorID: a.ID, States: states, BeforeSeq: before, MaxRows: int32(limit + 1)})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = strconv.FormatInt(rows[len(rows)-1].Seq, 10)
	}
	views, err := s.views(ctx, rows)
	return views, next, err
}

// AsksOfThread returns the asks asked in a thread (wake approvals left out), newest first, any state. It doesn't
// check visibility: the caller has checked that the actor can read the thread (the thread overview, #364), and an
// ask's question is a message in it.
func (s *Service) AsksOfThread(ctx context.Context, threadID string) ([]AskView, error) {
	rows, err := s.q.AsksOfThread(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return s.views(ctx, rows)
}

// ByMessage returns the asks whose questions are these messages, keyed by message id. It doesn't check visibility:
// the inbox asks only about messages the actor was addressed in.
func (s *Service) ByMessage(ctx context.Context, messageIDs []string) (map[string]AskView, error) {
	if len(messageIDs) == 0 {
		return map[string]AskView{}, nil
	}
	rows, err := s.q.AsksByMessageIDs(ctx, messageIDs)
	if err != nil {
		return nil, err
	}
	views, err := s.views(ctx, rows)
	if err != nil {
		return nil, err
	}
	out := make(map[string]AskView, len(views))
	for _, v := range views {
		out[v.Ask.MessageID] = v
	}
	return out, nil
}

func (s *Service) views(ctx context.Context, rows []store.Ask) ([]AskView, error) {
	var ids []string
	for _, r := range rows {
		ids = append(append(ids, r.AskedBy), r.AskedFor...)
		for _, p := range []*string{r.AnsweredBy, r.WakeAgentID, r.WakeTriggerAuthorID} {
			if p != nil {
				ids = append(ids, *p)
			}
		}
	}
	profiles, err := s.resolve(ctx, ids)
	if err != nil {
		return nil, err
	}
	optional := func(id *string) *auth.Profile {
		if id == nil {
			return nil
		}
		p := profiles[*id]
		return &p
	}
	out := make([]AskView, len(rows))
	for i, r := range rows {
		askedFor := make([]auth.Profile, len(r.AskedFor))
		for j, id := range r.AskedFor {
			askedFor[j] = profiles[id]
		}
		out[i] = AskView{
			Ask: r, AskedBy: profiles[r.AskedBy], AskedFor: askedFor, AnsweredBy: optional(r.AnsweredBy),
			WakeAgent: optional(r.WakeAgentID), WakeTriggerAuthor: optional(r.WakeTriggerAuthorID),
		}
	}
	return out, nil
}

// resolve looks profiles up and fills gaps (e.g. a deleted actor) with the bare id.
func (s *Service) resolve(ctx context.Context, ids []string) (map[string]auth.Profile, error) {
	profiles, err := s.Directory.Profiles(ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		if _, ok := profiles[id]; !ok {
			profiles[id] = auth.Profile{Kind: "system", ID: id, Handle: id, DisplayName: id}
		}
	}
	return profiles, nil
}

func toAsk(r store.Ask) domain.Ask {
	return domain.Ask{
		Exists: true, ID: r.ID, Kind: r.Kind, State: r.State, Options: r.Options, AskedFor: r.AskedFor, MessageID: r.MessageID,
		ThreadID: r.ThreadID, ExpiresAt: r.ExpiresAt,
	}
}

// ExpireDue expires every open ask whose deadline has passed, as the hub itself, and returns how many it expired.
func (s *Service) ExpireDue(ctx context.Context) (int, error) {
	now := s.Clock.Now()
	ids, err := s.q.DueAsks(ctx, store.DueAsksParams{Now: now, MaxRows: 100})
	if err != nil {
		return 0, err
	}
	expired := 0
	for _, id := range ids {
		ok, err := s.expireAsk(ctx, id, now)
		if err != nil {
			return expired, fmt.Errorf("expire %s: %w", id, err)
		}
		if ok {
			expired++
		}
	}
	// Scope requests whose turn is over, or whose grant ended (#277).
	ended, err := s.expireScopes(ctx)
	return expired + ended, err
}

// expireAsk expires one due ask as the hub itself, through its kind's resolution; false when it was not open.
func (s *Service) expireAsk(ctx context.Context, id string, now time.Time) (bool, error) {
	view, err := s.askView(ctx, id)
	if err != nil {
		return false, err
	}
	res, err := s.resolutionOf(ctx, view, answering{actor: auth.Actor{ID: eventstore.SystemActor}, now: now})
	if err != nil {
		return false, err
	}
	if err := res.PrepareExpiry(ctx); err != nil {
		return false, err
	}
	cmd := eventstore.Command{ActorID: eventstore.SystemActor, Operation: "expire_ask"}
	out, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[bool], error) {
		row, err := store.New(tx).LockAsk(ctx, id)
		if err != nil {
			return eventstore.Decision[bool]{}, err
		}
		var out []eventstore.NewEvent
		for _, e := range domain.Expire(toAsk(row), now) {
			out = append(out, askEvent(row.ID, row.Scope, e))
		}
		if len(out) == 0 {
			return eventstore.Decision[bool]{}, nil
		}
		facts := approvalFacts(view, row)
		facts.State = domain.StateExpired
		updated, err := s.updateCard(ctx, tx, row.MessageID, facts)
		if err != nil {
			return eventstore.Decision[bool]{}, err
		}
		kind, err := res.Expired(ctx, tx, row)
		if err != nil {
			return eventstore.Decision[bool]{}, err
		}
		return eventstore.Decision[bool]{Events: append(append(out, updated...), kind...), Result: true}, nil
	})
	return out.Result, err
}

// RunExpiry expires due asks every interval until ctx is cancelled.
func (s *Service) RunExpiry(ctx context.Context, interval time.Duration, logger *slog.Logger) {
	sweeper.Every(ctx, interval, func(ctx context.Context) {
		if _, err := s.ExpireDue(ctx); err != nil && ctx.Err() == nil {
			logger.ErrorContext(ctx, "expiring asks failed", "error", err)
		}
	})
}

// TxAsks answers the inbox policy's question about asks through the command's transaction. It has no state, so it
// can be wired before the event store exists.
type TxAsks struct {
	Clock kernel.Clock // nil: the system clock
}

var _ inboxapp.Asks = TxAsks{}

// AskedFor implements inboxapp.Asks.
func (TxAsks) AskedFor(ctx context.Context, tx pgx.Tx, messageID string) ([]string, error) {
	ids, err := store.New(tx).AskedForMessage(ctx, messageID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return ids, err
}

// AgentLimits reads an agent's loop guard limits from its policy through the command's transaction (#95); it
// implements messagingapp.Limits.
func (TxAsks) AgentLimits(ctx context.Context, tx pgx.Tx, agentID string) (maxAgentHops, agentThreadBudget int, err error) {
	row, err := store.New(tx).PolicyOf(ctx, agentID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.DefaultMaxAgentHops, domain.DefaultAgentThreadBudget, nil
	}
	if err != nil {
		return 0, 0, err
	}
	return int(row.MaxAgentHops), int(row.AgentThreadBudget), nil
}

var _ messagingapp.Limits = TxAsks{}

// isUniqueRace reports a lost race on a unique read-model column: the other request's row is there now.
func isUniqueRace(err error) bool { return db.IsUniqueViolation(err) }

// ownersOf says whom the personal agents among profiles act for, the people an agent counts as when the direct
// conversation of an ask is resolved (messagingapp.TxThreads.PostDirectAs, ADR-0008, #833).
func ownersOf(profiles map[string]auth.Profile) map[string]string {
	owners := map[string]string{}
	for id, p := range profiles {
		if p.OnBehalfOf != nil {
			owners[id] = p.OnBehalfOf.ID
		}
	}
	return owners
}
