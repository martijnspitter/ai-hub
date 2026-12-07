// Package app implements the push module (#104): a person's browsers register for Web Push, and the Notifier (a
// reactor, ADR-0006) sends them a pointer when an inbox item notifies the person.
//
// Why a module of its own and not a part of inbox: the inbox decides who is notified and when (policy, mute and follow,
// in the posting transaction); push is only a second way for the same decision to reach a person, and it carries its own
// state (browsers), its own credentials (VAPID keys) and its own failure modes (third-party push services). It reads
// the inbox's decision as the inbox.item_created events and never decides who to notify itself.
package app

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/push/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/push/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Service is the push module's application service.
type Service struct {
	events    *eventstore.Store
	q         *store.Queries
	publicKey string // the VAPID public key; empty means push is off (ADR-0009)
}

// New creates the service. publicKey is the VAPID public key, or "" when the hub has no keys.
func New(events *eventstore.Store, pool *pgxpool.Pool, publicKey string) *Service {
	return &Service{events: events, q: store.New(pool), publicKey: publicKey}
}

// Config says whether push is on and the key a browser subscribes with.
func (s *Service) Config() (enabled bool, publicKey string) {
	return s.publicKey != "", s.publicKey
}

// Subscription is a registered browser. The endpoint and keys are never part of it.
type Subscription struct {
	ID        string
	CreatedAt time.Time
}

// scope is who sees a person's push events: their own unit only (events carry the endpoint and keys).
func scope(userID string) string { return "actor:" + userID }

var errNotConfigured = kernel.Conflict("push_not_configured", "this hub has no Web Push keys",
	"The operator sets HUB_VAPID_PUBLIC_KEY and HUB_VAPID_PRIVATE_KEY (hub-server init generates them); until then notifications reach the tab only.")

func newEvents(events []kernel.Event) []eventstore.NewEvent {
	out := make([]eventstore.NewEvent, len(events))
	for i, e := range events {
		out[i] = eventstore.NewEvent{Subject: subjectOf(e), Scope: scopeOf(e), Data: e}
	}
	return out
}

func subjectOf(e kernel.Event) string {
	switch ev := e.(type) {
	case domain.SubscriptionAdded:
		return "push_subscription:" + ev.SubscriptionID
	case domain.SubscriptionRemoved:
		return "push_subscription:" + ev.SubscriptionID
	}
	return "push"
}

func scopeOf(e kernel.Event) string {
	switch ev := e.(type) {
	case domain.SubscriptionAdded:
		return scope(ev.UserID)
	case domain.SubscriptionRemoved:
		return scope(ev.UserID)
	}
	return "org"
}

func stateOf(rows []store.PushSubscription) domain.State {
	s := domain.State{Subs: make([]domain.Subscription, len(rows))}
	for i, r := range rows {
		s.Subs[i] = domain.Subscription{ID: r.ID, UserID: r.UserID, Endpoint: r.Endpoint, P256dh: r.P256dh, Auth: r.Auth}
	}
	return s
}

// Add registers one of the person's browsers and returns it. a must be a person (the operation is x-person-only).
func (s *Service) Add(ctx context.Context, a auth.Actor, idemKey, endpoint, p256dh, authKey string) (Subscription, error) {
	if s.publicKey == "" {
		return Subscription{}, errNotConfigured
	}
	out, err := eventstore.Execute(ctx, s.events, a.Command("add_push_subscription", idemKey, eventstore.HashRequest(endpoint, p256dh, authKey)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			rows, err := store.New(tx).SubscriptionsOfUserOrEndpoint(ctx, store.SubscriptionsOfUserOrEndpointParams{UserID: a.ID, Endpoint: endpoint})
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			state := stateOf(rows)
			n := domain.NewSubscription{ID: kernel.NewID("psh"), UserID: a.ID, Endpoint: endpoint, P256dh: p256dh, Auth: authKey}
			events, err := domain.Add(state, n)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			result := n.ID
			if len(events) == 0 { // the same browser again: its existing subscription
				for _, x := range state.Subs {
					if x.Endpoint == endpoint {
						result = x.ID
					}
				}
			}
			return eventstore.Decision[string]{Events: newEvents(events), Result: result}, nil
		})
	if err != nil {
		return Subscription{}, err
	}
	row, err := s.q.SubscriptionByID(ctx, out.Result)
	if err != nil {
		return Subscription{}, err
	}
	return Subscription{ID: row.ID, CreatedAt: row.CreatedAt}, nil
}

// Remove turns push off on one of the person's browsers.
func (s *Service) Remove(ctx context.Context, a auth.Actor, id string) error {
	_, err := eventstore.Execute(ctx, s.events, a.Command("remove_push_subscription", "", eventstore.HashRequest(id)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[struct{}], error) {
			rows, err := store.New(tx).SubscriptionsOfUser(ctx, a.ID)
			if err != nil {
				return eventstore.Decision[struct{}]{}, err
			}
			events, err := domain.Remove(stateOf(rows), id, a.ID, domain.ReasonPerson)
			if err != nil {
				return eventstore.Decision[struct{}]{}, err
			}
			return eventstore.Decision[struct{}]{Events: newEvents(events)}, nil
		})
	return err
}

// forget drops a subscription the push service reported gone, as the hub itself.
func (s *Service) forget(ctx context.Context, id string) error {
	_, err := eventstore.Execute(ctx, s.events, eventstore.Command{ActorID: eventstore.SystemActor, Operation: "forget_push_subscription"},
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[struct{}], error) {
			row, err := store.New(tx).SubscriptionByID(ctx, id)
			if errors.Is(err, pgx.ErrNoRows) {
				return eventstore.Decision[struct{}]{}, nil
			}
			if err != nil {
				return eventstore.Decision[struct{}]{}, err
			}
			events, err := domain.Forget(stateOf([]store.PushSubscription{row}), id)
			if err != nil {
				return eventstore.Decision[struct{}]{}, err
			}
			return eventstore.Decision[struct{}]{Events: newEvents(events)}, nil
		})
	return err
}
