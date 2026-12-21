package domain

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/diffanchor"
)

const anchorID = "art_01m9a2k7ve6ptx6tse9xpqbz3x"

func anchorOn(path string, mutate func(*diffanchor.Anchor)) diffanchor.Anchor {
	a := diffanchor.Anchor{Kind: "diff", DiffID: anchorID, Path: path, Side: "new", Line: 15}
	if mutate != nil {
		mutate(&a)
	}
	return a
}

// longFile is a file with one hunk of 41 rows (a removed and an added one among them), so context has room on both sides.
func longFile() DiffContent {
	rows := make([]DiffLine, 0, 42)
	for i := 1; i <= 20; i++ {
		rows = append(rows, DiffLine{T: " ", O: ptr(i), N: ptr(i), S: fmt.Sprintf("line %d", i)})
	}
	rows = append(rows, DiffLine{T: "-", O: ptr(21), S: "old 21"}, DiffLine{T: "+", N: ptr(21), S: "new 21"})
	for i := 22; i <= 41; i++ {
		rows = append(rows, DiffLine{T: " ", O: ptr(i), N: ptr(i), S: fmt.Sprintf("line %d", i)})
	}
	return DiffContent{Version: 1, Files: []DiffFile{{
		Path: "long.go", Status: "M", Additions: 1, Deletions: 1,
		Hunks: []DiffHunk{{OldStart: 1, OldLines: 41, NewStart: 1, NewLines: 41, Lines: rows}},
	}}}
}

func resolved(t *testing.T, c DiffContent, a diffanchor.Anchor, scan SecretScanner) (diffanchor.Anchor, diffanchor.Quote) {
	t.Helper()
	got, q, err := ResolveAnchor(c, a, scan)
	if err != nil {
		t.Fatalf("ResolveAnchor: %v", err)
	}
	return got, q
}

// quoteTexts are the rows of a quote as "context? sign text", in order.
func quoteTexts(q diffanchor.Quote) []string {
	var out []string
	for _, l := range q.Lines {
		prefix := ""
		if l.Context {
			prefix = "~"
		}
		out = append(out, prefix+l.T+l.S)
	}
	return out
}

func TestAnAnchoredLineIsQuotedFromTheStoredDiffWithItsContext(t *testing.T) {
	t.Parallel()
	a, q := resolved(t, validDiff(), anchorOn("src/jobs/export-job.ts", nil), nil)
	if a.EndLine != 15 || q.Path != "src/jobs/export-job.ts" {
		t.Fatalf("a single line ends where it starts: %+v %+v", a, q)
	}
	want := []string{"~ import { storage } from '../storage';", "~-const a = 1 < 2 && b > 3;", "+const a = 1 < 2 && b > 4;", "~ "}
	if got := quoteTexts(q); !reflect.DeepEqual(got, want) {
		t.Fatalf("the line, and the rows around it (the hunk has no more):\n%q\nwant\n%q", got, want)
	}
	if got := q.Lines[2]; got.N != 15 || got.O != 0 {
		t.Fatalf("the row keeps its line numbers: %+v", got)
	}
}

func TestTheOldSideOfARemovedLine(t *testing.T) {
	t.Parallel()
	_, q := resolved(t, validDiff(), anchorOn("src/jobs/export-job.ts", func(a *diffanchor.Anchor) { a.Side = "old" }), nil)
	for _, l := range q.Lines {
		if !l.Context && (l.T != "-" || l.O != 15 || l.S != "const a = 1 < 2 && b > 3;") {
			t.Fatalf("the anchored row: %+v", l)
		}
	}
}

func TestARangeQuotesEveryRowBetweenIncludingTheOtherSide(t *testing.T) {
	t.Parallel()
	_, q := resolved(t, validDiff(), anchorOn("src/jobs/export-job.ts", func(a *diffanchor.Anchor) { a.Line, a.EndLine = 14, 16 }), nil)
	want := []string{" import { storage } from '../storage';", "-const a = 1 < 2 && b > 3;", "+const a = 1 < 2 && b > 4;", " "}
	if got := quoteTexts(q); !reflect.DeepEqual(got, want) {
		t.Fatalf("the range is the whole hunk here: %q", got)
	}
}

func TestContextIsTenRowsOfTheSameHunkOnEachSide(t *testing.T) {
	t.Parallel()
	_, q := resolved(t, longFile(), diffanchor.Anchor{Kind: "diff", DiffID: anchorID, Path: "long.go", Side: "new", Line: 21}, nil)
	if len(q.Lines) != 21 {
		t.Fatalf("ten rows, the line, ten rows: %d", len(q.Lines))
	}
	for i, want := range map[int]string{0: "line 12", 9: "old 21", 10: "new 21", 20: "line 31"} {
		if q.Lines[i].S != want {
			t.Errorf("row %d: %q, want %q", i, q.Lines[i].S, want)
		}
	}
	for i, l := range q.Lines {
		if l.Context != (i != 10) {
			t.Errorf("row %d: context is %v", i, l.Context)
		}
	}
}

