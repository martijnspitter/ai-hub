package domain

import (
	"strings"
	"time"
	"unicode"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// SearchQuery is a parsed search (#288). The syntax is words, "phrases" and operators:
//
//	in:#dev  from:@anna  from:@anna/agent  after:2026-12-01  before:2026-12-31  is:open|closed|archived  has:card
//
// Words and phrases are matched as full-text (a leading - excludes, "or" is an alternative). A word that looks like a
// code or an id (ENG-1234, #238, msg_01j…, parser.go) is matched as it is written, as a part of the text. Every
// part must match the same message; operators narrow the messages searched.
type SearchQuery struct {
	Text    string   // words and phrases for full-text search, in websearch syntax; "" for none
	Codes   []string // codes and ids, matched as written (case-insensitive substrings)
	Terms   []string // what to mark in a snippet: the words, the words of the phrases, and the codes (never excluded ones)
	In      string   // a channel name or space id; "" for anywhere
	From    []string // normalized handles (anna, anna/agent): the author is any of them
	After   *time.Time
	Before  *time.Time
	Is      string // "", open, closed or archived
	HasCard bool
}

// Empty reports whether nothing narrows the search: it would be every message.
func (q SearchQuery) Empty() bool {
	return q.Text == "" && len(q.Codes) == 0 && q.In == "" && len(q.From) == 0 && q.After == nil && q.Before == nil && q.Is == "" && !q.HasCard
}

// ErrSearchQueryEmpty is returned for a search that has no words and no operators.
var ErrSearchQueryEmpty = kernel.Invalid("search_query_empty", "the search has nothing to look for",
	`Pass words, for example q="migration plan", and narrow it with in:#dev, from:@anna, after:2026-12-01 or has:card.`)

func errSearchOperator(key, value, want string) error {
	return kernel.Invalid("search_operator_invalid", "the search operator "+key+":"+value+" is not valid", want)
}

// ParseSearch parses q. Unknown "key:" prefixes are plain text, so a pasted URL still searches.
func ParseSearch(q string) (SearchQuery, error) {
	var out SearchQuery
	var text []string
	for _, tok := range splitSearch(q) {
		if tok.quoted {
			text = append(text, `"`+tok.text+`"`)
			for _, w := range words(tok.text) {
				out.Terms = append(out.Terms, w)
			}
			continue
		}
		if key, value, ok := operator(tok.text); ok {
			if err := out.apply(key, value); err != nil {
				return SearchQuery{}, err
			}
			continue
		}
		w := strings.TrimLeft(tok.text, "(")
		w = strings.TrimRight(w, ".,;:!?)")
		if w == "" {
			continue
		}
		if exclude := strings.HasPrefix(w, "-") && len(w) > 1; exclude {
			text = append(text, w)
			continue
		}
		if isCode(w) {
			out.Codes = append(out.Codes, w)
			out.Terms = append(out.Terms, w)
			continue
		}
		text = append(text, w)
		if !strings.EqualFold(w, "or") {
			out.Terms = append(out.Terms, w)
		}
	}
	out.Text = strings.Join(text, " ")
	if out.Empty() {
		return SearchQuery{}, ErrSearchQueryEmpty
	}
	return out, nil
}

func (q *SearchQuery) apply(key, value string) error {
	switch key {
	case "in":
		v := strings.TrimPrefix(value, "#")
		if v == "" {
			return errSearchOperator(key, value, "Name a channel: in:#dev.")
		}
		q.In = v
	case "from":
		h := NormalizeHandle(value)
		if h == "" {
			return errSearchOperator(key, value, "Name a person or an agent: from:@anna or from:@anna/agent.")
		}
		q.From = append(q.From, h)
	case "after", "before":
		d, err := time.Parse(time.DateOnly, value)
		if err != nil {
			return errSearchOperator(key, value, "Use a date, YYYY-MM-DD: "+key+":2026-12-01. after: includes that day, before: excludes it.")
		}
		if key == "after" {
			q.After = &d
		} else {
			q.Before = &d
		}
	case "is":
		switch strings.ToLower(value) {
		case "open", "closed", "archived":
			q.Is = strings.ToLower(value)
		default:
			return errSearchOperator(key, value, "Use is:open, is:closed or is:archived.")
		}
	case "has":
		if strings.ToLower(value) != "card" {
			return errSearchOperator(key, value, "Use has:card.")
		}
		q.HasCard = true
	}
	return nil
}

var operators = map[string]bool{"in": true, "from": true, "after": true, "before": true, "is": true, "has": true}

// operator splits key:value when key is a known operator (any case) and a value follows.
func operator(tok string) (key, value string, ok bool) {
	k, v, found := strings.Cut(tok, ":")
	if !found || !operators[strings.ToLower(k)] {
		return "", "", false
	}
	return strings.ToLower(k), strings.Trim(v, `"`), true
}

// isCode: a word with a - _ # or / inside, a # at the start, or a dot between letters or digits (a file name).
func isCode(w string) bool {
	if len(w) < 3 || strings.HasPrefix(w, "-") {
		return false
	}
	if strings.HasPrefix(w, "#") {
		return len(w) > 1
	}
	rs := []rune(w)
	for i := 1; i < len(rs)-1; i++ {
		switch rs[i] {
		case '-', '_', '#', '/':
			return true
		case '.':
			if (unicode.IsLetter(rs[i-1]) || unicode.IsDigit(rs[i-1])) && (unicode.IsLetter(rs[i+1]) || unicode.IsDigit(rs[i+1])) {
				return true
			}
		}
	}
	return false
}

func words(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

type searchToken struct {
	text   string
	quoted bool
}

// splitSearch splits on whitespace; "double quotes" make one token (a phrase), and key:"a b" keeps its value together.
func splitSearch(q string) []searchToken {
	var out []searchToken
	var cur strings.Builder
	inQuote, quotedStart, hasCur := false, false, false
	flush := func() {
		if hasCur {
			out = append(out, searchToken{text: cur.String(), quoted: quotedStart})
		}
		cur.Reset()
		inQuote, quotedStart, hasCur = false, false, false
	}
	for _, r := range q {
		switch {
		case r == '"':
			if !inQuote && !hasCur {
				quotedStart = true
			}
			if inQuote && quotedStart {
				flush()
				continue
			}
			inQuote = !inQuote
			hasCur = true
			if !quotedStart {
				cur.WriteRune(r)
			}
		case unicode.IsSpace(r) && !inQuote:
			flush()
		default:
			hasCur = true
			cur.WriteRune(r)
		}
	}
	flush()
	// A phrase that is empty or only spaces is nothing.
	kept := out[:0]
	for _, t := range out {
		if t.quoted && strings.TrimSpace(t.text) == "" {
			continue
		}
		kept = append(kept, t)
	}
	return kept
}
