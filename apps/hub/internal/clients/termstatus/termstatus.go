// Package termstatus reports what a hub command is doing to the terminal it runs in, with the Program Status
// Protocol (OSC 7501, revision 0.4): https://www.superlogical.com/rex/docs/build/program-status (#707). A terminal
// that knows it (Rex) shows the state on the tab and in its session picker; every other terminal ignores an OSC it
// doesn't know, so nothing visible changes there.
//
// The wire format, from the protocol's definition:
//
//	ESC ] 7501 ; state=<state>[:kind=<kind>]:app=hub[:msg=<base64>] ESC \
//
// pairs are separated by ":", the state is one of idle, working, done, blocked, error (or clear, which removes the
// record), kind is permission, question or auth (with blocked only), and msg is standard base64 of one line of
// UTF-8 text without control characters. A report replaces its record completely, so every report repeats app.
//
// It is on by default and costs nothing to set up: written only when the output is a terminal, never with
// HUB_NO_PROGRAM_STATUS=1. It carries only a state and a short reason the hub already shows, never message text or
// a transcript (ADR-0006, ADR-0013); the reason goes through termsafe like everything else a terminal prints.
package termstatus

import (
	"encoding/base64"
	"io"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/termsafe"
)

// Off is the environment variable that turns the reports off.
const Off = "HUB_NO_PROGRAM_STATUS"

// App names this program in a report (`app` is [A-Za-z0-9_.+-]{1,32}).
const App = "hub"

// maxMsg is how many bytes of a reason go out: the protocol allows 2048 decoded; a reason is a short line.
const maxMsg = 200

// State is the protocol's `state`.
type State string

const (
	Idle    State = "idle"
	Working State = "working"
	Done    State = "done"
	Blocked State = "blocked"
	Error   State = "error" // the protocol's word for failed
	Clear   State = "clear" // not a state: removes the record
)

// Kind is the protocol's `kind`, what a blocked program waits for.
type Kind string

const (
	NoKind     Kind = ""
	Permission Kind = "permission"
	Question   Kind = "question"
	Auth       Kind = "auth"
)

// Report is one report: a state, with what it waits for (Blocked only) and a short reason.
type Report struct {
	State State
	Kind  Kind
	Msg   string
}

// Encode is the escape sequence for r (OSC 7501 ; pairs ST, with ESC \ as ST).
func Encode(r Report) string {
	var b strings.Builder
	b.WriteString("\x1b]7501;state=")
	b.WriteString(string(r.State))
	if r.State == Blocked && r.Kind != NoKind {
		b.WriteString(":kind=" + string(r.Kind))
	}
	if r.State != Clear {
		b.WriteString(":app=" + App)
		if msg := cleanMsg(r.Msg); msg != "" {
			b.WriteString(":msg=" + base64.StdEncoding.EncodeToString([]byte(msg)))
		}
	}
	b.WriteString("\x1b\\")
	return b.String()
}

// cleanMsg makes a reason one safe line: control characters show visibly (termsafe), a newline or tab becomes a
// space (the protocol refuses them), and it is cut to maxMsg bytes on a character boundary.
func cleanMsg(s string) string {
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' || r == '\r' {
			return ' '
		}
		return r
	}, termsafe.Sanitize(s))
	s = strings.TrimSpace(s)
	if len(s) > maxMsg {
		s = s[:maxMsg]
		for !utf8.ValidString(s) {
			s = s[:len(s)-1]
		}
	}
	return s
}

// Writer writes reports to a terminal. A nil Writer, and one made for a destination that isn't a terminal, do nothing.
type Writer struct {
	mu   sync.Mutex
	w    io.Writer
	last string // the last sequence written: a repeated report is not written again
}

// New is the Writer for w: it writes only when isTTY says w is a terminal and getenv(Off) is empty, "0" or "false".
func New(w io.Writer, isTTY func(io.Writer) bool, getenv func(string) string) *Writer {
	if w == nil || isTTY == nil || !isTTY(w) {
		return nil
	}
	if v := getenv(Off); v != "" && v != "0" && !strings.EqualFold(v, "false") {
		return nil
	}
	return &Writer{w: w}
}

// Report writes r, unless it is the report written last. A failed write is ignored: this is decoration.
func (t *Writer) Report(r Report) {
	if t == nil {
		return
	}
	seq := Encode(r)
	t.mu.Lock()
	defer t.mu.Unlock()
	if seq == t.last {
		return
	}
	t.last = seq
	_, _ = io.WriteString(t.w, seq)
}

// Clear removes the record, so a finished command leaves nothing on the tab.
func (t *Writer) Clear() { t.Report(Report{State: Clear}) }
