package eventstore

import (
	"testing"
	"time"
)

func TestNextBackoffGrowsAndResetsAfterAHealthyConnection(t *testing.T) {
	b := minBackoff
	for range 20 { // flapping connections: growth is capped
		b = nextBackoff(b, time.Second)
	}
	if b != maxBackoff {
		t.Fatalf("backoff = %v, want capped at %v", b, maxBackoff)
	}
	if got := nextBackoff(b, maxBackoff+time.Second); got != minBackoff {
		t.Fatalf("after a healthy connection backoff = %v, want %v", got, minBackoff)
	}
}
