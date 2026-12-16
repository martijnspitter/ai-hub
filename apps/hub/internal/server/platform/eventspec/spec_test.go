package eventspec_test

import (
	"slices"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventspec"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"

	activity "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/activity/events"
	artifacts "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/events"
	asks "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/events"
	connections "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/events"
	extensions "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/events"
	identity "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/events"
	inbox "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/events"
	inboxstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/store"
	memory "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/memory/events"
	messaging "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/events"
	onboarding "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/onboarding/events"
	overview "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/overview/events"
	push "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/push/events"
	sessions "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/events"
	swarms "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/swarms/events"
)

// TestTheSpecDescribesExactlyTheEventsTheModulesEmit: the other direction of each module's test. A payload left in
// EventPayloads after its event was removed would give the web a type for an event that never comes.
func TestTheSpecDescribesExactlyTheEventsTheModulesEmit(t *testing.T) {
	t.Parallel()
	var types []string
	for _, all := range [][]kernel.Event{activity.All, artifacts.All, asks.All, connections.All, extensions.All, identity.All, inbox.All, memory.All, messaging.All, onboarding.All, overview.All, push.All, sessions.All, swarms.All} {
		for _, e := range all {
			types = append(types, e.EventType())
		}
	}
	slices.Sort(types)
	if got := eventspec.SpecTypes(t); !slices.Equal(got, types) {
		t.Errorf("EventPayloads and the modules' events differ:\n spec    %v\n modules %v", got, types)
	}
}

// TestEventPayloadsKeepTheirGoldenSchema: the log is immutable, so a payload that changes without a version bump and an
// upcaster would decode old events into zero values and make Rebuild differ silently (#488). Each type's current version
// is checked against testdata/events/<type>@<version>.json.
func TestEventPayloadsKeepTheirGoldenSchema(t *testing.T) {
	t.Parallel()
	upcastFrom := map[string][]int{}
	for _, u := range inboxstore.Upcasters() { // the only module with upcasters; add the others here (server.go builds the store)
		upcastFrom[u.Type] = append(upcastFrom[u.Type], u.From)
	}
	var all []kernel.Event
	for _, es := range [][]kernel.Event{activity.All, artifacts.All, asks.All, extensions.All, identity.All, inbox.All, memory.All, messaging.All, onboarding.All, overview.All, push.All, sessions.All, swarms.All} {
		all = append(all, es...)
	}
	eventspec.CheckGolden(t, all, upcastFrom)
}
