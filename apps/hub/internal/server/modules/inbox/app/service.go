// Package app implements the inbox use cases: listing an actor's items, handing out the next one (long-poll),
// and moving items along (ack, done, dismiss). The Policy creates items for posted messages.
package app

import (
	"context"
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// recheck is how often a waiting Next looks again without a commit notification, in case one was lost.
const recheck = 10 * time.Second

// Service is the inbox module's application service.
type Service struct {
	events    *eventstore.Store
	q         *store.Queries
	directory auth.Directory
	wake      *eventstore.Listener
	clock     kernel.Clock
	routed    ThreadsOfOtherRunners
	byRepo    ThreadsForOtherRunners
	threads   ThreadReads
	waiters   func(delta int)
}

// ThreadReads is what marking a thread read needs from messaging, which implements it.
type ThreadReads struct {
	// ThreadID resolves a message id to its thread's id; a thread the actor can't see is not found (ADR-0007).
	ThreadID func(ctx context.Context, a auth.Actor, ref string) (string, error)
	// ChannelID resolves a channel's id or name to its space id (#295); an unknown channel is not found.
	ChannelID func(ctx context.Context, a auth.Actor, ref string) (string, error)
	// MessageSeqs says where in the event log each message of the thread was posted, by message id, read through tx.
	MessageSeqs func(ctx context.Context, tx pgx.Tx, threadID string) (map[string]int64, error)
}

// ThreadsOfOtherRunners lists the agent's threads that belong to another connected runner than runnerID: their
// open session runs on its machine. The sessions module implements it (routing between runners, #139).
type ThreadsOfOtherRunners func(ctx context.Context, agentID, runnerID string) ([]string, error)

// ThreadsForOtherRunners lists, of the threads, those that another connected runner of the agent should take than
// runnerID, because it has their repo and runnerID doesn't (#291). The sessions module implements it.
type ThreadsForOtherRunners func(ctx context.Context, agentID, runnerID string, threadIDs []string) ([]string, error)

// WithThreadsForOtherRunners lets Next route new threads between an agent's runners by their repo.
func WithThreadsForOtherRunners(routed ThreadsForOtherRunners) Option {
	return func(s *Service) { s.byRepo = routed }
}

// Option configures the service.
type Option func(*Service)

// WithThreadsOfOtherRunners lets Next route threads between an agent's runners; without it, any runner gets any item.
func WithThreadsOfOtherRunners(routed ThreadsOfOtherRunners) Option {
	return func(s *Service) { s.routed = routed }
}

// WithWaiters reports +1 when a Next call starts waiting for an item (long poll) and -1 when it returns (metrics).
func WithWaiters(w func(delta int)) Option {
	return func(s *Service) { s.waiters = w }
}

// WithThreadReads lets MarkThreadRead see which threads the actor can see and when their messages were posted.
func WithThreadReads(t ThreadReads) Option {
	return func(s *Service) { s.threads = t }
}

// New creates the service. directory resolves recipients and units (identity); wake wakes waiting Next calls
// when events are committed; clock says when delivery leases expire (nil: the system clock).
func New(events *eventstore.Store, pool *pgxpool.Pool, directory auth.Directory, wake *eventstore.Listener, clock kernel.Clock, opts ...Option) *Service {
	if clock == nil {
		clock = kernel.SystemClock{}
	}
	svc := &Service{events: events, q: store.New(pool), directory: directory, wake: wake, clock: clock}
	for _, opt := range opts {
		opt(svc)
	}
	return svc
}

// ItemView is an inbox item with its recipient resolved.
type ItemView struct {
	Item      store.InboxItem
	Recipient auth.Profile
}

// Filter narrows which items Next hands out. Empty fields match everything.
type Filter struct {
	Kind     string // one of domain.Kinds
	ThreadID string // the thread's root message id
}

func (f Filter) kind() *string     { return nonEmpty(f.Kind) }
func (f Filter) threadID() *string { return nonEmpty(f.ThreadID) }

func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

var (
	errInvalidCursor = kernel.Invalid("invalid_cursor", "the cursor is not valid", "Pass next_cursor from the previous page unchanged.")
	errInvalidState  = kernel.Invalid("invalid_inbox_state", "unknown inbox item state",
		"Use pending, delivered, acked, done or dismissed.")
	errInvalidKind = kernel.Invalid("invalid_inbox_kind", "unknown inbox item kind", "Use mention, dm, reply, ask, follow, confused or scheduled_message_failed.")
)

// CanSeeScope reports whether a may see events with an "actor:<id>" scope: those of a's own unit, so a person
// sees their agent's inbox and the other way round (ADR-0005). It says no to every other scope; the event stream
// combines it with the other modules' hooks.
func (s *Service) CanSeeScope(ctx context.Context, a auth.Actor, scope string) (bool, error) {
	id, ok := strings.CutPrefix(scope, "actor:")
	if !ok {
		return false, nil
	}
	unit, err := s.directory.Unit(ctx, a.ID)
	if err != nil {
		return false, err
	}
	return slices.Contains(unit, id), nil
}

// List returns the actor's items in any of states (open items when empty), newest first. The cursor is a seq.
func (s *Service) List(ctx context.Context, a auth.Actor, states []string, after string, limit int) ([]ItemView, string, error) {
	if len(states) == 0 {
		states = domain.OpenStates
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
	rows, err := s.q.ListItems(ctx, store.ListItemsParams{RecipientID: a.ID, States: states, BeforeSeq: before, OnlyThreadIds: a.Session.OnlyThreads(), MaxRows: int32(limit + 1)})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = strconv.FormatInt(rows[len(rows)-1].Seq, 10)
	}
	views, err := s.views(ctx, a, rows)
	return views, next, err
}

// PendingCount is how many of the actor's items are pending.
func (s *Service) PendingCount(ctx context.Context, a auth.Actor) (int, error) {
	n, err := s.q.CountPending(ctx, a.ID)
	return int(n), err
}

// Item returns one of the actor's items; other actors' items don't exist for them.
func (s *Service) Item(ctx context.Context, a auth.Actor, id string) (ItemView, error) {
	row, err := s.q.ItemByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && (row.RecipientID != a.ID || outOfScope(a, row))) {
		return ItemView{}, domain.ErrItemNotFound
	}
	if err != nil {
		return ItemView{}, err
	}
	views, err := s.views(ctx, a, []store.InboxItem{row})
	if err != nil {
		return ItemView{}, err
	}
	return views[0], nil
}

