package events_test

import (
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/events"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventspec"
)

// TestEventsMatchTheSpec: the artifacts' events are complete, and packages/api/openapi.yaml (EventPayloads) describes each payload
// exactly as the server writes it, so the web's generated payload types can't drift (#487).
func TestEventsMatchTheSpec(t *testing.T) {
	t.Parallel()
	eventspec.CheckComplete(t, "../domain", events.All)
	eventspec.Check(t, events.All)
}

// TestDiffContentMatchesTheSpec: the Go type the hub validates and stores a diff with (domain.DiffContent) has exactly the properties
// and types of DiffContentV1, the schema clients are generated from (ADR-0036, #443).
func TestDiffContentMatchesTheSpec(t *testing.T) {
	t.Parallel()
	eventspec.CheckSchema(t, "DiffContentV1", domain.DiffContent{})
}
