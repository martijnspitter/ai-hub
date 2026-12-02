package tui

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// The Markdown subset the TUI renders: **bold**, *italic*, `code`, fenced code blocks, lists, quotes,
// headings and [links](url); @mentions are highlighted. Everything else shows as written.
// ```mermaid and ```vega-lite blocks, drawn as diagrams and charts in the web app (ADR-0026), show as code under a label.
// The body is sanitized first, so the only escape sequences in the output are the TUI's own styles.

var (
	styleBold    = lipgloss.NewStyle().Bold(true)
	styleItalic  = lipgloss.NewStyle().Italic(true)
	styleCode    = lipgloss.NewStyle().Foreground(lipgloss.Color("180"))
	styleLink    = lipgloss.NewStyle().Underline(true)
	styleMention = lipgloss.NewStyle().Bold(true).Foreground(accent)
	stylePlain   = lipgloss.NewStyle()
)

var (
	headingLine = regexp.MustCompile(`^#{1,6}\s+(.*)$`)
	listLine    = regexp.MustCompile(`^(\s*)([-*+]|\d{1,9}[.)])\s+(.*)$`)
	quoteLine   = regexp.MustCompile(`^>\s?(.*)$`)
	mention     = regexp.MustCompile(`^@[A-Za-z0-9][A-Za-z0-9._-]*(/agent)?`)
	link        = regexp.MustCompile(`^\[([^\]\n]+)\]\(([^)\s]+)\)`)
)

// span is a run of text in one style.
type span struct {
	text  string
	style lipgloss.Style
}

// renderMarkdown renders a message body into lines of at most width cells.
func renderMarkdown(body string, width int) []string {
	width = max(width, 4)
	var out []string
	fenced := false
	for _, line := range strings.Split(sanitize(body), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			fenced = !fenced
			if label, ok := fenceLabels[strings.TrimSpace(trimmed[3:])]; ok && fenced {
				out = append(out, wrapSpans([]span{{label, styleDim}}, width, "", "")...)
			}
			continue
		}
		if fenced {
			for _, l := range strings.Split(ansi.Hardwrap(line, width-2, true), "\n") {
				out = append(out, styleDim.Render("│ ")+styleCode.Render(l))
			}
			continue
		}
		switch {
		case trimmed == "":
			out = append(out, "")
		case headingLine.MatchString(trimmed):
			text := headingLine.FindStringSubmatch(trimmed)[1]
			out = append(out, wrapSpans([]span{{text, styleBold}}, width, "", "")...)
		case listLine.MatchString(line):
			parts := listLine.FindStringSubmatch(line)
			indent := strings.Repeat(" ", min(len(parts[1])/2, 4)*2)
			marker := "• "
			if r, _ := utf8.DecodeRuneInString(parts[2]); unicode.IsDigit(r) {
				marker = parts[2] + " "
			}
			first := indent + marker
			out = append(out, wrapSpans(inline(parts[3]), width, first, strings.Repeat(" ", ansi.StringWidth(first)))...)
		case quoteLine.MatchString(trimmed):
			bar := styleDim.Render("▏ ")
			out = append(out, wrapSpans(inline(quoteLine.FindStringSubmatch(trimmed)[1]), width, bar, bar)...)
		default:
			out = append(out, wrapSpans(inline(line), width, "", "")...)
		}
	}
	return out
}

