package domain

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// The diff kind (ADR-0036, #443): a code change that something outside the hub computed (the CLI, with local git), kept as
// an artifact. Its content is a JSON document the hub parses and validates when it is posted (DiffContent, schema
// DiffContentV1 in packages/api/openapi.yaml), so a stored diff is one every client can read without checking it again.
const (
	KindDiff      = "diff"
	DiffMediaType = "application/vnd.ai-hub.diff+json"
)

// Limits of a diff (docs/design/diff-view.md §4, "Limits and the secret guard"). Over one, the hub refuses the diff and the
// hint says what to collapse; it never truncates.
const (
	MaxDiffBytes     = 2 << 20 // the content, as sent and as stored
	MaxDiffFiles     = 500     // files listed, collapsed ones included
	MaxDiffFileRows  = 2000    // rows (hunk lines) of a file that is not collapsed
	MaxDiffLineChars = 2000    // characters in a row
	maxDiffTitle     = 200
	maxDiffName      = 200 // a repo, a worktree, a ref, a hunk header
	maxDiffPath      = 1000
	maxDiffContext   = 10
	maxDiffFields    = 20 // the field errors one refusal lists
)

// Statuses of a file, the kinds of source and the reasons for a collapsed file, as in the schema.
var (
	diffStatuses  = []string{"A", "M", "D", "R"}
	diffSources   = []string{"worktree", "commit", "pr", "range", "compare"}
	diffCollapsed = []string{"generated", "lock", "binary", "large", "excluded", "withheld"}
)

// DiffContent is the content of a diff artifact, as the hub stores and serves it (schema DiffContentV1).
type DiffContent struct {
	Version      int          `json:"version"`
	Title        string       `json:"title,omitempty"`
	Source       DiffSource   `json:"source"`
	Base         DiffRevision `json:"base"`
	Head         DiffRevision `json:"head"`
	ContextLines *int         `json:"context_lines,omitempty"`
	Stats        DiffStats    `json:"stats"`
	Files        []DiffFile   `json:"files"`
	Omitted      *DiffOmitted `json:"omitted,omitempty"`
}

// DiffOmitted says that the source has files the diff does not list (a pull request of more than MaxDiffFiles files, from GitHub).
type DiffOmitted struct {
	Files int    `json:"files"`
	URL   string `json:"url"`
}

// DiffSource is where the diff was computed from.
type DiffSource struct {
	Kind     string `json:"kind"`
	Repo     string `json:"repo,omitempty"`
	Worktree string `json:"worktree,omitempty"`
	PR       int    `json:"pr,omitempty"`
}

// DiffRevision is a base or a head.
type DiffRevision struct {
	Ref   string `json:"ref,omitempty"`
	SHA   string `json:"sha,omitempty"`
	Dirty bool   `json:"dirty,omitempty"`
}

// DiffStats are the totals of the files.
type DiffStats struct {
	Files     int `json:"files"`
	Additions int `json:"additions"`
	Deletions int `json:"deletions"`
	Collapsed int `json:"collapsed"`
}

// DiffFile is one changed file.
type DiffFile struct {
	Path      string         `json:"path"`
	OldPath   string         `json:"old_path,omitempty"`
	Status    string         `json:"status"`
	Additions int            `json:"additions"`
	Deletions int            `json:"deletions"`
	Collapsed *DiffCollapsed `json:"collapsed,omitempty"`
	Hunks     []DiffHunk     `json:"hunks"`
}

// DiffCollapsed says why a file has no hunks.
type DiffCollapsed struct {
	Reason string `json:"reason"`
	Lines  int    `json:"lines,omitempty"`
	URL    string `json:"url,omitempty"` // where to see the file when the hub could not keep it (GitHub)
}

// DiffHunk is a run of rows with their context.
type DiffHunk struct {
	OldStart int        `json:"old_start"`
	OldLines int        `json:"old_lines"`
	NewStart int        `json:"new_start"`
	NewLines int        `json:"new_lines"`
	Header   string     `json:"header,omitempty"`
	Lines    []DiffLine `json:"lines"`
}

