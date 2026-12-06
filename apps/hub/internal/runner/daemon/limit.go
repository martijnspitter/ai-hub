package daemon

import (
	"bytes"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Usage limits (#340): classifying a failed turn's output. A harness is flags plus data (ADR-0029), so what a limit
// looks like lives in its Recipe (LimitRecipe), and this file only applies it.

// LimitRecipe is how to recognise a usage limit in a failed turn's last output.
type LimitRecipe struct {
	// Patterns are case-insensitive regular expressions: a failed turn whose output matches one hit a usage or rate limit.
	Patterns []string
	// Resets are case-insensitive regular expressions with one capture group that holds the moment the harness says
	// capacity is back: an epoch (seconds or milliseconds), an RFC 3339 time, a number of seconds (Retry-After) or a
	// clock time ("3pm", "15:00", with a zone in parentheses). The first that matches and parses wins.
	Resets []string
}

// Limit is a turn that hit the usage limit. Reset is when the harness says to try again; zero when it doesn't say.
type Limit struct{ Reset time.Time }

// limitError is a failed turn that hit the usage limit: not a failure, the daemon waits and carries on.
type limitError struct {
	Limit
	err error
}

func (e *limitError) Error() string { return "usage limit: " + e.err.Error() }
func (e *limitError) Unwrap() error { return e.err }

func asLimit(err error) (Limit, bool) {
	var le *limitError
	if errors.As(err, &le) {
		return le.Limit, true
	}
	return Limit{}, false
}

// The limit messages below follow each harness's documented format (no real captures were available when this was
// written; testdata/limit holds the golden outputs the tests classify, redacted).
var (
	piLimit = LimitRecipe{
		Patterns: []string{`rate_limit_error`, `usage limit`, `rate limit`, `\b429\b`, `too many requests`, `overloaded`, `regain access`},
		Resets: []string{
			`regain access on\s+([0-9T:.+\-Z]+)`,
			`retry[-_ ]after"?\s*[:=]\s*"?(\d+)`,
			`resets?(?: at)?\s+(\d{1,2}(?::\d{2})?\s*[ap]m(?:\s*\([^)]+\))?|\d{1,2}:\d{2}(?:\s*\([^)]+\))?)`,
		},
	}
	claudeCodeLimit = LimitRecipe{
		Patterns: []string{`usage limit`, `limit reached`, `hit your (?:usage )?limit`, `rate_limit_error`, `\b429\b`, `overloaded`},
		Resets: []string{
			`limit reached\s*[|∙·]\s*(\d{10,13})\b`,
			`resets?(?: at)?\s+(\d{1,2}(?::\d{2})?\s*[ap]m(?:\s*\([^)]+\))?|\d{1,2}:\d{2}(?:\s*\([^)]+\))?)`,
			`retry[-_ ]after"?\s*[:=]\s*"?(\d+)`,
		},
	}
)

// Classify says whether out (a failed turn's last output) is a usage limit, and when it says the limit resets. A reset
// that isn't in the future counts as not given.
func (l LimitRecipe) Classify(out string, now time.Time) (Limit, bool) {
	hit := false
	for _, p := range l.Patterns {
		if re, err := regexp.Compile(`(?i)` + p); err == nil && re.MatchString(out) {
			hit = true
			break
		}
	}
	if !hit {
		return Limit{}, false
	}
	for _, p := range l.Resets {
		re, err := regexp.Compile(`(?i)` + p)
		if err != nil {
			continue
		}
		for _, m := range re.FindAllStringSubmatch(out, -1) {
			if at, ok := parseReset(m[1], now); ok && at.After(now) {
				return Limit{Reset: at}, true
			}
		}
	}
	return Limit{}, true
}

var clockTime = regexp.MustCompile(`(?i)^(\d{1,2})(?::(\d{2}))?\s*([ap]m)?(?:\s*\(([^)]+)\))?$`)

// parseReset reads one reset value: see LimitRecipe.Resets.
func parseReset(s string, now time.Time) (time.Time, bool) {
	s = strings.TrimRight(strings.TrimSpace(strings.ReplaceAll(s, `\/`, "/")), ".,;")
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		switch {
		case n >= 1e12:
			return time.UnixMilli(n), true
		case n >= 1e9:
			return time.Unix(n, 0), true
		default:
			return now.Add(time.Duration(n) * time.Second), true // Retry-After
		}
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, true
	}
	m := clockTime.FindStringSubmatch(s)
	if m == nil || (m[2] == "" && m[3] == "") {
		return time.Time{}, false
	}
	hour, _ := strconv.Atoi(m[1])
	minute, _ := strconv.Atoi(m[2])
	switch strings.ToLower(m[3]) {
	case "am":
		hour %= 12
	case "pm":
		hour = hour%12 + 12
	}
	if hour > 23 || minute > 59 {
		return time.Time{}, false
	}
	loc := now.Location()
	if m[4] != "" {
		l, err := time.LoadLocation(strings.TrimSpace(m[4]))
		if err != nil {
			return time.Time{}, false
		}
		loc = l
	}
	local := now.In(loc)
	at := time.Date(local.Year(), local.Month(), local.Day(), hour, minute, 0, 0, loc)
	if !at.After(now) {
		at = at.AddDate(0, 0, 1)
	}
	return at, true
}

// limitTail keeps the last bytes a turn wrote: what a limited turn says is at its end.
type limitTail struct{ buf bytes.Buffer }

const limitTailSize = 16 << 10

func (t *limitTail) Write(p []byte) (int, error) {
	t.buf.Write(p)
	if extra := t.buf.Len() - limitTailSize; extra > 0 {
		t.buf.Next(extra)
	}
	return len(p), nil
}

func (t *limitTail) String() string { return t.buf.String() }
