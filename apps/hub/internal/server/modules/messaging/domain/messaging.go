// Package domain holds the messaging rules: channels, direct conversations, membership, threads, messages
// and mentions. Pure: no IO.
package domain

import (
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/diffanchor"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeChannelCreated = "channel.created"
	TypeMemberJoined   = "space.member_joined"
	TypeMemberLeft     = "space.member_left"
	TypeMessagePosted  = "message.posted"

	TypeDirectConversationCreated = "direct_conversation.created"
	TypeParticipantAdded          = "direct_conversation.participant_added"
)

// ChannelCreated records a new channel.
type ChannelCreated struct {
	SpaceID   string `json:"space_id"`
	Name      string `json:"name"`
	Topic     string `json:"topic,omitempty"`
	CreatedBy string `json:"created_by"`
	// Repo is the channel's repo (#291), optional: a normalised remote.
	Repo string `json:"repo,omitempty"`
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
	// Mentions are the actor ids mentioned in Body, in order (the inbox, #10, picks them up).
	Mentions []string `json:"mentions,omitempty"`
	// Cards are typed cards from the catalog (ADR-0026), checked against it; Body is their summary line.
	Cards []cards.Card `json:"cards,omitempty"`
	// Hop is the loop guard's count (#95): 0 for a person's message (and before #95), see Hop.
	Hop int `json:"hop,omitempty"`
	// Answers is the ask this message answers (#341), set by the hub on the answer of an ask. Optional: only added.
	Answers *AnswerRef `json:"answers,omitempty"`
	// AnswersQuestion is the question Answers answers, kept out of Answers so that deleting the question message can
	// redact it alone (a top-level key) while the answer stays. Blank once the question is deleted.
	AnswersQuestion string `json:"answers_question,omitempty"`
	// Repo is the repo of the thread this message starts (#291), optional: a normalised remote. Only the message that
	// starts a thread has one.
	Repo string `json:"repo,omitempty"`
	// Anchor is the place in a diff this message is about (#444), checked against the stored diff; Quote is what it points at, derived
	// from that diff by the hub (never taken from the client). Both optional, only added.
	Anchor *diffanchor.Anchor `json:"anchor,omitempty"`
	Quote  *diffanchor.Quote  `json:"quote,omitempty"`
	// ScheduledID is the scheduled message this posts (send later, #309), set by the hub at the author's chosen time.
	ScheduledID string `json:"scheduled_id,omitempty"`
	// ScheduledFor is when it was scheduled for, set only when the hub posted it late (domain.LateAfter), so it can say so.
	ScheduledFor *time.Time `json:"scheduled_for,omitempty"`
}

// EventType implements kernel.Event.
func (MessagePosted) EventType() string { return TypeMessagePosted }

