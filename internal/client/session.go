package client

import (
	"context"
	"net/http"
)

// Hand-written helpers next to the generated client (client.gen.go). The CLI, daemon and TUI use
// these instead of touching net/http themselves (ADR-0016).

// Credentials identify the caller and record provenance on every request. The token alone decides who the
// requests act as (ADR-0027): a person token acts as the person, an agent token as their personal agent.
type Credentials struct {
	Token   string // API token (hubt_…)
	Harness string // e.g. "claude-code"
	Label   string // short session label
}

// WithCredentials adds Authorization and the Hub-* provenance headers to every request.
func WithCredentials(c Credentials) ClientOption {
	return WithRequestEditorFn(func(_ context.Context, req *http.Request) error {
		if c.Token != "" {
			req.Header.Set("Authorization", "Bearer "+c.Token)
		}
		if c.Harness != "" {
			req.Header.Set("Hub-Harness", c.Harness)
		}
		if c.Label != "" {
			req.Header.Set("Hub-Session-Label", c.Label)
		}
		return nil
	})
}

// Problem categories, so callers can branch without importing net/http.
const (
	StatusNoContent          = http.StatusNoContent
	StatusUnauthorized       = http.StatusUnauthorized
	StatusForbidden          = http.StatusForbidden
	StatusNotFound           = http.StatusNotFound
	StatusConflict           = http.StatusConflict
	StatusPreconditionFailed = http.StatusPreconditionFailed
)
