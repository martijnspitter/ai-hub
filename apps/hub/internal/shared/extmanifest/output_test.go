package extmanifest_test

import (
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/extmanifest"
)

// review is a command declaring its answer's shape (ADR-0038 amendment 2, point 3): tabs, outcomes, sections.
const review = `
id = "acme-review"
name = "Review"
version = "0.1.0"

[[commands]]
kind = "prompt"
id = "review"
title = "Review a pull request"
effects = "read"
prompt = "prompts/review.md"

[commands.output]
layout = "tabs"
outcomes = ["ready", "ready after small fixes", "needs another round"]

[[commands.output.sections]]
id = "overview"
title = "Overview"
elements = ["text", "facts"]
required = true

[[commands.output.sections]]
id = "changes"
title = "Changes"
elements = ["diff", "code"]
required = true

[[commands.output.sections]]
id = "findings"
title = "Findings"
elements = ["finding"]
`

func TestParsesTheOutputOfACommand(t *testing.T) {
	t.Parallel()
	m, err := extmanifest.Parse([]byte(review))
	if err != nil {
		t.Fatal(err)
	}
	out := m.Commands[0].Output
	if out == nil || out.Layout != "tabs" || len(out.Outcomes) != 3 || len(out.Sections) != 3 {
		t.Fatalf("output: %+v", out)
	}
	if s := out.Section("changes"); s == nil || !s.Required || strings.Join(s.Elements, ",") != "diff,code" || s.Title != "Changes" {
		t.Fatalf("changes: %+v", s)
	}
	if s := out.Section("findings"); s == nil || s.Required {
		t.Fatalf("findings is optional: %+v", s)
	}
	if out.Section("nope") != nil {
		t.Fatal("an undeclared section")
	}
	// Without [commands.output] a command answers with a message, as before.
	if m, err := extmanifest.Parse([]byte(good)); err != nil || m.Commands[0].Output != nil {
		t.Fatalf("no output: %+v %v", m.Commands[0].Output, err)
	}
	// The hub checks a received catalog with the same rules.
	if err := extmanifest.CheckCatalog(m); err != nil {
		t.Fatal(err)
	}
}

func TestChecksTheOutput(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ from, to, want string }{
		"unknown layout":     {`layout = "tabs"`, `layout = "grid"`, `output: layout must be "sections", "columns" or "tabs" (got "grid")`},
		"no layout":          {`layout = "tabs"`, ``, `layout must be`},
		"unknown element":    {`elements = ["finding"]`, `elements = ["verdict"]`, `section findings: elements: "verdict" is not an element of the hub's catalog (text, list, diagram, code, diff, finding, facts)`},
		"no elements":        {`elements = ["finding"]`, `elements = []`, `section findings: elements lists none`},
		"element twice":      {`elements = ["finding"]`, `elements = ["finding", "finding"]`, `elements lists finding twice`},
		"section id twice":   {`id = "findings"`, `id = "changes"`, `section changes: the id is used by another section`},
		"bad section id":     {`id = "findings"`, `id = "Findings!"`, `id must be 1 to 40 characters`},
		"no title":           {`title = "Findings"`, `title = ""`, `section findings: title is empty`},
		"outcome twice":      {`"needs another round"]`, `"ready"]`, `outcome "ready" is declared twice`},
		"unknown output key": {`layout = "tabs"`, "layout = \"tabs\"\ncolour = \"red\"", `unknown key commands.output.colour`},
		"unknown section key": {`required = true
`, "required = true\nhidden = true\n", `unknown key commands.output.sections.hidden`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := extmanifest.Parse([]byte(strings.Replace(review, tc.from, tc.to, 1)))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
	t.Run("no sections", func(t *testing.T) {
		t.Parallel()
		at := strings.Index(review, "[[commands.output.sections]]")
		if at < 0 {
			t.Fatal("no sections in the fixture")
		}
		cut := review[:at]
		if _, err := extmanifest.Parse([]byte(cut)); err == nil || !strings.Contains(err.Error(), "declares no [[commands.output.sections]]") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("too many sections", func(t *testing.T) {
		t.Parallel()
		more := review
		for i := range extmanifest.MaxOutputSections {
			more += "\n[[commands.output.sections]]\nid = \"s" + string(rune('a'+i)) + "\"\ntitle = \"S\"\nelements = [\"text\"]\n"
		}
		if _, err := extmanifest.Parse([]byte(more)); err == nil || !strings.Contains(err.Error(), "more than 12 sections") {
			t.Fatalf("got %v", err)
		}
	})
}
