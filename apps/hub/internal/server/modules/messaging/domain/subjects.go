package domain

// Subject is the aggregate an event belongs to, which the event store orders and locks on (ADR-0015). Every messaging
// event names its own, so the subject sits next to the event and not in a switch that a new event can be left out of.

// Subject implements the event subject.
func (e ChannelCreated) Subject() string { return "space:" + e.SpaceID }

// Subject implements the event subject.
func (e MemberJoined) Subject() string { return "space:" + e.SpaceID }

// Subject implements the event subject.
func (e MemberLeft) Subject() string { return "space:" + e.SpaceID }

// Subject implements the event subject.
func (e ChannelRepoSet) Subject() string { return "space:" + e.SpaceID }

// Subject implements the event subject.
func (e DirectConversationCreated) Subject() string { return "space:" + e.SpaceID }

// Subject implements the event subject.
func (e ParticipantAdded) Subject() string { return "space:" + e.SpaceID }

// Subject implements the event subject.
func (e SwarmChannelOpened) Subject() string { return "space:" + e.SpaceID }

// Subject implements the event subject.
func (e SwarmChannelArchived) Subject() string { return "space:" + e.SpaceID }

// Subject implements the event subject.
func (e ThreadClosed) Subject() string { return "thread:" + e.ThreadID }

// Subject implements the event subject.
func (e ThreadReopened) Subject() string { return "thread:" + e.ThreadID }

// Subject implements the event subject.
func (e ThreadArchived) Subject() string { return "thread:" + e.ThreadID }

// Subject implements the event subject.
func (e ThreadUnarchived) Subject() string { return "thread:" + e.ThreadID }

// Subject implements the event subject.
func (e MessagePosted) Subject() string { return "thread:" + e.ThreadID }

// Subject implements the event subject.
func (e MessageDeleted) Subject() string { return "thread:" + e.ThreadID }

// Subject implements the event subject.
func (e MessageEdited) Subject() string { return "thread:" + e.ThreadID }

// Subject implements the event subject.
func (e MessageCardUpdated) Subject() string { return "thread:" + e.ThreadID }

// Subject implements the event subject. A scheduled message's events share the subject of the thread it is for (the new
// thread's own id, fixed when scheduling), so deleting the message redacts them with its other events.
func (e MessageScheduled) Subject() string { return "thread:" + e.ThreadID }

// Subject implements the event subject.
func (e MessageScheduleEdited) Subject() string { return "thread:" + e.ThreadID }

// Subject implements the event subject.
func (e MessageScheduleCancelled) Subject() string { return "thread:" + e.ThreadID }

// Subject implements the event subject.
func (e MessageScheduleFailed) Subject() string { return "thread:" + e.ThreadID }

// Subject implements the event subject.
func (e ReactionAdded) Subject() string { return "thread:" + e.ThreadID }

// Subject implements the event subject.
func (e ReactionRemoved) Subject() string { return "thread:" + e.ThreadID }
