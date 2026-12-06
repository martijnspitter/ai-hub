package daemon

import (
	"bytes"
	"encoding/json"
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
	// ErrorText reads, from a finished turn's stdout and stderr, what the harness itself says went wrong: the text
	// Patterns and Resets are matched against. Never the whole output, which holds tool outputs (code, logs) that may
	// mention "429" or "rate limit" without the turn having hit one. Empty when the harness reports no error. Whatever
	// the exit code: pi's `--mode json` exits 0 after a turn that ended in an error. Unstructured text (plain stdout or
	// stderr, no error event) counts only when the turn failed (failed: non-zero exit): a talk turn that succeeded
	// answers in plain text, and an answer that mentions "usage limit" is no limit.
	ErrorText func(stdout, stderr []byte, failed bool) string
}

// A harness's own words for a failed turn, per output format. Both walk the JSON events of stdout.

// jsonEvents are the JSON values in out: one object, an array of them, or one per line (lines that aren't JSON, like
// the cut-off first line of a tail, are skipped).
func jsonEvents(out []byte) []map[string]any {
	var one map[string]any
	if json.Unmarshal(out, &one) == nil {
		return []map[string]any{one}
	}
	var many []map[string]any
	if json.Unmarshal(out, &many) == nil {
		return many
	}
	var events []map[string]any
	for _, line := range bytes.Split(out, []byte("\n")) {
		if json.Unmarshal(bytes.TrimSpace(line), &one) == nil && one != nil {
			events = append(events, one)
		}
		one = nil
	}
	return events
}

// piErrorText is the errorMessage of pi's last assistant message when that message stopped with stopReason "error"
// (a 429 that cut the turn off, say), from the `message_end` events (or `agent_end`'s messages) of `--mode json`.
func piErrorText(stdout, _ []byte, _ bool) string {
	text := ""
	assistant := func(m any) {
		msg, _ := m.(map[string]any)
		if msg == nil || msg["role"] != "assistant" {
			return
		}
		text = ""
		if msg["stopReason"] == "error" {
			text, _ = msg["errorMessage"].(string)
			if text == "" {
				text = "error"
			}
		}
	}
	for _, ev := range jsonEvents(stdout) {
		switch ev["type"] {
		case "message_end":
			assistant(ev["message"])
		case "agent_end":
			if msgs, _ := ev["messages"].([]any); len(msgs) > 0 {
				for _, m := range msgs {
					assistant(m)
				}
			}
		}
	}
	return text
}

// claudeErrorText is the `result` of Claude Code's last result event when it has is_error true (`--output-format json`
// or stream-json). Without a result event it is stderr, and with plain text output (talk mode) stdout too: that is
// only the harness's final answer, no tool output.
func claudeErrorText(stdout, stderr []byte, failed bool) string {
	events := jsonEvents(stdout)
	if len(events) == 0 {
		if !failed {
			return ""
		}
		return strings.TrimSpace(string(lastBytes(stdout, 4<<10)) + "\n" + string(lastBytes(stderr, 4<<10)))
	}
	for i := len(events) - 1; i >= 0; i-- {
		if events[i]["type"] != "result" {
			continue
		}
		if events[i]["is_error"] != true {
			return ""
		}
		text, _ := events[i]["result"].(string)
		if text == "" {
			text = "error"
		}
		return text
	}
	if !failed {
		return ""
	}
	return strings.TrimSpace(string(lastBytes(stderr, 4<<10)))
}

func lastBytes(b []byte, n int) []byte {
	if len(b) > n {
		return b[len(b)-n:]
	}
	return b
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
		ErrorText: piErrorText,
		Patterns:  []string{`rate_limit_error`, `usage limit`, `rate limit`, `\b429\b`, `too many requests`, `overloaded`, `regain access`},
		Resets: []string{
			`regain access on\s+([0-9T:.+\-Z]+)`,
			`retry[-_ ]after"?\s*[:=]\s*"?(\d+)`,
			`resets?(?: at)?\s+(\d{1,2}(?::\d{2})?\s*[ap]m(?:\s*\([^)]+\))?|\d{1,2}:\d{2}(?:\s*\([^)]+\))?)`,
		},
	}
	claudeCodeLimit = LimitRecipe{
		ErrorText: claudeErrorText,
		Patterns:  []string{`usage limit`, `limit reached`, `hit your (?:usage )?limit`, `rate_limit_error`, `\b429\b`, `overloaded`},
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

// limitTail keeps the last size bytes a turn wrote: what a limited turn says is at its end.
type limitTail struct {
	buf  bytes.Buffer
	size int
}

func (t *limitTail) Write(p []byte) (int, error) {
	t.buf.Write(p)
	if extra := t.buf.Len() - t.size; extra > 0 {
		t.buf.Next(extra)
	}
	return len(p), nil
}

func (t *limitTail) Bytes() []byte { return t.buf.Bytes() }
