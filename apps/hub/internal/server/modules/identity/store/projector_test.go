package store

import (
	"slices"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
)

// The event types this projector handles. A type that drops out of the registration would silently stop
// feeding the read model (Rebuild would lose it too), so the list is pinned.
func TestProjectorHandlesExactlyTheseEventTypes(t *testing.T) {
	t.Parallel()
	want := []string{
		domain.TypeUserJoined,
		domain.TypeLoginLinked,
		domain.TypeAgentRegistered,
		domain.TypeAgentProfileUpdated,
		domain.TypeUserProfileUpdated,
		domain.TypeUserDeactivated,
		domain.TypeUserReactivated,
		domain.TypeUserRoleChanged,
		domain.TypeOrgNamed,
		domain.TypeOrgAllowListChanged,
		domain.TypeTokensRevoked,
		domain.TypeRunnerRegistered,
		domain.TypeRunnerPresenceChanged,
		domain.TypeRunnerInventoryReported,
		domain.TypeRepoDiscovered,
		domain.TypeRepoAdded,
		domain.TypeRepoRemoved,
		domain.TypeRunnerRevoked,
		domain.TypeRunnerKeepAwakeSet,
		domain.TypeRunnerKeepingAwake,
		domain.TypeRunnerRepoPlacementSet,
		domain.TypeRunnerRepoPlacementChecked,
	}
	slices.Sort(want)
	if got := NewProjector().router.Types(); !slices.Equal(got, want) {
		t.Fatalf("handled types:\n got %v\nwant %v", got, want)
	}
}
