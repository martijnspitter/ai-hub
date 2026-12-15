// Package domain holds the inbox rules: who a posted message needs the attention of, and the life of an
// inbox item (pending → delivered → acked → done, or dismissed). Pure: no IO.
package domain

import (
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeItemCreated   = "inbox.item_created"
	TypeItemDelivered = "inbox.item_delivered"
	TypeItemAcked     = "inbox.item_acked"
	TypeItemDone      = "inbox.item_done"
	TypeItemDismissed = "inbox.item_dismissed"
)

// Kinds of item: why the recipient's attention is needed.
const (
	KindMention = "mention" // they were @mentioned
	KindDM      = "dm"      // a message in a direct conversation they take part in
	KindReply   = "reply"   // a reply in a thread they have posted in
	KindAsk     = "ask"     // the message is an ask (a question that waits for them to answer, #12)
	KindFollow  = "follow"  // a message in a thread or channel they follow (#295)
	// KindConfused: someone reacted ❓ to the recipient's agent's message (#300). The message is the agent's; its
	// reactions say who. It is the only reaction that reaches an inbox.
	KindConfused = "confused"
	// KindScheduledMessageFailed: a message the recipient scheduled was not posted (#309). It points at the scheduled message
	// (ItemCreated.ScheduledID), not at a message: its message_id, thread_id and space_id are where it would have gone.
	KindScheduledMessageFailed = "scheduled_message_failed"
)

// Kinds are all kinds of item.
var Kinds = []string{KindMention, KindDM, KindReply, KindAsk, KindFollow, KindConfused, KindScheduledMessageFailed}

// States of an item. done and dismissed are final.
const (
	StatePending   = "pending"   // waiting for the recipient
	StateDelivered = "delivered" // handed to one of the recipient's clients (next_inbox_item), under a lease
	StateAcked     = "acked"     // taken: the recipient has seen it and is on it
	StateDone      = "done"
	StateDismissed = "dismissed"
)

// OpenStates are the states of items that still need attention.
var OpenStates = []string{StatePending, StateDelivered, StateAcked}

// AllStates are all states, in lifecycle order.
var AllStates = []string{StatePending, StateDelivered, StateAcked, StateDone, StateDismissed}

// ItemCreated records a new item in the recipient's inbox.
type ItemCreated struct {
	ItemID      string `json:"item_id"`
	RecipientID string `json:"recipient_id"`
	Kind        string `json:"kind"`
	MessageID   string `json:"message_id"`
	ThreadID    string `json:"thread_id"`
	SpaceID     string `json:"space_id"`
	// ScheduledID is the scheduled message (sch_…) of a scheduled_message_failed item (#309); empty for every other kind.
	ScheduledID string `json:"scheduled_id,omitempty"`
}

// EventType implements kernel.Event.
func (ItemCreated) EventType() string { return TypeItemCreated }

// DeliveryLease is how long a delivered item is the taker's: unless it is acked (or done, or dismissed) by then,
// next_inbox_item hands it out again, so an item whose delivery got lost (a client crashed, the response never
// arrived) isn't stuck in delivered (#61).
const DeliveryLease = 5 * time.Minute

// ItemDelivered records that an item was handed to one of the recipient's clients, theirs until LeaseExpiresAt.
// Version 2 (#61) added the lease.
type ItemDelivered struct {
	ItemID         string    `json:"item_id"`
	RecipientID    string    `json:"recipient_id"`
	LeaseExpiresAt time.Time `json:"lease_expires_at"`
}

// EventType implements kernel.Event.
func (ItemDelivered) EventType() string { return TypeItemDelivered }

// EventVersion implements kernel.Event's versioning: version 2 added LeaseExpiresAt.
func (ItemDelivered) EventVersion() int { return 2 }

// UpcastItemDeliveredV1 turns a version 1 inbox.item_delivered payload into version 2. Version 1 deliveries had no
// lease: they get one that has already expired, so the items they left stuck in delivered are handed out again.
func UpcastItemDeliveredV1(payload json.RawMessage) (json.RawMessage, error) {
	var v1 struct {
		ItemID      string `json:"item_id"`
		RecipientID string `json:"recipient_id"`
	}
	if err := json.Unmarshal(payload, &v1); err != nil {
		return nil, err
	}
	return json.Marshal(ItemDelivered{ItemID: v1.ItemID, RecipientID: v1.RecipientID})
}