// DiffLine is a row: T is " ", "+" or "-", O the line in the old file and N in the new one (the rows that have one).
type DiffLine struct {
	T string `json:"t"`
	O *int   `json:"o,omitempty"`
	N *int   `json:"n,omitempty"`
	S string `json:"s"`
}

// SecretFinding is what a secret scanner found: the rule that matched, never the value. Line and Column are 1-based.
type SecretFinding struct {
	Rule, Description string
	Line, Column      int
}

// SecretScanner finds the secrets in a text. The app wires the secret guard's rules (ADR-0012) into it; the domain stays pure.
type SecretScanner func(text string) []SecretFinding

// Errors of a diff. A hint says what to do next.
var (
	ErrDiffTooLarge = kernel.Invalid("diff_too_large", "this diff is larger than 2 MiB",
		"Collapse what a reviewer doesn't need: lock files, generated and binary files, or a big fixture. "+
			"`hub diff post --exclude '<glob>'` leaves a file out (its content never leaves your machine) and the counts stay.")
	errDiffInvalid = kernel.Invalid("invalid_diff", "the content is not a diff the hub can keep",
		"Send a JSON document that matches DiffContentV1 (GET /v1/openapi.json): `hub diff post` writes it for you.")
)

// invalidDiff is the refusal for the field errors, naming the first.
func invalidDiff(fields []kernel.FieldError) error {
	e := *errDiffInvalid
	e.Message = fmt.Sprintf("the diff is not valid: %s %s", fields[0].Field, fields[0].Detail)
	e.Fields = fields[:min(len(fields), maxDiffFields)]
	return &e
}

// tooLarge is a refusal for a limit, naming what is over it.
func tooLarge(field, what string) error {
	e := *ErrDiffTooLarge
	e.Message = "this diff is over a limit: " + what
	e.Fields = []kernel.FieldError{{Field: field, Code: "too_large", Detail: what}}
	return &e
}

// CheckDiff parses and validates the content of a diff, scans it for secrets and returns it as the hub stores it: compact JSON
// of the fields it knows. A refusal is one of: invalid_diff (the shape, or numbers that don't add up), diff_too_large (a limit
// of MaxDiff…), or secret_detected (the rule, the file and its line, never the value; no override, ADR-0012). Nothing is
// truncated or repaired.
func CheckDiff(content string, scan SecretScanner) ([]byte, error) {
	if len(content) > MaxDiffBytes {
		return nil, ErrDiffTooLarge
	}
	d, err := parseDiff(content, scan)
	if err != nil {
		return nil, err
	}
	// The cheap checks first, so a diff that is wrong or too large is refused before the guard reads it; but what a
	// message names (a path, a title) is read by the guard before it is named.
	if err := guardDiffNames(d, scan); err != nil {
		return nil, err
	}
	if err := checkDiffLimits(d); err != nil {
		return nil, err
	}
	if fields := checkDiffShape(d); len(fields) > 0 {
		return nil, invalidDiff(fields)
	}
	if err := guardDiffRows(d, scan); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(d); err != nil {
		return nil, err
	}
	stored := bytes.TrimRight(out.Bytes(), "\n")
	if len(stored) > MaxDiffBytes {
		return nil, ErrDiffTooLarge
	}
	return stored, nil
}

// parseDiff decodes the document, refusing unknown fields, and gives every file a (possibly empty) list of hunks.
func parseDiff(content string, scan SecretScanner) (*DiffContent, error) {
	dec := json.NewDecoder(strings.NewReader(content))
	dec.DisallowUnknownFields()
	var d DiffContent
	if err := dec.Decode(&d); err != nil {
		return nil, invalidDiff([]kernel.FieldError{parseProblem(err, scan)})
	}
	if _, err := dec.Token(); err == nil {
		return nil, invalidDiff([]kernel.FieldError{{Field: "/", Code: "invalid_json", Detail: "has more than one JSON value"}})
	}
	for i := range d.Files {
		if d.Files[i].Hunks == nil {
			d.Files[i].Hunks = []DiffHunk{}
		}
		for j := range d.Files[i].Hunks {
			if d.Files[i].Hunks[j].Lines == nil {
				d.Files[i].Hunks[j].Lines = []DiffLine{}
			}
		}
	}
	return &d, nil
}

