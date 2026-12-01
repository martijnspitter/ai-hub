// Package auth carries the authenticated actor through a request. Modules read it; the identity
// module resolves it from credentials (ADR-0005, ADR-0011).
package auth

import (
	"context"

	"github.com/martijnspitter/ai-hub/internal/platform/eventstore"
	"github.com/martijnspitter/ai-hub/internal/platform/kernel"
)

// Kind of actor.
type Kind string

// Actor kinds.
const (
	KindUser  Kind = "user"
	KindAgent Kind = "agent"
)

// Actor is who a request acts as: a person, or that person's own agent (one unit, ADR-0005).
type Actor struct {
	Kind    Kind
	ID      string // usr_… or agt_…
	UserID  string // the person behind the request (the agent's owner)
	TokenID string // the credential used
	Harness string // provenance, e.g. "claude-code"
	Label   string // provenance, a short session label
}

// Command builds the eventstore command for this actor.
func (a Actor) Command(operation, idempotencyKey, requestHash string) eventstore.Command {
	return eventstore.Command{
		ActorID:        a.ID,
		Via:            eventstore.Via{Harness: a.Harness, Label: a.Label},
		Operation:      operation,
		IdempotencyKey: idempotencyKey,
		RequestHash:    requestHash,
	}
}

type ctxKey struct{}

// WithActor returns ctx carrying a.
func WithActor(ctx context.Context, a Actor) context.Context {
	return context.WithValue(ctx, ctxKey{}, a)
}

// FromContext returns the actor, if the request is authenticated.
func FromContext(ctx context.Context) (Actor, bool) {
	a, ok := ctx.Value(ctxKey{}).(Actor)
	return a, ok
}

// ErrUnauthenticated is returned when an operation needs a signed-in actor.
var ErrUnauthenticated = kernel.Unauthenticated("unauthenticated",
	"this operation requires you to be signed in",
	"Run `hub login`, or send an API token as Authorization: Bearer <token>.")

// Require returns the actor or ErrUnauthenticated.
func Require(ctx context.Context) (Actor, error) {
	a, ok := FromContext(ctx)
	if !ok {
		return Actor{}, ErrUnauthenticated
	}
	return a, nil
}

// Profile is how an actor is shown: embedded in responses so clients never need a second lookup (ADR-0016).
type Profile struct {
	Kind        string // "user", "agent" or "system"
	ID          string
	Handle      string
	DisplayName string
}

// Profiles resolves actor ids to profiles. The identity module implements it; other modules depend on
// this interface instead of identity's tables (ADR-0015).
type Profiles interface {
	Profiles(ctx context.Context, ids []string) (map[string]Profile, error)
}

// Directory looks people and agents up by handle and knows who forms a unit. The identity module implements
// it; other modules depend on this interface instead of identity's tables (ADR-0015).
type Directory interface {
	Profiles
	// ProfilesByHandle resolves handles ("anna", "anna/agent"; no @) to profiles, keyed by handle.
	// Unknown handles are left out.
	ProfilesByHandle(ctx context.Context, handles []string) (map[string]Profile, error)
	// Unit returns the actor ids that form actorID's unit: a person and their personal agent (ADR-0005).
	// Any other actor is a unit of one.
	Unit(ctx context.Context, actorID string) ([]string, error)
}

// Visibility decides whether an actor sees events whose scope isn't "org" (ADR-0007), e.g. "space:spc_…" for a
// direct conversation, which only its participants' units see. The event stream asks it about every such event;
// without one, those events are not delivered to anyone.
type Visibility interface {
	Visible(ctx context.Context, a Actor, scope string) (bool, error)
}

// SystemProfile is how events authored by the hub itself are shown.
var SystemProfile = Profile{Kind: "system", ID: eventstore.SystemActor, Handle: "hub", DisplayName: "Hub"}
