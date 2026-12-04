// Package kerneltest provides given/when/then helpers for pure domain tests (ADR-0015).
//
//	kerneltest.Given(t, Thread{}, Apply, threadStarted).
//		When(func(s Thread) ([]kernel.Event, error) { return Reply(s, cmd) }).
//		Then(messagePosted)
package kerneltest

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel"
)

// Scenario holds the state built from the given history.
type Scenario[S any] struct {
	t     testing.TB
	state S
}

// Given folds history into initial using apply.
func Given[S any](t testing.TB, initial S, apply func(S, kernel.Event) S, history ...kernel.Event) *Scenario[S] {
	t.Helper()
	s := initial
	for _, e := range history {
		s = apply(s, e)
	}
	return &Scenario[S]{t: t, state: s}
}

// When runs a decision against the state.
func (s *Scenario[S]) When(decide func(S) ([]kernel.Event, error)) *Outcome {
	s.t.Helper()
	events, err := decide(s.state)
	return &Outcome{t: s.t, events: events, err: err}
}

// Outcome is the result of a decision.
type Outcome struct {
	t      testing.TB
	events []kernel.Event
	err    error
}

// Then asserts the decision succeeded with exactly these events, in order.
func (o *Outcome) Then(want ...kernel.Event) {
	o.t.Helper()
	if o.err != nil {
		o.t.Fatalf("expected events, got error: %v", o.err)
		return
	}
	if len(o.events) != len(want) {
		o.t.Fatalf("expected %d event(s), got %d:\n%s", len(want), len(o.events), describe(o.events))
		return
	}
	for i := range want {
		if !reflect.DeepEqual(o.events[i], want[i]) {
			o.t.Fatalf("event %d:\n  got  %#v\n  want %#v", i, o.events[i], want[i])
			return
		}
	}
}

// ThenNothing asserts the decision succeeded without events (an idempotent no-op).
func (o *Outcome) ThenNothing() {
	o.t.Helper()
	o.Then()
}

// ThenError asserts the decision failed with a kernel.Error carrying code.
func (o *Outcome) ThenError(code string) {
	o.t.Helper()
	var ke *kernel.Error
	switch {
	case o.err == nil:
		o.t.Fatalf("expected error %q, got events:\n%s", code, describe(o.events))
	case !errors.As(o.err, &ke):
		o.t.Fatalf("expected kernel.Error %q, got %T: %v", code, o.err, o.err)
	case ke.Code != code:
		o.t.Fatalf("expected error code %q, got %q (%v)", code, ke.Code, ke)
	}
}

func describe(events []kernel.Event) string {
	if len(events) == 0 {
		return "  (none)"
	}
	out := ""
	for i, e := range events {
		out += fmt.Sprintf("  %d: %s %#v\n", i, e.EventType(), e)
	}
	return out
}