// parseProblem says what is wrong with a document that doesn't decode, without echoing any value of it.
func parseProblem(err error, scan SecretScanner) kernel.FieldError {
	var typeErr *json.UnmarshalTypeError
	var syntax *json.SyntaxError
	switch {
	case errors.As(err, &typeErr):
		return kernel.FieldError{Field: "/" + strings.ReplaceAll(typeErr.Field, ".", "/"), Code: "wrong_type", Detail: "must be " + jsonType(typeErr.Type.String())}
	case errors.As(err, &syntax):
		return kernel.FieldError{Field: "/", Code: "invalid_json", Detail: fmt.Sprintf("is not valid JSON (at byte %d)", syntax.Offset)}
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		name := strings.TrimPrefix(err.Error(), "json: unknown field ")
		if len(scan(name)) > 0 { // a field name is the sender's text: not echoed if it looks like a secret
			name = `"…"`
		}
		return kernel.FieldError{Field: "/", Code: "unknown_field", Detail: name + " is not part of the schema"}
	}
	return kernel.FieldError{Field: "/", Code: "invalid_json", Detail: "is not valid JSON"}
}

func jsonType(goType string) string {
	switch {
	case strings.HasPrefix(goType, "int"):
		return "a whole number"
	case goType == "string":
		return "a string"
	case goType == "bool":
		return "a boolean"
	case strings.HasPrefix(goType, "[]"):
		return "a list"
	case strings.HasPrefix(goType, "domain."):
		return "an object"
	}
	return "of another type"
}

// checkDiffLimits refuses what is over a limit: the files, the rows of a file that isn't collapsed, the characters of a row.
func checkDiffLimits(d *DiffContent) error {
	if len(d.Files) > MaxDiffFiles {
		return tooLarge("/files", fmt.Sprintf("%d files (at most %d); collapse or exclude the ones a reviewer doesn't need", len(d.Files), MaxDiffFiles))
	}
	for i, f := range d.Files {
		rows := 0
		for j, h := range f.Hunks {
			rows += len(h.Lines)
			for k, l := range h.Lines {
				if utf8.RuneCountInString(l.S) > MaxDiffLineChars {
					return tooLarge(fmt.Sprintf("/files/%d/hunks/%d/lines/%d/s", i, j, k),
						fmt.Sprintf("%s has a line of more than %d characters (a minified file?); exclude it", f.Path, MaxDiffLineChars))
				}
			}
		}
		if rows > MaxDiffFileRows && f.Collapsed == nil {
			return tooLarge(fmt.Sprintf("/files/%d", i), fmt.Sprintf("%s has %d rows (at most %d); collapse it as large, or exclude it", f.Path, rows, MaxDiffFileRows))
		}
	}
	return nil
}

// fieldList collects field errors.
type fieldList struct{ errs []kernel.FieldError }

func (l *fieldList) add(field, code, detail string) {
	l.errs = append(l.errs, kernel.FieldError{Field: field, Code: code, Detail: detail})
}

// checkDiffShape checks everything the schema says and what its numbers must add up to.
func checkDiffShape(d *DiffContent) []kernel.FieldError {
	var l fieldList
	if d.Version != 1 {
		l.add("/version", "invalid_version", "must be 1")
	}
	if d.Title != "" {
		l.line("/title", d.Title, maxDiffTitle, false)
	}
	l.checkSource(d.Source)
	l.checkOmitted(d.Omitted)
	l.checkRevision("/base", d.Base, false)
	l.checkRevision("/head", d.Head, true)
	if d.ContextLines != nil && (*d.ContextLines < 0 || *d.ContextLines > maxDiffContext) {
		l.add("/context_lines", "out_of_range", fmt.Sprintf("must be 0 to %d", maxDiffContext))
	}
	if len(d.Files) == 0 {
		l.add("/files", "too_few", "needs at least one changed file: a diff with no changes is not worth posting")
	}
	var sum DiffStats
	seen := map[string]bool{}
	for i, f := range d.Files {
		l.checkFile(fmt.Sprintf("/files/%d", i), f, seen)
		sum.Additions += f.Additions
		sum.Deletions += f.Deletions
		if f.Collapsed != nil {
			sum.Collapsed++
		}
	}
	for _, c := range []struct {
		name      string
		got, want int
	}{
		{"files", d.Stats.Files, len(d.Files)},
		{"additions", d.Stats.Additions, sum.Additions},
		{"deletions", d.Stats.Deletions, sum.Deletions},
		{"collapsed", d.Stats.Collapsed, sum.Collapsed},
	} {
		if c.got != c.want {
			l.add("/stats/"+c.name, "stats_mismatch", fmt.Sprintf("is %d, the files add up to %d", c.got, c.want))
		}
	}
	return l.errs
}

