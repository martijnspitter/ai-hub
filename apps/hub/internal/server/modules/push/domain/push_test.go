package domain

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"slices"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

// keys makes a well-formed subscription key pair for a test (generated, never a real credential).
func keys(t *testing.T) (p256dh, auth string) {
	t.Helper()
	k, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	a := make([]byte, 16)
	_, _ = rand.Read(a)
	return base64.RawURLEncoding.EncodeToString(k.PublicKey().Bytes()), base64.RawURLEncoding.EncodeToString(a)
}

func newSub(t *testing.T, endpoint string) NewSubscription {
	p, a := keys(t)
	return NewSubscription{ID: "psh_1", UserID: "usr_anna", Endpoint: endpoint, P256dh: p, Auth: a}
}

const endpointA = "https://push.example.test/send/abc"

func TestAddingASubscriptionRecordsIt(t *testing.T) {
	n := newSub(t, endpointA)
	kerneltest.Given(t, State{}, Apply).
		When(func(s State) ([]kernel.Event, error) { return Add(s, n) }).
		Then(SubscriptionAdded{SubscriptionID: "psh_1", UserID: "usr_anna", Endpoint: endpointA, P256dh: n.P256dh, Auth: n.Auth})
}

func TestAddingTheSameBrowserTwiceRecordsNothing(t *testing.T) {
	n := newSub(t, endpointA)
	added := SubscriptionAdded{SubscriptionID: "psh_0", UserID: "usr_anna", Endpoint: endpointA, P256dh: n.P256dh, Auth: n.Auth}
	kerneltest.Given(t, State{}, Apply, added).
		When(func(s State) ([]kernel.Event, error) { return Add(s, n) }).
		ThenNothing()
}

func TestNewKeysForTheSameEndpointReplaceTheSubscription(t *testing.T) {
	old := newSub(t, endpointA)
	fresh := newSub(t, endpointA)
	fresh.ID = "psh_2"
	added := SubscriptionAdded{SubscriptionID: "psh_0", UserID: "usr_anna", Endpoint: endpointA, P256dh: old.P256dh, Auth: old.Auth}
	kerneltest.Given(t, State{}, Apply, added).
		When(func(s State) ([]kernel.Event, error) { return Add(s, fresh) }).
		Then(SubscriptionRemoved{SubscriptionID: "psh_0", UserID: "usr_anna", Reason: ReasonReplaced},
			SubscriptionAdded{SubscriptionID: "psh_2", UserID: "usr_anna", Endpoint: endpointA, P256dh: fresh.P256dh, Auth: fresh.Auth})
}

func TestABrowserSwitchingPersonMovesItsSubscription(t *testing.T) {
	// Bob signs in on the browser Anna registered: pushes for Anna must stop arriving there.
	n := newSub(t, endpointA)
	n.ID, n.UserID = "psh_2", "usr_bob"
	added := SubscriptionAdded{SubscriptionID: "psh_0", UserID: "usr_anna", Endpoint: endpointA, P256dh: "x", Auth: "y"}
	kerneltest.Given(t, State{}, Apply, added).
		When(func(s State) ([]kernel.Event, error) { return Add(s, n) }).
		Then(SubscriptionRemoved{SubscriptionID: "psh_0", UserID: "usr_anna", Reason: ReasonReplaced},
			SubscriptionAdded{SubscriptionID: "psh_2", UserID: "usr_bob", Endpoint: endpointA, P256dh: n.P256dh, Auth: n.Auth})
}

func TestEndpointsMustBeHTTPSURLsWithoutCredentials(t *testing.T) {
	for name, endpoint := range map[string]string{
		"http":        "http://push.example.test/x",
		"no host":     "https:///x",
		"credentials": "https://user:pw@push.example.test/x",
		"not a url":   "push",
		"too long":    "https://push.example.test/" + strings.Repeat("a", 3000),
		"fragment":    "https://push.example.test/x#y",
	} {
		t.Run(name, func(t *testing.T) {
			n := newSub(t, endpoint)
			kerneltest.Given(t, State{}, Apply).
				When(func(s State) ([]kernel.Event, error) { return Add(s, n) }).
				ThenError("invalid_push_subscription")
		})
	}
}

