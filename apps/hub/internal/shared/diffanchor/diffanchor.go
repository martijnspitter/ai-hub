// Package diffanchor is the place in a diff that a message is about (docs/design/diff-view.md §6, ADR-0036 decision 6): a line, a
// range of lines or a hunk of one file of a diff artifact, its text form for terminals and agents
// (`diff:<id>#src/jobs/retry.ts:R9`), and the quote the hub derives from the stored diff. Pure: the hub's messaging and artifacts
// modules, the CLI and the daemon all read the same forms.
package diffanchor

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Kind of an anchor. More kinds are additive.
const KindDiff = "diff"

// Sides of a line: the old file (`L` in the text form) or the new one (`R`).
const (
	SideOld = "old"
	SideNew = "new"
)

// Limits.
const (
	MaxPath      = 1000
	MaxRangeSize = 2000 // lines in one range: the most a stored file may hold
	TextPrefix   = "diff:"
)

// Anchor is the place in a diff a message is about. A line or a range (Side, Line, EndLine) or a hunk (Hunk, `-14,9+14,17`).
// A diff is immutable, so an anchor always means the same line.
type Anchor struct {
	Kind   string `json:"kind"`
	DiffID string `json:"diff_id"`
	Path   string `json:"path"`
	Side   string `json:"side,omitempty"`
	Line   int    `json:"line,omitempty"`
	// EndLine is the last line of a range; the hub fills it with Line for a single line.
	EndLine int `json:"end_line,omitempty"`
	// Hunk is `-<old_start>,<old_lines>+<new_start>,<new_lines>`, the numbers of the hunk's header.
	Hunk string `json:"hunk,omitempty"`
}

// Quote is what an anchor points at, copied from the stored diff by the hub when the message is posted (never taken from the
// client). Lines are the anchored rows; with Context they are followed and preceded by up to ContextLines rows around them
// (flagged), so a reader or an agent needn't fetch the diff.
type Quote struct {
	Path    string      `json:"path"`
	OldPath string      `json:"old_path,omitempty"`
	Lines   []QuoteLine `json:"lines"`
	// Truncated: the anchor covers more rows than a quote keeps (MaxQuoteLines); the first ones are here.
	Truncated bool `json:"truncated,omitempty"`
}

// QuoteLine is one row of a diff: T is " ", "+" or "-", O the line in the old file and N in the new one (the rows that have one).
// Withheld is a row whose text the secret guard (ADR-0012) would refuse in a message: it is kept without S. Context marks a row
// around the anchor, not part of it.
type QuoteLine struct {
	T        string `json:"t"`
	O        int    `json:"o,omitempty"`
	N        int    `json:"n,omitempty"`
	S        string `json:"s,omitempty"`
	Withheld bool   `json:"withheld,omitempty"`
	Context  bool   `json:"context,omitempty"`
}

// Resolved is an anchor the hub has checked against the stored diff: normalised, with its quote and the thread that keeps the diff.
type Resolved struct {
	Anchor   Anchor
	Quote    Quote
	ThreadID string
}

// Limits of a quote.
const (
	MaxQuoteLines = 40 // anchored rows kept
	ContextLines  = 10 // rows kept on each side of a line or range
)

// invalid is the refusal for an anchor that is not well formed. Whether the diff, the file and the lines exist is checked
// against the stored diff.
func invalid(msg, hint string) error { return kernel.Invalid("invalid_anchor", msg, hint) }

const textHint = "Write it as diff:<id>#<path>:R9 (a line in the new file), :L9 (the old file), :R9-R12 (a range) or @-14,9+14,17 (a hunk, the numbers of its header)."

var (
	hunkRe  = regexp.MustCompile(`^-(\d+),(\d+)\+(\d+),(\d+)$`)
	textRe  = regexp.MustCompile(`^(.*?)(?::([LR])(\d+)(?:-([LR]?)(\d+))?|@(-\d+,\d+\+\d+,\d+))$`)
	pathBad = regexp.MustCompile(`[\x00-\x1f\x7f]`)
)

