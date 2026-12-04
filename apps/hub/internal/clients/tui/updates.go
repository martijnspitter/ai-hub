package tui

import (
	"context"
	"strings"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Change tells the TUI that something on the hub changed, so it refetches what is on screen.
//
// An empty ChannelID means "anything may have changed": the TUI refreshes everything it shows.
// Sources send that after they recover from an outage. ThreadID is set when the source knows
// which thread changed (an event stream does, polling doesn't).
type Change struct {
	ChannelID string
	ThreadID  string
	// Inbox is set when one of the caller's inbox items was created or changed state; only the inbox is refetched.
	Inbox bool
	// Presence is set when an agent's runner connected, got busy or went offline; only presence is refetched.
	Presence bool
	// Err is set when the source cannot reach the hub. The TUI shows it until the next Change.
	Err error
}

// Updates is where the TUI learns about changes. Poller implements it today; the event stream
// (#9) can implement it too without touching the views.
type Updates interface {
	// Run calls send for every change until ctx is done, then returns ctx.Err().
	Run(ctx context.Context, send func(Change)) error
}

// Poller is an Updates source that polls the channel list and reports channels whose last
// activity moved. One request per interval, whatever is on screen.
type Poller struct {
	api   client.ClientWithResponsesInterface
	every time.Duration
}

// NewPoller polls the hub every interval.
func NewPoller(api client.ClientWithResponsesInterface, every time.Duration) *Poller {
	return &Poller{api: api, every: every}
}

// Run polls until ctx is done. The first poll only records where every channel is.
func (p *Poller) Run(ctx context.Context, send func(Change)) error {
	var seen map[string]time.Time
	failing := false
	ticker := time.NewTicker(p.every)
	defer ticker.Stop()
	for {
		now, err := p.lastActivity(ctx)
		switch {
		case ctx.Err() != nil:
			return ctx.Err()
		case err != nil:
			failing = true
			send(Change{Err: err})
		case failing:
			failing = false
			seen = now
			send(Change{})
		case seen == nil:
			seen = now
		default:
			for id, at := range now {
				if before, ok := seen[id]; !ok || !before.Equal(at) {
					send(Change{ChannelID: id})
				}
			}
			seen = now
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

// lastActivity maps every channel id to when its last message was posted (zero if none).
func (p *Poller) lastActivity(ctx context.Context) (map[string]time.Time, error) {
	channels, err := listChannels(ctx, p.api)
	if err != nil {
		return nil, err
	}
	out := make(map[string]time.Time, len(channels))
	for _, c := range channels {
		var at time.Time
		if c.LastActivityAt != nil {
			at = *c.LastActivityAt
		}
		out[c.Id] = at
	}
	return out, nil
}

// Stream is an Updates source backed by the hub's event stream (GET /v1/events): changes arrive as they are
// committed, and it knows which channel and thread changed. It resumes from the last event after a dropped
// connection and then asks for a full refresh, since events may have been missed while disconnected.
type Stream struct {
	api     *client.ClientWithResponses
	backoff time.Duration // first retry delay; doubles up to maxBackoff
}

const maxStreamBackoff = 30 * time.Second

// NewStream follows the hub's event stream.
func NewStream(api *client.ClientWithResponses) *Stream {
	return &Stream{api: api, backoff: time.Second}
}

// Run follows the stream until ctx is done.
func (s *Stream) Run(ctx context.Context, send func(Change)) error {
	cursor, err := s.head(ctx)
	for err != nil {
		send(Change{Err: err})
		if !sleep(ctx, s.backoff) {
			return ctx.Err()
		}
		cursor, err = s.head(ctx)
	}
	wait, failing := s.backoff, false
	for {
		err := client.FollowEvents(ctx, s.api.ClientInterface, cursor, func(e client.Event) error {
			if failing {
				failing, wait = false, s.backoff
				send(Change{})
			}
			cursor = e.Seq
			if c, ok := changeOf(e); ok {
				send(c)
			}
			return nil
		})
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !failing {
			failing = true
			send(Change{Err: err})
		}
		if !sleep(ctx, wait) {
			return ctx.Err()
		}
		wait = min(wait*2, maxStreamBackoff)
	}
}

func (s *Stream) head(ctx context.Context) (int64, error) {
	boot, err := s.api.GetBootstrapWithResponse(ctx, &client.GetBootstrapParams{})
	if err != nil {
		return 0, err
	}
	if boot.JSON200 == nil {
		return 0, &client.ProblemError{Status: boot.StatusCode(), Problem: boot.ApplicationproblemJSONDefault}
	}
	return boot.JSON200.Seq, nil
}

// changeOf maps an event to the part of the screen it affects.
func changeOf(e client.Event) (Change, bool) {
	if strings.HasPrefix(e.Type, "inbox.") {
		return Change{Inbox: true}, true
	}
	if e.Type == "runner.presence_changed" {
		return Change{Presence: true}, true
	}
	space, _ := e.Payload["space_id"].(string)
	if space == "" {
		return Change{}, false
	}
	thread, _ := e.Payload["thread_id"].(string)
	return Change{ChannelID: space, ThreadID: thread}, true
}

func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}
