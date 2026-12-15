package app

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
)

// TxThreads answers questions about spaces and threads through a transaction, for in-transaction policies (the
// inbox's). It has no state, so it can be wired before the event store exists.
type TxThreads struct{}

// DirectParticipants returns the participants of a direct conversation, or nil for a channel, read through tx.
func (TxThreads) DirectParticipants(ctx context.Context, tx pgx.Tx, spaceID string) ([]string, error) {
	q := store.New(tx)
	sp, err := q.SpaceByID(ctx, spaceID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && sp.Kind != kindDirect) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d, err := directState(ctx, q, sp)
	return d.Participants, err
}

// ThreadAuthors returns everyone who has posted in the thread, in order of their first message, read through tx.
func (TxThreads) ThreadAuthors(ctx context.Context, tx pgx.Tx, threadID string) ([]string, error) {
	return store.New(tx).ThreadAuthors(ctx, threadID)
}

// ScheduledMessage returns who wrote the scheduled message and the space it goes to (#309), read through tx, or "" for an unknown
// one: how the inbox tells a scheduled message's author that it was not posted.
func (TxThreads) ScheduledMessage(ctx context.Context, tx pgx.Tx, id string) (authorID, spaceID string, err error) {
	row, err := store.New(tx).ScheduledByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", nil
	}
	return row.AuthorID, row.SpaceID, err
}

// WorkAgents returns the agents that posted in the thread from a work-mode session, read through tx: the agents whose branch is
// agent/<the thread's suffix> (#424).
func (TxThreads) WorkAgents(ctx context.Context, tx pgx.Tx, threadID string) ([]string, error) {
	return store.New(tx).WorkAgentsOfThread(ctx, threadID)
}

// HasCardChange reports whether a message carries a card of cardType whose change is one of changes, read through tx: how a
// module knows one of the hub's own entries by what it says (e.g. connections' CI entries).
func (TxThreads) HasCardChange(ctx context.Context, tx pgx.Tx, messageID, cardType string, changes []string) (bool, error) {
	return store.New(tx).MessageHasCardChange(ctx, store.MessageHasCardChangeParams{MessageID: messageID, CardType: cardType, Changes: changes})
}

// MessageSeqs returns where in the event log each message of the thread was posted, by message id, read through tx.
func (TxThreads) MessageSeqs(ctx context.Context, tx pgx.Tx, threadID string) (map[string]int64, error) {
	rows, err := store.New(tx).MessageSeqsInThread(ctx, threadID)
	if err != nil {
		return nil, err
	}
	out := make(map[string]int64, len(rows))
	for _, r := range rows {
		out[r.ID] = r.Seq
	}
	return out, nil
}

// ThreadRepos is Service.ThreadRepos read through tx: the repo the thread or else its channel has (#291), by thread id.
func (TxThreads) ThreadRepos(ctx context.Context, tx pgx.Tx, threadIDs []string) (map[string]string, error) {
	return threadRepos(ctx, store.New(tx), threadIDs)
}

// ThreadsEndingWith gives the threads whose id ends with suffix, read through tx: an agent's branch names its thread by the
// last 8 characters of its id (agent/<suffix>), so a pull request on that branch belongs to it (ADR-0037 decision 10).
func (TxThreads) ThreadsEndingWith(ctx context.Context, tx pgx.Tx, suffix string) ([]string, error) {
	return store.New(tx).ThreadsEndingWith(ctx, suffix)
}

// DeleteNotice deletes one of the hub's own entries in a thread (a Linear comment's, ADR-0037 decision 2) through another module's
// command transaction, as the hub itself: the events, and the redactions that blank what it said in the log (as DeleteMessage does
// for a person's message). A message that is gone, or already deleted, gets none.
func (TxThreads) DeleteNotice(ctx context.Context, tx pgx.Tx, messageID string) ([]eventstore.NewEvent, []eventstore.Redaction, error) {
	q := store.New(tx)
	locked, err := q.LockMessage(ctx, messageID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	sp, err := q.SpaceByID(ctx, locked.SpaceID)
	if err != nil {
		return nil, nil, err
	}
	var attached []cards.Card
	if err := json.Unmarshal(locked.Cards, &attached); err != nil {
		return nil, nil, err
	}
	events, err := domain.DeleteMessage(domain.Message{
		Exists: true, ID: locked.ID, ThreadID: locked.ThreadID, SpaceID: locked.SpaceID, AuthorID: locked.AuthorID,
		Deleted: locked.DeletedAt != nil, Version: int(locked.Version), Body: locked.Body, Mentions: locked.Mentions, Cards: attached,
	}, domain.Deleter{ActorID: eventstore.SystemActor}, nil)
	if err != nil || len(events) == 0 {
		return nil, nil, err
	}
	return toEvents(scopeOf(sp), events), contentRedactions(locked), nil
}
