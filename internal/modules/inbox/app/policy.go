package app

import (
	"context"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/internal/modules/inbox/domain"
	"github.com/martijnspitter/ai-hub/internal/modules/inbox/store"
	"github.com/martijnspitter/ai-hub/internal/platform/eventstore"
	"github.com/martijnspitter/ai-hub/internal/platform/kernel"
)

// Threads is what the policy reads about where a message was posted, through the command's transaction.
// The messaging module implements it.
type Threads interface {
	// DirectParticipants returns a direct conversation's participants, or nil for a channel.
	DirectParticipants(ctx context.Context, tx pgx.Tx, spaceID string) ([]string, error)
	// ThreadAuthors returns everyone who has posted in the thread.
	ThreadAuthors(ctx context.Context, tx pgx.Tx, threadID string) ([]string, error)
}

// Actors is what the policy reads about recipients, through the command's transaction. The identity module
// implements it.
type Actors interface {
	// Deactivated returns which of these people and agents are deactivated (#97).
	Deactivated(ctx context.Context, tx pgx.Tx, ids []string) (map[string]bool, error)
}

// Messaging's events; their payloads are the contract the policy reads.
const (
	typeMessagePosted  = "message.posted"
	typeMessageDeleted = "message.deleted"
)

// messagePosted is the part of the message.posted payload the inbox needs.
type messagePosted struct {
	MessageID string   `json:"message_id"`
	ThreadID  string   `json:"thread_id"`
	SpaceID   string   `json:"space_id"`
	AuthorID  string   `json:"author_id"`
	Mentions  []string `json:"mentions"`
}

// Policy creates inbox items for the people and agents a posted message needs, in the same transaction
// (domain.Recipients decides who), and dismisses a deleted message's open items.
type Policy struct {
	threads Threads
	actors  Actors
}

var _ eventstore.Policy = Policy{}

// NewPolicy creates the policy.
func NewPolicy(threads Threads, actors Actors) Policy {
	return Policy{threads: threads, actors: actors}
}

// Name implements eventstore.Policy.
func (Policy) Name() string { return "inbox" }

// React implements eventstore.Policy.
func (p Policy) React(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) ([]eventstore.NewEvent, error) {
	switch e.Type {
	case typeMessagePosted:
		return p.posted(ctx, tx, e)
	case typeMessageDeleted:
		return deleted(ctx, tx, e)
	}
	return nil, nil
}

// deleted dismisses the open items of a deleted message (#99).
func deleted(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) ([]eventstore.NewEvent, error) {
	var m struct {
		MessageID string `json:"message_id"`
	}
	if err := e.Decode(&m); err != nil {
		return nil, err
	}
	items, err := store.New(tx).OpenItemsOfMessage(ctx, m.MessageID)
	if err != nil {
		return nil, err
	}
	var out []eventstore.NewEvent
	for _, it := range items {
		for _, ev := range domain.DismissDeleted(domain.Item{Exists: true, ID: it.ID, RecipientID: it.RecipientID, State: it.State}) {
			out = append(out, itemEvent(it.ID, it.RecipientID, ev))
		}
	}
	return out, nil
}

func (p Policy) posted(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) ([]eventstore.NewEvent, error) {
	var m messagePosted
	if err := e.Decode(&m); err != nil {
		return nil, err
	}
	participants, err := p.threads.DirectParticipants(ctx, tx, m.SpaceID)
	if err != nil {
		return nil, err
	}
	authors, err := p.threads.ThreadAuthors(ctx, tx, m.ThreadID)
	if err != nil {
		return nil, err
	}
	deactivated, err := p.actors.Deactivated(ctx, tx, slices.Concat(m.Mentions, participants, authors))
	if err != nil {
		return nil, err
	}
	posted := domain.Posted{
		AuthorID: m.AuthorID, Mentions: m.Mentions, Direct: participants != nil, Participants: participants, ThreadAuthors: authors,
		Deactivated: deactivated,
	}
	var out []eventstore.NewEvent
	for _, r := range domain.Recipients(posted) {
		item := domain.ItemCreated{
			ItemID: kernel.NewID("inb"), RecipientID: r.ActorID, Kind: r.Kind,
			MessageID: m.MessageID, ThreadID: m.ThreadID, SpaceID: m.SpaceID,
		}
		out = append(out, itemEvent(item.ItemID, item.RecipientID, item))
	}
	return out, nil
}

// itemEvent gives an item event its subject and scope: only the recipient's unit sees it (ADR-0005).
func itemEvent(itemID, recipientID string, e kernel.Event) eventstore.NewEvent {
	return eventstore.NewEvent{Subject: "inbox_item:" + itemID, Scope: ActorScope(recipientID), Data: e}
}
