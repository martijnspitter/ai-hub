package store

import (
	"slices"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
)

// The event types this projector handles. A type that drops out of the registration would silently stop
// feeding the read model (Rebuild would lose it too), so the list is pinned.
func TestProjectorHandlesExactlyTheseEventTypes(t *testing.T) {
	t.Parallel()
	want := []string{
		domain.TypeChannelCreated,
		domain.TypeChannelRepoSet,
		domain.TypeDirectConversationCreated,
		domain.TypeSwarmChannelOpened,
		domain.TypeSwarmChannelArchived,
		domain.TypeParticipantAdded,
		domain.TypeMemberJoined,
		domain.TypeMemberLeft,
		domain.TypeMessagePosted,
		domain.TypeThreadClosed,
		domain.TypeThreadReopened,
		domain.TypeThreadArchived,
		domain.TypeThreadUnarchived,
		domain.TypeMessageEdited,
		domain.TypeMessageCardUpdated,
		domain.TypeMessageDeleted,
		domain.TypeMessageScheduled,
		domain.TypeMessageScheduleEdited,
		domain.TypeMessageScheduleCancelled,
		domain.TypeMessageScheduleFailed,
		domain.TypeReactionAdded,
		domain.TypeReactionRemoved,
		domain.TypeSpaceStarSet,
	}
	slices.Sort(want)
	if got := NewProjector().router.Types(); !slices.Equal(got, want) {
		t.Fatalf("handled types:\n got %v\nwant %v", got, want)
	}
}