// Next hands the actor's oldest deliverable item matching f to the caller and marks it delivered under a lease
// (domain.DeliveryLease), so no other poller gets it until the lease expires unacked. Deliverable: pending, or
// delivered with an expired lease. Without one it waits up to wait for one to arrive (or a lease to expire; it looks
// again every recheck), or until stop closes; ok is false when nothing arrived.
func (s *Service) Next(ctx context.Context, a auth.Actor, f Filter, wait time.Duration, stop <-chan struct{}) (view ItemView, ok bool, err error) {
	if f.Kind != "" && !slices.Contains(domain.Kinds, f.Kind) {
		return ItemView{}, false, errInvalidKind
	}
	if wait > 0 && s.waiters != nil {
		s.waiters(1)
		defer s.waiters(-1)
	}
	var wake <-chan struct{}
	if s.wake != nil {
		ch, unsubscribe := s.wake.Subscribe() // before the first look, so no commit goes unnoticed
		defer unsubscribe()
		wake = ch
	}
	deadline := time.NewTimer(wait)
	defer deadline.Stop()
	tick := time.NewTicker(recheck)
	defer tick.Stop()
	for {
		skip, err := s.otherRunnersThreads(ctx, a) // again on every look: runners may have connected or gone offline
		if err != nil {
			return ItemView{}, false, err
		}
		id, err := s.deliverNext(ctx, a, f, skip)
		if err != nil {
			return ItemView{}, false, err
		}
		if id != "" {
			view, err := s.Item(ctx, a, id)
			return view, err == nil, err
		}
		if wait <= 0 {
			return ItemView{}, false, nil
		}
		select {
		case <-wake:
		case <-tick.C:
		case <-deadline.C:
			return ItemView{}, false, nil
		case <-stop:
			return ItemView{}, false, nil
		case <-ctx.Done():
			return ItemView{}, false, nil
		}
	}
}

// otherRunnersThreads are the threads a runner's Next skips: those of the agent's other connected runners (#139).
// Requests with other tokens skip none.
func (s *Service) otherRunnersThreads(ctx context.Context, a auth.Actor) ([]string, error) {
	if a.RunnerID == "" || (s.routed == nil && s.byRepo == nil) {
		return []string{}, nil
	}
	var threads []string
	if s.routed != nil {
		var err error
		if threads, err = s.routed(ctx, a.ID, a.RunnerID); err != nil {
			return []string{}, err
		}
	}
	if s.byRepo != nil {
		pending, err := s.q.DeliverableThreads(ctx, store.DeliverableThreadsParams{RecipientID: a.ID, Now: s.clock.Now()})
		if err != nil {
			return []string{}, err
		}
		pending = slices.DeleteFunc(pending, func(id string) bool { return slices.Contains(threads, id) })
		more, err := s.byRepo(ctx, a.ID, a.RunnerID, pending)
		if err != nil {
			return []string{}, err
		}
		threads = append(threads, more...)
	}
	if threads == nil {
		threads = []string{}
	}
	return threads, nil
}