// line checks a single line of text of 1 to max characters without control or bidi control characters (a tab only when allowTab).
func (l *fieldList) line(field, s string, maxRunes int, allowTab bool) {
	n := utf8.RuneCountInString(s)
	switch {
	case n == 0:
		l.add(field, "too_short", "must not be empty")
	case n > maxRunes:
		l.add(field, "too_long", fmt.Sprintf("must have at most %d characters", maxRunes))
	case strings.ContainsFunc(s, func(r rune) bool {
		return unicode.IsControl(r) && (!allowTab || r != '\t') || unicode.Is(unicode.Bidi_Control, r)
	}):
		l.add(field, "control_character", "contains a control character (such as a newline or a terminal escape sequence)")
	}
}

func (l *fieldList) checkSource(s DiffSource) {
	if !slices.Contains(diffSources, s.Kind) {
		l.add("/source/kind", "invalid_value", "must be one of "+strings.Join(diffSources, ", "))
	}
	if s.Repo != "" {
		l.line("/source/repo", s.Repo, maxDiffName, false)
	}
	if s.Worktree != "" {
		l.line("/source/worktree", s.Worktree, maxDiffName, false)
	}
	switch {
	case s.Kind == "pr" && s.PR < 1:
		l.add("/source/pr", "required", "a pr source needs the pull request's number")
	case s.Kind != "pr" && s.PR != 0:
		l.add("/source/pr", "unexpected", "only a pr source has a pull request number")
	}
}

// link checks a link to show: one line, https, at most maxDiffPath characters.
func (l *fieldList) link(field, u string) {
	l.line(field, u, maxDiffPath, false)
	if !strings.HasPrefix(u, "https://") {
		l.add(field, "invalid_value", "must be an https:// link")
	}
}

func (l *fieldList) checkOmitted(o *DiffOmitted) {
	if o == nil {
		return
	}
	if o.Files < 1 {
		l.add("/omitted/files", "out_of_range", "must be 1 or more")
	}
	l.link("/omitted/url", o.URL)
}

func (l *fieldList) checkRevision(field string, r DiffRevision, isHead bool) {
	if r.Ref != "" {
		l.line(field+"/ref", r.Ref, maxDiffName, false)
	}
	switch {
	case r.Dirty && !isHead:
		l.add(field+"/dirty", "unexpected", "only a head can be the working tree")
	case r.Dirty && r.SHA != "":
		l.add(field+"/sha", "unexpected", "a head that is the working tree has no commit: leave sha out")
	case !r.Dirty && r.SHA == "":
		l.add(field+"/sha", "required", "needs the commit's sha (a head that is the working tree says dirty instead)")
	}
	if r.SHA != "" && !isHexSHA(r.SHA) {
		l.add(field+"/sha", "invalid_sha", "must be 7 to 64 lowercase hex characters")
	}
}

func isHexSHA(s string) bool {
	return len(s) >= 7 && len(s) <= 64 && !strings.ContainsFunc(s, func(r rune) bool { return (r < '0' || r > '9') && (r < 'a' || r > 'f') })
}

