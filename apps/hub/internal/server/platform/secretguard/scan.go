// Package secretguard keeps credentials out of the hub (ADR-0012). Every event is scanned before it
// is stored; a finding rejects the write with a problem that says where and what, never the secret.
package secretguard

import (
	"math"
	"sort"
	"strings"
	"unicode/utf8"
)

// Finding is one detected secret. It never contains the secret itself.
type Finding struct {
	Rule        string // e.g. "github_token"
	Description string // e.g. "a GitHub token"
	Line        int    // 1-based
	Column      int    // 1-based, in characters
	offset      int    // byte offset, for de-duplication
	end         int    // byte offset of the end of the secret
}

// Scan returns the secrets found in text, in order of appearance.
func Scan(text string) []Finding {
	var out []Finding
	for _, r := range rules {
		for _, m := range r.re.FindAllStringSubmatchIndex(text, -1) {
			start, end := m[0], m[1]
			if len(m) >= 4 && m[2] >= 0 {
				start, end = m[2], m[3]
			}
			secret := text[start:end]
			if isPlaceholder(secret) {
				continue
			}
			if r.minLength > 0 && utf8.RuneCountInString(secret) < r.minLength {
				continue
			}
			if r.minEntropy > 0 && entropy(secret) < r.minEntropy {
				continue
			}
			line, col := position(text, start)
			out = append(out, Finding{Rule: r.id, Description: r.description, Line: line, Column: col, offset: start, end: end})
		}
	}
	return dedupe(out)
}

// dedupe keeps the first (most specific) rule per position and sorts by position.
func dedupe(fs []Finding) []Finding {
	seen := map[int]bool{}
	out := fs[:0]
	for _, f := range fs {
		if seen[f.offset] {
			continue
		}
		seen[f.offset] = true
		out = append(out, f)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].offset < out[j].offset })
	return out
}

func position(text string, offset int) (line, col int) {
	before := text[:offset]
	line = strings.Count(before, "\n") + 1
	col = utf8.RuneCountInString(before[strings.LastIndexByte(before, '\n')+1:]) + 1
	return line, col
}

// entropy is the Shannon entropy in bits per character.
func entropy(s string) float64 {
	if s == "" {
		return 0
	}
	freq := map[rune]float64{}
	n := 0.0
	for _, r := range s {
		freq[r]++
		n++
	}
	h := 0.0
	for _, c := range freq {
		p := c / n
		h -= p * math.Log2(p)
	}
	return h
}

// Redacted is what Redact leaves where a secret was.
const Redacted = "[redacted]"

// Redact returns text with every secret Scan finds replaced by Redacted, for text the hub shows but must not keep
// a secret in (ADR-0012), such as the commands a harness was denied (#184).
func Redact(text string) string {
	fs := Scan(text)
	if len(fs) == 0 {
		return text
	}
	var b strings.Builder
	last := 0
	for _, f := range fs {
		if f.offset < last {
			if f.end > last {
				last = f.end // overlapping findings: the earlier replacement covers the start
			}
			continue
		}
		b.WriteString(text[last:f.offset])
		b.WriteString(Redacted)
		last = f.end
	}
	b.WriteString(text[last:])
	return b.String()
}
