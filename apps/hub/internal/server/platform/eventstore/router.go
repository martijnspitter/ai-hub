package eventstore

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
)

// Router is the body of a projector's Project: it sends a recorded event to the handler registered for its type,
// decoded into the handler's payload type, and ignores the types nobody registered. It replaces a switch over
// e.Type whose every case decodes the payload by hand. C is what the handlers write through, bound once per event
// from the transaction (a module's sqlc `*Queries`).
//
// Register everything before the first Project call; a Router is read-only after that, so it is safe to share.
type Router[C any] struct {
	bind   func(pgx.Tx) C
	routes map[string]func(context.Context, C, Recorded) error
}

// NewRouter is a router whose handlers write through bind(tx).
func NewRouter[C any](bind func(pgx.Tx) C) *Router[C] {
	return &Router[C]{bind: bind, routes: map[string]func(context.Context, C, Recorded) error{}}
}

// On registers h for events of eventType. The payload is decoded into a T before h runs; a payload that doesn't
// decode is an error (it rolls the command back). Registering a type twice panics: it is a wiring mistake that
// would silently drop one of the handlers.
func On[C, T any](r *Router[C], eventType string, h func(ctx context.Context, c C, e Recorded, ev T) error) {
	if _, dup := r.routes[eventType]; dup {
		panic(fmt.Sprintf("eventstore: %s is registered twice", eventType))
	}
	r.routes[eventType] = func(ctx context.Context, c C, e Recorded) error {
		var ev T
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return h(ctx, c, e, ev)
	}
}

// Project runs the handler registered for e.Type; an unregistered type is not an error.
func (r *Router[C]) Project(ctx context.Context, tx pgx.Tx, e Recorded) error {
	route, ok := r.routes[e.Type]
	if !ok {
		return nil
	}
	return route(ctx, r.bind(tx), e)
}

// Types lists the registered event types, sorted. A test pins it, so a dropped registration is noticed.
func (r *Router[C]) Types() []string {
	types := make([]string, 0, len(r.routes))
	for t := range r.routes {
		types = append(types, t)
	}
	slices.Sort(types)
	return types
}
