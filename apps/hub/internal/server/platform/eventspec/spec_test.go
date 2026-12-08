package eventspec_test

import (
	"slices"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventspec"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"

	activity "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/activity/events"
	asks "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/events"
	identity "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/events"
	inbox "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/events"
	memory "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/memory/events"
	messaging "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/events"
	onboarding "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/onboarding/events"
	push "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/push/events"
	sessions "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/events"
	swarms "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/swarms/events"
)

// TestTheSpecDescribesExactlyTheEventsTheModulesEmit: the other direction of each module's test. A payload left in
// EventPayloads after its event was removed would give the web a type for an event that never comes.
func TestTheSpecDescribesExactlyTheEventsTheModulesEmit(t *testing.T) {
	t.Parallel()
	var types []string
	for _, all := range [][]kernel.Event{activity.All, asks.All, identity.All, inbox.All, memory.All, messaging.All, onboarding.All, push.All, sessions.All, swarms.All} {
		for _, e := range all {
			types = append(types, e.EventType())
		}
	}
	slices.Sort(types)
	if got := eventspec.SpecTypes(t); !slices.Equal(got, types) {
		t.Errorf("EventPayloads and the modules' events differ:\n spec    %v\n modules %v", got, types)
	}
}