// inline splits one line into styled spans: code, bold, italic, links and mentions. Styles don't nest.
func inline(s string) []span {
	var spans []span
	var plain strings.Builder
	flush := func() {
		if plain.Len() > 0 {
			spans = append(spans, span{plain.String(), stylePlain})
			plain.Reset()
		}
	}
	emit := func(text string, style lipgloss.Style) {
		flush()
		spans = append(spans, span{text, style})
	}
	for i := 0; i < len(s); {
		rest := s[i:]
		prev := rune(' ')
		if i > 0 {
			prev, _ = utf8.DecodeLastRuneInString(s[:i])
		}
		atBoundary := unicode.IsSpace(prev) || unicode.IsPunct(prev)
		switch {
		case rest[0] == '`':
			if end := strings.IndexByte(rest[1:], '`'); end > 0 {
				emit(rest[1:1+end], styleCode)
				i += end + 2
				continue
			}
		case strings.HasPrefix(rest, "**") || strings.HasPrefix(rest, "__"):
			if text, n, ok := delimited(rest, rest[:2]); ok && atBoundary {
				emit(text, styleBold)
				i += n
				continue
			}
		case rest[0] == '*' || rest[0] == '_':
			if text, n, ok := delimited(rest, rest[:1]); ok && atBoundary {
				emit(text, styleItalic)
				i += n
				continue
			}
		case rest[0] == '[':
			if m := link.FindStringSubmatch(rest); m != nil {
				emit(m[1], styleLink)
				if m[1] != m[2] {
					emit(" ("+m[2]+")", styleDim)
				}
				i += len(m[0])
				continue
			}
		case rest[0] == '@' && atBoundary:
			if m := mention.FindString(rest); m != "" {
				emit(m, styleMention)
				i += len(m)
				continue
			}
		}
		r, size := utf8.DecodeRuneInString(rest)
		plain.WriteRune(r)
		i += size
	}
	flush()
	return spans
}

// delimited finds "<delim>text<delim>" at the start of s: text doesn't start or end with a space, and the
// closing delimiter isn't followed by a letter or digit (so snake_case stays as written).
func delimited(s, delim string) (text string, n int, ok bool) {
	body := s[len(delim):]
	end := strings.Index(body, delim)
	if end <= 0 {
		return "", 0, false
	}
	text = body[:end]
	if strings.TrimSpace(text) != text {
		return "", 0, false
	}
	if next, _ := utf8.DecodeRuneInString(body[end+len(delim):]); unicode.IsLetter(next) || unicode.IsDigit(next) {
		return "", 0, false
	}
	return text, len(delim) + end + len(delim), true
}

// wrapSpans word-wraps styled spans into lines of at most width cells. Each piece is styled on its own, so a
// style never spills over a line break. first and rest prefix the first and the following lines.
func wrapSpans(spans []span, width int, first, rest string) []string {
	// A word is text between spaces; it may be made of pieces in different styles ("**bold**," is two).
	type piece struct {
		text  string
		style lipgloss.Style
	}
	var words [][]piece
	space := true
	for _, sp := range spans {
		for _, tok := range tokens(sp.text) {
			if strings.TrimSpace(tok) == "" {
				space = true
				continue
			}
			if space {
				words = append(words, nil)
			}
			words[len(words)-1] = append(words[len(words)-1], piece{tok, sp.style})
			space = false
		}
	}
	var lines []string
	var line strings.Builder
	line.WriteString(first)
	used, empty := ansi.StringWidth(first), true
	room := max(width-ansi.StringWidth(rest), 1)
	breakLine := func() {
		lines = append(lines, line.String())
		line.Reset()
		line.WriteString(rest)
		used, empty = ansi.StringWidth(rest), true
	}
	for _, w := range words {
		ww := 0
		for _, p := range w {
			ww += ansi.StringWidth(p.text)
		}
		if !empty && used+1+ww > width {
			breakLine()
		}
		if !empty {
			line.WriteByte(' ')
			used++
		}
		for _, p := range w {
			// A word longer than a line is split where it has to be.
			for i, part := range strings.Split(ansi.Hardwrap(p.text, room, false), "\n") {
				pw := ansi.StringWidth(part)
				if i > 0 || used+pw > width && used > ansi.StringWidth(rest) {
					breakLine()
				}
				line.WriteString(p.style.Render(part))
				used += pw
				empty = false
			}
		}
	}
	return append(lines, line.String())
}

// tokens splits s into alternating runs of whitespace and non-whitespace.
func tokens(s string) []string {
	var out []string
	start, inSpace := 0, false
	for i, r := range s {
		space := unicode.IsSpace(r)
		if i > 0 && space != inSpace {
			out = append(out, s[start:i])
			start = i
		}
		inSpace = space
	}
	if start < len(s) {
		out = append(out, s[start:])
	}
	return out
}
