package store

import (
	"slices"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/domain"
)

// A type that drops out of the registration would silently stop feeding the read model (Rebuild would lose it too).
func TestProjectorHandlesExactlyTheseEventTypes(t *testing.T) {
	t.Parallel()
	want := []string{
		domain.TypeConnectionCreated, domain.TypeConnectionRevoked, domain.TypeEventReceived, domain.TypeThreadIssueLinked, domain.TypeThreadIssueUnlinked,
		"message.deleted", "message.edited", "message.posted",
	}
	slices.Sort(want)
	if got := NewProjector().router.Types(); !slices.Equal(got, want) {
		t.Fatalf("handled types:\n got %v\nwant %v", got, want)
	}
}
