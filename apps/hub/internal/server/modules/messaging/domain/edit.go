package domain

import (
	"bytes"
	"fmt"
	"slices"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Editing messages (#87, ADR-0026): the author changes a message's body and/or cards in place, e.g. a status card
// posted once and edited as the work moves on. Edits notify nobody.

// TypeMessageEdited is the event type of MessageEdited.
const TypeMessageEdited = "message.edited"

// MessageEdited records an edit: what the message says now, and its Version after the edit. It holds content, so
// deleting the message redacts it too (ContentFields).
type MessageEdited struct {
	MessageID string `json:"message_id"`
	ThreadID  string `json:"thread_id"`
	SpaceID   string `json:"space_id"`
	AuthorID  string `json:"author_id"`
	Body      string `json:"body"`
	// Mentions are the actor ids mentioned in Body, shown with the message; nobody is notified of an edit.
	Mentions []string     `json:"mentions,omitempty"`
	Cards    []cards.Card `json:"cards,omitempty"`
	Version  int          `json:"version"`
}

// EventType implements kernel.Event.
func (MessageEdited) EventType() string { return TypeMessageEdited }

// Edit is what an edit changes; nil fields stay as they are.
type Edit struct {
	Body     *string
	Mentions []string      // the actor ids mentioned in Body, when Body is set
	Cards    *[]cards.Card // the new cards, replacing all of them; empty removes them
}

// Errors.
var (
	// ErrEditForbidden is returned when someone other than the author edits a message.
	ErrEditForbidden = kernel.Forbidden("message_edit_forbidden", "only its author can edit a message",
		"Reply in the thread instead. The owner of a personal agent can delete its messages, but not edit them: "+
			"the words would be theirs under the agent's name (ADR-0027).")
	// ErrMessageDeleted is returned when a deleted message is edited.
	ErrMessageDeleted = kernel.Conflict("message_deleted", "the message was deleted", "Post a new message instead.")
	errNothingToEdit  = kernel.Invalid("nothing_to_edit", "the edit changes neither the body nor the cards",
		"Pass the new body, the new cards, or both.")
)

// checkVersion compares the version the caller read (If-Match) with the message's; nil checks nothing.
func checkVersion(m Message, ifMatch *int) error {
	if ifMatch == nil || *ifMatch == m.Version {
		return nil
	}
	return kernel.PreconditionFailed("message_version_mismatch",
		fmt.Sprintf("the message changed: it is at version %d, not %d", m.Version, *ifMatch),
		`Read it again (GET /v1/messages/{message_id}, hub read) and retry with its version as If-Match ("`+fmt.Sprint(m.Version)+`").`)
}

// EditMessage edits a message for editorID, who must be its author, at the version they read (ifMatch). The new
// body and cards are checked like a post. The hub's own cards on it stay as they are (the author can neither change
// nor remove them). An edit that changes nothing records nothing.
func EditMessage(m Message, editorID string, ifMatch int, e Edit) ([]kernel.Event, error) {
	if !m.Exists {
		return nil, ErrThreadNotFound
	}
	if editorID != m.AuthorID {
		return nil, ErrEditForbidden
	}
	if m.Deleted {
		return nil, ErrMessageDeleted
	}
	if err := checkVersion(m, &ifMatch); err != nil {
		return nil, err
	}
	if e.Body == nil && e.Cards == nil {
		return nil, errNothingToEdit
	}
	// The hub's cards (an ask's approval card, #90) stay: the author's cards are the ones an edit replaces.
	body, mentions, attached := m.Body, m.Mentions, authorCards(m.Cards)
	if e.Body != nil {
		body, mentions = *e.Body, e.Mentions
	}
	if e.Cards != nil {
		attached = *e.Cards
	}
	body, attached, err := checkContent(body, attached)
	if err != nil {
		return nil, err
	}
	if hub := hubCards(m.Cards); len(hub) > 0 {
		if len(attached)+len(hub) > cards.MaxPerMessage {
			return nil, errTooManyCards
		}
		attached = append(attached, hub...)
	}
	if body == m.Body && sameCards(attached, m.Cards) {
		return nil, nil
	}
	return []kernel.Event{MessageEdited{
		MessageID: m.ID, ThreadID: m.ThreadID, SpaceID: m.SpaceID, AuthorID: m.AuthorID,
		Body: body, Mentions: mentions, Cards: attached, Version: m.Version + 1,
	}}, nil
}

// sameCards compares cards as stored: compacted data (cards.Validate).
func sameCards(a, b []cards.Card) bool {
	return slices.EqualFunc(a, b, func(x, y cards.Card) bool {
		return x.Key() == y.Key() && bytes.Equal(x.Data, y.Data)
	})
}