// deliverNext marks the oldest matching deliverable item not in skip delivered and returns its id, or "" when there
// is none.
func (s *Service) deliverNext(ctx context.Context, a auth.Actor, f Filter, skip []string) (string, error) {
	now := s.clock.Now()
	params := store.LockNextDeliverableParams{
		RecipientID: a.ID, Now: now, Kind: f.kind(), ExceptKind: exceptKind(a, f), ThreadID: f.threadID(), SkipThreadIds: skip, OnlyThreadIds: a.Session.OnlyThreads(),
	}
	out, err := eventstore.Execute(ctx, s.events, a.Command("next_inbox_item", "", ""),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			row, err := store.New(tx).LockNextDeliverable(ctx, params)
			if errors.Is(err, pgx.ErrNoRows) {
				return eventstore.Decision[string]{}, nil
			}
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.Deliver(toItem(row), a.ID, now)
			return decision(row, events, err)
		})
	return out.Result, err
}

// exceptKind is the kind next_inbox_item doesn't hand an agent unless it asks for it by kind: the notice that a scheduled
// message wasn't posted (#309) has no message to wake the agent for, so a poller that takes what comes (the daemon) never gets it.
// The agent reads it in its inbox list, or with kind=scheduled_message_failed.
func exceptKind(a auth.Actor, f Filter) *string {
	if f.Kind != "" || !kernel.HasPrefix(a.ID, "agt") {
		return nil
	}
	k := domain.KindScheduledMessageFailed
	return &k
}

// Ack marks one of the actor's items as taken.
func (s *Service) Ack(ctx context.Context, a auth.Actor, idemKey, id string) (ItemView, error) {
	return s.transition(ctx, a, "ack_inbox_item", idemKey, id, domain.Ack)
}

// Complete marks one of the actor's items as done.
func (s *Service) Complete(ctx context.Context, a auth.Actor, idemKey, id string) (ItemView, error) {
	return s.transition(ctx, a, "complete_inbox_item", idemKey, id, domain.Complete)
}

// Dismiss sets one of the actor's items aside.
func (s *Service) Dismiss(ctx context.Context, a auth.Actor, idemKey, id string) (ItemView, error) {
	return s.transition(ctx, a, "dismiss_inbox_item", idemKey, id, domain.Dismiss)
}

// SeenSeq is the seq of the last message in a thread (its id, not a ref) that the actor took in through their inbox:
// an item of theirs for it that they acknowledged or completed; 0 when none. It answers messaging's `since=me` (#285).
func (s *Service) SeenSeq(ctx context.Context, actorID, threadID string) (int64, error) {
	return s.q.SeenSeqInThread(ctx, store.SeenSeqInThreadParams{RecipientID: actorID, ThreadID: threadID})
}

// MarkThreadRead marks the actor's own open mention, dm and reply items for messages in the thread (any message id in
// it) posted at or before upToSeq done, and returns how many it completed and the seq of the last event it wrote (0
// when there was none). Asks stay open. Items of other actors are never touched. A thread the actor can't see is not
// found. A message posted after upToSeq keeps its item, so one that arrives as the thread is opened isn't swallowed.
func (s *Service) MarkThreadRead(ctx context.Context, a auth.Actor, idemKey, ref string, upToSeq int64) (completed int, seq int64, err error) {
	if s.threads.ThreadID == nil || s.threads.MessageSeqs == nil {
		return 0, 0, errors.New("inbox: marking threads read needs WithThreadReads")
	}
	threadID, err := s.threads.ThreadID(ctx, a, ref)
	if err != nil {
		return 0, 0, err
	}
	out, err := eventstore.Execute(ctx, s.events, a.Command("mark_thread_read", idemKey, eventstore.HashRequest(ref, upToSeq)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[int], error) {
			rows, err := store.New(tx).LockOpenItemsInThread(ctx, store.LockOpenItemsInThreadParams{RecipientID: a.ID, ThreadID: threadID})
			if err != nil || len(rows) == 0 {
				return eventstore.Decision[int]{}, err
			}
			seqs, err := s.threads.MessageSeqs(ctx, tx, threadID)
			if err != nil {
				return eventstore.Decision[int]{}, err
			}
			items := make([]domain.ReadItem, 0, len(rows))
			for _, r := range rows {
				if messageSeq, ok := seqs[r.MessageID]; ok {
					items = append(items, domain.ReadItem{Item: toItem(r), Kind: r.Kind, ThreadID: r.ThreadID, MessageSeq: messageSeq})
				}
			}
			events := domain.MarkThreadRead(items, a.ID, threadID, upToSeq)
			out := make([]eventstore.NewEvent, len(events))
			for i, e := range events {
				done := e.(domain.ItemDone)
				out[i] = itemEvent(done.ItemID, done.RecipientID, e)
			}
			return eventstore.Decision[int]{Events: out, Result: len(out)}, nil
		})
	return out.Result, out.LastSeq, err
}