// ItemAcked records that the recipient has taken an item.
type ItemAcked struct {
	ItemID      string `json:"item_id"`
	RecipientID string `json:"recipient_id"`
}

// EventType implements kernel.Event.
func (ItemAcked) EventType() string { return TypeItemAcked }

// ItemDone records that the recipient has dealt with an item.
type ItemDone struct {
	ItemID      string `json:"item_id"`
	RecipientID string `json:"recipient_id"`
}

// EventType implements kernel.Event.
func (ItemDone) EventType() string { return TypeItemDone }

// ItemDismissed records that the recipient set an item aside without acting on it.
type ItemDismissed struct {
	ItemID      string `json:"item_id"`
	RecipientID string `json:"recipient_id"`
}

// EventType implements kernel.Event.
func (ItemDismissed) EventType() string { return TypeItemDismissed }

// Posted is what the inbox needs to know about a posted message to decide whose attention it needs.
type Posted struct {
	AuthorID      string
	Notice        bool              // written by the hub itself (e.g. "the wake-up was declined"): reaches only whom it mentions
	Asked         []string          // the people the message asks, when it is an ask's question
	Mentions      []string          // mentioned actor ids, in order
	Direct        bool              // whether the message is in a direct conversation
	Participants  []string          // the direct conversation's participants
	ThreadAuthors []string          // everyone who has posted in the thread, this message included
	Deactivated   map[string]bool   // deactivated people and agents among them (#97): they get nothing
	ThreadModes   map[string]string // each actor's own mode for the thread (#295); missing is normal
	SpaceModes    map[string]string // each actor's own mode for the channel (#295)
}

// Recipient is who gets an item, and why.
type Recipient struct {
	ActorID string
	Kind    string
}

// Recipients decides who gets an item for a posted message: one item per recipient, never the author, with
// precedence ask > mention > dm > reply:
//   - ask: the people an ask's question asks: it waits for their answer, so it is the most specific reason;
//   - mention: every mentioned actor;
//   - dm: every participant of a direct conversation except the author, so a person and their own agent ping each
//     other (talking to your agent is a direct conversation with it);
//   - reply: everyone who has already posted in the thread, so an answer reaches whoever asked;
//   - follow: everyone who follows the thread or its channel (#295), for every message in it.
//
// Muting (#295) takes away dm, reply and follow, never ask and mention: whoever is asked or mentioned is needed. A
// thread's own mode wins over its channel's (domain.Effective).
//
// Only the actor addressed gets an item: a message to a person never pings their agent, nor the other way round
// (silent participant, ADR-0008). That holds because every rule names exact actor ids and never expands to units.
// A notice from the hub reaches only the actors it mentions: it never wakes an agent that merely takes part.
// Deactivated people and agents get no items.
func Recipients(p Posted) []Recipient {
	var out []Recipient
	add := func(id, kind string) {
		if id == p.AuthorID || p.Deactivated[id] || slices.ContainsFunc(out, func(r Recipient) bool { return r.ActorID == id }) {
			return
		}
		out = append(out, Recipient{ActorID: id, Kind: kind})
	}
	for _, id := range p.Asked {
		add(id, KindAsk)
	}
	for _, id := range p.Mentions {
		add(id, KindMention)
	}
	if p.Notice {
		return out
	}
	unmuted := func(id, kind string) {
		if Effective(p.ThreadModes, p.SpaceModes, id) != ModeMuted {
			add(id, kind)
		}
	}
	if p.Direct {
		for _, id := range p.Participants {
			unmuted(id, KindDM)
		}
	}
	for _, id := range p.ThreadAuthors {
		unmuted(id, KindReply)
	}
	for _, id := range Followers(p.ThreadModes, p.SpaceModes) {
		if Effective(p.ThreadModes, p.SpaceModes, id) == ModeFollowing {
			add(id, KindFollow)
		}
	}
	return out
}

