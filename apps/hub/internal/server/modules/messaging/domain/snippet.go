package domain

import (
	"sort"
	"strings"
	"unicode"
)

// Snippet marks, around each match in a search snippet. They are plain text: clients split on them and render
// everything else as text (the hub strips these two strings from the body first, so a message can't forge a mark).
const (
	SnippetOpen  = "<mark>"
	SnippetClose = "</mark>"
)

// SnippetWidth is about how many characters a snippet shows around the match.
const SnippetWidth = 160

// Snippet is the part of a message body around its first match of any of terms, about SnippetWidth characters, with
// every match in it marked. Matching ignores case and accents, like the search index does. A body without a match
// (it matched on a card, say) shows its start. Line breaks become spaces, so a snippet is one line.
func Snippet(body string, terms []string) string {
	body = strings.NewReplacer(SnippetOpen, "", SnippetClose, "").Replace(body)
	text := []rune(strings.Join(strings.Fields(body), " "))
	folded := fold(text)

	var spans [][2]int
	for _, term := range terms {
		needle := fold([]rune(strings.Trim(term, `"`)))
		if len(needle) == 0 {
			continue
		}
		for i := 0; i+len(needle) <= len(folded); i++ {
			if equalRunes(folded[i:i+len(needle)], needle) {
				spans = append(spans, [2]int{i, i + len(needle)})
				i += len(needle) - 1
			}
		}
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i][0] < spans[j][0] })

	start := 0
	if len(spans) > 0 && spans[0][0] > SnippetWidth/4 {
		start = spans[0][0] - SnippetWidth/4
		for start > 0 && text[start-1] != ' ' && start > spans[0][0]-SnippetWidth/3 { // begin at a word
			start--
		}
	}
	end := min(len(text), start+SnippetWidth)
	if end < len(text) && end > start {
		for end > start+SnippetWidth/2 && text[end] != ' ' { // end at a word
			end--
		}
	}

	var b strings.Builder
	if start > 0 {
		b.WriteString("…")
	}
	pos := start
	for _, sp := range spans {
		if sp[0] < pos || sp[0] >= end {
			continue
		}
		stop := min(sp[1], end)
		b.WriteString(string(text[pos:sp[0]]))
		b.WriteString(SnippetOpen + string(text[sp[0]:stop]) + SnippetClose)
		pos = stop
	}
	b.WriteString(string(text[pos:end]))
	if end < len(text) {
		b.WriteString("…")
	}
	return b.String()
}

func equalRunes(a, b []rune) bool {
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// fold lowercases and strips the accents of Latin letters, one rune for one, so positions line up with the original.
func fold(in []rune) []rune {
	out := make([]rune, len(in))
	for i, r := range in {
		r = unicode.ToLower(r)
		if base, ok := accents[r]; ok {
			r = base
		}
		out[i] = r
	}
	return out
}

var accents = func() map[rune]rune {
	m := map[rune]rune{}
	for base, with := range map[rune]string{
		'a': "àáâãäåāăą", 'c': "çćĉċč", 'd': "ďđ", 'e': "èéêëēĕėęě", 'g': "ĝğġģ", 'h': "ĥħ", 'i': "ìíîïĩīĭįı",
		'j': "ĵ", 'k': "ķ", 'l': "ĺļľŀł", 'n': "ñńņňŉ", 'o': "òóôõöøōŏő", 'r': "ŕŗř", 's': "śŝşš", 't': "ţťŧ",
		'u': "ùúûüũūŭůűų", 'w': "ŵ", 'y': "ýÿŷ", 'z': "źżž",
	} {
		for _, r := range with {
			m[r] = base
		}
	}
	return m
}()
