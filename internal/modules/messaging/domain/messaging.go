// Package domain holds the messaging rules: channels, membership, threads and messages. Pure: no IO.
package domain

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/internal/platform/kernel"
)

// Event types.
const (
	TypeChannelCreated = "channel.created"
	TypeMemberJoined   = "space.member_joined"
	TypeMemberLeft     = "space.member_left"
	TypeMessagePosted  = "message.posted"
)

// ChannelCreated records a new channel.
type ChannelCreated struct {
	SpaceID   string `json:"space_id"`
	Name      string `json:"name"`
	Topic     string `json:"topic,omitempty"`
	CreatedBy string `json:"created_by"`
}

// EventType implements kernel.Event.
func (ChannelCreated) EventType() string { return TypeChannelCreated }

// MemberJoined records an actor joining a space.
type MemberJoined struct {
	SpaceID string `json:"space_id"`
	ActorID string `json:"actor_id"`
}

// EventType implements kernel.Event.
func (MemberJoined) EventType() string { return TypeMemberJoined }

// MemberLeft records an actor leaving a space.
type MemberLeft struct {
	SpaceID string `json:"space_id"`
	ActorID string `json:"actor_id"`
}

// EventType implements kernel.Event.
func (MemberLeft) EventType() string { return TypeMemberLeft }

// MessagePosted records a message. ThreadID equals MessageID for the message that starts a thread.
type MessagePosted struct {
	MessageID string `json:"message_id"`
	ThreadID  string `json:"thread_id"`
	SpaceID   string `json:"space_id"`
	AuthorID  string `json:"author_id"`
	Body      string `json:"body"`
}

// EventType implements kernel.Event.
func (MessagePosted) EventType() string { return TypeMessagePosted }

// Channel is what decisions need to know about a channel and the acting actor.
type Channel struct {
	Exists      bool
	ID          string
	ActorMember bool // whether the acting actor is a member
}

// Limits.
const (
	MaxChannelName = 64
	MaxTopic       = 250
	MaxBody        = 10000
)

var (
	nonChannel = regexp.MustCompile(`[^a-z0-9-]+`)
	dashes     = regexp.MustCompile(`-+`)
)

// ErrChannelNotFound is returned for unknown channels.
var ErrChannelNotFound = kernel.NotFound("channel_not_found", "no channel with this id or name",
	"List channels with GET /v1/channels (hub channels).")

// NormalizeChannelName lowercases and turns spaces, dots and underscores into dashes: "Eng 1234" → "eng-1234".
func NormalizeChannelName(raw string) (string, error) {
	n := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "#")))
	n = strings.Map(func(r rune) rune {
		if r == ' ' || r == '_' || r == '.' || r == '/' {
			return '-'
		}
		return r
	}, n)
	n = strings.Trim(dashes.ReplaceAllString(nonChannel.ReplaceAllString(n, ""), "-"), "-")
	if n == "" || len(n) > MaxChannelName {
		return "", kernel.Invalid("invalid_channel_name",
			"channel names need 1–64 letters, digits or dashes",
			"Pick a short name such as dev or eng-1234.")
	}
	return n, nil
}

// CreateChannel creates a channel and joins its creator.
func CreateChannel(nameTaken bool, spaceID, rawName, topic, actorID string) ([]kernel.Event, error) {
	name, err := NormalizeChannelName(rawName)
	if err != nil {
		return nil, err
	}
	if nameTaken {
		return nil, kernel.Conflict("channel_name_taken", "a channel named "+name+" already exists",
			"Join it with POST /v1/channels/"+name+"/join, or pick another name.")
	}
	topic = strings.TrimSpace(topic)
	if utf8.RuneCountInString(topic) > MaxTopic {
		return nil, kernel.Invalid("topic_too_long", "the topic is longer than 250 characters", "Shorten the topic.")
	}
	return []kernel.Event{
		ChannelCreated{SpaceID: spaceID, Name: name, Topic: topic, CreatedBy: actorID},
		MemberJoined{SpaceID: spaceID, ActorID: actorID},
	}, nil
}

// Join adds the actor to the channel; a no-op for members.
func Join(c Channel, actorID string) ([]kernel.Event, error) {
	if !c.Exists {
		return nil, ErrChannelNotFound
	}
	if c.ActorMember {
		return nil, nil
	}
	return []kernel.Event{MemberJoined{SpaceID: c.ID, ActorID: actorID}}, nil
}

// Leave removes the actor from the channel; a no-op for non-members.
func Leave(c Channel, actorID string) ([]kernel.Event, error) {
	if !c.Exists {
		return nil, ErrChannelNotFound
	}
	if !c.ActorMember {
		return nil, nil
	}
	return []kernel.Event{MemberLeft{SpaceID: c.ID, ActorID: actorID}}, nil
}

// Post starts a thread in the channel, joining the author if needed.
func Post(c Channel, actorID, messageID, body string) ([]kernel.Event, error) {
	return post(c, actorID, messageID, messageID, body)
}

// Reply adds a message to an existing thread, joining the author to its channel if needed.
func Reply(c Channel, threadID, actorID, messageID, body string) ([]kernel.Event, error) {
	return post(c, actorID, messageID, threadID, body)
}

func post(c Channel, actorID, messageID, threadID, body string) ([]kernel.Event, error) {
	if !c.Exists {
		return nil, ErrChannelNotFound
	}
	body = strings.TrimSpace(body)
	switch {
	case body == "":
		return nil, kernel.Invalid("empty_message", "the message is empty", "Write something before sending.")
	case utf8.RuneCountInString(body) > MaxBody:
		return nil, kernel.Invalid("message_too_long", "the message is longer than 10,000 characters",
			"Split it into several messages, or attach the long part as a file.")
	}
	var events []kernel.Event
	if !c.ActorMember {
		events = append(events, MemberJoined{SpaceID: c.ID, ActorID: actorID})
	}
	return append(events, MessagePosted{MessageID: messageID, ThreadID: threadID, SpaceID: c.ID, AuthorID: actorID, Body: body}), nil
}
