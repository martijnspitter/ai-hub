package eventstore_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

type routerWrites struct{ log []string }

func TestRouterDecodesIntoTheHandlersType(t *testing.T) {
	t.Parallel()
	type renamed struct {
		Name string `json:"name"`
	}
	w := &routerWrites{}
	r := eventstore.NewRouter(func(pgx.Tx) *routerWrites { return w })
	eventstore.On(r, "demo.renamed", func(_ context.Context, c *routerWrites, e eventstore.Recorded, ev renamed) error {
		c.log = append(c.log, e.Type+":"+ev.Name)
		return nil
	})
	rec := eventstore.Recorded{Type: "demo.renamed", Payload: []byte(`{"name":"anna"}`)}
	if err := r.Project(context.Background(), nil, rec); err != nil {
		t.Fatal(err)
	}
	if len(w.log) != 1 || w.log[0] != "demo.renamed:anna" {
		t.Fatalf("handler saw %v", w.log)
	}
}

func TestRouterIgnoresAnUnregisteredType(t *testing.T) {
	t.Parallel()
	r := eventstore.NewRouter(func(pgx.Tx) struct{} { return struct{}{} })
	if err := r.Project(context.Background(), nil, eventstore.Recorded{Type: "demo.other", Payload: []byte(`{}`)}); err != nil {
		t.Fatalf("unregistered type: %v", err)
	}
}

func TestRouterFailsOnAnUndecodablePayloadAndKeepsTheHandlersError(t *testing.T) {
	t.Parallel()
	boom := errors.New("boom")
	r := eventstore.NewRouter(func(pgx.Tx) struct{} { return struct{}{} })
	eventstore.On(r, "demo.a", func(context.Context, struct{}, eventstore.Recorded, struct{ N int }) error { return boom })
	if err := r.Project(context.Background(), nil, eventstore.Recorded{Type: "demo.a", Payload: []byte(`{"N":"x"}`)}); err == nil || errors.Is(err, boom) {
		t.Fatalf("bad payload: %v", err)
	}
	if err := r.Project(context.Background(), nil, eventstore.Recorded{Type: "demo.a", Payload: []byte(`{"N":1}`)}); !errors.Is(err, boom) {
		t.Fatalf("handler error: %v", err)
	}
}

func TestRouterRefusesTwoHandlersForOneType(t *testing.T) {
	t.Parallel()
	r := eventstore.NewRouter(func(pgx.Tx) struct{} { return struct{}{} })
	h := func(context.Context, struct{}, eventstore.Recorded, struct{}) error { return nil }
	eventstore.On(r, "demo.a", h)
	defer func() {
		if recover() == nil {
			t.Fatal("a second registration should panic")
		}
	}()
	eventstore.On(r, "demo.a", h)
}

func TestRouterListsItsTypes(t *testing.T) {
	t.Parallel()
	r := eventstore.NewRouter(func(pgx.Tx) struct{} { return struct{}{} })
	h := func(context.Context, struct{}, eventstore.Recorded, struct{}) error { return nil }
	eventstore.On(r, "demo.b", h)
	eventstore.On(r, "demo.a", h)
	if got := r.Types(); len(got) != 2 || got[0] != "demo.a" || got[1] != "demo.b" {
		t.Fatalf("types %v", got)
	}
}
