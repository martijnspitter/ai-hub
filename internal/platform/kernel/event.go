package kernel

import "time"

// Event is a domain event payload. Its type is a dotted, lowercase name such as "message.posted".
// Payload fields are serialized as JSON with snake_case tags.
type Event interface {
	EventType() string
}

// Versioned events declare their schema version; others are version 1. Old versions are upcast on read (ADR-0015).
type Versioned interface {
	EventVersion() int
}

// VersionOf returns the schema version of e.
func VersionOf(e Event) int {
	if v, ok := e.(Versioned); ok {
		return v.EventVersion()
	}
	return 1
}

// Clock tells the time; inject it so domain code and tests stay deterministic.
type Clock interface {
	Now() time.Time
}

// SystemClock is the real clock, in UTC.
type SystemClock struct{}

// Now returns the current UTC time.
func (SystemClock) Now() time.Time { return time.Now().UTC() }
