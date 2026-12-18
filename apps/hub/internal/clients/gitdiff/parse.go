package gitdiff

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The hub's limits (domain/diff.go); the CLI collapses what is over them instead of being refused.
const (
	maxFileRows  = 2000
	maxLineChars = 2000
	maxHeader    = 200
)

// fileDiff is one file of git's patch as parsed: counts from every row, rows kept only while they can still be shown.
type fileDiff struct {
	path, oldPath string
	status        string // A, M, D or R
	binary        bool
	generated     bool // .gitattributes says so (linguist-generated)
	adds, dels    int
	rows          int
	skip          string // a collapse reason decided by the file's name while streaming: its rows are counted, not kept
	overflow      bool   // more rows than a file may show
	longLine      bool   // a row over the limit (a minified file)
	sawHunk       bool
	hunks         []client.DiffHunk
}

// hunkState is the hunk being read: git says how many rows it has, so a row that looks like a header is still a row.
type hunkState struct {
	index   int // into fileDiff.hunks, or -1 when its rows aren't kept
	oldLeft int
	newLeft int
	oldNext int
	newNext int
	storing bool
}

var hunkHeader = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@ ?(.*)$`)

// parsePatch reads git's unified diff. nameRule says, from a file's paths, if it is collapsed by its name (excluded, lock,
// generated), so such a file's rows are counted but never held.
func parsePatch(r io.Reader, nameRule func(path, oldPath string) string) ([]*fileDiff, error) {
	br := bufio.NewReaderSize(r, 64<<10)
	var files []*fileDiff
	var cur *fileDiff
	var h *hunkState
	for {
		line, err := readLine(br)
		if errors.Is(err, io.EOF) {
			return files, nil
		}
		if err != nil {
			return nil, err
		}
		if strings.HasPrefix(line, `\`) { // "\ No newline at end of file": the rows have no marker for it
			continue
		}
		if h != nil && (h.oldLeft > 0 || h.newLeft > 0) {
			if err := cur.addRow(h, line); err != nil {
				return nil, err
			}
			continue
		}
		h = nil
		switch {
		case strings.HasPrefix(line, "diff --git "):
			cur = &fileDiff{status: "M"}
			files = append(files, cur)
			cur.path, cur.oldPath = pathsOfHeader(strings.TrimPrefix(line, "diff --git "))
		case cur == nil:
			continue
		case strings.HasPrefix(line, "new file mode"):
			cur.status = "A"
		case strings.HasPrefix(line, "deleted file mode"):
			cur.status = "D"
		case strings.HasPrefix(line, "rename from "):
			cur.status, cur.oldPath = "R", unquote(strings.TrimPrefix(line, "rename from "))
		case strings.HasPrefix(line, "rename to "):
			cur.status, cur.path = "R", unquote(strings.TrimPrefix(line, "rename to "))
		case strings.HasPrefix(line, "Binary files "), strings.HasPrefix(line, "GIT binary patch"):
			cur.binary = true
		case strings.HasPrefix(line, "--- "), strings.HasPrefix(line, "+++ "):
			cur.refinePath(line)
		case strings.HasPrefix(line, "@@ "):
			var herr error
			if h, herr = cur.startHunk(line, nameRule); herr != nil {
				return nil, herr
			}
		}
	}
}

// readLine reads a line of any length without its newline. io.EOF only when nothing is left.
func readLine(br *bufio.Reader) (string, error) {
	var buf []byte
	for {
		part, err := br.ReadSlice('\n')
		buf = append(buf, part...)
		switch {
		case errors.Is(err, bufio.ErrBufferFull):
			continue
		case errors.Is(err, io.EOF):
			if len(buf) == 0 {
				return "", io.EOF
			}
			return string(buf), nil
		case err != nil:
			return "", err
		}
		return strings.TrimSuffix(string(buf), "\n"), nil
	}
}

// pathsOfHeader reads `a/x b/y` (new path first in the result). An ambiguous header (a rename between names with
// spaces) gives nothing; the `rename from` and `rename to` lines come next and set both.
func pathsOfHeader(rest string) (path, old string) {
	var a, b string
	switch {
	case strings.HasPrefix(rest, `"`):
		first, tail := cutQuoted(rest)
		a, b = first, unquote(strings.TrimPrefix(tail, " "))
	case strings.Contains(rest, ` "b/`):
		i := strings.Index(rest, ` "b/`)
		a, b = rest[:i], unquote(rest[i+1:])
	case len(rest)%2 == 1 && rest[len(rest)/2] == ' ' && len(rest) > 5 && rest[:len(rest)/2][2:] == rest[len(rest)/2+1:][2:]:
		a, b = rest[:len(rest)/2], rest[len(rest)/2+1:]
	default:
		return "", ""
	}
	a, b = strings.TrimPrefix(a, "a/"), strings.TrimPrefix(b, "b/")
	if a == b {
		return b, ""
	}
	return b, a
}

