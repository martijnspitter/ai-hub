package kerneltest

import (
	"fmt"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel"
)

// A toy domain: a counter that can't exceed a limit.
type incremented struct{ By int }

func (incremented) EventType() string { return "counter.incremented" }

type counter struct{ value int }

func apply(c counter, e kernel.Event) counter {
	if inc, ok := e.(incremented); ok {
		c.value += inc.By
	}
	return c
}

func increment(by int) func(counter) ([]kernel.Event, error) {
	return func(c counter) ([]kernel.Event, error) {
		switch {
		case by == 0:
			return nil, nil
		case c.value+by > 10:
			return nil, kernel.Invalid("counter_limit", "the counter can't exceed 10", "increment by less")
		}
		return []kernel.Event{incremented{By: by}}, nil
	}
}

func TestScenarioPasses(t *testing.T) {
	Given(t, counter{}, apply, incremented{By: 4}).When(increment(5)).Then(incremented{By: 5})
	Given(t, counter{}, apply, incremented{By: 4}).When(increment(0)).ThenNothing()
	Given(t, counter{}, apply, incremented{By: 4}).When(increment(7)).ThenError("counter_limit")
}

// recorder captures failures so we can assert the helpers fail when they should.
type recorder struct {
	testing.TB
	failed string
}

func (r *recorder) Helper() {}
func (r *recorder) Fatalf(format string, args ...any) {
	if r.failed == "" {
		r.failed = fmt.Sprintf(format, args...)
	}
}

func TestScenarioFailsOnMismatch(t *testing.T) {
	cases := map[string]func(*recorder){
		"wrong event":      func(r *recorder) { Given(r, counter{}, apply).When(increment(1)).Then(incremented{By: 2}) },
		"missing event":    func(r *recorder) { Given(r, counter{}, apply).When(increment(1)).ThenNothing() },
		"unexpected error": func(r *recorder) { Given(r, counter{}, apply).When(increment(11)).Then(incremented{By: 11}) },
		"wrong code":       func(r *recorder) { Given(r, counter{}, apply).When(increment(11)).ThenError("other") },
		"no error":         func(r *recorder) { Given(r, counter{}, apply).When(increment(1)).ThenError("counter_limit") },
	}
	for name, run := range cases {
		r := &recorder{TB: t}
		run(r)
		if r.failed == "" {
			t.Errorf("%s: helper should have failed", name)
		}
	}
}
