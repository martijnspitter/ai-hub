package domain

import "github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"

// Stars (#654): a person pins a channel or direct conversation, for themselves only. A star is the person's own
// setting, like a notification mode: it changes nothing anyone else sees, and the event is scoped to the person's own
// unit. The person is the event's actor.

// TypeSpaceStarSet is the event type of a person starring or unstarring a space.
const TypeSpaceStarSet = "space.star_set"

// SpaceStarSet records that the event's actor starred (or unstarred) a channel or direct conversation. Version 1.
type SpaceStarSet struct {
	SpaceID string `json:"space_id"`
	Starred bool   `json:"starred"`
}

// EventType implements kernel.Event.
func (SpaceStarSet) EventType() string { return TypeSpaceStarSet }

// SetStar decides a star: current is whether the actor has the space starred now. Setting what is already set
// records nothing.
func SetStar(spaceID string, current, starred bool) []kernel.Event {
	if current == starred {
		return nil
	}
	return []kernel.Event{SpaceStarSet{SpaceID: spaceID, Starred: starred}}
}
