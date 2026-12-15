package extmanifest

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
)

// Output is what a command's answer must hold, [commands.output] (ADR-0038 amendment 2, point 3): a layout, optional outcomes,
// and its sections, each allowing some kinds of element from the hub's catalog (cards.ElementKinds). The hub refuses a result
// that misses a required section, uses an element a section doesn't allow, or names an outcome the command doesn't declare.
type Output struct {
	Layout   string          `toml:"layout" json:"layout"`
	Outcomes []string        `toml:"outcomes" json:"outcomes,omitempty"`
	Sections []OutputSection `toml:"sections" json:"sections"`
}

// OutputSection is one section of an answer: its id and title, the element kinds it allows, and whether it is required (at
// least one element).
type OutputSection struct {
	ID       string   `toml:"id" json:"id"`
	Title    string   `toml:"title" json:"title"`
	Elements []string `toml:"elements" json:"elements"`
	Required bool     `toml:"required" json:"required"`
}

// Layouts of an answer: sections stacked, side by side, or as tabs.
const (
	LayoutSections = "sections"
	LayoutColumns  = "columns"
	LayoutTabs     = "tabs"
)

// Limits of [commands.output] (the hub's card holds as many, cards.MaxResultSections).
const (
	MaxOutputSections = cards.MaxResultSections
	MaxOutcomes       = 10
	MaxOutcomeRunes   = cards.ResultMaxOutcome
	MaxSectionTitle   = 80
	maxSectionIDLen   = 40
)

const layoutsInWords = `"sections", "columns" or "tabs"`

// Layouts lists the layouts, in order.
func Layouts() []string { return []string{LayoutSections, LayoutColumns, LayoutTabs} }

// Section is the declared section by id, nil when there is none.
func (o Output) Section(id string) *OutputSection {
	for i := range o.Sections {
		if o.Sections[i].ID == id {
			return &o.Sections[i]
		}
	}
	return nil
}

func outputProblems(where string, o Output) Problems {
	c := checker{}
	prefix := where + ": "
	if !slices.Contains(Layouts(), o.Layout) {
		c.add(prefix + "layout must be " + layoutsInWords + " (got " + strconv.Quote(clip(o.Layout)) + ")")
	}
	if len(o.Outcomes) > MaxOutcomes {
		c.add(fmt.Sprintf("%smore than %d outcomes", prefix, MaxOutcomes))
	}
	seenOutcome := map[string]bool{}
	for _, oc := range o.Outcomes {
		c.text(prefix+"outcome", oc, MaxOutcomeRunes, true)
		if seenOutcome[oc] {
			c.add(prefix + "outcome " + strconv.Quote(clip(oc)) + " is declared twice")
		}
		seenOutcome[oc] = true
	}
	switch {
	case len(o.Sections) == 0:
		c.add(prefix + "declares no [[commands.output.sections]]: add at least one")
	case len(o.Sections) > MaxOutputSections:
		c.add(fmt.Sprintf("%smore than %d sections", prefix, MaxOutputSections))
	}
	seen := map[string]bool{}
	for i, s := range o.Sections {
		at := fmt.Sprintf("%ssections[%d]", prefix, i)
		if s.ID != "" {
			at = prefix + "section " + clip(s.ID)
		}
		if seen[s.ID] {
			c.add(at + ": the id is used by another section")
		}
		seen[s.ID] = true
		c.section(at, s)
	}
	return c.problems
}

func (c *checker) section(where string, s OutputSection) {
	prefix := where + ": "
	if len(s.ID) == 0 || len(s.ID) > maxSectionIDLen || !idPattern.MatchString(s.ID) {
		c.add(prefix + "id must be 1 to 40 characters: lower-case letters, digits and hyphens, starting with a letter (got " + strconv.Quote(clip(s.ID)) + ")")
	}
	c.text(prefix+"title", s.Title, MaxSectionTitle, true)
	kinds := cards.ElementKinds()
	if len(s.Elements) == 0 {
		c.add(prefix + "elements lists none: allow one or more of " + strings.Join(kinds, ", "))
	}
	seen := map[string]bool{}
	for _, e := range s.Elements {
		switch {
		case !slices.Contains(kinds, e):
			c.add(prefix + "elements: " + strconv.Quote(clip(e)) + " is not an element of the hub's catalog (" + strings.Join(kinds, ", ") + ")")
		case seen[e]:
			c.add(prefix + "elements lists " + e + " twice")
		}
		seen[e] = true
	}
}