// Channel is what decisions need to know about a channel and the acting actor.
type Channel struct {
	Exists      bool
	ID          string
	ActorMember bool   // whether the acting actor is a member
	Repo        string // the channel's repo (#291), "" for none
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
func CreateChannel(nameTaken bool, spaceID, rawName, topic, repo, actorID string) ([]kernel.Event, error) {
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
	repo, err = CheckRepo(repo)
	if err != nil {
		return nil, err
	}
	return []kernel.Event{
		ChannelCreated{SpaceID: spaceID, Name: name, Topic: topic, CreatedBy: actorID, Repo: repo},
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

// Post starts a thread in the channel, joining the author if needed. mentions are the resolved actor ids;
// attached are the message's cards.
func Post(c Channel, actorID, messageID, body string, attached []cards.Card, mentions []string, hop int) ([]kernel.Event, error) {
	return post(c, actorID, messageID, messageID, body, attached, mentions, hop)
}

// Reply adds a message to an existing thread, joining the author to its channel if needed.
func Reply(c Channel, threadID, actorID, messageID, body string, attached []cards.Card, mentions []string, hop int) ([]kernel.Event, error) {
	return post(c, actorID, messageID, threadID, body, attached, mentions, hop)
}

func post(c Channel, actorID, messageID, threadID, body string, attached []cards.Card, mentions []string, hop int) ([]kernel.Event, error) {
	if !c.Exists {
		return nil, ErrChannelNotFound
	}
	body, attached, err := checkContent(body, attached)
	if err != nil {
		return nil, err
	}
	var events []kernel.Event
	if !c.ActorMember {
		events = append(events, MemberJoined{SpaceID: c.ID, ActorID: actorID})
	}
	return append(events, MessagePosted{
		MessageID: messageID, ThreadID: threadID, SpaceID: c.ID, AuthorID: actorID, Body: body, Mentions: mentions, Cards: attached, Hop: hop,
	}), nil
}

// PostNotice posts a notice from the hub itself (authorID is the system actor) as a reply in a thread, e.g. that a
// wake-up was declined. The hub is no member of the space, and joins none.
func PostNotice(authorID, spaceID, threadID, messageID, body string, mentions []string) ([]kernel.Event, error) {
	body, err := checkBody(body)
	if err != nil {
		return nil, err
	}
	return []kernel.Event{MessagePosted{
		MessageID: messageID, ThreadID: threadID, SpaceID: spaceID, AuthorID: authorID, Body: body, Mentions: mentions,
	}}, nil
}

// checkContent checks a message's body and its cards (against the catalog); the body stays required.
func checkContent(body string, attached []cards.Card) (string, []cards.Card, error) {
	body, err := checkBody(body)
	if err != nil {
		return "", nil, err
	}
	if len(attached) == 0 {
		return body, nil, nil
	}
	attached, err = cards.Validate(attached)
	return body, attached, err
}

func checkBody(body string) (string, error) {
	body = strings.TrimSpace(body)
	switch {
	case body == "":
		return "", kernel.Invalid("empty_message", "the message is empty", "Write something before sending.")
	case utf8.RuneCountInString(body) > MaxBody:
		return "", kernel.Invalid("message_too_long", "the message is longer than 10,000 characters",
			"Split it into several messages, or attach the long part as a file.")
	}
	return body, nil
}

// DirectConversationCreated records a new direct conversation between people and/or agents.
type DirectConversationCreated struct {
	SpaceID      string   `json:"space_id"`
	Participants []string `json:"participants"` // actor ids, sorted
	CreatedBy    string   `json:"created_by"`
}

// EventType implements kernel.Event.
func (DirectConversationCreated) EventType() string { return TypeDirectConversationCreated }

// ParticipantAdded records someone joining a direct conversation (e.g. pulled in by a mention).
// They see its whole history (ADR-0007).
type ParticipantAdded struct {
	SpaceID string `json:"space_id"`
	ActorID string `json:"actor_id"`
	AddedBy string `json:"added_by"`
}

// EventType implements kernel.Event.
func (ParticipantAdded) EventType() string { return TypeParticipantAdded }

// Direct is what decisions need to know about a direct conversation.
type Direct struct {
	Exists       bool
	ID           string
	Participants []string // actor ids
}

// VisibleTo reports whether an actor whose unit (they and their personal agent, ADR-0005) is unit can see the
// conversation: direct conversations are visible to their participants' units (ADR-0007).
func (d Direct) VisibleTo(unit []string) bool {
	if !d.Exists {
		return false
	}
	for _, id := range unit {
		if slices.Contains(d.Participants, id) {
			return true
		}
	}
	return false
}

// MaxParticipants bounds the handles named when starting a direct conversation.
const MaxParticipants = 20

// ErrConversationNotFound is returned for unknown direct conversations and for those the actor can't see,
// so their existence isn't revealed.
var ErrConversationNotFound = kernel.NotFound("conversation_not_found", "no direct conversation with this id",
	"List your direct conversations with GET /v1/conversations (hub conversations).")

// ErrThreadNotFound is returned for unknown threads or messages, and for direct threads the actor can't see.
var ErrThreadNotFound = kernel.NotFound("thread_not_found", "no thread or message with this id",
	"List a channel's threads with GET /v1/channels/{channel}/threads (hub read <channel>).")

// NormalizeHandle lowercases a handle and drops a leading @: "@Bob/Agent" → "bob/agent".
func NormalizeHandle(raw string) string {
	return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(raw), "@"))
}

// Participants is the participant set of a conversation that creatorID starts with the actors named by
// handles: the creator plus everyone named, deduplicated and sorted, so the same people always make the
// same set. resolved maps normalized handles to actor ids; naming an unknown handle is an error.
func Participants(creatorID string, handles []string, resolved map[string]string) ([]string, error) {
	if len(handles) == 0 {
		return nil, kernel.Invalid("no_participants", "name at least one person or agent to talk to",
			"Pass handles such as bob or bob/agent.")
	}
	if len(handles) > MaxParticipants {
		return nil, kernel.Invalid("too_many_participants", "a direct conversation can name at most 20 people and agents",
			"Use a channel for larger groups (POST /v1/channels).")
	}
	set := []string{creatorID}
	for _, raw := range handles {
		h := NormalizeHandle(raw)
		id, ok := resolved[h]
		if !ok {
			return nil, kernel.NotFound("actor_not_found", "nobody has the handle @"+h,
				"People are @<handle> and their agents @<handle>/agent; list people with GET /v1/users.")
		}
		if !slices.Contains(set, id) {
			set = append(set, id)
		}
	}
	slices.Sort(set)
	return set, nil
}

// StartDirect starts a direct conversation with exactly these participants, unless existing (the conversation
// with exactly this participant set, if any) is there: talking to the same people continues that conversation.
func StartDirect(existing Direct, spaceID, creatorID string, participants []string) ([]kernel.Event, error) {
	if existing.Exists {
		return nil, nil
	}
	return []kernel.Event{DirectConversationCreated{SpaceID: spaceID, Participants: participants, CreatedBy: creatorID}}, nil
}

// PostDirect starts a thread in a direct conversation: every top-level message does. unit is the author's unit.
// Mentioned actors who aren't participants yet are added first.
func PostDirect(d Direct, unit []string, actorID, messageID, body string, attached []cards.Card, mentions []string, hop int) ([]kernel.Event, error) {
	if !d.VisibleTo(unit) {
		return nil, ErrConversationNotFound
	}
	return postDirect(d, actorID, messageID, messageID, body, attached, mentions, hop)
}

// ReplyDirect adds a message to a thread in a direct conversation, like PostDirect.
func ReplyDirect(d Direct, unit []string, threadID, actorID, messageID, body string, attached []cards.Card, mentions []string, hop int) ([]kernel.Event, error) {
	if !d.VisibleTo(unit) {
		return nil, ErrThreadNotFound
	}
	return postDirect(d, actorID, messageID, threadID, body, attached, mentions, hop)
}

func postDirect(d Direct, actorID, messageID, threadID, body string, attached []cards.Card, mentions []string, hop int) ([]kernel.Event, error) {
	body, attached, err := checkContent(body, attached)
	if err != nil {
		return nil, err
	}
	var events []kernel.Event
	for _, id := range mentions {
		if !slices.Contains(d.Participants, id) {
			events = append(events, ParticipantAdded{SpaceID: d.ID, ActorID: id, AddedBy: actorID})
		}
	}
	return append(events, MessagePosted{
		MessageID: messageID, ThreadID: threadID, SpaceID: d.ID, AuthorID: actorID, Body: body, Mentions: mentions, Cards: attached, Hop: hop,
	}), nil
}

// mention finds @handle and @handle/agent. The character before the @ is checked separately so that e-mail
// addresses (anna@acme.test) don't count.
var mention = regexp.MustCompile(`@([A-Za-z0-9][A-Za-z0-9-]*(?:/[A-Za-z0-9][A-Za-z0-9-]*)?)`)

// MentionedHandles returns the handles mentioned in body (@anna → anna, @anna/agent → anna/agent),
// lowercased and deduplicated, in order of appearance.
func MentionedHandles(body string) []string {
	var out []string
	for _, m := range mention.FindAllStringSubmatchIndex(body, -1) {
		if before, _ := utf8.DecodeLastRuneInString(body[:m[0]]); unicode.IsLetter(before) || unicode.IsDigit(before) || strings.ContainsRune("_.-/@", before) {
			continue
		}
		h := strings.TrimRight(strings.ToLower(body[m[2]:m[3]]), "-")
		if !slices.Contains(out, h) {
			out = append(out, h)
		}
	}
	return out
}

// ResolveMentions maps mentioned handles to actor ids via resolved (handle → id), deduplicated, in order.
// Handles that match nobody stay plain text.
func ResolveMentions(handles []string, resolved map[string]string) []string {
	var out []string
	for _, h := range handles {
		if id, ok := resolved[h]; ok && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}