func (l *fieldList) checkFile(at string, f DiffFile, seen map[string]bool) {
	l.line(at+"/path", f.Path, maxDiffPath, false)
	if seen[f.Path] {
		l.add(at+"/path", "duplicate", "is listed twice")
	}
	seen[f.Path] = true
	if !slices.Contains(diffStatuses, f.Status) {
		l.add(at+"/status", "invalid_value", "must be one of "+strings.Join(diffStatuses, ", "))
	}
	switch {
	case f.Status == "R" && f.OldPath == "":
		l.add(at+"/old_path", "required", "a renamed file says where it was")
	case f.Status != "R" && f.OldPath != "":
		l.add(at+"/old_path", "unexpected", "only a renamed file (status R) has an old_path")
	case f.OldPath != "":
		l.line(at+"/old_path", f.OldPath, maxDiffPath, false)
	}
	if f.Additions < 0 || f.Deletions < 0 {
		l.add(at, "negative", "additions and deletions are counts of rows: 0 or more")
	}
	if f.Status == "A" && f.Deletions != 0 || f.Status == "D" && f.Additions != 0 {
		l.add(at, "status_mismatch", "an added file has no deletions and a deleted file has no additions")
	}
	if f.Collapsed != nil {
		if !slices.Contains(diffCollapsed, f.Collapsed.Reason) {
			l.add(at+"/collapsed/reason", "invalid_value", "must be one of "+strings.Join(diffCollapsed, ", "))
		}
		if f.Collapsed.Lines < 0 {
			l.add(at+"/collapsed/lines", "negative", "must be 0 or more")
		}
		if f.Collapsed.URL != "" {
			l.link(at+"/collapsed/url", f.Collapsed.URL)
		}
		if len(f.Hunks) > 0 {
			l.add(at+"/hunks", "unexpected", "a collapsed file has no hunks")
		}
		return
	}
	adds, dels := 0, 0
	for j, h := range f.Hunks {
		a, d := l.checkHunk(fmt.Sprintf("%s/hunks/%d", at, j), h)
		adds, dels = adds+a, dels+d
	}
	if adds != f.Additions || dels != f.Deletions {
		l.add(at, "counts_mismatch", fmt.Sprintf("says +%d -%d, its rows are +%d -%d", f.Additions, f.Deletions, adds, dels))
	}
}

// checkHunk checks a hunk's rows and returns how many it adds and removes.
func (l *fieldList) checkHunk(at string, h DiffHunk) (adds, dels int) {
	if h.Header != "" {
		l.line(at+"/header", h.Header, maxDiffName, true)
	}
	if len(h.Lines) == 0 {
		l.add(at+"/lines", "too_few", "a hunk has at least one row")
		return 0, 0
	}
	if h.OldStart < 0 || h.NewStart < 0 || h.OldLines < 0 || h.NewLines < 0 {
		l.add(at, "negative", "starts and counts are 0 or more")
	}
	oldRows, newRows := 0, 0
	for k, row := range h.Lines {
		rowAt := fmt.Sprintf("%s/lines/%d", at, k)
		hasOld, hasNew := row.T != "+", row.T != "-"
		if !slices.Contains([]string{" ", "+", "-"}, row.T) {
			l.add(rowAt+"/t", "invalid_value", `must be " " (context), "+" (added) or "-" (removed)`)
			continue
		}
		if strings.ContainsAny(row.S, "\n\x00") {
			l.add(rowAt+"/s", "invalid_text", "a row is one line: no newline, no NUL")
		}
		switch row.T {
		case "+":
			adds++
		case "-":
			dels++
		}
		l.checkRowNumber(rowAt+"/o", row.O, hasOld, h.OldStart, &oldRows)
		l.checkRowNumber(rowAt+"/n", row.N, hasNew, h.NewStart, &newRows)
	}
	if oldRows != h.OldLines || newRows != h.NewLines {
		l.add(at, "counts_mismatch", fmt.Sprintf("says -%d +%d rows, has -%d +%d", h.OldLines, h.NewLines, oldRows, newRows))
	}
	return adds, dels
}

