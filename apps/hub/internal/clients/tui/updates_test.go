package tui

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// startPoller runs a Poller until the test ends and returns the changes it sends.
func startPoller(t *testing.T, api client.ClientWithResponsesInterface) <-chan Change {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	changes := make(chan Change, 16)
	done := make(chan error, 1)
	go func() { done <- NewPoller(api, 10*time.Millisecond).Run(ctx, func(c Change) { changes <- c }) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Errorf("Run returned %v, want context.Canceled", err)
		}
	})
	return changes
}

func nextChange(t *testing.T, changes <-chan Change) Change {
	t.Helper()
	select {
	case c := <-changes:
		return c
	case <-time.After(5 * time.Second):
		t.Fatal("no change within 5s")
		return Change{}
	}
}

func TestPollerReportsChannelsWithNewActivity(t *testing.T) {
	hub := startHub(t)
	anna := signIn(t, hub, "Anna", client.Credentials{})
	dev := createChannel(t, anna, "dev", "")
	createChannel(t, anna, "ops", "")
	root := post(t, anna, "dev", "Hello")

	changes := startPoller(t, anna)
	time.Sleep(50 * time.Millisecond) // let the first poll record where the channels are
	select {
	case c := <-changes:
		t.Fatalf("nothing changed yet, got %+v", c)
	default:
	}

	reply(t, anna, root.ThreadId, "Replies count as activity")
	if c := nextChange(t, changes); c != (Change{ChannelID: dev.Id}) {
		t.Fatalf("got %+v, want a change in #dev", c)
	}

	releases := createChannel(t, anna, "releases", "")
	if c := nextChange(t, changes); c.ChannelID != releases.Id {
		t.Fatalf("got %+v, want the new channel", c)
	}
}

// flakyAPI fails the first `failures` channel lists, like a hub that is briefly down.
type flakyAPI struct {
	client.ClientWithResponsesInterface
	failures atomic.Int32
}

func (f *flakyAPI) ListChannelsWithResponse(ctx context.Context, params *client.ListChannelsParams, editors ...client.RequestEditorFn) (*client.ListChannelsResponse, error) {
	if f.failures.Add(-1) >= 0 {
		return nil, errors.New("connection refused")
	}
	return f.ClientWithResponsesInterface.ListChannelsWithResponse(ctx, params, editors...)
}

func TestPollerReportsOutagesAndRecovery(t *testing.T) {
	hub := startHub(t)
	api := &flakyAPI{ClientWithResponsesInterface: signIn(t, hub, "Anna", client.Credentials{})}
	api.failures.Store(2)
	changes := startPoller(t, api)
	for range 2 {
		if c := nextChange(t, changes); c.Err == nil {
			t.Fatalf("got %+v, want the outage", c)
		}
	}
	if c := nextChange(t, changes); c != (Change{}) {
		t.Fatalf("got %+v, want a refresh-everything change after recovery", c)
	}
}

func TestStreamReportsTheChannelAndThreadThatChanged(t *testing.T) {
	hub := startHub(t)
	anna := signIn(t, hub, "Anna", client.Credentials{})
	dev := createChannel(t, anna, "dev", "")
	root := post(t, anna, "dev", "Hello")

	ctx, cancel := context.WithCancel(t.Context())
	changes := make(chan Change, 16)
	done := make(chan error, 1)
	go func() {
		done <- NewStream(anna.(*client.ClientWithResponses)).Run(ctx, func(c Change) { changes <- c })
	}()
	t.Cleanup(func() {
		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Errorf("Run returned %v, want context.Canceled", err)
		}
	})
	time.Sleep(200 * time.Millisecond) // let it connect; it starts from the head, so earlier posts don't show up

	start := time.Now()
	reply(t, anna, root.ThreadId, "live")
	if c := nextChange(t, changes); c != (Change{ChannelID: dev.Id, ThreadID: root.ThreadId}) {
		t.Fatalf("got %+v, want #dev and the replied thread", c)
	}
	if d := time.Since(start); d > time.Second {
		t.Fatalf("the change took %v; the stream should deliver it within a second", d)
	}
}
