package store

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	messagingevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/events"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/overview/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// A type that drops out of the registration would silently stop feeding the read model (Rebuild would lose it too).
func TestProjectorHandlesExactlyTheseEventTypes(t *testing.T) {
	t.Parallel()
	want := []string{
		domain.TypeOverviewUpdated,
		messagingevents.TypeMessageCardUpdated,
		messagingevents.TypeMessageEdited,
		messagingevents.TypeMessagePosted,
	}
	got := NewProjector().Types()
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("handled types: %v, want %v", got, want)
	}
}

// TestHistoricalStatusCardsOfAgentsAreUpdates: a status@1 card in a message an agent posted before the Overview existed
// is read as an update by the agent, a person's is not, and a deleted message's (blanked cards) changes nothing; the same
// card twice records nothing the second time. This is what a rebuild replays.
func TestHistoricalStatusCardsOfAgentsAreUpdates(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, testpg.Database(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // rolled back after the test
	person, agent := kernel.NewID("usr"), kernel.NewID("agt")
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	card := cards.Card{Type: "status", Version: 1, Data: json.RawMessage(`{"title":"#87","state":"blocked","goal":"Edit messages","steps":[{"title":"CLI","state":"done"}]}`)}
	posted := func(actor string, cs ...cards.Card) eventstore.Recorded {
		payload, _ := json.Marshal(messagingevents.MessagePosted{MessageID: "msg_2", ThreadID: "msg_1", Cards: cs})
		return eventstore.Recorded{Type: messagingevents.TypeMessagePosted, ActorID: actor, OccurredAt: at, Payload: payload}
	}
	p := NewProjector()
	for _, e := range []eventstore.Recorded{posted(person, card), posted(agent), posted(agent, card), posted(agent, card)} {
		if err := p.Project(ctx, tx, e); err != nil {
			t.Fatal(err)
		}
	}
	o, err := Current(ctx, New(tx), "msg_1")
	if err != nil {
		t.Fatal(err)
	}
	if o.Version != 1 || o.Status != "blocked" || o.Goal != "Edit messages" || len(o.Steps) != 1 {
		t.Fatalf("the agent's card, once: %+v", o)
	}
	updates, err := New(tx).ListOverviewUpdates(ctx, ListOverviewUpdatesParams{ThreadID: "msg_1", Limit: 10})
	if err != nil || len(updates) != 1 || updates[0].ActorID != agent {
		t.Fatalf("updates: %+v %v", updates, err)
	}
}