// ConfusedRecipient returns who is told that someone reacted ❓ to an agent's message (#300): the agent's owner, or ""
// for nobody: the message isn't a personal agent's, the owner is the one who reacted (or the agent itself reacted),
// the owner is deactivated, or an item for this message is still open for them (several ❓ make one item; the item's
// message lists who).
func ConfusedRecipient(reactorID, authorID, ownerID string, deactivated, alreadyOpen bool) string {
	if ownerID == "" || reactorID == ownerID || reactorID == authorID || deactivated || alreadyOpen {
		return ""
	}
	return ownerID
}

// ScheduleFailedRecipient returns who is told that a scheduled message was not posted (#309): its author, and only them: not
// their owner, not their agent (the item says what they wrote and where, which nobody else may know). "" for nobody: the
// author is deactivated, or an item for this scheduled message exists already (the failure is recorded once; this keeps a
// replayed event from making a second item).
func ScheduleFailedRecipient(authorID string, deactivated, alreadyTold bool) string {
	if authorID == "" || deactivated || alreadyTold {
		return ""
	}
	return authorID
}

// SettleScheduled resolves the items of a scheduled message its author cancelled (#309): nothing is left to tell them.
// Items that are done or dismissed stay as they are.
func SettleScheduled(items []Item) []kernel.Event {
	var out []kernel.Event
	for _, it := range items {
		if !it.Exists || it.final() {
			continue
		}
		out = append(out, ItemDone{ItemID: it.ID, RecipientID: it.RecipientID})
	}
	return out
}

// Item is what decisions need to know about an inbox item.
type Item struct {
	Exists         bool
	ID             string
	RecipientID    string
	State          string
	LeaseExpiresAt time.Time // while delivered: when the taker's lease ends
}

// ErrItemNotFound is returned for unknown items and for other actors' items, so their existence isn't revealed.
var ErrItemNotFound = kernel.NotFound("inbox_item_not_found", "no inbox item with this id in your inbox",
	"List your inbox with GET /v1/inbox (hub inbox). Items belong to whoever you act as: you, or your agent with --as agent.")

func (it Item) final() bool { return it.State == StateDone || it.State == StateDismissed }

func (it Item) mine(actorID string) error {
	if !it.Exists || it.RecipientID != actorID {
		return ErrItemNotFound
	}
	return nil
}

// Deliverable reports whether next_inbox_item may hand the item out at now: it is pending, or it was delivered and
// its lease has expired without an ack.
func (it Item) Deliverable(now time.Time) bool {
	return it.State == StatePending || (it.State == StateDelivered && !now.Before(it.LeaseExpiresAt))
}

// Deliver hands a deliverable item to one of the recipient's clients, under a lease of DeliveryLease from now;
// other items are left as they are.
func Deliver(it Item, actorID string, now time.Time) ([]kernel.Event, error) {
	if err := it.mine(actorID); err != nil {
		return nil, err
	}
	if !it.Deliverable(now) {
		return nil, nil
	}
	return []kernel.Event{ItemDelivered{ItemID: it.ID, RecipientID: it.RecipientID, LeaseExpiresAt: now.Add(DeliveryLease)}}, nil
}

// Ack marks an item as taken. Acking it again, or after it is done or dismissed, changes nothing.
func Ack(it Item, actorID string) ([]kernel.Event, error) {
	if err := it.mine(actorID); err != nil {
		return nil, err
	}
	if it.State == StateAcked || it.final() {
		return nil, nil
	}
	return []kernel.Event{ItemAcked{ItemID: it.ID, RecipientID: it.RecipientID}}, nil
}

// Complete marks an item as done. Items that are already done or dismissed stay as they are.
func Complete(it Item, actorID string) ([]kernel.Event, error) {
	if err := it.mine(actorID); err != nil {
		return nil, err
	}
	if it.final() {
		return nil, nil
	}
	return []kernel.Event{ItemDone{ItemID: it.ID, RecipientID: it.RecipientID}}, nil
}

