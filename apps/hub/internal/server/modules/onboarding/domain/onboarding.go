// Package domain holds the onboarding rules (#260, docs/design/onboarding.md §3.3): the "Get started" checklist of a
// person. Its items tick themselves from things that already happened (events other modules wrote); the only fact this
// module writes is the person dismissing the checklist. Pure: no IO.
package domain

import (
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// TypeDismissed is the event type of Dismissed.
const TypeDismissed = "onboarding.dismissed"

// Dismissed records that a person hid their checklist for good. Subject onboarding:<user id>, scope actor:<user id>.
type Dismissed struct {
	UserID string `json:"user_id"`
}

// EventType implements kernel.Event.
func (Dismissed) EventType() string { return TypeDismissed }

// Item keys. The web labels them by key (onboarding.checklist.<key>), so they are part of the contract.
const (
	ItemSignedIn     = "signed_in"
	ItemHubLogin     = "hub_login"
	ItemRunner       = "runner"
	ItemFirstMessage = "first_message"
	ItemFirstAnswer  = "first_answer"
	ItemProfile      = "profile"
	ItemChannel      = "channel"
	ItemInvite       = "invite" // admins only
)

// Progress is what the hub knows about one person's onboarding: when each thing first happened (nil: not yet).
type Progress struct {
	UserID string
	Admin  bool
	// JoinedAt is the person's first sign-in (user.joined).
	JoinedAt time.Time
	// AgentID is their personal agent; SpaceID the direct conversation with it ("" until it exists).
	AgentID, SpaceID string
	RunnerAt         *time.Time // a runner was registered for the agent
	FirstMessageAt   *time.Time // the person's first message to the agent
	FirstAnswerAt    *time.Time // the agent's first message after that
	ProfileAt        *time.Time // the owner described the agent
	ChannelAt        *time.Time // the person joined (or created) a channel
	DismissedAt      *time.Time
	// Test is the first message the person sent their agent and how far it got (#800); nil before they sent one.
	Test *Attempt
}

// Facts are what the projector reads out of events of other modules, free of their payload types.
type (
	// AgentRegistered: the person's personal agent exists.
	AgentRegistered struct{ AgentID string }
	// DirectCreated: a direct conversation between these actors exists.
	DirectCreated struct {
		SpaceID      string
		Participants []string
	}
	// MessagePosted: an author posted in a space.
	MessagePosted struct {
		SpaceID, ThreadID, MessageID, AuthorID, Body string
		At                                           time.Time
	}
	// RunnerRegistered: a runner was registered for the person's agent.
	RunnerRegistered struct{ At time.Time }
	// ProfileUpdated: the owner changed the agent's profile.
	ProfileUpdated struct{ At time.Time }
	// ChannelJoined: the person joined a space that isn't a direct conversation.
	ChannelJoined struct{ At time.Time }
	// RoleChanged: the person's role changed.
	RoleChanged struct{ Admin bool }
	// DismissedAt: the person dismissed the checklist.
	DismissedAt struct{ At time.Time }
	// SessionStarted: a runner started a session of an agent in a thread (thread_session.started).
	SessionStarted struct {
		SessionID, AgentID, ThreadID, RunnerID string
		At                                     time.Time
	}
	// SessionHeld: the holder of a session reported its state (thread_session.held), with the note it gave.
	SessionHeld struct {
		SessionID, AgentID, State, Note string
		At                              time.Time
	}
	// SessionReleased: a session's hold ended, with the reason when it ended on its own (thread_session.released).
	SessionReleased struct{ SessionID, AgentID, Reason string }
	// AskCreated: someone asked someone for something (ask.created).
	AskCreated struct{ AskID, AskedBy, Kind string }
)

// Apply returns p with fact f taken into account. Facts only ever set a time once: the first occurrence stays.
func (p Progress) Apply(f any) Progress {
	first := func(cur *time.Time, at time.Time) *time.Time {
		if cur != nil {
			return cur
		}
		return &at
	}
	switch f := f.(type) {
	case AgentRegistered:
		p.AgentID = f.AgentID
	case DirectCreated:
		if p.AgentID != "" && p.SpaceID == "" && has(f.Participants, p.UserID) && has(f.Participants, p.AgentID) {
			p.SpaceID = f.SpaceID
		}
	case MessagePosted:
		switch {
		case p.SpaceID == "" || f.SpaceID != p.SpaceID:
		case f.AuthorID == p.UserID:
			p.FirstMessageAt = first(p.FirstMessageAt, f.At)
			p = p.testMessage(f)
		case f.AuthorID == p.AgentID && p.FirstMessageAt != nil:
			// An answer is a reply: an agent speaking before the person did (a greeting) isn't one.
			p.FirstAnswerAt = first(p.FirstAnswerAt, f.At)
			p = p.testReply(f)
		}
	case SessionStarted:
		p = p.testSessionStarted(f)
	case SessionHeld:
		p = p.testSessionHeld(f)
	case SessionReleased:
		p = p.testSessionReleased(f)
	case AskCreated:
		p = p.testAsk(f)
	case RunnerRegistered:
		p.RunnerAt = first(p.RunnerAt, f.At)
	case ProfileUpdated:
		p.ProfileAt = first(p.ProfileAt, f.At)
	case ChannelJoined:
		p.ChannelAt = first(p.ChannelAt, f.At)
	case RoleChanged:
		p.Admin = f.Admin
	case DismissedAt:
		p.DismissedAt = first(p.DismissedAt, f.At)
	}
	return p
}

func has(ids []string, id string) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

// Context is what a checklist needs besides the person's progress.
type Context struct {
	// People is how many people have joined the hub (an admin's "invite your team" ticks when it is more than one).
	People int
	// CLISignedIn: the person has a token from `hub login` (credentials aren't events, so the identity module says).
	CLISignedIn bool
}

// Item is one line of the checklist.
type Item struct {
	Key      string
	Required bool
	Done     bool
	DoneAt   *time.Time
}

// Checklist is a person's checklist: what they see.
type Checklist struct {
	Items     []Item
	Dismissed bool
	// Done: every required item is done.
	Done bool
	// Visible: show it in the app's chrome: neither dismissed nor done (no timer: it never fades by itself).
	Visible bool
}

// Build derives the checklist from progress. Items 1-5 are required; the extras follow, admin items only for admins.
func Build(p Progress, c Context) Checklist {
	item := func(key string, required, done bool, at *time.Time) Item {
		return Item{Key: key, Required: required, Done: done, DoneAt: at}
	}
	signedIn := p.JoinedAt
	items := []Item{
		item(ItemSignedIn, true, true, &signedIn),
		item(ItemHubLogin, true, c.CLISignedIn, nil),
		item(ItemRunner, true, p.RunnerAt != nil, p.RunnerAt),
		item(ItemFirstMessage, true, p.FirstMessageAt != nil, p.FirstMessageAt),
		item(ItemFirstAnswer, true, p.FirstAnswerAt != nil, p.FirstAnswerAt),
		item(ItemProfile, false, p.ProfileAt != nil, p.ProfileAt),
		item(ItemChannel, false, p.ChannelAt != nil, p.ChannelAt),
	}
	if p.Admin {
		items = append(items, item(ItemInvite, false, c.People > 1, nil))
	}
	done := true
	for _, it := range items {
		if it.Required && !it.Done {
			done = false
		}
	}
	dismissed := p.DismissedAt != nil
	return Checklist{Items: items, Dismissed: dismissed, Done: done, Visible: !dismissed && !done}
}

// Dismiss decides to hide the checklist; dismissing it twice records nothing.
func Dismiss(p Progress) ([]kernel.Event, error) {
	if p.DismissedAt != nil {
		return nil, nil
	}
	return []kernel.Event{Dismissed{UserID: p.UserID}}, nil
}
