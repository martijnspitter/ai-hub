package store

import (
	"slices"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/domain"
)

// A type that drops out of the registration would silently stop feeding the read model (Rebuild would lose it too).
func TestProjectorHandlesExactlyTheseEventTypes(t *testing.T) {
	t.Parallel()
	want := []string{
		domain.TypeCommandInvoked, domain.TypeCommandStarted, domain.TypeCommandFinished, domain.TypeCommandResultPosted, domain.TypeExtensionRegistered, domain.TypeExtensionUnlinked,
		domain.TypeExtensionOffered, domain.TypeExtensionWithdrawn, domain.TypeCommandTurnedOff, domain.TypeCommandTurnedOn,
	}
	got := NewProjector().Types()
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("handled types: %v, want %v", got, want)
	}
}