// Dismiss sets an item aside. Items that are already done or dismissed stay as they are.
func Dismiss(it Item, actorID string) ([]kernel.Event, error) {
	if err := it.mine(actorID); err != nil {
		return nil, err
	}
	if it.final() {
		return nil, nil
	}
	return []kernel.Event{ItemDismissed{ItemID: it.ID, RecipientID: it.RecipientID}}, nil
}

// DismissDeleted dismisses an item whose message was deleted (#99): nobody needs to act on it any more. Items that
// are done or dismissed stay as they are.
func DismissDeleted(it Item) []kernel.Event {
	if !it.Exists || it.final() {
		return nil
	}
	return []kernel.Event{ItemDismissed{ItemID: it.ID, RecipientID: it.RecipientID}}
}

// ReadItem is an item as marking a thread read sees it: the item, why it exists, the thread and where in the event
// log its message was posted (not where the item was created, which is later).
type ReadItem struct {
	Item
	Kind       string
	ThreadID   string
	MessageSeq int64
}

// ReadKinds are the kinds of item reading a thread completes (a follow item too: reading what you follow is seeing it). An ask is never one of them: it needs an answer or an
// explicit dismiss, so seeing it doesn't deal with it.
var ReadKinds = []string{KindMention, KindDM, KindReply, KindFollow, KindConfused}

// MarkThreadRead completes the actor's own open items of kind mention, dm, reply and follow for messages in the thread
// posted at or before upToSeq. Items of other actors (an agent never clears its owner's items, nor the reverse,
// ADR-0027), of other threads, of asks, of later messages and the ones that are done or dismissed stay as they are.
func MarkThreadRead(items []ReadItem, actorID, threadID string, upToSeq int64) []kernel.Event {
	var out []kernel.Event
	for _, it := range items {
		if it.RecipientID != actorID || it.ThreadID != threadID || !slices.Contains(ReadKinds, it.Kind) ||
			it.MessageSeq > upToSeq || !slices.Contains(OpenStates, it.State) {
			continue
		}
		out = append(out, ItemDone{ItemID: it.ID, RecipientID: it.RecipientID})
	}
	return out
}

// CloseKinds are the kinds of item closing a thread settles for the closer (#545): what mark-read settles, minus
// "confused" (a ❓ on an agent's message isn't about the thread being done). An ask is never one of them: it needs an
// answer, or the explicit choice to close anyway.
var CloseKinds = []string{KindMention, KindDM, KindReply, KindFollow}

// ClearedByClosing is who a close clears for: a person clears their own items and their personal agent's (their
// unit), an agent only its own, never its owner's (ADR-0027). The unit comes from the identity module, which knows who
// owns whom; it always contains the closer.
func ClearedByClosing(closerID string, unit []string) []string {
	if strings.HasPrefix(closerID, "agt_") {
		return []string{closerID}
	}
	if !slices.Contains(unit, closerID) {
		return append([]string{closerID}, unit...)
	}
	return unit
}

// SettleOnClose completes the open items a thread's closing settles: the cleared actors' own items of CloseKinds for
// messages in the thread. Others' items, asks and items that are done or dismissed stay as they are.
func SettleOnClose(items []ReadItem, cleared []string, threadID string) []kernel.Event {
	var out []kernel.Event
	for _, it := range items {
		if it.ThreadID != threadID || !slices.Contains(cleared, it.RecipientID) || !slices.Contains(CloseKinds, it.Kind) ||
			!slices.Contains(OpenStates, it.State) {
			continue
		}
		out = append(out, ItemDone{ItemID: it.ID, RecipientID: it.RecipientID})
	}
	return out
}

// Followers are the actors that have a following setting for the thread or its channel, sorted, so items come in a
// stable order. Whether one still follows (a thread's mute wins over a channel's follow) is Effective's call.
func Followers(thread, space map[string]string) []string {
	var ids []string
	for _, m := range []map[string]string{thread, space} {
		for id, mode := range m {
			if mode == ModeFollowing && !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}
	slices.Sort(ids)
	return ids
}
