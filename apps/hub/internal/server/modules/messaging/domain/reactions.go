package domain

import (
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Reactions (#300): a small fixed set of emoji anyone who can read a message may put on it, the lightweight "seen",
// "ok" or "done" that needs no message. A reaction is a fact about a message, not a message: it never wakes an agent,
// never creates an inbox item and never counts as a reply for the loop guard. The one exception, a ❓ on an agent's
// message that puts an item in its owner's inbox, is the inbox module's policy (it reads TypeReactionAdded).

// Event types.
const (
	TypeReactionAdded   = "reaction.added"
	TypeReactionRemoved = "reaction.removed"
)

// The reactions there are.
const (
	ReactionThumbsUp = "👍"
	ReactionCheck    = "✅"
	ReactionEyes     = "👀"
	ReactionHeart    = "❤️"
	ReactionTada     = "🎉"
	ReactionQuestion = "❓"
)

// Reactions are the allowed emoji, in the order clients offer them.
var Reactions = []string{ReactionThumbsUp, ReactionCheck, ReactionEyes, ReactionHeart, ReactionTada, ReactionQuestion}

// ErrReactionNotAllowed is returned for an emoji outside the set.
var ErrReactionNotAllowed = kernel.Invalid("reaction_not_allowed", "that emoji isn't one of the reactions",
	"React with one of 👍 ✅ 👀 ❤️ 🎉 ❓.")

// NormalizeReaction returns the allowed reaction that emoji is (ignoring a variation selector, which some keyboards
// add after ❤ and others leave out), or false.
func NormalizeReaction(emoji string) (string, bool) {
	bare := strings.ReplaceAll(strings.TrimSpace(emoji), "\uFE0F", "")
	for _, r := range Reactions {
		if strings.ReplaceAll(r, "\uFE0F", "") == bare && bare != "" {
			return r, true
		}
	}
	return "", false
}

// ReactionAdded records that the event's actor reacted to a message. It holds no content of the message.
// AuthorOwnerID is the person a personal agent author acts for, if the author is one (what the ❓ rule needs).
type ReactionAdded struct {
	MessageID     string `json:"message_id"`
	ThreadID      string `json:"thread_id"`
	SpaceID       string `json:"space_id"`
	AuthorID      string `json:"author_id"`
	AuthorOwnerID string `json:"author_owner_id,omitempty"`
	Emoji         string `json:"emoji"`
}

// EventType implements kernel.Event.
func (ReactionAdded) EventType() string { return TypeReactionAdded }

// ReactionRemoved records that the event's actor took their reaction back.
type ReactionRemoved struct {
	MessageID string `json:"message_id"`
	ThreadID  string `json:"thread_id"`
	SpaceID   string `json:"space_id"`
	AuthorID  string `json:"author_id"`
	Emoji     string `json:"emoji"`
}

// EventType implements kernel.Event.
func (ReactionRemoved) EventType() string { return TypeReactionRemoved }

// AddReaction puts the actor's reaction on a message. Anyone who can read it may (a message they can't see doesn't
// exist for them); reacting again changes nothing; a deleted message can't be reacted to.
func AddReaction(m Message, reacted bool, emoji string) ([]kernel.Event, error) {
	emoji, ok := NormalizeReaction(emoji)
	if !ok {
		return nil, ErrReactionNotAllowed
	}
	if !m.Exists {
		return nil, ErrThreadNotFound
	}
	if m.Deleted {
		return nil, ErrMessageDeleted
	}
	if reacted {
		return nil, nil
	}
	return []kernel.Event{ReactionAdded{
		MessageID: m.ID, ThreadID: m.ThreadID, SpaceID: m.SpaceID, AuthorID: m.AuthorID, AuthorOwnerID: m.AuthorOwnerID, Emoji: emoji,
	}}, nil
}

// RemoveReaction takes the actor's reaction back. Removing one that isn't there changes nothing, and neither does
// removing from a deleted message, whose reactions are gone.
func RemoveReaction(m Message, reacted bool, emoji string) ([]kernel.Event, error) {
	emoji, ok := NormalizeReaction(emoji)
	if !ok {
		return nil, ErrReactionNotAllowed
	}
	if !m.Exists {
		return nil, ErrThreadNotFound
	}
	if m.Deleted || !reacted {
		return nil, nil
	}
	return []kernel.Event{ReactionRemoved{MessageID: m.ID, ThreadID: m.ThreadID, SpaceID: m.SpaceID, AuthorID: m.AuthorID, Emoji: emoji}}, nil
}
