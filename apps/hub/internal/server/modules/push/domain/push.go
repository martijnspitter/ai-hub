// Package domain holds the Web Push rules (#104): a person's browsers that may be pushed to. Pure: no IO.
//
// A subscription is what a browser hands the web app when its person opts in: an endpoint on the browser vendor's
// push service plus the keys messages to it are encrypted with. The endpoint is a capability (whoever holds it may
// push to that browser), so it and the keys only ever appear in events scoped to the person's own unit, and never in
// logs (ADR-0012).
package domain

import (
	"encoding/base64"
	"net/url"
	"slices"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeSubscriptionAdded   = "push.subscription_added"
	TypeSubscriptionRemoved = "push.subscription_removed"
)

// Why a subscription was removed.
const (
	ReasonPerson   = "person"   // the person turned push off on that browser
	ReasonGone     = "gone"     // the push service said the subscription no longer exists (404 or 410)
	ReasonReplaced = "replaced" // the same browser registered again, with new keys or for another person
)

// MaxPerPerson is how many browsers one person may have subscribed.
const MaxPerPerson = 20

// maxEndpointLength bounds an endpoint (push services use a few hundred characters).
const maxEndpointLength = 2048

// SubscriptionAdded records that a person's browser may be pushed to. Version 1.
type SubscriptionAdded struct {
	SubscriptionID string `json:"subscription_id"`
	UserID         string `json:"user_id"`
	Endpoint       string `json:"endpoint"`
	P256dh         string `json:"p256dh"`
	Auth           string `json:"auth"`
}

// EventType implements kernel.Event.
func (SubscriptionAdded) EventType() string { return TypeSubscriptionAdded }

// SubscriptionRemoved records that a browser is not pushed to any more. Version 1.
type SubscriptionRemoved struct {
	SubscriptionID string `json:"subscription_id"`
	UserID         string `json:"user_id"`
	Reason         string `json:"reason"`
}

// EventType implements kernel.Event.
func (SubscriptionRemoved) EventType() string { return TypeSubscriptionRemoved }

// Subscription is one browser's subscription.
type Subscription struct {
	ID, UserID, Endpoint, P256dh, Auth string
}

// State is the subscriptions a decision needs to see: the person's own and whoever holds the endpoint.
type State struct {
	Subs []Subscription
}

// Apply folds an event into the state.
func Apply(s State, e kernel.Event) State {
	switch ev := e.(type) {
	case SubscriptionAdded:
		s.Subs = append(slices.Clone(s.Subs), Subscription{ID: ev.SubscriptionID, UserID: ev.UserID, Endpoint: ev.Endpoint, P256dh: ev.P256dh, Auth: ev.Auth})
	case SubscriptionRemoved:
		s.Subs = slices.DeleteFunc(slices.Clone(s.Subs), func(x Subscription) bool { return x.ID == ev.SubscriptionID })
	}
	return s
}

// NewSubscription is what a person's browser registers. ID is the id the subscription gets.
type NewSubscription struct {
	ID, UserID, Endpoint, P256dh, Auth string
}

func invalid(msg string) error {
	return kernel.Invalid("invalid_push_subscription", msg, "Send the endpoint and keys exactly as the browser's PushSubscription gives them (toJSON()).")
}

// Add decides registering a browser. Registering the same browser again (endpoint and keys) records nothing; with new
// keys it replaces the old subscription; a browser another person registered moves to this person (they now use it).
func Add(s State, n NewSubscription) ([]kernel.Event, error) {
	if err := validate(n); err != nil {
		return nil, err
	}
	var out []kernel.Event
	mine := 0
	for _, x := range s.Subs {
		switch {
		case x.Endpoint == n.Endpoint && x.UserID == n.UserID && x.P256dh == n.P256dh && x.Auth == n.Auth:
			return nil, nil
		case x.Endpoint == n.Endpoint:
			out = append(out, SubscriptionRemoved{SubscriptionID: x.ID, UserID: x.UserID, Reason: ReasonReplaced})
		case x.UserID == n.UserID:
			mine++
		}
	}
	if mine >= MaxPerPerson {
		return nil, kernel.Conflict("push_subscription_limit", "you have subscribed as many browsers as allowed",
			"Turn push off on a browser you no longer use (remove_push_subscription), then try again.")
	}
	return append(out, SubscriptionAdded{SubscriptionID: n.ID, UserID: n.UserID, Endpoint: n.Endpoint, P256dh: n.P256dh, Auth: n.Auth}), nil
}

// Remove decides turning push off on one of userID's browsers. Someone else's subscription, or none, is not found.
func Remove(s State, id, userID, reason string) ([]kernel.Event, error) {
	for _, x := range s.Subs {
		if x.ID == id && x.UserID == userID {
			return []kernel.Event{SubscriptionRemoved{SubscriptionID: id, UserID: userID, Reason: reason}}, nil
		}
	}
	return nil, kernel.NotFound("push_subscription_not_found", "there is no such subscription of yours",
		"Use the id add_push_subscription returned; a browser that was already removed has none.")
}

// Forget decides dropping a subscription the push service reports gone. One that is already removed records nothing,
// because the reactor that calls it may see a failure twice.
func Forget(s State, id string) ([]kernel.Event, error) {
	for _, x := range s.Subs {
		if x.ID == id {
			return []kernel.Event{SubscriptionRemoved{SubscriptionID: id, UserID: x.UserID, Reason: ReasonGone}}, nil
		}
	}
	return nil, nil
}

func validate(n NewSubscription) error {
	u, err := url.Parse(n.Endpoint)
	switch {
	case err != nil || len(n.Endpoint) > maxEndpointLength:
		return invalid("the endpoint is not a URL a push service could have given")
	case u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "":
		return invalid("the endpoint must be an https URL without credentials or a fragment")
	}
	// The browser's public key is an uncompressed P-256 point (65 bytes, 0x04 first); the auth secret is 16 bytes.
	if k, err := base64.RawURLEncoding.DecodeString(n.P256dh); err != nil || len(k) != 65 || k[0] != 4 {
		return invalid("p256dh must be the browser's public key (65 bytes, base64url)")
	}
	if a, err := base64.RawURLEncoding.DecodeString(n.Auth); err != nil || len(a) != 16 {
		return invalid("auth must be the browser's auth secret (16 bytes, base64url)")
	}
	return nil
}