// cutQuoted splits a leading C-style quoted name (git's form for names with a tab, a quote or a backslash) from what follows.
func cutQuoted(s string) (name, rest string) {
	for i := 1; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '"':
			return unquote(s[:i+1]), s[i+1:]
		}
	}
	return s, ""
}

func unquote(s string) string {
	if strings.HasPrefix(s, `"`) {
		if u, err := strconv.Unquote(s); err == nil {
			return u
		}
	}
	return s
}

// refinePath takes the name from a `--- a/x` or `+++ b/x` line when the header gave none (git adds a tab after names with spaces).
func (f *fileDiff) refinePath(line string) {
	name := strings.TrimSuffix(line[4:], "\t")
	if name == "/dev/null" || f.path != "" {
		return
	}
	name = unquote(name)
	if strings.HasPrefix(line, "--- ") {
		f.path = strings.TrimPrefix(name, "a/")
	} else {
		f.path = strings.TrimPrefix(name, "b/")
	}
}

func (f *fileDiff) startHunk(line string, nameRule func(string, string) string) (*hunkState, error) {
	m := hunkHeader.FindStringSubmatch(line)
	if m == nil {
		return nil, fmt.Errorf("cannot read git's hunk header %q", line)
	}
	if !f.sawHunk {
		f.sawHunk = true
		if f.skip = nameRule(f.path, f.oldPath); f.skip != "" {
			f.hunks = nil
		}
	}
	num := func(s string, def int) int {
		if s == "" {
			return def
		}
		n, _ := strconv.Atoi(s)
		return n
	}
	hk := client.DiffHunk{
		OldStart: num(m[1], 0), OldLines: num(m[2], 1), NewStart: num(m[3], 0), NewLines: num(m[4], 1),
		Lines: []client.DiffLine{},
	}
	if hdr := cleanHeader(m[5]); hdr != "" {
		hk.Header = &hdr
	}
	st := &hunkState{
		index: -1, oldLeft: hk.OldLines, newLeft: hk.NewLines, oldNext: hk.OldStart, newNext: hk.NewStart,
		storing: f.skip == "" && !f.overflow && !f.longLine,
	}
	if st.storing {
		f.hunks = append(f.hunks, hk)
		st.index = len(f.hunks) - 1
	}
	return st, nil
}

// cleanHeader is what git prints after the second @@ (the enclosing function), made fit for the field: one line, at
// most 200 characters, only tabs among the control characters.
func cleanHeader(s string) string {
	s = strings.ToValidUTF8(s, "\uFFFD")
	s = strings.Map(func(r rune) rune {
		if (unicode.IsControl(r) && r != '\t') || unicode.Is(unicode.Bidi_Control, r) {
			return ' '
		}
		return r
	}, s)
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > maxHeader {
		s = string([]rune(s)[:maxHeader])
	}
	return s
}

// addRow takes one row of the current hunk: counted always, kept while the file can still be shown.
func (f *fileDiff) addRow(h *hunkState, line string) error {
	t, text := " ", ""
	if line != "" {
		t, text = line[:1], line[1:]
	}
	switch t {
	case " ":
		h.oldLeft--
		h.newLeft--
	case "+":
		h.newLeft--
		f.adds++
	case "-":
		h.oldLeft--
		f.dels++
	default:
		return fmt.Errorf("cannot read git's row %q", truncate(line, 40))
	}
	if h.oldLeft < 0 || h.newLeft < 0 {
		return errors.New("a hunk has more rows than its header says")
	}
	f.rows++
	if h.storing && !f.overflow && !f.longLine {
		f.keepRow(h, t, text)
	}
	if t != "+" {
		h.oldNext++
	}
	if t != "-" {
		h.newNext++
	}
	return nil
}

func (f *fileDiff) keepRow(h *hunkState, t, text string) {
	if utf8.RuneCountInString(text) > maxLineChars {
		f.longLine, f.hunks = true, nil
		return
	}
	if f.rows > maxFileRows {
		f.overflow, f.hunks = true, nil
		return
	}
	row := client.DiffLine{T: client.DiffLineType(t), S: strings.ToValidUTF8(text, "\uFFFD")}
	if t != "+" {
		o := h.oldNext
		row.O = &o
	}
	if t != "-" {
		n := h.newNext
		row.N = &n
	}
	hk := &f.hunks[h.index]
	hk.Lines = append(hk.Lines, row)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return strings.ToValidUTF8(s[:n], "") + "…"
}
