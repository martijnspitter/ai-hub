package tui

import (
	"context"
	"time"

	"github.com/martijnspitter/ai-hub/internal/client"
)

// Change tells the TUI that something on the hub changed, so it refetches what is on screen.
//
// An empty ChannelID means "anything may have changed": the TUI refreshes everything it shows.
// Sources send that after they recover from an outage. ThreadID is set when the source knows
// which thread changed (an event stream does, polling doesn't).
type Change struct {
	ChannelID string
	ThreadID  string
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
