package store

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	messagingevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/events"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/overview/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Projector keeps thread_overviews and thread_overview_updates in step with the log (in the command's transaction).
//
// Two things change an Overview: thread.overview_updated, and a deprecated status@1 card an agent posted in a message
// before the Overview existed, which counts as an update by the message's author (domain.Legacy): the upcaster of
// those historical cards, so a rebuild gives the Overview of threads whose agents kept a status card. Since then
// messaging takes an agent's status card out of the message and records thread.overview_updated instead
// (messaging.StatusCards), so a card is never read twice, and deleting its message doesn't touch the Overview.
type Projector struct{ router *eventstore.Router[*Queries] }

var _ eventstore.Projector = Projector{}

// Name implements eventstore.Projector.
func (Projector) Name() string { return "overview" }

// NewProjector registers one handler per event type it projects.
func NewProjector() Projector {
	r := eventstore.NewRouter(func(tx pgx.Tx) *Queries { return New(tx) })
	eventstore.On(r, domain.TypeOverviewUpdated, onOverviewUpdated)
	eventstore.On(r, messagingevents.TypeMessagePosted, func(ctx context.Context, q *Queries, e eventstore.Recorded, ev messagingevents.MessagePosted) error {
		return legacyCards(ctx, q, e, ev.ThreadID, ev.Cards)
	})
	eventstore.On(r, messagingevents.TypeMessageEdited, func(ctx context.Context, q *Queries, e eventstore.Recorded, ev messagingevents.MessageEdited) error {
		return legacyCards(ctx, q, e, ev.ThreadID, ev.Cards)
	})
	eventstore.On(r, messagingevents.TypeMessageCardUpdated, func(ctx context.Context, q *Queries, e eventstore.Recorded, ev messagingevents.MessageCardUpdated) error {
		return legacyCards(ctx, q, e, ev.ThreadID, ev.Cards)
	})
	return Projector{router: r}
}

// Project implements eventstore.Projector.
func (p Projector) Project(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) error {
	return p.router.Project(ctx, tx, e)
}

// Types lists the event types it handles (pinned by a test).
func (p Projector) Types() []string { return p.router.Types() }

// Reset implements eventstore.Projector.
func (Projector) Reset(ctx context.Context, tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, `DELETE FROM thread_overview_updates`); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `DELETE FROM thread_overviews`)
	return err
}

// Projectors is everything this module projects.
func Projectors() []eventstore.Projector { return []eventstore.Projector{NewProjector()} }

func onOverviewUpdated(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.OverviewUpdated) error {
	cur, err := Current(ctx, q, ev.ThreadID)
	if err != nil {
		return err
	}
	return write(ctx, q, domain.Apply(cur, ev), ev, e)
}

// A thread.overview_updated event's own updated_by says who changed it, as for the status@1 cards an agent posted
// (messaging hands those to the Overview as such events, in the message's own transaction).

// legacyCards reads each status@1 card of a message as an update by the message's author, when that is an agent: only
// agents update an Overview, so a person's card is a plain card now (ADR-0027, #548). A message that was deleted has
// blank cards (redaction), so it changes nothing.
func legacyCards(ctx context.Context, q *Queries, e eventstore.Recorded, threadID string, cs []cards.Card) error {
	if !kernel.HasPrefix(e.ActorID, "agt") {
		return nil
	}
	for _, c := range cs {
		if c.Key() != "status@1" {
			continue
		}
		var card cards.StatusV1
		if json.Unmarshal(c.Data, &card) != nil {
			continue
		}
		cur, err := Current(ctx, q, threadID)
		if err != nil {
			return err
		}
		for _, ev := range domain.Legacy(cur, threadID, card, e.ActorID) {
			u := ev.(domain.OverviewUpdated)
			if err := write(ctx, q, domain.Apply(cur, u), u, e); err != nil {
				return err
			}
		}
	}
	return nil
}

// LockThread serialises the changes to the Overview of a thread until the transaction ends, the first one too.
func LockThread(ctx context.Context, q *Queries, threadID string) error {
	return q.LockThreadOverview(ctx, threadID)
}

// Current is the stored Overview of a thread; Version 0 when it has none.
func Current(ctx context.Context, q *Queries, threadID string) (domain.Overview, error) {
	row, err := q.GetOverview(ctx, threadID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Overview{ThreadID: threadID}, nil
		}
		return domain.Overview{}, err
	}
	return FromRow(row)
}

// FromRow decodes a stored Overview.
func FromRow(row ThreadOverview) (domain.Overview, error) {
	o := domain.Overview{ThreadID: row.ThreadID, Version: int(row.Version), Status: row.Status, Goal: row.Goal}
	for _, f := range []struct {
		raw []byte
		to  any
	}{{row.Decisions, &o.Decisions}, {row.OpenPoints, &o.OpenPoints}, {row.Steps, &o.Steps}} {
		if err := json.Unmarshal(f.raw, f.to); err != nil {
			return domain.Overview{}, err
		}
	}
	return o, nil
}

func write(ctx context.Context, q *Queries, next domain.Overview, ev domain.OverviewUpdated, e eventstore.Recorded) error {
	enc := func(v any) []byte {
		b, err := json.Marshal(v)
		if err != nil {
			panic(kernel.Invalid("encode", err.Error(), "")) // plain structs: cannot happen
		}
		return b
	}
	list := func(v any, empty bool) []byte {
		if empty {
			return []byte("[]")
		}
		return enc(v)
	}
	if err := q.UpsertOverview(ctx, UpsertOverviewParams{
		ThreadID: next.ThreadID, Version: int32(next.Version), Status: next.Status, Goal: next.Goal,
		Decisions: list(next.Decisions, len(next.Decisions) == 0), OpenPoints: list(next.OpenPoints, len(next.OpenPoints) == 0),
		Steps: list(next.Steps, len(next.Steps) == 0), UpdatedAt: e.OccurredAt, UpdatedBy: ev.UpdatedBy,
	}); err != nil {
		return err
	}
	return q.InsertOverviewUpdate(ctx, InsertOverviewUpdateParams{
		ThreadID: next.ThreadID, Version: int32(ev.Version), At: e.OccurredAt, ActorID: ev.UpdatedBy,
		Fields: domain.Change{Status: ev.Status, Goal: ev.Goal, Decisions: ev.Decisions, OpenPoints: ev.OpenPoints, Steps: ev.Steps}.Fields(),
		Status: ev.Status, Goal: ev.Goal,
	})
}
