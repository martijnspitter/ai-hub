package client

import (
	"testing"
	"time"
)

func TestBackoffDoublesToItsMaximumAndResets(t *testing.T) {
	t.Parallel()
	b := NewBackoff(time.Second, 5*time.Second)
	var got []time.Duration
	for range 5 {
		got = append(got, b.Next())
	}
	want := []time.Duration{time.Second, 2 * time.Second, 4 * time.Second, 5 * time.Second, 5 * time.Second}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("pause %d = %s, want %s", i, got[i], want[i])
		}
	}
	b.Reset()
	if b.Peek() != time.Second {
		t.Fatalf("after Reset the pause is %s, want 1s", b.Peek())
	}
}
