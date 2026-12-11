package store

import (
	"slices"
	"testing"

	asksevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/events"
	extensionsevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/events"
	messagingevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/events"
	sessionsevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/events"
)

// The event types this projector handles. A type that drops out of the registration would silently stop
// feeding the read model (Rebuild would lose it too), so the list is pinned.
func TestProjectorHandlesExactlyTheseEventTypes(t *testing.T) {
	t.Parallel()
	want := []string{
		asksevents.TypeWakeRequested,
		asksevents.TypeWakeAsked,
		asksevents.TypeAskAnswered,
		asksevents.TypeAskExpired,
		asksevents.TypeAskCancelled,
		sessionsevents.TypeSessionStarted,
		sessionsevents.TypeSessionHeld,
		sessionsevents.TypeSessionReleased,
		messagingevents.TypeMessagePosted,
		extensionsevents.TypeCommandInvoked,
		extensionsevents.TypeCommandFinished,
	}
	slices.Sort(want)
	if got := NewProjector().router.Types(); !slices.Equal(got, want) {
		t.Fatalf("handled types:\n got %v\nwant %v", got, want)
	}
}
