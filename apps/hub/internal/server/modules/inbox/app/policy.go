package app

import (
	"context"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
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

// Asks tells the policy which messages are asks' questions, through the command's transaction. The asks module
// implements it.
type Asks interface {
	// AskedFor returns the people the ask whose question is messageID asks, or nil when the message isn't one.
	AskedFor(ctx context.Context, tx pgx.Tx, messageID string) ([]string, error)
}

// Other modules' events; their payloads are the contract the policy reads.
const (
	typeMessagePosted  = "message.posted"
	typeAskAnswered    = "ask.answered"
	typeAskExpired     = "ask.expired"
	typeAskCancelled   = "ask.cancelled"
	typeMessageDeleted = "message.deleted"
	typeReactionAdded  = "reaction.added"
)

// reactionAdded is the part of the reaction.added payload the inbox needs.
type reactionAdded struct {
	MessageID     string `json:"message_id"`
	ThreadID      string `json:"thread_id"`
	SpaceID       string `json:"space_id"`
	AuthorID      string `json:"author_id"`
	AuthorOwnerID string `json:"author_owner_id"`
	Emoji         string `json:"emoji"`
}

// questionMark is the one reaction that creates an inbox item, for the owner of the agent whose message it is on.
const questionMark = "❓"

// askClosed is the part of the ask.answered, ask.expired and ask.cancelled payloads the inbox needs.
type askClosed struct {
	MessageID string `json:"message_id"`
}

// messagePosted is the part of the message.posted payload the inbox needs.
type messagePosted struct {
	MessageID string   `json:"message_id"`
	ThreadID  string   `json:"thread_id"`
	SpaceID   string   `json:"space_id"`
	AuthorID  string   `json:"author_id"`
	Mentions  []string `json:"mentions"`
}

// Policy creates inbox items for the people and agents a posted message needs, in the same transaction
// (domain.Recipients decides who), and closes the items of an ask once it is answered, expires or is cancelled, and dismisses a deleted message's open items.
type Policy struct {
	threads Threads
	actors  Actors
	asks    Asks
}

var _ eventstore.Policy = Policy{}

// NewPolicy creates the policy.
func NewPolicy(threads Threads, actors Actors, asks Asks) Policy {
	return Policy{threads: threads, actors: actors, asks: asks}
}

// Name implements eventstore.Policy.
func (Policy) Name() string { return "inbox" }

// React implements eventstore.Policy.
func (p Policy) React(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) ([]eventstore.NewEvent, error) {
	switch e.Type {
	case typeMessagePosted:
		return p.posted(ctx, tx, e)
	case typeAskAnswered, typeAskExpired, typeAskCancelled:
		return closeAskItems(ctx, tx, e)
	case typeMessageDeleted:
		return deleted(ctx, tx, e)
	case typeReactionAdded:
		return p.confused(ctx, tx, e)
	}
	return nil, nil
}

// confused creates the item for a ❓ on an agent's message, for the agent's owner (#300). Every other reaction
// creates nothing: reactions never wake an agent or reach an inbox.
func (p Policy) confused(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) ([]eventstore.NewEvent, error) {
	var r reactionAdded
	if err := e.Decode(&r); err != nil {
		return nil, err
	}
	if r.Emoji != questionMark || r.AuthorOwnerID == "" {
		return nil, nil
	}
	deactivated, err := p.actors.Deactivated(ctx, tx, []string{r.AuthorOwnerID})
	if err != nil {
		return nil, err
	}
	open, err := store.New(tx).OpenItemsOfMessageOfKind(ctx, store.OpenItemsOfMessageOfKindParams{MessageID: r.MessageID, Kind: domain.KindConfused})
	if err != nil {
		return nil, err
	}
	pending := slices.ContainsFunc(open, func(it store.InboxItem) bool { return it.RecipientID == r.AuthorOwnerID })
	to := domain.ConfusedRecipient(e.ActorID, r.AuthorID, r.AuthorOwnerID, deactivated[r.AuthorOwnerID], pending)
	if to == "" {
		return nil, nil
	}
	item := domain.ItemCreated{
		ItemID: kernel.NewID("inb"), RecipientID: to, Kind: domain.KindConfused,
		MessageID: r.MessageID, ThreadID: r.ThreadID, SpaceID: r.SpaceID,
	}
	return []eventstore.NewEvent{itemEvent(item.ItemID, to, item)}, nil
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
	threadModes, spaceModes, err := notifyModes(ctx, tx, m.ThreadID, m.SpaceID)
	if err != nil {
		return nil, err
	}
	deactivated, err := p.actors.Deactivated(ctx, tx, slices.Concat(m.Mentions, participants, authors, domain.Followers(threadModes, spaceModes)))
	if err != nil {
		return nil, err
	}
	asked, err := p.asks.AskedFor(ctx, tx, m.MessageID)
	if err != nil {
		return nil, err
	}
	posted := domain.Posted{
		AuthorID: m.AuthorID, Notice: m.AuthorID == eventstore.SystemActor, Asked: asked, Mentions: m.Mentions,
		Direct: participants != nil, Participants: participants, ThreadAuthors: authors, Deactivated: deactivated,
		ThreadModes: threadModes, SpaceModes: spaceModes,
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

// notifyModes reads everybody's settings for the message's thread and channel (#295), in the posting transaction.
func notifyModes(ctx context.Context, tx pgx.Tx, threadID, spaceID string) (thread, space map[string]string, err error) {
	rows, err := store.New(tx).NotifyForTargets(ctx, []string{threadID, spaceID})
	if err != nil {
		return nil, nil, err
	}
	thread, space = map[string]string{}, map[string]string{}
	for _, r := range rows {
		if r.Kind == "thread" {
			thread[r.ActorID] = r.Mode
		} else {
			space[r.ActorID] = r.Mode
		}
	}
	return thread, space, nil
}

// closeAskItems marks the open ask items of an answered, expired or cancelled ask done: nobody needs to answer it any
// more. (A cancelled ask's items were dismissed with its deleted question already.)
func closeAskItems(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) ([]eventstore.NewEvent, error) {
	var a askClosed
	if err := e.Decode(&a); err != nil {
		return nil, err
	}
	items, err := store.New(tx).OpenItemsOfMessageOfKind(ctx, store.OpenItemsOfMessageOfKindParams{MessageID: a.MessageID, Kind: domain.KindAsk})
	if err != nil {
		return nil, err
	}
	out := make([]eventstore.NewEvent, len(items))
	for i, it := range items {
		out[i] = itemEvent(it.ID, it.RecipientID, domain.ItemDone{ItemID: it.ID, RecipientID: it.RecipientID})
	}
	return out, nil
}

// itemEvent gives an item event its subject and scope: only the recipient's unit sees it (ADR-0005).
func itemEvent(itemID, recipientID string, e kernel.Event) eventstore.NewEvent {
	return eventstore.NewEvent{Subject: "inbox_item:" + itemID, Scope: ActorScope(recipientID), Data: e}
}

// CompleteAskItems marks recipientID's open ask items of the ask whose question is messageID done, in the command's
// transaction: they responded in its thread (#271). The ask itself stays as it is. The asks module calls it.
func CompleteAskItems(ctx context.Context, tx pgx.Tx, messageID, recipientID string) ([]eventstore.NewEvent, error) {
	items, err := store.New(tx).OpenItemsOfMessageOfKind(ctx, store.OpenItemsOfMessageOfKindParams{MessageID: messageID, Kind: domain.KindAsk})
	if err != nil {
		return nil, err
	}
	var out []eventstore.NewEvent
	for _, it := range items {
		if it.RecipientID == recipientID {
			out = append(out, itemEvent(it.ID, it.RecipientID, domain.ItemDone{ItemID: it.ID, RecipientID: it.RecipientID}))
		}
	}
	return out, nil
}
