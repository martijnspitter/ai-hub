package events_test

import (
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/events"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventspec"
)

// TestEventsMatchTheSpec: connections's events are complete, and packages/api/openapi.yaml (EventPayloads) describes each payload
// exactly as the server writes it, so the web's generated payload types can't drift (#487).
func TestEventsMatchTheSpec(t *testing.T) {
	t.Parallel()
	eventspec.CheckComplete(t, "../domain", events.All)
	eventspec.Check(t, events.All)
}
