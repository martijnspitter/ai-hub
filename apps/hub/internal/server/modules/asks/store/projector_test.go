package store

import (
	"slices"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/domain"
	messagingevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/events"
)

// The event types this projector handles. A type that drops out of the registration would silently stop
// feeding the read model (Rebuild would lose it too), so the list is pinned.
func TestProjectorHandlesExactlyTheseEventTypes(t *testing.T) {
	t.Parallel()
	want := []string{
		domain.TypeAskCreated,
		domain.TypeAskAnswered,
		domain.TypeAskExpired,
		domain.TypeAskCancelled,
		messagingevents.TypeMessageDeleted,
		domain.TypeWakeRequested,
		domain.TypeWakeAsked,
		domain.TypeGrantCreated,
		domain.TypeGrantRevoked,
		domain.TypeHandoffRequested,
		domain.TypeHandoffAccepted,
		domain.TypeHandoffDeclined,
		domain.TypeHandoffWorking,
		domain.TypeHandoffFinished,
		domain.TypeScopeRequested,
		domain.TypeScopeGranted,
		domain.TypeScopeDenied,
		domain.TypeScopeExpired,
		domain.TypePolicyChanged,
	}
	slices.Sort(want)
	if got := NewProjector().router.Types(); !slices.Equal(got, want) {
		t.Fatalf("handled types:\n got %v\nwant %v", got, want)
	}
}
