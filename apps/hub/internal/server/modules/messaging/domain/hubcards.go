package domain

import (
	"slices"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Hub cards (#90): cards of the hub's own types (cards.HubOnly, e.g. an ask's approval@1 card) are attached and
// updated only by the hub, never by a message's author. Updating one is not an edit by the author: it is its own
// event, which keeps the message's edited time, its hop, and notifies nobody.

// TypeMessageCardUpdated is the event type of MessageCardUpdated.
const TypeMessageCardUpdated = "message.card_updated"

// MessageCardUpdated records that the hub updated one of its own cards on a message in place, e.g. an ask's
// approval card once the ask is answered. Cards are all the message's cards now, and Version its version after the
// update. The event's actor is whoever caused it (the person who answered, or the hub when the ask expired); the
// message's author didn't change anything. It holds content, so deleting the message redacts it (ContentFields).
type MessageCardUpdated struct {
	MessageID string       `json:"message_id"`
	ThreadID  string       `json:"thread_id"`
	SpaceID   string       `json:"space_id"`
	AuthorID  string       `json:"author_id"`
	Cards     []cards.Card `json:"cards"`
	Version   int          `json:"version"`
}

// EventType implements kernel.Event.
func (MessageCardUpdated) EventType() string { return TypeMessageCardUpdated }

// errTooManyCards: the hub's card doesn't fit beside the author's.
var errTooManyCards = kernel.Invalid("too_many_cards", "a message can carry at most 5 cards, the hub's included",
	"Put the rest in a follow-up message.")

// WithHubCards attaches the hub's own cards to the message messageID that events post (e.g. an ask's question
// with its approval card), after the author's cards.
func WithHubCards(events []kernel.Event, messageID string, hub []cards.Card) ([]kernel.Event, error) {
	if len(hub) == 0 {
		return events, nil
	}
	hub, err := cards.ValidateHub(hub)
	if err != nil {
		return nil, err
	}
	out := slices.Clone(events)
	for i, e := range out {
		posted, ok := e.(MessagePosted)
		if !ok || posted.MessageID != messageID {
			continue
		}
		if len(posted.Cards)+len(hub) > cards.MaxPerMessage {
			return nil, errTooManyCards
		}
		posted.Cards = append(slices.Clone(posted.Cards), hub...)
		out[i] = posted
		return out, nil
	}
	return nil, ErrThreadNotFound
}

// UpdateHubCard replaces the hub's card of the same type@version on a message with card. A deleted message, or one
// without such a card (e.g. an ask from before approval cards), stays as it is; so does a card that didn't change.
func UpdateHubCard(m Message, card cards.Card) ([]kernel.Event, error) {
	if !cards.HubOnly(card.Key()) {
		return nil, kernel.Invalid("not_a_hub_card", "only the hub's own cards are updated in place by the hub",
			"Edit the message (edit_message) instead.")
	}
	if !m.Exists || m.Deleted {
		return nil, nil
	}
	i := slices.IndexFunc(m.Cards, func(c cards.Card) bool { return c.Key() == card.Key() })
	if i < 0 {
		return nil, nil
	}
	checked, err := cards.ValidateHub([]cards.Card{card})
	if err != nil {
		return nil, err
	}
	updated := slices.Clone(m.Cards)
	updated[i] = checked[0]
	if sameCards(updated, m.Cards) {
		return nil, nil
	}
	return []kernel.Event{MessageCardUpdated{
		MessageID: m.ID, ThreadID: m.ThreadID, SpaceID: m.SpaceID, AuthorID: m.AuthorID, Cards: updated, Version: m.Version + 1,
	}}, nil
}

// hubCards are the cards of a message that the hub attached.
func hubCards(attached []cards.Card) []cards.Card {
	var out []cards.Card
	for _, c := range attached {
		if cards.HubOnly(c.Key()) {
			out = append(out, c)
		}
	}
	return out
}

// authorCards are the cards of a message that its author attached.
func authorCards(attached []cards.Card) []cards.Card {
	var out []cards.Card
	for _, c := range attached {
		if !cards.HubOnly(c.Key()) {
			out = append(out, c)
		}
	}
	return out
}

// ReplaceHubContent replaces the body and the hub's card of card's type on a message, for its author (editorID) at the version
// they read (ifMatch): a command's result replaced in place by the agent that posted it (ADR-0038 amendment 2, point 4). It
// is an edit, recorded as message.edited: nobody is notified. A deleted message, or one without such a card, is refused.
func ReplaceHubContent(m Message, editorID string, ifMatch int, body string, card cards.Card) ([]kernel.Event, error) {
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
	i := slices.IndexFunc(m.Cards, func(c cards.Card) bool { return c.Key() == card.Key() && cards.HubOnly(c.Key()) })
	if i < 0 {
		return nil, kernel.Conflict("hub_card_missing", "the message has no "+card.Key()+" card to replace",
			"Post a new one instead.")
	}
	body, err := checkBody(body)
	if err != nil {
		return nil, err
	}
	checked, err := cards.ValidateHub([]cards.Card{card})
	if err != nil {
		return nil, err
	}
	updated := slices.Clone(m.Cards)
	updated[i] = checked[0]
	if body == m.Body && sameCards(updated, m.Cards) {
		return nil, nil
	}
	return []kernel.Event{MessageEdited{
		MessageID: m.ID, ThreadID: m.ThreadID, SpaceID: m.SpaceID, AuthorID: m.AuthorID, Body: body, Cards: updated, Version: m.Version + 1,
	}}, nil
}
