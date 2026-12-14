package daemon

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
)

// A failed turn's log line says status and size, never what the harness printed, unless the owner asks (#484).
func TestAFailedTurnLogsNoHarnessOutputByDefault(t *testing.T) {
	t.Parallel()
	for _, debug := range []bool{false, true} {
		var buf bytes.Buffer
		cfg := Config{
			Logger:           slog.New(slog.NewTextHandler(&buf, nil)),
			Recipe:           Recipe{Harness: "fake", Bin: "sh", Start: []string{"-c", "echo token-sk-12345 >&2; exit 3"}, Resume: []string{"-c", "exit 3"}},
			LogHarnessOutput: debug,
		}
		d := New(cfg)
		_, err := d.exec(context.Background(), execTurn{dir: t.TempDir(), threadID: "msg_x"})
		if err == nil {
			t.Fatal("the turn should fail")
		}
		d.log.Warn("turn failed", d.turnFailureAttrs(err)...)
		out := buf.String()
		if !strings.Contains(out, "exit status 3") || !strings.Contains(out, "output_bytes=") {
			t.Errorf("debug=%v: status and size missing: %s", debug, out)
		}
		if got := strings.Contains(out, "token-sk-12345"); got != debug {
			t.Errorf("debug=%v: output tail in the log = %v: %s", debug, got, out)
		}
	}
}
