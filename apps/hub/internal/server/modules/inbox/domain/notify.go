package domain

import (
	"slices"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Notification settings (#295): per person or agent, per channel and per thread, how much of what happens there needs
// their attention. They are private to the actor's unit and decide only which items the inbox policy creates: an ask
// and a direct mention always reach the person, whatever they muted.

// Event types.
const (
	TypeSpaceNotifySet  = "space.notify_set"
	TypeThreadNotifySet = "thread.notify_set"
)

// Modes of a channel or thread.
const (
	ModeNormal    = "normal"    // the default: replies to threads you posted in, direct messages, mentions, asks
	ModeMuted     = "muted"     // only asks and mentions
	ModeFollowing = "following" // everything: every message of the thread, or of every thread of the channel
)

// Modes are all modes.
var Modes = []string{ModeNormal, ModeMuted, ModeFollowing}

// SpaceNotifySet records that an actor chose a mode for a channel. Version 1.
type SpaceNotifySet struct {
	ActorID string `json:"actor_id"`
	SpaceID string `json:"space_id"`
	Mode    string `json:"mode"`
}

// EventType implements kernel.Event.
func (SpaceNotifySet) EventType() string { return TypeSpaceNotifySet }

// ThreadNotifySet records that an actor chose a mode for a thread. Version 1.
type ThreadNotifySet struct {
	ActorID  string `json:"actor_id"`
	ThreadID string `json:"thread_id"`
	Mode     string `json:"mode"`
}

// EventType implements kernel.Event.
func (ThreadNotifySet) EventType() string { return TypeThreadNotifySet }

// ErrInvalidMode is returned for a mode that is not one of Modes.
var ErrInvalidMode = kernel.Invalid("invalid_notify_mode", "unknown notification mode", "Use normal, muted or following.")

// SetSpaceMode decides a channel's setting: current is the mode now. Choosing the mode already set records nothing.
func SetSpaceMode(actorID, spaceID, current, mode string) ([]kernel.Event, error) {
	if !slices.Contains(Modes, mode) {
		return nil, ErrInvalidMode
	}
	if mode == current {
		return nil, nil
	}
	return []kernel.Event{SpaceNotifySet{ActorID: actorID, SpaceID: spaceID, Mode: mode}}, nil
}

// SetThreadMode decides a thread's setting, like SetSpaceMode.
func SetThreadMode(actorID, threadID, current, mode string) ([]kernel.Event, error) {
	if !slices.Contains(Modes, mode) {
		return nil, ErrInvalidMode
	}
	if mode == current {
		return nil, nil
	}
	return []kernel.Event{ThreadNotifySet{ActorID: actorID, ThreadID: threadID, Mode: mode}}, nil
}

// Effective is the mode that applies to an actor for a message: a thread's own setting wins over its channel's. Both
// maps are keyed by actor id; a missing entry is normal.
func Effective(thread, space map[string]string, actorID string) string {
	if m := thread[actorID]; m == ModeMuted || m == ModeFollowing {
		return m
	}
	if m := space[actorID]; m == ModeMuted || m == ModeFollowing {
		return m
	}
	return ModeNormal
}
