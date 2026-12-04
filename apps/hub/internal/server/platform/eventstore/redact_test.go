package eventstore_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

type said struct {
	ID       string   `json:"id"`
	Text     string   `json:"text"`
	Mentions []string `json:"mentions"`
}

func (said) EventType() string { return "test.said" }

type unsaid struct {
	ID string `json:"id"`
}

func (unsaid) EventType() string { return "test.unsaid" }

// unsay writes test.unsaid for id and redacts what test.said said about it.
func unsay(ctx context.Context, s *eventstore.Store, id string) (eventstore.Outcome[string], error) {
	return eventstore.Execute(ctx, s, eventstore.Command{ActorID: actor, Operation: "unsay"},
		func(context.Context, pgx.Tx) (eventstore.Decision[string], error) {
			return eventstore.Decision[string]{
				Events: []eventstore.NewEvent{{Subject: "talk:1", Scope: "org", Data: unsaid{ID: id}}},
				Redactions: []eventstore.Redaction{{
					Type: "test.said", Subject: "talk:1", Match: map[string]string{"id": id}, Fields: []string{"text", "mentions"},
				}},
				Result: id,
			}, nil
		})
}

func TestRedactionBlanksContentAndRecordsWhy(t *testing.T) {
	ctx := context.Background()
	pool := newPool(t)
	s := eventstore.New(pool, eventstore.Options{})
	say := func(key, id, text string) eventstore.Outcome[string] {
		t.Helper()
		cmd := eventstore.Command{ActorID: actor, Operation: "say", IdempotencyKey: key, RequestHash: eventstore.HashRequest(text)}
		out, err := write(ctx, s, cmd, []eventstore.NewEvent{{Subject: "talk:1", Scope: "org", Data: said{ID: id, Text: text, Mentions: []string{"usr_bob"}}}})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	say("k1", "m1", "the deploy password is in the vault")
	kept := say("k2", "m2", "lunch?")

	out, err := unsay(ctx, s, "m1")
	if err != nil {
		t.Fatal(err)
	}
	unsaidID := out.Events[0].ID

	// The log keeps the event, blanked, and says which event redacted it. The other message is untouched.
	rows, err := pool.Query(ctx, `SELECT payload::text, coalesce(redacted_by, '') FROM events WHERE type = 'test.said' ORDER BY seq`)
	if err != nil {
		t.Fatal(err)
	}
	type row struct{ payload, redactedBy string }
	got, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
		var x row
		return x, r.Scan(&x.payload, &x.redactedBy)
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || strings.Contains(got[0].payload, "vault") || got[0].redactedBy != unsaidID ||
		!strings.Contains(got[1].payload, "lunch?") || got[1].redactedBy != "" {
		t.Fatalf("events after the redaction: %+v (want the first redacted by %s)", got, unsaidID)
	}
	// Readers see the blanked shape.
	read, err := s.ReadAfter(ctx, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	var first said
	if err := json.Unmarshal(read[0].Payload, &first); err != nil || first.ID != "m1" || first.Text != "" || first.Mentions == nil || len(first.Mentions) != 0 {
		t.Fatalf("read after the redaction: %s (%v)", read[0].Payload, err)
	}
	// A retry of the command that said it replays its result instead of saying it again; the other key still
	// tells a different request apart.
	cmd := eventstore.Command{ActorID: actor, Operation: "say", IdempotencyKey: "k1", RequestHash: eventstore.HashRequest("the deploy password is in the vault")}
	if retry, err := write(ctx, s, cmd, note("x")); err != nil || !retry.Replayed {
		t.Fatalf("retry after the redaction: %v %+v", err, retry)
	}
	other := eventstore.Command{ActorID: actor, Operation: "say", IdempotencyKey: "k2", RequestHash: eventstore.HashRequest("dinner?")}
	if _, err := write(ctx, s, other, note("x")); err == nil {
		t.Fatalf("a different request with an unredacted key must still be refused (kept seq %d)", kept.LastSeq)
	}
	// Redacting again changes nothing.
	if _, err := unsay(ctx, s, "m1"); err != nil {
		t.Fatal(err)
	}
	var redactedBy string
	if err := pool.QueryRow(ctx, `SELECT redacted_by FROM events WHERE payload->>'id' = 'm1' AND type = 'test.said'`).Scan(&redactedBy); err != nil ||
		redactedBy != unsaidID {
		t.Fatalf("a second redaction must keep the first: %q %v", redactedBy, err)
	}
}

func TestARedactionNeedsAnEventThatRecordsIt(t *testing.T) {
	ctx := context.Background()
	pool := newPool(t)
	s := eventstore.New(pool, eventstore.Options{})
	_, err := eventstore.Execute(ctx, s, eventstore.Command{ActorID: actor}, func(context.Context, pgx.Tx) (eventstore.Decision[string], error) {
		return eventstore.Decision[string]{Redactions: []eventstore.Redaction{{Type: "test.said", Subject: "talk:1", Match: map[string]string{"id": "m1"}, Fields: []string{"text"}}}}, nil
	})
	if err == nil {
		t.Fatal("a redaction without an event must fail")
	}
}

// The log allows exactly one change, through redact_events; nothing else can rewrite an event, not even with the
// redaction setting forged.
func TestOnlyRedactEventsCanChangeAnEvent(t *testing.T) {
	ctx := context.Background()
	pool := newPool(t)
	s := eventstore.New(pool, eventstore.Options{})
	if _, err := write(ctx, s, eventstore.Command{ActorID: actor}, []eventstore.NewEvent{{Subject: "talk:1", Scope: "org", Data: said{ID: "m1", Text: "hi"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := write(ctx, s, eventstore.Command{ActorID: actor}, note("later")); err != nil {
		t.Fatal(err)
	}
	var target, later string
	if err := pool.QueryRow(ctx, `SELECT (SELECT id FROM events WHERE type = 'test.said'), (SELECT id FROM events WHERE type = 'test.noted')`).Scan(&target, &later); err != nil {
		t.Fatal(err)
	}
	for name, q := range map[string]string{
		"blank directly":           `UPDATE events SET payload = '{"id":"m1","text":""}', redacted_by = $2 WHERE id = $1`,
		"forged: change the type":  `UPDATE events SET type = 'x', redacted_by = $2 WHERE id = $1`,
		"forged: rewrite the text": `UPDATE events SET payload = '{"id":"m1","text":"bye"}', redacted_by = $2 WHERE id = $1`,
		"forged: drop a key":       `UPDATE events SET payload = '{"id":"m1"}', redacted_by = $2 WHERE id = $1`,
		"forged: no reason":        `UPDATE events SET payload = '{"id":"m1","text":""}' WHERE id = $1 AND $2 <> ''`,
	} {
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if strings.HasPrefix(name, "forged") {
				if _, err := tx.Exec(ctx, "SELECT set_config('hub.redacting', $1, true)", target); err != nil {
					return err
				}
			}
			_, err := tx.Exec(ctx, q, target, later)
			return err
		})
		if err == nil || !strings.Contains(err.Error(), "append-only") {
			t.Errorf("%s: %v, want the append-only error", name, err)
		}
	}
	if _, err := pool.Exec(ctx, `DELETE FROM events WHERE id = $1`, target); err == nil {
		t.Error("deleting an event must fail")
	}
}

// Upcasters and Rebuild read redacted events like any other: a redacted version 1 payload upcasts to an empty
// version 2, and a rebuild projects it.
func TestRedactedEventsUpcastAndRebuild(t *testing.T) {
	ctx := context.Background()
	pool := greetingsPool(t)
	release1 := eventstore.New(pool, eventstore.Options{})
	if _, err := write(ctx, release1, eventstore.Command{ActorID: actor}, greet(greetedV1{Name: "Anna van der Berg"})); err != nil {
		t.Fatal(err)
	}
	_, err := eventstore.Execute(ctx, release1, eventstore.Command{ActorID: actor}, func(context.Context, pgx.Tx) (eventstore.Decision[string], error) {
		return eventstore.Decision[string]{
			Events:     note("forget the greeting"),
			Redactions: []eventstore.Redaction{{Type: "test.greeted", Subject: "greeting:1", Match: map[string]string{}, Fields: []string{"name"}}},
		}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	release2 := eventstore.New(pool, eventstore.Options{Upcasters: []eventstore.Upcaster{greetedV1ToV2}, Projectors: []eventstore.Projector{greetings{}}})
	read, err := release2.ReadAfter(ctx, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	var g greeted
	if err := read[0].Decode(&g); err != nil || read[0].Version != 2 || g != (greeted{}) {
		t.Fatalf("the redacted greeting, upcast: version %d %+v (%v)", read[0].Version, g, err)
	}
	if _, err := release2.Rebuild(ctx, "greetings"); err != nil {
		t.Fatal(err)
	}
	var first, last string
	if err := pool.QueryRow(ctx, "SELECT first_name, last_name FROM greetings").Scan(&first, &last); err != nil || first != "" || last != "" {
		t.Fatalf("the rebuilt greeting: %q %q (%v)", first, last, err)
	}
}
