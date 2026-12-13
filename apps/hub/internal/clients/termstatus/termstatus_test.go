package termstatus_test

import (
	"bytes"
	"encoding/base64"
	"io"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/termstatus"
)

func TestEncodeGoldenSequencesPerState(t *testing.T) {
	t.Parallel()
	// "waiting for Anna's answer" and "usage limit until 14:30" in standard base64.
	tests := []struct {
		name string
		r    termstatus.Report
		want string
	}{
		{"working", termstatus.Report{State: termstatus.Working, Msg: "2 turns"}, "\x1b]7501;state=working:app=hub:msg=MiB0dXJucw==\x1b\\"},
		{"working without a reason", termstatus.Report{State: termstatus.Working}, "\x1b]7501;state=working:app=hub\x1b\\"},
		{"blocked on a question", termstatus.Report{State: termstatus.Blocked, Kind: termstatus.Question, Msg: "waiting for Anna's answer"}, "\x1b]7501;state=blocked:kind=question:app=hub:msg=d2FpdGluZyBmb3IgQW5uYSdzIGFuc3dlcg==\x1b\\"},
		{"blocked without a kind", termstatus.Report{State: termstatus.Blocked, Msg: "usage limit until 14:30"}, "\x1b]7501;state=blocked:app=hub:msg=dXNhZ2UgbGltaXQgdW50aWwgMTQ6MzA=\x1b\\"},
		{"done", termstatus.Report{State: termstatus.Done, Msg: "turn finished"}, "\x1b]7501;state=done:app=hub:msg=dHVybiBmaW5pc2hlZA==\x1b\\"},
		{"error", termstatus.Report{State: termstatus.Error, Msg: "turn failed"}, "\x1b]7501;state=error:app=hub:msg=dHVybiBmYWlsZWQ=\x1b\\"},
		{"idle", termstatus.Report{State: termstatus.Idle}, "\x1b]7501;state=idle:app=hub\x1b\\"},
		{"clear", termstatus.Report{State: termstatus.Clear, Msg: "ignored"}, "\x1b]7501;state=clear\x1b\\"},
		{"a kind only goes with blocked", termstatus.Report{State: termstatus.Working, Kind: termstatus.Auth}, "\x1b]7501;state=working:app=hub\x1b\\"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := termstatus.Encode(tc.r); got != tc.want {
				t.Fatalf("Encode = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestAReasonWithControlCharactersCannotInjectASequence(t *testing.T) {
	t.Parallel()
	got := termstatus.Encode(termstatus.Report{State: termstatus.Working, Msg: "a\x1b]0;pwned\x07\nb\tc\u202e"})
	if strings.Count(got, "\x1b") != 2 || strings.Contains(got, "\x07") || strings.Contains(got, "\n") {
		t.Fatalf("control characters got through: %q", got)
	}
	// the base64 decodes to one line, the controls made visible
	const prefix = "\x1b]7501;state=working:app=hub:msg="
	enc := strings.TrimSuffix(strings.TrimPrefix(got, prefix), "\x1b\\")
	dec, err := decode(enc)
	if err != nil {
		t.Fatal(err)
	}
	if want := "a<U+001B>]0;pwned<U+0007> b c<U+202E>"; dec != want {
		t.Fatalf("decoded %q, want %q", dec, want)
	}
}

func TestALongReasonIsCutOnACharacterBoundary(t *testing.T) {
	t.Parallel()
	got := termstatus.Encode(termstatus.Report{State: termstatus.Working, Msg: strings.Repeat("é", 500)})
	dec, err := decode(strings.TrimSuffix(strings.TrimPrefix(got, "\x1b]7501;state=working:app=hub:msg="), "\x1b\\"))
	if err != nil || len(dec) > 200 || strings.Contains(dec, "\ufffd") || dec == "" {
		t.Fatalf("decoded %q (%v)", dec, err)
	}
}

func isTTY(io.Writer) bool  { return true }
func notTTY(io.Writer) bool { return false }

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestNothingIsWrittenWhenOutputIsNotATerminalOrItIsSwitchedOff(t *testing.T) {
	t.Parallel()
	for name, mk := range map[string]func(*bytes.Buffer) *termstatus.Writer{
		"not a terminal": func(b *bytes.Buffer) *termstatus.Writer { return termstatus.New(b, notTTY, env(nil)) },
		"HUB_NO_PROGRAM_STATUS=1": func(b *bytes.Buffer) *termstatus.Writer {
			return termstatus.New(b, isTTY, env(map[string]string{termstatus.Off: "1"}))
		},
		"HUB_NO_PROGRAM_STATUS=yes": func(b *bytes.Buffer) *termstatus.Writer {
			return termstatus.New(b, isTTY, env(map[string]string{termstatus.Off: "yes"}))
		},
		"no seam": func(b *bytes.Buffer) *termstatus.Writer { return termstatus.New(b, nil, env(nil)) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var b bytes.Buffer
			w := mk(&b)
			w.Report(termstatus.Report{State: termstatus.Working})
			w.Clear()
			if b.Len() != 0 {
				t.Fatalf("wrote %q", b.String())
			}
		})
	}
}

func TestOnATerminalItWritesEachChangeOnceAndClears(t *testing.T) {
	t.Parallel()
	var b bytes.Buffer
	w := termstatus.New(&b, isTTY, env(map[string]string{termstatus.Off: "0"}))
	w.Report(termstatus.Report{State: termstatus.Working})
	w.Report(termstatus.Report{State: termstatus.Working})
	w.Report(termstatus.Report{State: termstatus.Done, Msg: "x"})
	w.Clear()
	want := "\x1b]7501;state=working:app=hub\x1b\\" + "\x1b]7501;state=done:app=hub:msg=eA==\x1b\\" + "\x1b]7501;state=clear\x1b\\"
	if b.String() != want {
		t.Fatalf("wrote %q, want %q", b.String(), want)
	}
}

func decode(s string) (string, error) {
	b, err := base64.StdEncoding.DecodeString(s)
	return string(b), err
}
