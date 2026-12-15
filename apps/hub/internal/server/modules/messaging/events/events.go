// Package events is the read-only vocabulary of messaging's events (ADR-0015, #487): the event type constants and the payload
// structs, for the modules, the projectors and the tests that read them. messaging/domain owns and emits them (this package
// only re-exports, so the shape has one definition); read them from here instead of keeping a private copy.
// The same payloads are described in packages/api/openapi.yaml (EventPayloads), and a test of this package fails when
// the two drift.
package events

import (
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeChannelCreated            = domain.TypeChannelCreated            // channel.created
	TypeChannelRepoSet            = domain.TypeChannelRepoSet            // channel.repo_set
	TypeDirectConversationCreated = domain.TypeDirectConversationCreated // direct_conversation.created
	TypeMemberJoined              = domain.TypeMemberJoined              // space.member_joined
	TypeMemberLeft                = domain.TypeMemberLeft                // space.member_left
	TypeMessageCardUpdated        = domain.TypeMessageCardUpdated        // message.card_updated
	TypeMessageDeleted            = domain.TypeMessageDeleted            // message.deleted
	TypeMessageEdited             = domain.TypeMessageEdited             // message.edited
	TypeMessagePosted             = domain.TypeMessagePosted             // message.posted
	TypeMessageScheduleCancelled  = domain.TypeMessageScheduleCancelled  // message.schedule_cancelled
	TypeMessageScheduleEdited     = domain.TypeMessageScheduleEdited     // message.schedule_edited
	TypeMessageScheduleFailed     = domain.TypeMessageScheduleFailed     // message.schedule_failed
	TypeMessageScheduled          = domain.TypeMessageScheduled          // message.scheduled
	TypeParticipantAdded          = domain.TypeParticipantAdded          // direct_conversation.participant_added
	TypeReactionAdded             = domain.TypeReactionAdded             // reaction.added
	TypeReactionRemoved           = domain.TypeReactionRemoved           // reaction.removed
	TypeSpaceStarSet              = domain.TypeSpaceStarSet              // space.star_set
	TypeSwarmChannelArchived      = domain.TypeSwarmChannelArchived      // swarm_channel.archived
	TypeSwarmChannelOpened        = domain.TypeSwarmChannelOpened        // swarm_channel.opened
	TypeThreadArchived            = domain.TypeThreadArchived            // thread.archived
	TypeThreadClosed              = domain.TypeThreadClosed              // thread.closed
	TypeThreadReopened            = domain.TypeThreadReopened            // thread.reopened
	TypeThreadUnarchived          = domain.TypeThreadUnarchived          // thread.unarchived
)

// Payloads.
type (
	// ChannelCreated is channel.created: records a new channel.
	ChannelCreated = domain.ChannelCreated
	// ChannelRepoSet is channel.repo_set: records that a member set or cleared (Repo "") the repo of a channel.
	ChannelRepoSet = domain.ChannelRepoSet
	// DirectConversationCreated is direct_conversation.created: records a new direct conversation between people and/or agents.
	DirectConversationCreated = domain.DirectConversationCreated
	// MemberJoined is space.member_joined: records an actor joining a space.
	MemberJoined = domain.MemberJoined
	// MemberLeft is space.member_left: records an actor leaving a space.
	MemberLeft = domain.MemberLeft
	// MessageCardUpdated is message.card_updated: records that the hub updated one of its own cards on a message in place, e.g.
	MessageCardUpdated = domain.MessageCardUpdated
	// MessageDeleted is message.deleted: records that a message was deleted.
	MessageDeleted = domain.MessageDeleted
	// MessageEdited is message.edited: records an edit.
	MessageEdited = domain.MessageEdited
	// MessagePosted is message.posted: records a message.
	MessagePosted = domain.MessagePosted
	// MessageScheduleCancelled is message.schedule_cancelled: records that its author cancelled a scheduled message.
	MessageScheduleCancelled = domain.MessageScheduleCancelled
	// MessageScheduleEdited is message.schedule_edited: records a change of a pending scheduled message: what it says and when it is sent, now, and its
	MessageScheduleEdited = domain.MessageScheduleEdited
	// MessageScheduleFailed is message.schedule_failed: records that a scheduled message could not be posted at its time: Code and Message are the problem
	MessageScheduleFailed = domain.MessageScheduleFailed
	// MessageScheduled is message.scheduled: records a message written now to be posted later, as AuthorID.
	MessageScheduled = domain.MessageScheduled
	// ParticipantAdded is direct_conversation.participant_added: records someone joining a direct conversation (e.g.
	ParticipantAdded = domain.ParticipantAdded
	// ReactionAdded is reaction.added: records that the event's actor reacted to a message.
	ReactionAdded = domain.ReactionAdded
	// ReactionRemoved is reaction.removed: records that the event's actor took their reaction back.
	ReactionRemoved = domain.ReactionRemoved
	// SpaceStarSet is space.star_set: records that the event's actor starred or unstarred a channel or direct conversation.
	SpaceStarSet = domain.SpaceStarSet
	// SwarmChannelArchived is swarm_channel.archived: records that the swarm's work is done.
	SwarmChannelArchived = domain.SwarmChannelArchived
	// SwarmChannelOpened is swarm_channel.opened: records a swarm channel a personal agent opens for its swarm.
	SwarmChannelOpened = domain.SwarmChannelOpened
	// ThreadArchived is thread.archived: records that a thread that stayed closed was archived.
	ThreadArchived = domain.ThreadArchived
	// ThreadClosed is thread.closed: records that a thread was closed.
	ThreadClosed = domain.ThreadClosed
	// ThreadReopened is thread.reopened: records that a closed thread is open again.
	ThreadReopened = domain.ThreadReopened
	// ThreadUnarchived is thread.unarchived: records that an archived thread is back among the others (it is reopened right after).
	ThreadUnarchived = domain.ThreadUnarchived
)

// All has one zero value of every event this module emits, in a stable order.
var All = []kernel.Event{
	ChannelCreated{},
	ChannelRepoSet{},
	DirectConversationCreated{},
	MemberJoined{},
	MemberLeft{},
	MessageCardUpdated{},
	MessageDeleted{},
	MessageEdited{},
	MessagePosted{},
	MessageScheduleCancelled{},
	MessageScheduleEdited{},
	MessageScheduleFailed{},
	MessageScheduled{},
	ParticipantAdded{},
	ReactionAdded{},
	ReactionRemoved{},
	SpaceStarSet{},
	SwarmChannelArchived{},
	SwarmChannelOpened{},
	ThreadArchived{},
	ThreadClosed{},
	ThreadReopened{},
	ThreadUnarchived{},
}
