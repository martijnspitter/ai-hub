// Package auth carries the authenticated actor through a request. Modules read it; the identity
// module resolves it from credentials (ADR-0005, ADR-0011).
package auth

import (
	"context"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Kind of actor.
type Kind string

// Actor kinds.
const (
	KindUser  Kind = "user"
	KindAgent Kind = "agent"
)

// Credential is the kind of token a request came with. The token alone decides the actor (ADR-0027): a person
// token acts as its person, an agent token only as that person's agent.
type Credential string

// Credential kinds.
const (
	CredentialPerson Credential = "person"
	CredentialAgent  Credential = "agent"
)

// Actor is who a request acts as: a person, or that person's own agent (one unit, ADR-0005).
type Actor struct {
	Kind       Kind
	ID         string     // usr_… or agt_…
	UserID     string     // the person behind the request (the agent's owner)
	TokenID    string     // the credential used
	Credential Credential // its kind: an agent token never acts as the person
	RunnerID   string     // the runner the agent token was issued to, if any (#11)
	Harness    string     // provenance, e.g. "claude-code"
	Label      string     // provenance, a short session label
	Repo       string     // provenance, the repo the session works in (Hub-Repo): a normalised remote
	Session    *Session   // set for a session token (ADR-0034): what it is scoped to. Nil for every other token.
}

// Command builds the eventstore command for this actor.
func (a Actor) Command(operation, idempotencyKey, requestHash string) eventstore.Command {
	via := eventstore.Via{Credential: string(a.Credential), RunnerID: a.RunnerID, Harness: a.Harness, Label: a.Label, Repo: a.Repo}
	if a.Session != nil { // a session token (ADR-0034 decision 9): the hub's own record of the session
		via.SessionID, via.Mode = a.Session.SessionID, a.Session.Mode
	}
	return eventstore.Command{
		ActorID:        a.ID,
		Via:            via,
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

// ErrPersonOnly is returned when an agent token calls an owner-only operation (ADR-0027).
var ErrPersonOnly = kernel.Forbidden("person_only",
	"this operation is owner-only: an agent token can't use it",
	"Agents act only as themselves. Ask your owner to do this, signed in as themselves (hub login or the web app).")

// RequirePerson returns the actor if the request came with a person token: owner-only operations (answering asks,
// policy and admin changes, managing tokens, linking logins) never accept agent credentials (ADR-0027).
func RequirePerson(ctx context.Context) (Actor, error) {
	a, err := Require(ctx)
	if err != nil {
		return Actor{}, err
	}
	if a.Credential != CredentialPerson {
		return Actor{}, ErrPersonOnly
	}
	return a, nil
}

// ErrRunnerOnly is returned when a token that isn't a runner's calls an operation only a runner may (`x-runner-only`).
var ErrRunnerOnly = kernel.Forbidden("runner_only",
	"this operation is for runners only: this token can't use it",
	"Only a runner (hub daemon), with the token it got for its key, calls this.")

// RequireRunner returns the actor if the request came with a runner's token: an agent token issued to a runner, not
// a session token (ADR-0034 decision 2: session tokens can't touch runners).
func RequireRunner(ctx context.Context) (Actor, error) {
	a, err := Require(ctx)
	if err != nil {
		return Actor{}, err
	}
	if a.Credential != CredentialAgent || a.RunnerID == "" || a.Session != nil {
		return Actor{}, ErrRunnerOnly
	}
	return a, nil
}

// Profile is how an actor is shown: embedded in responses so clients never need a second lookup (ADR-0016).
type Profile struct {
	Kind        string // "user", "agent" or "system"
	ID          string
	Handle      string
	DisplayName string
	OnBehalfOf  *Profile // personal agents: the person they act for (ADR-0027)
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

// ActorScope is the visibility scope of events only one actor's unit sees (ADR-0005): inbox items, wake requests, an
// agent's memory, sessions and runners, a person's push subscriptions. Modules build it here, not by hand.
func ActorScope(actorID string) string { return "actor:" + actorID }