func TestAHunkIsQuotedWholeWithoutContextAndCutAtTheLimit(t *testing.T) {
	t.Parallel()
	_, q := resolved(t, longFile(), diffanchor.Anchor{Kind: "diff", DiffID: anchorID, Path: "long.go", Hunk: "-1,41+1,41"}, nil)
	if len(q.Lines) != diffanchor.MaxQuoteLines || !q.Truncated {
		t.Fatalf("a hunk of 42 rows is cut at the limit and says so: %d rows, truncated %v", len(q.Lines), q.Truncated)
	}
	for _, l := range q.Lines {
		if l.Context {
			t.Fatalf("a hunk has no context rows: %+v", l)
		}
	}
}

func TestARowThatTripsTheGuardIsWithheldFromTheQuote(t *testing.T) {
	t.Parallel()
	d := validDiff()
	d.Files[0].Hunks[0].Lines[2].S = "const k = '" + fakeSecret + "';"
	_, q := resolved(t, d, anchorOn("src/jobs/export-job.ts", nil), fakeScan)
	var withheld []diffanchor.QuoteLine
	for _, l := range q.Lines {
		if l.Withheld {
			withheld = append(withheld, l)
		}
	}
	if want := []diffanchor.QuoteLine{{T: "+", N: 15, Withheld: true}}; !reflect.DeepEqual(withheld, want) {
		t.Fatalf("no text, the row's place kept: %+v", withheld)
	}
	for _, l := range q.Lines {
		if strings.Contains(l.S, "AKIA") {
			t.Fatalf("the secret is in the quote: %+v", l)
		}
	}
}

func TestAnAnchorThatTheDiffDoesNotHoldIsRefusedWithAHint(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		a        diffanchor.Anchor
		code     string
		hintHave string
	}{
		"unknown file":             {anchorOn("src/nope.ts", nil), "anchor_path_not_in_diff", "src/jobs/retry.ts"},
		"a line not shown":         {anchorOn("src/jobs/export-job.ts", func(a *diffanchor.Anchor) { a.Line = 99 }), "anchor_line_not_in_diff", "14-16"},
		"a line of the wrong side": {anchorOn("src/jobs/retry.ts", func(a *diffanchor.Anchor) { a.Side = "old"; a.Line = 1 }), "anchor_line_not_in_diff", "none"},
		"a range past the end":     {anchorOn("src/jobs/export-job.ts", func(a *diffanchor.Anchor) { a.Line, a.EndLine = 15, 19 }), "anchor_line_not_in_diff", "14-16"},
		"a collapsed file":         {anchorOn("pnpm-lock.yaml", nil), "anchor_file_collapsed", ""},
		"a renamed file":           {anchorOn("src/jobs/export.test.ts", nil), "anchor_line_not_in_diff", "none"},
		"a hunk that isn't":        {diffanchor.Anchor{Kind: "diff", DiffID: anchorID, Path: "src/jobs/export-job.ts", Hunk: "-1,2+1,2"}, "anchor_hunk_not_in_diff", "-14,3+14,3"},
		"a malformed anchor":       {diffanchor.Anchor{Kind: "diff", DiffID: anchorID, Path: "a.go", Side: "new"}, "invalid_anchor", ""},
	} {
		_, _, err := ResolveAnchor(validDiff(), tc.a, nil)
		ke := refusal(t, err, tc.code)
		if !strings.Contains(ke.Hint, tc.hintHave) {
			t.Errorf("%s: the hint %q lacks %q", name, ke.Hint, tc.hintHave)
		}
	}
}

func TestARangeCannotJumpOverWhatTheDiffLeavesOut(t *testing.T) {
	t.Parallel()
	d := longFile()
	h := d.Files[0].Hunks[0]
	d.Files[0].Hunks = []DiffHunk{
		{OldStart: 1, OldLines: 3, NewStart: 1, NewLines: 3, Lines: h.Lines[:3]},
		{OldStart: 10, OldLines: 3, NewStart: 10, NewLines: 3, Lines: h.Lines[9:12]},
	}
	_, _, err := ResolveAnchor(d, diffanchor.Anchor{Kind: "diff", DiffID: anchorID, Path: "long.go", Side: "new", Line: 2, EndLine: 11}, nil)
	ke := refusal(t, err, "anchor_line_not_in_diff")
	if !strings.Contains(ke.Hint, "1-3, 10-12") {
		t.Fatalf("the hint says which lines the diff shows: %q", ke.Hint)
	}
}
