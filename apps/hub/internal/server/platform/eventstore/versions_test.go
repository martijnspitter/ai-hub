package eventstore_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// A real version bump: release 1 wrote test.greeted with one name; release 2 splits it into first and last name.

// greetedV1 is test.greeted as release 1 wrote it.
type greetedV1 struct {
	Name string `json:"name"`
}

func (greetedV1) EventType() string { return "test.greeted" }

// greeted is test.greeted since release 2.
type greeted struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

func (greeted) EventType() string { return "test.greeted" }
func (greeted) EventVersion() int { return 2 }

// greetedV1ToV2 is release 2's upcaster.
var greetedV1ToV2 = eventstore.Upcaster{Type: "test.greeted", From: 1, Upcast: func(payload json.RawMessage) (json.RawMessage, error) {
	var v1 greetedV1
	if err := json.Unmarshal(payload, &v1); err != nil {
		return nil, err
	}
	first, last, _ := strings.Cut(v1.Name, " ")
	return json.Marshal(greeted{FirstName: first, LastName: last})
}}

// greetings projects test.greeted into a read model; v1 is release 1's projector, which split the name itself.
type greetings struct{ v1 bool }

func (greetings) Name() string { return "greetings" }
func (p greetings) Project(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) error {
	if e.Type != "test.greeted" {
		return nil
	}
	var g greeted
	if p.v1 {
		var old greetedV1
		if err := e.Decode(&old); err != nil {
			return err
		}
		g.FirstName, g.LastName, _ = strings.Cut(old.Name, " ")
	} else if err := e.Decode(&g); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, "INSERT INTO greetings (seq, first_name, last_name, at) VALUES ($1, $2, $3, $4)", e.Seq, g.FirstName, g.LastName, e.OccurredAt)
	return err
}

func (greetings) Reset(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, "DELETE FROM greetings")
	return err
}

func greet(data kernel.Event) []eventstore.NewEvent {
	return []eventstore.NewEvent{{Subject: "greeting:1", Scope: "org", Data: data}}
}

func greetingsPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := newPool(t)
	if _, err := pool.Exec(context.Background(), `
		CREATE TABLE greetings (seq bigint PRIMARY KEY, first_name text NOT NULL, last_name text NOT NULL, at timestamptz NOT NULL);
		CREATE TABLE notes (text text)`); err != nil {
		t.Fatal(err)
	}
	return pool
}

func TestOldEventsAreUpcastOnRead(t *testing.T) {
	ctx := context.Background()
	pool := greetingsPool(t)
	release1 := eventstore.New(pool, eventstore.Options{})
	if _, err := write(ctx, release1, eventstore.Command{ActorID: actor}, greet(greetedV1{Name: "Anna van der Berg"})); err != nil {
		t.Fatal(err)
	}

	release2 := eventstore.New(pool, eventstore.Options{Upcasters: []eventstore.Upcaster{greetedV1ToV2}})
	if _, err := write(ctx, release2, eventstore.Command{ActorID: actor}, greet(greeted{FirstName: "Bob", LastName: "Smith"})); err != nil {
		t.Fatal(err)
	}
	read, err := release2.ReadAfter(ctx, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	want := []greeted{{FirstName: "Anna", LastName: "van der Berg"}, {FirstName: "Bob", LastName: "Smith"}}
	if len(read) != len(want) {
		t.Fatalf("read %d events, want %d", len(read), len(want))
	}
	for i, r := range read {
		var g greeted
		if err := r.Decode(&g); err != nil || r.Version != 2 || g != want[i] {
			t.Errorf("event %d: version %d, %+v (%v); want version 2, %+v", i, r.Version, g, err, want[i])
		}
	}

	// The log itself is never rewritten.
	var stored int
	if err := pool.QueryRow(ctx, "SELECT version FROM events WHERE seq = $1", read[0].Seq).Scan(&stored); err != nil || stored != 1 {
		t.Fatalf("stored version = %d (%v), want 1", stored, err)
	}

	// Only the current version may be written.
	if _, err := write(ctx, release2, eventstore.Command{ActorID: actor}, greet(greetedV1{Name: "Carol"})); err == nil || !strings.Contains(err.Error(), "current version is 2") {
		t.Fatalf("writing version 1 after the bump: %v", err)
	}
	// An older hub can't read what it doesn't know, rather than misreading it.
	if _, err := release1.ReadAfter(ctx, 0, 10); err == nil || !strings.Contains(err.Error(), "run a newer hub") {
		t.Fatalf("release 1 reading a version 2 event: %v", err)
	}
}

func TestUpcastersMustFormAChainFromVersionOne(t *testing.T) {
	upcast := greetedV1ToV2.Upcast
	cases := map[string][]eventstore.Upcaster{
		"gap":       {{Type: "test.greeted", From: 2, Upcast: upcast}},
		"duplicate": {greetedV1ToV2, greetedV1ToV2},
		"no func":   {{Type: "test.greeted", From: 1}},
		"bad type":  {{Type: "Greeted", From: 1, Upcast: upcast}},
	}
	for name, upcasters := range cases {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("New accepted a broken version chain")
				}
			}()
			eventstore.New(nil, eventstore.Options{Upcasters: upcasters})
		})
	}
}