// Check validates the shape of an anchor and returns it with EndLine filled in. It doesn't know the diff.
func (a Anchor) Check() (Anchor, error) {
	if a.Kind != KindDiff {
		return a, invalid("the anchor's kind is not one the hub knows", "Only kind \"diff\" exists; "+textHint)
	}
	if _, err := kernel.ParseID("art", a.DiffID); err != nil {
		return a, invalid("the anchor's diff_id is not a diff's id", "Use the artifact id of the diff (art_…): `hub read` shows it with the diff's card.")
	}
	if a.Path == "" || len(a.Path) > MaxPath || pathBad.MatchString(a.Path) {
		return a, invalid("the anchor needs the path of a file of the diff", "Name the file as the diff lists it, e.g. src/jobs/retry.ts.")
	}
	if a.Hunk != "" {
		if a.Side != "" || a.Line != 0 || a.EndLine != 0 {
			return a, invalid("an anchor is a hunk or lines, not both", "Leave side, line and end_line out for a hunk, hunk out for lines.")
		}
		if !hunkRe.MatchString(a.Hunk) {
			return a, invalid("the hunk is not written as -<old_start>,<old_lines>+<new_start>,<new_lines>", textHint)
		}
		return a, nil
	}
	if a.Side != SideOld && a.Side != SideNew {
		return a, invalid("the anchor's side must be old or new", textHint)
	}
	if a.Line < 1 {
		return a, invalid("the anchor's line must be 1 or more", textHint)
	}
	if a.EndLine == 0 {
		a.EndLine = a.Line
	}
	if a.EndLine < a.Line {
		return a, invalid("end_line is before line", "A range runs from the lower line to the higher one: R9-R12, never R12-R9.")
	}
	if a.EndLine-a.Line >= MaxRangeSize {
		return a, invalid("the range is longer than a file the hub keeps", "Anchor a smaller range, or the hunk.")
	}
	return a, nil
}

// String is the text form: `diff:<id>#<path>:R9`, `…:R9-R12`, `…:L14` or `…@-14,9+14,17`.
func (a Anchor) String() string {
	b := TextPrefix + a.DiffID + "#" + a.Path
	if a.Hunk != "" {
		return b + "@" + a.Hunk
	}
	s := "R"
	if a.Side == SideOld {
		s = "L"
	}
	b += ":" + s + strconv.Itoa(a.Line)
	if a.EndLine > a.Line {
		b += "-" + s + strconv.Itoa(a.EndLine)
	}
	return b
}

// Parse reads the text form. The result is checked (Check): a diff id that isn't one, a range backwards and a range over two
// sides are errors with a hint.
func Parse(text string) (Anchor, error) {
	rest, ok := strings.CutPrefix(strings.TrimSpace(text), TextPrefix)
	if !ok {
		return Anchor{}, invalid("an anchor starts with diff:", textHint)
	}
	id, loc, ok := strings.Cut(rest, "#")
	if !ok || id == "" || loc == "" {
		return Anchor{}, invalid("an anchor names the diff, then # and the place in it", textHint)
	}
	m := textRe.FindStringSubmatch(loc)
	if m == nil || m[1] == "" {
		return Anchor{}, invalid("the place in the diff is not a file with a line, a range or a hunk", textHint)
	}
	a := Anchor{Kind: KindDiff, DiffID: id, Path: m[1]}
	if m[6] != "" {
		a.Hunk = m[6]
		return a.Check()
	}
	a.Side = SideNew
	if m[2] == "L" {
		a.Side = SideOld
	}
	var err error
	if a.Line, err = strconv.Atoi(m[3]); err != nil {
		return Anchor{}, invalid("the line is not a number", textHint)
	}
	if m[5] != "" {
		if m[4] != "" && m[4] != m[2] {
			return Anchor{}, invalid("a range stays on one side of the diff", "Anchor the old and the new side with two comments.")
		}
		if a.EndLine, err = strconv.Atoi(m[5]); err != nil {
			return Anchor{}, invalid("the end of the range is not a number", textHint)
		}
	}
	return a.Check()
}

// Hunk formats a hunk header's numbers as an anchor's Hunk.
func Hunk(oldStart, oldLines, newStart, newLines int) string {
	return fmt.Sprintf("-%d,%d+%d,%d", oldStart, oldLines, newStart, newLines)
}

// ParseHunk reads an anchor's Hunk back into the numbers of the header.
func ParseHunk(h string) (oldStart, oldLines, newStart, newLines int, ok bool) {
	m := hunkRe.FindStringSubmatch(h)
	if m == nil {
		return 0, 0, 0, 0, false
	}
	n := make([]int, 4)
	for i := range n {
		n[i], _ = strconv.Atoi(m[i+1])
	}
	return n[0], n[1], n[2], n[3], true
}

// Where is the anchor said in words, for a hint or a line of output: "src/jobs/retry.ts, new line 9".
func (a Anchor) Where() string {
	switch {
	case a.Hunk != "":
		return fmt.Sprintf("%s, hunk %s", a.Path, a.Hunk)
	case a.EndLine > a.Line:
		return fmt.Sprintf("%s, %s lines %d to %d", a.Path, a.Side, a.Line, a.EndLine)
	default:
		return fmt.Sprintf("%s, %s line %d", a.Path, a.Side, a.Line)
	}
}