func TestKeysMustBeWellFormed(t *testing.T) {
	good := newSub(t, endpointA)
	for name, mutate := range map[string]func(*NewSubscription){
		"p256dh not base64": func(n *NewSubscription) { n.P256dh = "!!!" },
		"p256dh too short":  func(n *NewSubscription) { n.P256dh = base64.RawURLEncoding.EncodeToString([]byte{4, 1, 2}) },
		"auth too short":    func(n *NewSubscription) { n.Auth = base64.RawURLEncoding.EncodeToString([]byte{1}) },
		"empty auth":        func(n *NewSubscription) { n.Auth = "" },
	} {
		t.Run(name, func(t *testing.T) {
			n := good
			mutate(&n)
			kerneltest.Given(t, State{}, Apply).
				When(func(s State) ([]kernel.Event, error) { return Add(s, n) }).
				ThenError("invalid_push_subscription")
		})
	}
}

func TestAPersonHasAtMostSomeBrowsers(t *testing.T) {
	var history []kernel.Event
	for i := range MaxPerPerson {
		history = append(history, SubscriptionAdded{SubscriptionID: kernel.NewID("psh"), UserID: "usr_anna", Endpoint: endpointA + string(rune('a'+i)), P256dh: "x", Auth: "y"})
	}
	n := newSub(t, endpointA+"-one-too-many")
	kerneltest.Given(t, State{}, Apply, history...).
		When(func(s State) ([]kernel.Event, error) { return Add(s, n) }).
		ThenError("push_subscription_limit")
}

func TestRemovingYourOwnSubscription(t *testing.T) {
	added := SubscriptionAdded{SubscriptionID: "psh_1", UserID: "usr_anna", Endpoint: endpointA, P256dh: "x", Auth: "y"}
	kerneltest.Given(t, State{}, Apply, added).
		When(func(s State) ([]kernel.Event, error) { return Remove(s, "psh_1", "usr_anna", ReasonPerson) }).
		Then(SubscriptionRemoved{SubscriptionID: "psh_1", UserID: "usr_anna", Reason: ReasonPerson})
}

func TestYouCannotRemoveSomeoneElsesSubscription(t *testing.T) {
	added := SubscriptionAdded{SubscriptionID: "psh_1", UserID: "usr_anna", Endpoint: endpointA, P256dh: "x", Auth: "y"}
	// It looks exactly like one that doesn't exist: a person can't probe for other people's ids.
	kerneltest.Given(t, State{}, Apply, added).
		When(func(s State) ([]kernel.Event, error) { return Remove(s, "psh_1", "usr_bob", ReasonPerson) }).
		ThenError("push_subscription_not_found")
	kerneltest.Given(t, State{}, Apply, added).
		When(func(s State) ([]kernel.Event, error) { return Remove(s, "psh_nope", "usr_anna", ReasonPerson) }).
		ThenError("push_subscription_not_found")
}

func TestRemovingAnAlreadyRemovedSubscriptionByThePushServiceIsANoOp(t *testing.T) {
	// The hub's own clean-up (a 410) is idempotent: the reactor may deliver an event twice.
	kerneltest.Given(t, State{}, Apply).
		When(func(s State) ([]kernel.Event, error) { return Forget(s, "psh_1") }).
		ThenNothing()
}

// Apply folds an event into the state: the given/when/then seam. Production reads the rows (the projector writes them).
func Apply(s State, e kernel.Event) State {
	switch ev := e.(type) {
	case SubscriptionAdded:
		s.Subs = append(slices.Clone(s.Subs), Subscription{ID: ev.SubscriptionID, UserID: ev.UserID, Endpoint: ev.Endpoint, P256dh: ev.P256dh, Auth: ev.Auth})
	case SubscriptionRemoved:
		s.Subs = slices.DeleteFunc(slices.Clone(s.Subs), func(x Subscription) bool { return x.ID == ev.SubscriptionID })
	}
	return s
}
