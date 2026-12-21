package domain

import (
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Deleting messages (#99): a deleted message becomes a tombstone (who deleted it, and when), and what it said is
// removed from the read models and from the event log (ContentFields).

// TypeMessageDeleted is the event type of MessageDeleted.
const TypeMessageDeleted = "message.deleted"

// MessageDeleted records that a message was deleted: the tombstone, and the audit fact (the event's actor is who
// deleted it). It never holds what the message said.
type MessageDeleted struct {
	MessageID string `json:"message_id"`
	ThreadID  string `json:"thread_id"`
	SpaceID   string `json:"space_id"`
	AuthorID  string `json:"author_id"`
}

// EventType implements kernel.Event.
func (MessageDeleted) EventType() string { return TypeMessageDeleted }

// ContentFields are, per event type, the payload keys that hold what a message said. Deleting a message blanks them
// in every such event about it (eventstore.Redaction), and the read models drop their copies. Every event type or
// key that carries message content must be listed here.
var ContentFields = map[string][]string{
	TypeMessagePosted: {"body", "mentions", "cards", "answers", "answers_question", "anchor", "quote"},
	TypeMessageEdited: {"body", "mentions", "cards"},
	// A scheduled message (#309) holds what it will say until it is posted, and after: cancelling it, or deleting the message
	// it became, redacts them.
	TypeMessageScheduled:      {"body", "cards"},
	TypeMessageScheduleEdited: {"body"},
	// The hub's update of its own card on the message, e.g. an ask's approval card (#90).
	TypeMessageCardUpdated: {"cards"},
}

// Message is what deciding about a message needs to know.
type Message struct {
	Exists        bool // false too for messages in direct conversations the actor can't see
	ID            string
	ThreadID      string
	SpaceID       string
	AuthorID      string
	AuthorOwnerID string // the person a personal agent author acts for, if the author is one
	Deleted       bool
	Version       int // 1 when posted, one more with every edit
	Body          string
	Mentions      []string
	Cards         []cards.Card
}

// Deleter is who deletes a message.
type Deleter struct {
	ActorID string
	Person  bool // acting as themselves, with a person token (ADR-0027)
	Admin   bool // a person with the admin role
}

// ErrDeleteForbidden is returned when someone may not delete a message.
var ErrDeleteForbidden = kernel.Forbidden("message_delete_forbidden", "you can't delete this message",
	"Only its author can delete a message, the author's owner for their agent's messages (signed in as themselves), "+
		"or an admin of this hub. Ask one of them.")

// DeleteMessage deletes a message. Its author may, an agent with its own token included; so may the owner of a
// personal agent for the agent's messages, and an admin, both acting as themselves (an agent never deletes its
// owner's messages). With ifMatch, only that version of the message (#87). Deleting a deleted message changes
// nothing.
func DeleteMessage(m Message, by Deleter, ifMatch *int) ([]kernel.Event, error) {
	if !m.Exists {
		return nil, ErrThreadNotFound
	}
	allowed := by.ActorID == m.AuthorID ||
		by.Person && (by.Admin || m.AuthorOwnerID != "" && m.AuthorOwnerID == by.ActorID)
	if !allowed {
		return nil, ErrDeleteForbidden
	}
	if err := checkVersion(m, ifMatch); err != nil {
		return nil, err
	}
	if m.Deleted {
		return nil, nil
	}
	return []kernel.Event{MessageDeleted{MessageID: m.ID, ThreadID: m.ThreadID, SpaceID: m.SpaceID, AuthorID: m.AuthorID}}, nil
}
