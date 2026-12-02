package app

import (
	"context"
	"errors"
	"slices"

	"github.com/martijnspitter/ai-hub/internal/cards"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/internal/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/internal/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/internal/platform/eventstore"
	"github.com/martijnspitter/ai-hub/internal/platform/kernel"
)

// Placed is a message that another module's command posts (an ask's question or answer, a notice from the hub):
// where it goes, and the events that post it, for that command to append with its own.
type Placed struct {
	MessageID string
	ThreadID  string
	SpaceID   string
	Scope     string // who may see the space's events: "org" for a channel, "space:<id>" for a direct conversation
	Events    []eventstore.NewEvent
}

// ReplyAs posts body by actorID (whose unit is unit) as a reply in the thread of ref (any message in it), with the
// rules of reply_to_thread, through another module's command transaction.
// Its hop counts the agent messages that end the thread (#95); asks are for people, so the loop guard's limits don't
// apply.
func (TxThreads) ReplyAs(ctx context.Context, tx pgx.Tx, actorID string, unit []string, ref, messageID, body string, mentions []string) (Placed, error) {
	q := store.New(tx)
	hop := func(threadID string) (int, error) {
		trailing, _, err := threadLoad(ctx, q, threadID)
		return domain.Hop(actorID, trailing, -1), err
	}
	return replyAs(ctx, q, actorID, unit, ref, messageID, body, nil, mentions, hop)
}

// replyAs posts a reply; hop gives the reply's hop for its thread, or refuses it (the loop guard).
func replyAs(ctx context.Context, q *store.Queries, actorID string, unit []string, ref, messageID, body string, attached []cards.Card, mentions []string,
	hop func(threadID string) (int, error),
) (Placed, error) {
	m, err := q.MessageByID(ctx, ref)
	if errors.Is(err, pgx.ErrNoRows) {
		return Placed{}, domain.ErrThreadNotFound
	}
	if err != nil {
		return Placed{}, err
	}
	sp, err := q.SpaceByID(ctx, m.SpaceID)
	if err != nil {
		return Placed{}, err
	}
	var events []kernel.Event
	if sp.Kind == kindDirect {
		d, err := directState(ctx, q, sp)
		if err != nil {
			return Placed{}, err
		}
		if !d.VisibleTo(unit) {
			return Placed{}, domain.ErrThreadNotFound
		}
		n, err := hop(m.ThreadID)
		if err != nil {
			return Placed{}, err
		}
		events, err = domain.ReplyDirect(d, unit, m.ThreadID, actorID, messageID, body, attached, mentions, n)
		if err != nil {
			return Placed{}, err
		}
	} else {
		c, err := channelState(ctx, q, sp, actorID)
		if err != nil {
			return Placed{}, err
		}
		n, err := hop(m.ThreadID)
		if err != nil {
			return Placed{}, err
		}
		if events, err = domain.Reply(c, m.ThreadID, actorID, messageID, body, attached, mentions, n); err != nil {
			return Placed{}, err
		}
	}
	scope := scopeOf(sp)
	return Placed{MessageID: messageID, ThreadID: m.ThreadID, SpaceID: sp.ID, Scope: scope, Events: toEvents(scope, events)}, nil
}

// PostDirectAs starts a thread by actorID in the direct conversation between actorID and others, through another
// module's command transaction. Without such a conversation it starts one, with the id newSpaceID.
func (TxThreads) PostDirectAs(ctx context.Context, tx pgx.Tx, actorID string, others []string, newSpaceID, messageID, body string, mentions []string) (Placed, error) {
	q := store.New(tx)
	participants := []string{actorID}
	for _, id := range others {
		if !slices.Contains(participants, id) {
			participants = append(participants, id)
		}
	}
	slices.Sort(participants)
	d := domain.Direct{Exists: true, ID: newSpaceID, Participants: participants}
	var events []kernel.Event
	found, err := q.DirectWithParticipants(ctx, store.DirectWithParticipantsParams{MemberID: actorID, Participants: participants})
	switch {
	case err == nil:
		d.ID = found
	case errors.Is(err, pgx.ErrNoRows):
		if events, err = domain.StartDirect(domain.Direct{}, newSpaceID, actorID, participants); err != nil {
			return Placed{}, err
		}
	default:
		return Placed{}, err
	}
	posted, err := domain.PostDirect(d, []string{actorID}, actorID, messageID, body, nil, mentions, domain.Hop(actorID, 0, -1))
	if err != nil {
		return Placed{}, err
	}
	scope := "space:" + d.ID
	return Placed{MessageID: messageID, ThreadID: messageID, SpaceID: d.ID, Scope: scope, Events: toEvents(scope, append(events, posted...))}, nil
}

// PostNotice posts body as the hub itself in threadID, e.g. to tell someone their message won't wake an agent.
// It reaches only the actors it mentions (the inbox's rule for notices).
func (TxThreads) PostNotice(ctx context.Context, tx pgx.Tx, threadID, messageID, body string, mentions []string) (Placed, error) {
	q := store.New(tx)
	m, err := q.MessageByID(ctx, threadID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Placed{}, domain.ErrThreadNotFound
	}
	if err != nil {
		return Placed{}, err
	}
	sp, err := q.SpaceByID(ctx, m.SpaceID)
	if err != nil {
		return Placed{}, err
	}
	events, err := domain.PostNotice(eventstore.SystemActor, sp.ID, m.ThreadID, messageID, body, mentions)
	if err != nil {
		return Placed{}, err
	}
	scope := scopeOf(sp)
	return Placed{MessageID: messageID, ThreadID: m.ThreadID, SpaceID: sp.ID, Scope: scope, Events: toEvents(scope, events)}, nil
}

// MessageAuthor returns who wrote a message, read through tx; ok is false for unknown messages.
func (TxThreads) MessageAuthor(ctx context.Context, tx pgx.Tx, messageID string) (authorID string, ok bool, err error) {
	m, err := store.New(tx).MessageByID(ctx, messageID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return m.AuthorID, true, nil
}