func (s *Service) transition(ctx context.Context, a auth.Actor, op, idemKey, id string, decide func(domain.Item, string) ([]kernel.Event, error)) (ItemView, error) {
	_, err := eventstore.Execute(ctx, s.events, a.Command(op, idemKey, eventstore.HashRequest(id)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			// Lock the row before the append lock, the same order Next takes them in.
			row, err := store.New(tx).LockItem(ctx, id)
			if errors.Is(err, pgx.ErrNoRows) {
				return eventstore.Decision[string]{}, domain.ErrItemNotFound
			}
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			if outOfScope(a, row) {
				return eventstore.Decision[string]{}, domain.ErrItemNotFound
			}
			events, err := decide(toItem(row), a.ID)
			return decision(row, events, err)
		})
	if err != nil {
		return ItemView{}, err
	}
	return s.Item(ctx, a, id)
}

// outOfScope is whether a session token can't see the item: the inbox carries other threads' text, so a `thread` or
// `brief` token only gets the items of its own threads (ADR-0034 decision 6).
func outOfScope(a auth.Actor, row store.InboxItem) bool {
	return a.Session.Filtered() && !a.Session.InThreads(row.ThreadID)
}

func toItem(row store.InboxItem) domain.Item {
	it := domain.Item{Exists: true, ID: row.ID, RecipientID: row.RecipientID, State: row.State}
	if row.LeaseExpiresAt != nil {
		it.LeaseExpiresAt = *row.LeaseExpiresAt
	}
	return it
}

func decision(row store.InboxItem, events []kernel.Event, err error) (eventstore.Decision[string], error) {
	if err != nil {
		return eventstore.Decision[string]{}, err
	}
	out := make([]eventstore.NewEvent, len(events))
	for i, e := range events {
		out[i] = itemEvent(row.ID, row.RecipientID, e)
	}
	return eventstore.Decision[string]{Events: out, Result: row.ID}, nil
}

// views resolves the recipient, who is always the acting actor.
func (s *Service) views(ctx context.Context, a auth.Actor, rows []store.InboxItem) ([]ItemView, error) {
	profiles, err := s.directory.Profiles(ctx, []string{a.ID})
	if err != nil {
		return nil, err
	}
	recipient, ok := profiles[a.ID]
	if !ok {
		recipient = auth.Profile{Kind: "system", ID: a.ID, Handle: a.ID, DisplayName: a.ID}
	}
	out := make([]ItemView, len(rows))
	for i, r := range rows {
		out[i] = ItemView{Item: r, Recipient: recipient}
	}
	return out, nil
}

// TxItems reads inbox items through another module's command transaction (a wake request reads the item it is
// about). It has no state, so it can be wired before the event store exists.
type TxItems struct{}

// ItemRef is an inbox item as other modules see it.
type ItemRef struct {
	ID          string
	RecipientID string
	Kind        string
	MessageID   string
	ThreadID    string
	SpaceID     string
}

// Item returns the item with this id; ok is false when there is none.
func (TxItems) Item(ctx context.Context, tx pgx.Tx, id string) (ref ItemRef, ok bool, err error) {
	row, err := store.New(tx).ItemByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ItemRef{}, false, nil
	}
	if err != nil {
		return ItemRef{}, false, err
	}
	return ItemRef{
		ID: row.ID, RecipientID: row.RecipientID, Kind: row.Kind, MessageID: row.MessageID, ThreadID: row.ThreadID, SpaceID: row.SpaceID,
	}, true, nil
}
