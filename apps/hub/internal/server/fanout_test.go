package server_test

import (
	"fmt"
	"strconv"
	"sync"
	"testing"
	"time"
)

// A cheap guard for the numbers in docs/reviews/2026-12/measurements.md (#511): the bounds are far above what we
// measure (milliseconds), so they only fail when delivery or Rebuild gets orders of magnitude slower, not on a slow CI.

func TestFiftyStreamsEachGetAnEventPromptly(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	createChannel(t, anna, "dev")
	from := bootstrapSeq(t, anna)

	streams := make([]<-chan struct{}, 0, 50)
	for i := range 50 {
		c, _ := signIn(t, base, fmt.Sprintf("p%d@acme.test", i), fmt.Sprintf("Person %d", i), false)
		events := follow(t, c, from)
		got := make(chan struct{}, 1)
		go func() {
			for e := range events {
				if e.Type == "message.posted" {
					got <- struct{}{}
					return
				}
			}
		}()
		streams = append(streams, got)
	}
	post(t, anna, "dev", "to everyone")
	deadline := time.After(10 * time.Second)
	for i, got := range streams {
		select {
		case <-got:
		case <-deadline:
			t.Fatalf("stream %d of 50 got no event within 10s", i)
		}
	}
}

func TestRebuildOfAThousandEventsIsQuick(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false) // the first person: admin
	createChannel(t, anna, "dev")
	var wg sync.WaitGroup
	for w := range 8 {
		wg.Go(func() {
			for i := range 125 {
				post(t, anna, "dev", "message "+strconv.Itoa(w)+"/"+strconv.Itoa(i))
			}
		})
	}
	wg.Wait()

	start := time.Now()
	resp := rebuild(t, anna, "all")
	if resp.JSON200 == nil || resp.JSON200.Events < 1000 {
		t.Fatalf("rebuild: %d %s", resp.StatusCode(), resp.Body)
	}
	if took := time.Since(start); took > 20*time.Second {
		t.Fatalf("rebuilding %d events took %s; it runs under the append lock, so writes wait that long", resp.JSON200.Events, took)
	}
}
