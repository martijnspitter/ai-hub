package cards

import (
	"net/url"
	"slices"
	"strings"
	"time"
)

// oneOf checks that v is one of the allowed strings.
func (c *checker) oneOf(v any, allowed []string) {
	s, ok := v.(string)
	if !ok {
		c.fail("wrong_type", "must be a string")
		return
	}
	if !slices.Contains(allowed, s) {
		c.fail("invalid_value", "must be one of: "+strings.Join(allowed, ", "))
	}
}

// webURL checks that v is an http or https URL of at most maxLen characters.
func (c *checker) webURL(v any, maxLen int) {
	s, ok := c.text(v, 1, maxLen)
	if !ok {
		return
	}
	if u, err := url.Parse(s); err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
		c.fail("invalid_url", "must be an http or https URL")
	}
}

// dateTime checks that v is an RFC 3339 timestamp, as JSON Schema's date-time format.
func (c *checker) dateTime(v any) {
	s, ok := v.(string)
	if !ok {
		c.fail("wrong_type", "must be a string")
		return
	}
	if _, err := time.Parse(time.RFC3339Nano, s); err != nil {
		c.fail("invalid_date_time", "must be an RFC 3339 date-time, e.g. 2026-12-02T10:00:00Z")
	}
}
