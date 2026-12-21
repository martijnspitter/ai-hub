package domain

import (
	"fmt"
	"slices"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/diffanchor"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Anchors on a diff (docs/design/diff-view.md §6, #444): a message may point at a line, a range or a hunk of a stored diff. The hub
// checks the anchor against the stored diff and derives the quote from it; a diff is immutable, so the anchor stays true.

// Errors of an anchor. The diff may not exist, or be one the author can't read: that is the app's refusal, with the same words.
var (
	ErrAnchorDiffNotFound = kernel.Invalid("anchor_diff_not_found", "the anchor names a diff that doesn't exist, or one you can't read",
		"Use the id of a diff in a thread you can read (`hub read` shows it with the diff's card), and a diff that was not withdrawn.")
	errAnchorPath = kernel.Invalid("anchor_path_not_in_diff", "the anchor names a file the diff doesn't have",
		"Name the file as the diff lists it.")
	errAnchorLine = kernel.Invalid("anchor_line_not_in_diff", "the anchor names a line the diff doesn't show",
		"Anchor a line the diff shows.")
	errAnchorHunk = kernel.Invalid("anchor_hunk_not_in_diff", "the anchor names a hunk the diff doesn't have",
		"Name a hunk by the numbers of its header.")
	errAnchorCollapsed = kernel.Invalid("anchor_file_collapsed", "the anchor names a file the diff has collapsed",
		"A collapsed file (generated, lock, binary, too large or excluded) keeps no lines to point at: anchor another file.")
)

func anchorErr(base *kernel.Error, message, hint string) error {
	e := *base
	if message != "" {
		e.Message = message
	}
	if hint != "" {
		e.Hint = hint
	}
	return &e
}

// anchorRow is a row of a file with the hunk it is in.
type anchorRow struct {
	hunk int
	DiffLine
}

// ResolveAnchor checks an anchor (its shape too) against a stored diff and returns the quote the message carries: the anchored
// rows and, for a line or a range, up to diffanchor.ContextLines rows of the same hunk before and after, flagged as context. A row the secret
// scanner would refuse in a message is kept without its text. The anchor's EndLine is filled in.
func ResolveAnchor(c DiffContent, a diffanchor.Anchor, scan SecretScanner) (diffanchor.Anchor, diffanchor.Quote, error) {
	a, err := a.Check()
	if err != nil {
		return a, diffanchor.Quote{}, err
	}
	i := slices.IndexFunc(c.Files, func(f DiffFile) bool { return f.Path == a.Path })
	if i < 0 {
		return a, diffanchor.Quote{}, anchorErr(errAnchorPath, "", pathHint(c))
	}
	f := c.Files[i]
	if f.Collapsed != nil {
		return a, diffanchor.Quote{}, anchorErr(errAnchorCollapsed, fmt.Sprintf("%s is collapsed in this diff (%s)", f.Path, f.Collapsed.Reason), "")
	}
	rows := rowsOf(f)
	var from, to int // the anchored rows are rows[from:to]
	if a.Hunk != "" {
		if from, to, err = hunkRows(f, rows, a); err != nil {
			return a, diffanchor.Quote{}, err
		}
	} else if from, to, err = lineRows(f, rows, a); err != nil {
		return a, diffanchor.Quote{}, err
	}
	q := diffanchor.Quote{Path: f.Path, OldPath: f.OldPath}
	anchored := rows[from:to]
	if len(anchored) > diffanchor.MaxQuoteLines {
		anchored, q.Truncated = anchored[:diffanchor.MaxQuoteLines], true
		to = from + len(anchored)
	}
	if a.Hunk == "" {
		for j := max(from-diffanchor.ContextLines, 0); j < from; j++ {
			if rows[j].hunk == rows[from].hunk {
				q.Lines = append(q.Lines, quoteLine(rows[j].DiffLine, true, scan))
			}
		}
	}
	for _, r := range anchored {
		q.Lines = append(q.Lines, quoteLine(r.DiffLine, false, scan))
	}
	if a.Hunk == "" {
		for j := to; j < min(to+diffanchor.ContextLines, len(rows)); j++ {
			if rows[j].hunk == rows[to-1].hunk {
				q.Lines = append(q.Lines, quoteLine(rows[j].DiffLine, true, scan))
			}
		}
	}
	return a, q, nil
}

func rowsOf(f DiffFile) []anchorRow {
	var rows []anchorRow
	for h, hunk := range f.Hunks {
		for _, l := range hunk.Lines {
			rows = append(rows, anchorRow{hunk: h, DiffLine: l})
		}
	}
	return rows
}

// hunkRows are the rows of the hunk whose header has the anchor's numbers.
func hunkRows(f DiffFile, rows []anchorRow, a diffanchor.Anchor) (from, to int, err error) {
	os, ol, ns, nl, _ := diffanchor.ParseHunk(a.Hunk)
	h := slices.IndexFunc(f.Hunks, func(x DiffHunk) bool {
		return x.OldStart == os && x.OldLines == ol && x.NewStart == ns && x.NewLines == nl
	})
	if h < 0 {
		var have []string
		for _, x := range f.Hunks {
			have = append(have, diffanchor.Hunk(x.OldStart, x.OldLines, x.NewStart, x.NewLines))
		}
		return 0, 0, anchorErr(errAnchorHunk, fmt.Sprintf("%s has no hunk %s", f.Path, a.Hunk),
			"Its hunks: "+listOrNone(have)+".")
	}
	from = slices.IndexFunc(rows, func(r anchorRow) bool { return r.hunk == h })
	to = from
	for to < len(rows) && rows[to].hunk == h {
		to++
	}
	return from, to, nil
}

// lineRows are the rows from the one with the anchor's first line to the one with its last, on its side. Every number between
// has to be a row of the diff: a range doesn't jump over what the diff leaves out.
func lineRows(f DiffFile, rows []anchorRow, a diffanchor.Anchor) (from, to int, err error) {
	number := func(r anchorRow) int {
		if a.Side == diffanchor.SideOld && r.O != nil {
			return *r.O
		}
		if a.Side == diffanchor.SideNew && r.N != nil {
			return *r.N
		}
		return 0
	}
	from = slices.IndexFunc(rows, func(r anchorRow) bool { return number(r) == a.Line })
	last := slices.IndexFunc(rows, func(r anchorRow) bool { return number(r) == a.EndLine })
	if from < 0 || last < from {
		what := fmt.Sprintf("line %d", a.Line)
		if a.EndLine > a.Line {
			what = fmt.Sprintf("lines %d to %d", a.Line, a.EndLine)
		}
		return 0, 0, anchorErr(errAnchorLine, fmt.Sprintf("%s has no %s %s in the diff", f.Path, a.Side, what),
			fmt.Sprintf("The diff shows the %s lines %s of that file: anchor one of them.", a.Side, shown(rows, number)))
	}
	seen := 0
	for _, r := range rows[from : last+1] {
		if n := number(r); n >= a.Line && n <= a.EndLine {
			seen++
		}
	}
	if seen != a.EndLine-a.Line+1 {
		return 0, 0, anchorErr(errAnchorLine, fmt.Sprintf("%s: the range %d to %d is not all in the diff", f.Path, a.Line, a.EndLine),
			fmt.Sprintf("The diff shows the %s lines %s of that file: a range stays inside what it shows.", a.Side, shown(rows, number)))
	}
	return from, last + 1, nil
}

// shown is the line numbers the rows have on a side, as runs: "14-22, 40-55".
func shown(rows []anchorRow, number func(anchorRow) int) string {
	var runs []string
	start, prev := 0, 0
	flush := func() {
		if start == 0 {
			return
		}
		if start == prev {
			runs = append(runs, fmt.Sprint(start))
			return
		}
		runs = append(runs, fmt.Sprintf("%d-%d", start, prev))
	}
	for _, r := range rows {
		n := number(r)
		if n == 0 {
			continue
		}
		if start != 0 && n == prev+1 {
			prev = n
			continue
		}
		flush()
		start, prev = n, n
	}
	flush()
	if len(runs) > 8 {
		runs = append(runs[:8], "…")
	}
	return listOrNone(runs)
}

func listOrNone(items []string) string {
	if len(items) == 0 {
		return "none"
	}
	return strings.Join(items, ", ")
}

func pathHint(c DiffContent) string {
	var paths []string
	for _, f := range c.Files {
		paths = append(paths, f.Path)
		if len(paths) == 8 {
			paths = append(paths, "…")
			break
		}
	}
	return "Name the file as the diff lists it: " + listOrNone(paths) + "."
}

// quoteLine is a row as the quote keeps it. A row that holds what the secret guard refuses in a message is kept without its text:
// the diff passed the guard in whole hunks, a message sees each row alone.
func quoteLine(l DiffLine, context bool, scan SecretScanner) diffanchor.QuoteLine {
	q := diffanchor.QuoteLine{T: l.T, S: l.S, Context: context}
	if l.O != nil {
		q.O = *l.O
	}
	if l.N != nil {
		q.N = *l.N
	}
	if scan != nil && len(scan(l.S)) > 0 {
		q.S, q.Withheld = "", true
	}
	return q
}
