package client

import "time"

// Backoff is the doubling pause between reconnect attempts: Next returns the pause to take now and doubles the next
// one up to Max; Reset starts over at Min (after a connection that worked).
type Backoff struct {
	Min, Max time.Duration
	cur      time.Duration
}

// NewBackoff starts at min and doubles up to max.
func NewBackoff(minWait, maxWait time.Duration) *Backoff {
	return &Backoff{Min: minWait, Max: maxWait, cur: minWait}
}

// Next returns the pause to take now and doubles the following one.
func (b *Backoff) Next() time.Duration {
	d := b.cur
	b.cur = min(b.cur*2, b.Max)
	return d
}

// Peek returns the pause Next would return, without advancing.
func (b *Backoff) Peek() time.Duration { return b.cur }

// Reset starts over at Min.
func (b *Backoff) Reset() { b.cur = b.Min }
