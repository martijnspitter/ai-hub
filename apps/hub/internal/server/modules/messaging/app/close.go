package app

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/sweeper"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Closing and archiving threads (#287). The domain rules are in domain/close.go; this is the use cases, the policy
// that reopens a thread when a message arrives, and the two timers the server runs. The timers coordinate only
// (ADR-0006): they change what the hub shows, and run nothing.

// OpenWork tells which of the threads have something open in them: a live session, an open ask or handoff.
// Those modules implement it (their ThreadsWithOpenWork); the server wires them. db is a transaction or the pool.
type OpenWork func(ctx context.Context, db store.DBTX, threadIDs []string) ([]string, error)

// WithOpenWork adds a module's answer to what is open in a thread: it keeps the thread from closing by the quiet rule,
// and takes away the suggestion to close it.
func WithOpenWork(w ...OpenWork) Option {
	return func(s *Service) { s.openWork = append(s.openWork, w...) }
}

// WithClock sets the clock the timers read (tests move it).
func WithClock(c kernel.Clock) Option { return func(s *Service) { s.clock = c } }

// openIn returns the threads among threadIDs with something open in them.
func (s *Service) openIn(ctx context.Context, db store.DBTX, threadIDs []string) (map[string]bool, error) {
	open := map[string]bool{}
	if len(threadIDs) == 0 {
		return open, nil
	}
	for _, w := range s.openWork {
		ids, err := w(ctx, db, threadIDs)
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			open[id] = true
		}
	}
	return open, nil
}

