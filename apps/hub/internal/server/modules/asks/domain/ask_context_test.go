package domain

import (
	"errors"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

const (
	diagram = "```mermaid\ngraph TD; A-->B\n```"
	code    = "```go\nfunc main() {}\n```"
)

// complete is a choice ask from an agent that carries everything an informed answer needs.
func complete() NewAsk {
	return NewAsk{
		ID: askID, Kind: KindChoice, Question: "Which database?", Options: []string{"Postgres", "SQLite"},
		AskedBy: annaAgent, AskedFor: []string{anna},
		Context:        "The hub needs a store.\n\n" + diagram + "\n\n" + code,
		Analyses:       []OptionAnalysis{{Option: "postgres", Analysis: "Pros: events. Cons: ops."}, {Option: "SQLite", Analysis: "Simple."}},
		Recommendation: "Postgres: the hub already runs it.",
	}
}

func validate(n NewAsk) ([]kernel.Event, error) {
	_, err := n.Validate(now)
	return nil, err
}

func TestAgentAskNeedsItsContext(t *testing.T) {
	kerneltest.Given(t, complete(), nil).When(validate).ThenNothing()

	for _, tc := range []struct {
		name   string
		edit   func(*NewAsk)
		wanted string // what the hint names
	}{
		{"no context", func(n *NewAsk) { n.Context = "  " }, "context"},
		{"no analysis for an option", func(n *NewAsk) { n.Analyses = n.Analyses[:1] }, `"SQLite"`},
		{"no analyses at all", func(n *NewAsk) { n.Analyses = nil }, "analysis"},
		{"blank analysis", func(n *NewAsk) { n.Analyses[1].Analysis = " " }, `"SQLite"`},
		{"no recommendation", func(n *NewAsk) { n.Recommendation = "" }, "recommendation"},
		{"no diagram", func(n *NewAsk) { n.Context = code }, "diagram"},
		{"no code", func(n *NewAsk) { n.Context = diagram }, "code block"},
		{"an empty fence is no code", func(n *NewAsk) { n.Context = diagram + "\n```go\n```" }, "code block"},
		{"an unclosed text mention is no fence", func(n *NewAsk) { n.Context = "use ```mermaid``` and ```go``` inline" }, "diagram"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n := complete()
			n.Analyses = append([]OptionAnalysis(nil), n.Analyses...)
			tc.edit(&n)
			_, err := n.Validate(now)
			var e *kernel.Error
			if !asKernel(err, &e) || e.Code != "ask_context_incomplete" || !strings.Contains(e.Hint+e.Message, tc.wanted) {
				t.Fatalf("want ask_context_incomplete naming %q, got %v", tc.wanted, err)
			}
		})
	}
}

func TestAgentAskContextDetails(t *testing.T) {
	// A diagram in an analysis, and code in another, count.
	n := complete()
	n.Context = "Situation."
	n.Analyses = []OptionAnalysis{{Option: "Postgres", Analysis: diagram}, {Option: "SQLite", Analysis: "~~~sh\nmake db\n~~~"}}
	kerneltest.Given(t, n, nil).When(validate).ThenNothing()

	// Vega-Lite is a diagram too.
	n = complete()
	n.Context = "```vega-lite\n{}\n```\n" + code
	kerneltest.Given(t, n, nil).When(validate).ThenNothing()

	// no_code_reason waives the diagram and the code, nothing else.
	n = complete()
	n.Context, n.NoCodeReason = "A naming decision.", " Copy for the UI. "
	got, err := n.Validate(now)
	if err != nil || got.NoCodeReason != "Copy for the UI." {
		t.Fatalf("no code reason: %+v %v", got, err)
	}
	n.Recommendation = ""
	kerneltest.Given(t, n, nil).When(validate).ThenError("ask_context_incomplete")

	// Every problem is named at once.
	_, err = NewAsk{ID: askID, Kind: KindApprove, Question: "q", AskedBy: annaAgent, AskedFor: []string{anna}}.Validate(now)
	var e *kernel.Error
	if !asKernel(err, &e) {
		t.Fatal(err)
	}
	for _, w := range []string{"context", "analysis", "recommendation", "diagram", "code block", `"approve"`} {
		if !strings.Contains(e.Hint, w) {
			t.Errorf("hint %q misses %q", e.Hint, w)
		}
	}
}

func TestAskContextIsOptionalForPeopleAndChecked(t *testing.T) {
	// People may leave it all out.
	n := complete()
	n.AskedBy, n.Context, n.Analyses, n.Recommendation = bob, "", nil, ""
	kerneltest.Given(t, n, nil).When(validate).ThenNothing()
	// A text ask of an agent needs context, a recommendation and the diagram and code, but no analyses.
	text := NewAsk{
		ID: askID, Kind: KindText, Question: "Name?", AskedBy: annaAgent, AskedFor: []string{anna},
		Context: diagram + "\n\n" + code, Recommendation: "Call it X.",
	}
	kerneltest.Given(t, text, nil).When(validate).ThenNothing()
	// An approve ask's analysis is the one of approving; deny's is optional.
	approve := NewAsk{
		ID: askID, Kind: KindApprove, Question: "Merge?", AskedBy: annaAgent, AskedFor: []string{anna},
		Context: diagram + "\n\n" + code, Recommendation: "Approve.", Analyses: []OptionAnalysis{{Option: "approve", Analysis: "Merges it."}},
	}
	kerneltest.Given(t, approve, nil).When(validate).ThenNothing()
	approve.Analyses = []OptionAnalysis{{Option: "deny", Analysis: "Keeps it open."}}
	kerneltest.Given(t, approve, nil).When(validate).ThenError("ask_context_incomplete")

	for _, tc := range []struct {
		name string
		edit func(*NewAsk)
		code string
	}{
		{"analysis of an unknown option", func(n *NewAsk) { n.Analyses = append(n.Analyses, OptionAnalysis{Option: "MySQL", Analysis: "x"}) }, "unknown_analysis_option"},
		{"two analyses of one option", func(n *NewAsk) { n.Analyses = append(n.Analyses, OptionAnalysis{Option: "POSTGRES", Analysis: "x"}) }, "duplicate_analysis"},
		{"context is long", func(n *NewAsk) { n.Context = strings.Repeat("x", MaxContext+1) }, "context_too_long"},
		{"analysis is long", func(n *NewAsk) { n.Analyses[0].Analysis = strings.Repeat("x", MaxAnalysis+1) }, "analysis_too_long"},
		{"recommendation is long", func(n *NewAsk) { n.Recommendation = strings.Repeat("x", MaxRecommendation+1) }, "recommendation_too_long"},
		{"reason is short", func(n *NewAsk) { n.NoCodeReason = strings.Repeat("x", MaxNoCodeReason+1) }, "no_code_reason_too_long"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n := complete()
			n.Analyses = append([]OptionAnalysis(nil), n.Analyses...)
			n.AskedBy = bob // the limits hold for people too
			tc.edit(&n)
			kerneltest.Given(t, n, nil).When(validate).ThenError(tc.code)
		})
	}
}

func TestCreatedCarriesTheContext(t *testing.T) {
	got, err := complete().Validate(now)
	if err != nil {
		t.Fatal(err)
	}
	ev := got.Created("msg_q", "msg_q", "spc_1", nil)
	if ev.Context == "" || len(ev.Analyses) != 2 || ev.Analyses[0].Option != "Postgres" || ev.Recommendation == "" {
		t.Fatalf("created: %+v", ev)
	}
}

func asKernel(err error, target **kernel.Error) bool { return errors.As(err, target) }