// checkRowNumber checks the line number a row has on one side: there exactly when the row is on that side, and counting up from
// the hunk's start. A hunk with no rows on a side keeps whatever start git printed (0, or the line before with no context).
func (l *fieldList) checkRowNumber(field string, got *int, onSide bool, start int, seen *int) {
	switch {
	case !onSide && got != nil:
		l.add(field, "unexpected", "this row is not on that side of the file: leave the number out")
	case onSide && got == nil:
		l.add(field, "required", "this row is on that side of the file: it needs its line number")
	case onSide && *got != start+*seen:
		l.add(field, "line_mismatch", fmt.Sprintf("is %d, the hunk's rows count up from %d, so it should be %d", *got, start, start+*seen))
	}
	if onSide {
		*seen++
	}
}

// guardDiffNames scans what is shown as a name (the title, the repo, the refs, every path and hunk header) with the secret guard.
func guardDiffNames(d *DiffContent, scan SecretScanner) error {
	var fields []kernel.FieldError
	check := func(field, text string) {
		for _, f := range scan(text) {
			fields = append(fields, kernel.FieldError{Field: field, Code: f.Rule, Detail: "looks like " + f.Description})
		}
	}
	check("/title", d.Title)
	check("/source/repo", d.Source.Repo)
	check("/source/worktree", d.Source.Worktree)
	check("/base/ref", d.Base.Ref)
	check("/head/ref", d.Head.Ref)
	if d.Omitted != nil {
		check("/omitted/url", d.Omitted.URL)
	}
	for i, f := range d.Files {
		check(fmt.Sprintf("/files/%d/path", i), f.Path)
		if f.Collapsed != nil {
			check(fmt.Sprintf("/files/%d/collapsed/url", i), f.Collapsed.URL)
		}
		check(fmt.Sprintf("/files/%d/old_path", i), f.OldPath)
		for j, h := range f.Hunks {
			check(fmt.Sprintf("/files/%d/hunks/%d/header", i, j), h.Header)
		}
	}
	if len(fields) == 0 {
		return nil
	}
	return secretRefusal(fields, fields[0].Field)
}

// guardDiffRows scans every row of every file that isn't collapsed: added, removed and context, since everyone who can read the
// thread can read all of them. A hunk is scanned as one text (so a secret that a rule finds across lines is found), and a finding
// is named by the file and its line (the new file's, or the old file's for a removed row), never by its value.
func guardDiffRows(d *DiffContent, scan SecretScanner) error {
	var fields []kernel.FieldError
	var first string
	for i, f := range d.Files {
		for j, h := range f.Hunks {
			texts := make([]string, len(h.Lines))
			for k, row := range h.Lines {
				texts[k] = row.S
			}
			for _, found := range scan(strings.Join(texts, "\n")) {
				if found.Line < 1 || found.Line > len(h.Lines) {
					continue
				}
				row, side, n := h.Lines[found.Line-1], "new", 0
				if row.T == "-" {
					side = "old"
				}
				if row.T == "-" && row.O != nil {
					n = *row.O
				} else if row.N != nil {
					n = *row.N
				}
				where := fmt.Sprintf("%s, line %d (%s side)", f.Path, n, side)
				if first == "" {
					first = where
				}
				fields = append(fields, kernel.FieldError{
					Field:  fmt.Sprintf("/files/%d/hunks/%d/lines/%d/s", i, j, found.Line-1),
					Code:   found.Rule,
					Detail: fmt.Sprintf("%s, column %d: looks like %s", where, found.Column, found.Description),
				})
			}
		}
	}
	if len(fields) == 0 {
		return nil
	}
	return secretRefusal(fields, first)
}

// secretRefusal is the refusal of the secret guard (ADR-0012) for the findings (at least one): the rule and where, never the value,
// and no override. at is where the first one is.
func secretRefusal(fields []kernel.FieldError, at string) error {
	e := kernel.Invalid("secret_detected",
		fmt.Sprintf("This looks like it contains a secret (%s at %s). Nothing was saved.", strings.ReplaceAll(fields[0].Code, "_", " "), at),
		"Remove or redact the secret in the diff, or leave the file out of it (`hub diff post --exclude '<glob>'`: its content never leaves your machine), and send again. "+
			"Everyone in the org can read the hub, and agents may repeat what they read. If the credential is real, rotate it.")
	e.Fields = fields[:min(len(fields), maxDiffFields)]
	return e
}
