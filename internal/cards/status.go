package cards

import (
	"encoding/json"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// StatusV1 is the data of a status@1 card (schema StatusCardV1): where a piece of work stands. It is posted once
// and edited as the work moves on (#87).
type StatusV1 struct {
	Title string         `json:"title"`
	State string         `json:"state"`
	Steps []StatusV1Step `json:"steps,omitempty"`
	Link  *StatusV1Link  `json:"link,omitempty"`
}

// StatusV1Step is one step of the work and its state.
type StatusV1Step struct {
	Title string `json:"title"`
	State string `json:"state"`
}

// StatusV1Link is where the work is, such as a pull request; URL is an http(s) URL.
type StatusV1Link struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// States of a status@1 card and of its steps, as in the schema.
var (
	statusStates     = []string{"working", "blocked", "done", "failed"}
	statusStepStates = []string{"pending", "working", "blocked", "done", "failed"}
)

// Limits of status@1, as in the schema.
const (
	statusMaxTitle     = 200
	statusMaxSteps     = 20
	statusMaxStepTitle = 200
	statusMaxLinkLabel = 200
	statusMaxLinkURL   = 2000
)

func checkStatusV1(c *checker, data any) {
	obj, ok := c.object(data, []string{"title", "state"}, "steps", "link")
	if !ok {
		return
	}
	if title, ok := obj["title"]; ok {
		c.at("title", func(c *checker) { c.text(title, 1, statusMaxTitle) })
	}
	if state, ok := obj["state"]; ok {
		c.at("state", func(c *checker) { c.oneOf(state, statusStates) })
	}
	if stepsValue, ok := obj["steps"]; ok {
		c.at("steps", func(c *checker) {
			steps, ok := c.array(stepsValue, 1, statusMaxSteps)
			if !ok {
				return
			}
			for i, step := range steps {
				c.at(strconv.Itoa(i), func(c *checker) { checkStatusV1Step(c, step) })
			}
		})
	}
	if link, ok := obj["link"]; ok {
		c.at("link", func(c *checker) { checkStatusV1Link(c, link) })
	}
}

func checkStatusV1Step(c *checker, v any) {
	step, ok := c.object(v, []string{"title", "state"})
	if !ok {
		return
	}
	if title, ok := step["title"]; ok {
		c.at("title", func(c *checker) { c.text(title, 1, statusMaxStepTitle) })
	}
	if state, ok := step["state"]; ok {
		c.at("state", func(c *checker) { c.oneOf(state, statusStepStates) })
	}
}

func checkStatusV1Link(c *checker, v any) {
	link, ok := c.object(v, []string{"label", "url"})
	if !ok {
		return
	}
	if label, ok := link["label"]; ok {
		c.at("label", func(c *checker) { c.text(label, 1, statusMaxLinkLabel) })
	}
	if raw, ok := link["url"]; ok {
		c.at("url", func(c *checker) {
			s, ok := c.text(raw, 1, statusMaxLinkURL)
			if !ok {
				return
			}
			if u, err := url.Parse(s); err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
				c.fail("invalid_url", "must be an http or https URL")
			}
		})
	}
}

// statusV1Text renders the state and title, then one line per step with the states aligned, then the link:
//
//	working · #87 edit messages
//	  done     Spec and domain
//	  working  CLI and web
//	  pending  Review
//	  PR #92 (https://github.com/acme/web-app/pull/92)
func statusV1Text(data []byte) (string, error) {
	var s StatusV1
	if err := json.Unmarshal(data, &s); err != nil {
		return "", err
	}
	lines := []string{s.State + " · " + s.Title}
	width := 0
	for _, step := range s.Steps {
		width = max(width, utf8.RuneCountInString(step.State))
	}
	for _, step := range s.Steps {
		lines = append(lines, "  "+step.State+strings.Repeat(" ", width-utf8.RuneCountInString(step.State))+"  "+step.Title)
	}
	if s.Link != nil {
		lines = append(lines, "  "+s.Link.Label+" ("+s.Link.URL+")")
	}
	return strings.Join(lines, "\n"), nil
}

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
