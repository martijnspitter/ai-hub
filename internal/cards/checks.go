package cards

import (
	"net/url"
	"slices"
	"strings"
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