// markNothingOpen sets NothingOpen on the views: the derived suggestion to close. Only open threads are asked about.
func (s *Service) markNothingOpen(ctx context.Context, views []ThreadView) error {
	var ids []string
	for _, v := range views {
		if v.Thread.State == domain.ThreadOpen {
			ids = append(ids, v.Thread.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	open, err := s.openIn(ctx, s.db, ids)
	if err != nil {
		return err
	}
	for i := range views {
		views[i].NothingOpen = domain.NothingOpen(views[i].Thread.State, open[views[i].Thread.ID])
	}
	return nil
}

// toThread is what decisions about a thread's state need to know.
func toThread(t store.Thread) domain.Thread {
	th := domain.Thread{Exists: true, ID: t.ID, SpaceID: t.SpaceID, State: t.State, LastActivityAt: t.LastActivityAt}
	if t.ClosedAt != nil {
		th.ClosedAt = *t.ClosedAt
	}
	if t.ReopenedAt != nil {
		th.ReopenedAt = *t.ReopenedAt
	}
	return th
}

// CloseThread closes the thread that ref (any message in it) belongs to. Anyone who can see the thread may: closing is
// about relevance, not privacy (ADR-0007). Closing a closed thread changes nothing. An agent token only acts in turns its
// owner started: the operation says so (x-session-scope: agent). onOpenAsks (domain.OpenAsksKeep, Refuse or Cancel;
// empty is keep) says what happens to an ask still open for the closer in it (#545). The closer's inbox items for the
// thread are settled in the same write, by the inbox policy.
func (s *Service) CloseThread(ctx context.Context, a auth.Actor, idemKey, ref, onOpenAsks string) (ThreadView, error) {
	return s.changeState(ctx, a, "close_thread", idemKey, ref, onOpenAsks, domain.CloseThread)
}

// ArchiveThread archives the thread from any state (#545): an open one is closed first, as CloseThread does.
func (s *Service) ArchiveThread(ctx context.Context, a auth.Actor, idemKey, ref, onOpenAsks string) (ThreadView, error) {
	return s.changeState(ctx, a, "archive_thread", idemKey, ref, onOpenAsks, domain.ArchiveThread)
}

// ReopenThread opens a closed or archived thread again; reopening an open one changes nothing.
func (s *Service) ReopenThread(ctx context.Context, a auth.Actor, idemKey, ref string) (ThreadView, error) {
	return s.changeState(ctx, a, "reopen_thread", idemKey, ref, "",
		func(t domain.Thread, actorID string, _ []domain.OpenAsk, _ string) ([]kernel.Event, error) {
			return domain.ReopenThread(t, actorID)
		})
}

func (s *Service) changeState(ctx context.Context, a auth.Actor, op, idemKey, ref, onOpenAsks string,
	decide func(t domain.Thread, actorID string, openAsks []domain.OpenAsk, onOpenAsks string) ([]kernel.Event, error),
) (ThreadView, error) {
	if onOpenAsks == "" {
		onOpenAsks = domain.OpenAsksKeep
	}
	unit, err := s.unit(ctx, a)
	if err != nil {
		return ThreadView{}, err
	}
	threadID := ""
	_, err = eventstore.Execute(ctx, s.events, s.withSession(ctx, a, ref, a.Command(op, idemKey, eventstore.HashRequest(ref, onOpenAsks))),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			th, sp, err := threadFor(ctx, store.New(tx), ref, unit)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			threadID = th.ID
			asks, err := s.openAsksFor(ctx, tx, th, a.ID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := decide(th, a.ID, asks, onOpenAsks)
			return decision(scopeOf(sp), events, err, th.ID)
		})
	if err != nil {
		return ThreadView{}, err
	}
	p, err := s.ReadThread(ctx, a, threadID, ThreadRead{Limit: 1})
	return p.Thread, err
}

// openAsksFor is what is still open for the actor in a thread they can see and that is open (a closed one is not closed
// again): asked about before the thread closes. The asks are locked until the command commits.
func (s *Service) openAsksFor(ctx context.Context, tx pgx.Tx, th domain.Thread, actorID string) ([]domain.OpenAsk, error) {
	if s.openAsks == nil || !th.Exists || th.State != domain.ThreadOpen {
		return nil, nil
	}
	asks, err := s.openAsks.OpenAsksFor(ctx, tx, th.ID, actorID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.OpenAsk, len(asks))
	for i, a := range asks {
		out[i] = domain.OpenAsk{ID: a.ID, Question: a.Question}
	}
	return out, nil
}

// threadFor reads the thread that ref (any message in it) belongs to, with its space, as the actor's unit sees it: a
// thread in a direct conversation or swarm channel the unit can't see doesn't exist for them.
func threadFor(ctx context.Context, q *store.Queries, ref string, unit []string) (domain.Thread, store.Space, error) {
	m, err := q.MessageByID(ctx, ref)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Thread{}, store.Space{}, domain.ErrThreadNotFound
	}
	if err != nil {
		return domain.Thread{}, store.Space{}, err
	}
	t, err := q.ThreadState(ctx, m.ThreadID)
	if err != nil {
		return domain.Thread{}, store.Space{}, err
	}
	sp, err := q.SpaceByID(ctx, t.SpaceID)
	if err != nil {
		return domain.Thread{}, store.Space{}, err
	}
	th := toThread(t)
	switch sp.Kind {
	case kindDirect:
		d, err := directState(ctx, q, sp)
		if err != nil {
			return domain.Thread{}, store.Space{}, err
		}
		th.Exists = d.VisibleTo(unit)
	case kindSwarm:
		th.Exists = swarmOf(sp).VisibleTo(unit)
	}
	return th, sp, nil
}

// ReopenPolicy reopens a closed or archived thread when a message is posted in it (in the message's transaction): the
// thread.reopened (and thread.unarchived) events come right after the message.
type ReopenPolicy struct{}

var _ eventstore.Policy = ReopenPolicy{}

// Name implements eventstore.Policy.
func (ReopenPolicy) Name() string { return "messaging.reopen_thread" }

// React implements eventstore.Policy.
func (ReopenPolicy) React(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) ([]eventstore.NewEvent, error) {
	if e.Type != domain.TypeMessagePosted {
		return nil, nil
	}
	var ev domain.MessagePosted
	if err := e.Decode(&ev); err != nil {
		return nil, err
	}
	if ev.ThreadID == ev.MessageID { // the message that starts a thread
		return nil, nil
	}
	if slices.ContainsFunc(ev.Cards, func(c cards.Card) bool { return c.Key() == "external_event@1" }) {
		return nil, nil // an event line of a linked pull request or issue (#423) is news, not someone coming back to the thread
	}
	q := store.New(tx)
	t, err := q.ThreadState(ctx, ev.ThreadID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	events := domain.ReopenedBy(toThread(t), ev.AuthorID, ev.MessageID)
	if len(events) == 0 {
		return nil, nil
	}
	sp, err := q.SpaceByID(ctx, t.SpaceID)
	if err != nil {
		return nil, err
	}
	return toEvents(scopeOf(sp), events), nil
}

// timerBatch is how many threads one run of a timer changes at most; the next run takes the rest.
const timerBatch = 100

// CloseQuiet is the quiet rule (#287): it closes the open threads nobody wrote in for limit and that have nothing open
// in them, with reason inactive, and returns how many. Each is decided again with the log held still
// (eventstore.LockAppends), so a thread that got a message or a session since the timer looked is left alone.
func (s *Service) CloseQuiet(ctx context.Context, limit time.Duration) (int, error) {
	if limit <= 0 {
		return 0, nil
	}
	ids, err := s.q.QuietThreads(ctx, store.QuietThreadsParams{Cutoff: s.clock.Now().Add(-limit), MaxRows: timerBatch})
	if err != nil {
		return 0, err
	}
	return s.runTimer(ctx, "close_quiet_thread", ids, func(ctx context.Context, tx pgx.Tx, th domain.Thread) ([]kernel.Event, error) {
		open, err := s.openIn(ctx, tx, []string{th.ID})
		if err != nil {
			return nil, err
		}
		return domain.CloseIfQuiet(th, open[th.ID], limit, s.clock.Now()), nil
	})
}

// ArchiveClosed archives the threads that have been closed for after, and returns how many.
func (s *Service) ArchiveClosed(ctx context.Context, after time.Duration) (int, error) {
	if after <= 0 {
		return 0, nil
	}
	ids, err := s.q.ThreadsClosedBefore(ctx, store.ThreadsClosedBeforeParams{Cutoff: s.clock.Now().Add(-after), MaxRows: timerBatch})
	if err != nil {
		return 0, err
	}
	return s.runTimer(ctx, "archive_closed_thread", ids, func(_ context.Context, _ pgx.Tx, th domain.Thread) ([]kernel.Event, error) {
		return domain.ArchiveIfDue(th, after, s.clock.Now()), nil
	})
}

func (s *Service) runTimer(ctx context.Context, op string, ids []string,
	decide func(context.Context, pgx.Tx, domain.Thread) ([]kernel.Event, error),
) (int, error) {
	n := 0
	for _, id := range ids {
		out, err := eventstore.Execute(ctx, s.events, eventstore.Command{ActorID: eventstore.SystemActor, Operation: op},
			func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[int], error) {
				if err := eventstore.LockAppends(ctx, tx); err != nil {
					return eventstore.Decision[int]{}, err
				}
				q := store.New(tx)
				t, err := q.ThreadState(ctx, id)
				if errors.Is(err, pgx.ErrNoRows) {
					return eventstore.Decision[int]{}, nil
				}
				if err != nil {
					return eventstore.Decision[int]{}, err
				}
				sp, err := q.SpaceByID(ctx, t.SpaceID)
				if err != nil {
					return eventstore.Decision[int]{}, err
				}
				events, err := decide(ctx, tx, toThread(t))
				if err != nil {
					return eventstore.Decision[int]{}, err
				}
				return eventstore.Decision[int]{Events: toEvents(scopeOf(sp), events), Result: len(events)}, nil
			})
		if err != nil {
			return n, err
		}
		n += out.Result
	}
	return n, nil
}

// RunThreadTimers closes quiet threads and archives closed ones now and every interval until ctx is cancelled. A limit
// of 0 turns that timer off.
func (s *Service) RunThreadTimers(ctx context.Context, inactiveClose, archiveAfter, interval time.Duration, logger *slog.Logger) {
	sweeper.Every(ctx, interval, func(ctx context.Context) {
		if n, err := s.CloseQuiet(ctx, inactiveClose); err != nil && ctx.Err() == nil {
			logger.ErrorContext(ctx, "closing quiet threads failed", "error", err)
		} else if n > 0 {
			logger.InfoContext(ctx, "closed quiet threads", "count", n, "quiet_for", inactiveClose.String())
		}
		if n, err := s.ArchiveClosed(ctx, archiveAfter); err != nil && ctx.Err() == nil {
			logger.ErrorContext(ctx, "archiving closed threads failed", "error", err)
		} else if n > 0 {
			logger.InfoContext(ctx, "archived closed threads", "count", n, "closed_for", archiveAfter.String())
		}
	})
}
