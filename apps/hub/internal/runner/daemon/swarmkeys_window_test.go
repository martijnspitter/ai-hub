package daemon

import (
	"testing"
	"time"
)

// A window still open when the daemon stopped ends when its state was last written, not at the restart: a restart
// never stretches a key's window across the downtime.
func TestAnOpenWindowEndsWhenTheDaemonWasLastKnownToRun(t *testing.T) {
	t.Parallel()
	issued := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	lastWrite := issued.Add(2 * time.Minute)
	w := closeOpenWindow(keyWindow{IssuedAt: issued}, lastWrite)
	if !w.EndedAt.Equal(lastWrite) {
		t.Fatalf("ended at %v, want %v", w.EndedAt, lastWrite)
	}
	if w.covers(lastWrite.Add(time.Hour), time.Second) {
		t.Fatal("a sub-agent requested during the downtime is accepted")
	}
	if got := closeOpenWindow(keyWindow{IssuedAt: issued}, issued.Add(-time.Hour)); !got.EndedAt.Equal(issued) {
		t.Fatalf("a window never ends before it began: %v", got.EndedAt)
	}
	ended := keyWindow{IssuedAt: issued, EndedAt: issued.Add(time.Minute)}
	if got := closeOpenWindow(ended, lastWrite); !got.EndedAt.Equal(ended.EndedAt) {
		t.Fatalf("an ended window changed: %v", got.EndedAt)
	}
}