func TestRebuildReplaysTheLogIntoIdenticalReadModels(t *testing.T) {
	ctx := context.Background()
	pool := greetingsPool(t)
	release1 := eventstore.New(pool, eventstore.Options{Projectors: []eventstore.Projector{greetings{v1: true}, projector{}}})
	for _, name := range []string{"Anna van der Berg", "Bob"} {
		if _, err := write(ctx, release1, eventstore.Command{ActorID: actor}, greet(greetedV1{Name: name})); err != nil {
			t.Fatal(err)
		}
	}
	release2 := eventstore.New(pool, eventstore.Options{
		Projectors: []eventstore.Projector{greetings{}, projector{}},
		Upcasters:  []eventstore.Upcaster{greetedV1ToV2},
	})
	last, err := write(ctx, release2, eventstore.Command{ActorID: actor}, append(greet(greeted{FirstName: "Carol", LastName: "Jones"}), note("hello")...))
	if err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, pool, "greetings", "notes")

	got, err := release2.Rebuild(ctx, "greetings")
	if err != nil {
		t.Fatal(err)
	}
	if want := (eventstore.Rebuilt{Projections: []string{"greetings"}, Events: 4, Seq: last.LastSeq}); !reflect.DeepEqual(got, want) {
		t.Fatalf("rebuilt %+v, want %+v", got, want)
	}
	if after := snapshot(t, pool, "greetings", "notes"); !reflect.DeepEqual(after, before) {
		t.Fatalf("read models changed by the rebuild:\nbefore %v\nafter  %v", before, after)
	}

	all, err := release2.Rebuild(ctx, eventstore.AllProjections)
	if err != nil || !reflect.DeepEqual(all.Projections, []string{"greetings", "notes"}) {
		t.Fatalf("rebuild all: %+v (%v)", all, err)
	}
	if after := snapshot(t, pool, "greetings", "notes"); !reflect.DeepEqual(after, before) {
		t.Fatalf("read models changed by rebuilding all:\nbefore %v\nafter  %v", before, after)
	}

	var ke *kernel.Error
	if _, err := release2.Rebuild(ctx, "nope"); !errors.As(err, &ke) || ke.Code != "projection_not_found" || !strings.Contains(ke.Hint, "greetings, notes") {
		t.Fatalf("unknown projection: %v", err)
	}
}

// snapshot returns every row of the tables as JSON, in a stable order.
func snapshot(t *testing.T, pool *pgxpool.Pool, tables ...string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, table := range tables {
		var rows string
		err := pool.QueryRow(context.Background(),
			"SELECT coalesce(jsonb_agg(to_jsonb(t) ORDER BY to_jsonb(t)::text), '[]')::text FROM "+pgx.Identifier{table}.Sanitize()+" t").Scan(&rows)
		if err != nil {
			t.Fatal(err)
		}
		out[table] = rows
	}
	return out
}
