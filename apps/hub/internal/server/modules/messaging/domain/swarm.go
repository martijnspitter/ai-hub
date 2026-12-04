package domain

import (
	"slices"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Swarm channel event types (#175).
const (
	TypeSwarmChannelOpened   = "swarm_channel.opened"
	TypeSwarmChannelArchived = "swarm_channel.archived"
)

// SwarmChannelOpened records a swarm channel a personal agent opens for its swarm.
type SwarmChannelOpened struct {
	SpaceID string `json:"space_id"`
	AgentID string `json:"agent_id"`
	Title   string `json:"title"`
}

// EventType implements kernel.Event.
func (SwarmChannelOpened) EventType() string { return TypeSwarmChannelOpened }

// SwarmChannelArchived records that the swarm's work is done: nothing is written there any more.
type SwarmChannelArchived struct {
	SpaceID string `json:"space_id"`
}

// EventType implements kernel.Event.
func (SwarmChannelArchived) EventType() string { return TypeSwarmChannelArchived }

// SwarmChannel is what decisions need to know about a swarm channel. Only the agent that opened it writes there;
// its unit (the agent and its owner) reads it, and nobody else sees it.
type SwarmChannel struct {
	Exists   bool
	ID       string
	AgentID  string
	Archived bool
}

// VisibleTo reports whether an actor whose unit is unit can see the swarm channel.
func (c SwarmChannel) VisibleTo(unit []string) bool {
	return c.Exists && slices.Contains(unit, c.AgentID)
}

var (
	// ErrSwarmChannelNotFound is returned for unknown swarm channels and those the actor can't see.
	ErrSwarmChannelNotFound = kernel.NotFound("swarm_channel_not_found", "no swarm channel with this id",
		"Swarm channels are visible only to the agent that leads the swarm and its owner (hub swarm status).")
	// ErrSwarmReadOnly is returned when someone but the swarm writes in a swarm channel.
	ErrSwarmReadOnly = kernel.Forbidden("swarm_channel_read_only", "only the swarm writes in a swarm channel",
		"Talk to your agent in its own thread: it directs its sub-agents.")
	// ErrSwarmArchived is returned for writes to an archived swarm channel.
	ErrSwarmArchived = kernel.Conflict("swarm_channel_archived", "this swarm channel is archived: its work is done",
		"Start a new swarm for new work (hub swarm start).")
)

// OpenSwarmChannel opens a swarm channel for agentID.
func OpenSwarmChannel(spaceID, agentID, title string) ([]kernel.Event, error) {
	return []kernel.Event{SwarmChannelOpened{SpaceID: spaceID, AgentID: agentID, Title: title}}, nil
}

// ArchiveSwarmChannel archives the swarm channel; a no-op once archived. Only its agent may.
func ArchiveSwarmChannel(c SwarmChannel, unit []string) ([]kernel.Event, error) {
	if !c.VisibleTo(unit) {
		return nil, ErrSwarmChannelNotFound
	}
	if c.Archived {
		return nil, nil
	}
	return []kernel.Event{SwarmChannelArchived{SpaceID: c.ID}}, nil
}

// PostSwarm starts a thread in the swarm channel. Mentions are dropped: nobody is woken from there.
func PostSwarm(c SwarmChannel, unit []string, actorID, messageID, body string, attached []cards.Card, hop int) ([]kernel.Event, error) {
	return postSwarm(c, unit, actorID, messageID, messageID, body, attached, hop, ErrSwarmChannelNotFound)
}

// ReplySwarm adds a message to a thread in the swarm channel, like PostSwarm.
func ReplySwarm(c SwarmChannel, unit []string, threadID, actorID, messageID, body string, attached []cards.Card, hop int) ([]kernel.Event, error) {
	return postSwarm(c, unit, actorID, messageID, threadID, body, attached, hop, ErrThreadNotFound)
}

func postSwarm(c SwarmChannel, unit []string, actorID, messageID, threadID, body string, attached []cards.Card, hop int, notFound error) ([]kernel.Event, error) {
	switch {
	case !c.VisibleTo(unit):
		return nil, notFound
	case actorID != c.AgentID:
		return nil, ErrSwarmReadOnly
	case c.Archived:
		return nil, ErrSwarmArchived
	}
	body, attached, err := checkContent(body, attached)
	if err != nil {
		return nil, err
	}
	return []kernel.Event{MessagePosted{
		MessageID: messageID, ThreadID: threadID, SpaceID: c.ID, AuthorID: actorID, Body: body, Cards: attached, Hop: hop,
	}}, nil
}
