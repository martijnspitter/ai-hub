// Package events is the read-only vocabulary of inbox's events (ADR-0015, #487): the event type constants and the payload
// structs, for the modules, the projectors and the tests that read them. inbox/domain owns and emits them (this package
// only re-exports, so the shape has one definition); read them from here instead of keeping a private copy.
// The same payloads are described in packages/api/openapi.yaml (EventPayloads), and a test of this package fails when
// the two drift.
package events

import (
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeItemAcked       = domain.TypeItemAcked       // inbox.item_acked
	TypeItemCreated     = domain.TypeItemCreated     // inbox.item_created
	TypeItemDelivered   = domain.TypeItemDelivered   // inbox.item_delivered
	TypeItemDismissed   = domain.TypeItemDismissed   // inbox.item_dismissed
	TypeItemDone        = domain.TypeItemDone        // inbox.item_done
	TypeSpaceNotifySet  = domain.TypeSpaceNotifySet  // space.notify_set
	TypeThreadNotifySet = domain.TypeThreadNotifySet // thread.notify_set
)

// Kinds of item (inbox.item_created's kind) other modules tell apart.
const (
	KindScheduledMessageFailed = domain.KindScheduledMessageFailed // a scheduled message was not posted (#309): there is no message to act on
)

// Payloads.
type (
	// ItemAcked is inbox.item_acked: records that the recipient has taken an item.
	ItemAcked = domain.ItemAcked
	// ItemCreated is inbox.item_created: records a new item in the recipient's inbox.
	ItemCreated = domain.ItemCreated
	// ItemDelivered is inbox.item_delivered: records that an item was handed to one of the recipient's clients, theirs until LeaseExpiresAt.
	ItemDelivered = domain.ItemDelivered
	// ItemDismissed is inbox.item_dismissed: records that the recipient set an item aside without acting on it.
	ItemDismissed = domain.ItemDismissed
	// ItemDone is inbox.item_done: records that the recipient has dealt with an item.
	ItemDone = domain.ItemDone
	// SpaceNotifySet is space.notify_set: records that an actor chose a mode for a channel.
	SpaceNotifySet = domain.SpaceNotifySet
	// ThreadNotifySet is thread.notify_set: records that an actor chose a mode for a thread.
	ThreadNotifySet = domain.ThreadNotifySet
)

// All has one zero value of every event this module emits, in a stable order.
var All = []kernel.Event{
	ItemAcked{},
	ItemCreated{},
	ItemDelivered{},
	ItemDismissed{},
	ItemDone{},
	SpaceNotifySet{},
	ThreadNotifySet{},
}
