// Package termsafe makes text from the hub safe to show in a terminal or an agent's prompt (#116): messages,
// card text, names and topics are written by other people, and a terminal acts on control characters (escape
// sequences, carriage returns) while bidi controls make text display differently from how it reads (Trojan
// Source). Sanitize shows each such character visibly as <U+XXXX> instead, so the reader sees it was there.
//
// The pi hub bridge applies the same rules in TypeScript (integrations/pi-hub-bridge/src/termsafe.ts); both test
// suites read testdata/vectors.json.
package termsafe

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// Unsafe reports the characters Sanitize replaces: C0 and C1 control characters and DEL (newline and tab
// excepted), and the Unicode bidi controls (U+061C, U+200E, U+200F, U+202A–U+202E, U+2066–U+2069).
func Unsafe(r rune) bool {
	if r == '\n' || r == '\t' {
		return false
	}
	return unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r)
}

// Sanitize replaces every unsafe character with its visible form, e.g. ESC with <U+001B> and U+202E with
// <U+202E>. A carriage return before a newline (Windows line endings) is dropped; invalid UTF-8 becomes U+FFFD.
func Sanitize(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i, r := range s {
		switch {
		case r == '\r' && strings.HasPrefix(s[i+1:], "\n"):
		case Unsafe(r):
			_, _ = fmt.Fprintf(&b, "<U+%04X>", r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Writer sanitizes everything written to it before passing it on. A character (or a carriage return that may
// end a line) split across writes waits for the next write; Flush writes what is still waiting. It is safe for
// concurrent use.
type Writer struct {
	mu      sync.Mutex
	w       io.Writer
	pending []byte
}

func NewWriter(w io.Writer) *Writer { return &Writer{w: w} }

// Write implements io.Writer: it reports all of p as written once the sanitized text is passed on.
func (t *Writer) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	buf := make([]byte, 0, len(t.pending)+len(p))
	buf = append(append(buf, t.pending...), p...)
	cut := len(buf)
	if start := lastRuneStart(buf); !utf8.FullRune(buf[start:]) {
		cut = start
	}
	if cut > 0 && buf[cut-1] == '\r' {
		cut--
	}
	t.pending = append([]byte(nil), buf[cut:]...)
	if cut == 0 {
		return len(p), nil
	}
	if _, err := io.WriteString(t.w, Sanitize(string(buf[:cut]))); err != nil {
		return 0, err
	}
	return len(p), nil
}

// Flush writes what is still waiting (an incomplete character shows as U+FFFD).
func (t *Writer) Flush() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.pending) == 0 {
		return nil
	}
	s := Sanitize(string(t.pending))
	t.pending = nil
	_, err := io.WriteString(t.w, s)
	return err
}

// lastRuneStart is the index where the last (possibly incomplete) UTF-8 sequence in b starts.
func lastRuneStart(b []byte) int {
	for i := len(b) - 1; i >= 0 && i >= len(b)-utf8.UTFMax; i-- {
		if utf8.RuneStart(b[i]) {
			return i
		}
	}
	return len(b)
}
