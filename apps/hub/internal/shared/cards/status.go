package cards

import (
	"encoding/json"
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

	// Where the thread stands for someone who just arrived (#302): the Summary of the thread panel.
	Goal       string              `json:"goal,omitempty"`
	Decisions  []StatusV1Decision  `json:"decisions,omitempty"`
	OpenPoints []StatusV1OpenPoint `json:"open_points,omitempty"`
}

// StatusV1Decision is something decided, and the message where.
type StatusV1Decision struct {
	Text      string `json:"text"`
	MessageID string `json:"message_id,omitempty"`
}

// StatusV1OpenPoint is something still open, with who has it.
type StatusV1OpenPoint struct {
	Text  string          `json:"text"`
	Owner *HandoffV1Actor `json:"owner,omitempty"`
	State string          `json:"state"`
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
	statusStates      = []string{"working", "blocked", "done", "failed"}
	statusStepStates  = []string{"pending", "working", "blocked", "done", "failed"}
	statusPointStates = []string{"open", "in_progress", "done", "stuck"}
)

// Limits of status@1, as in the schema.
const (
	statusMaxTitle     = 200
	statusMaxSteps     = 20
	statusMaxStepTitle = 200
	statusMaxLinkLabel = 200
	statusMaxLinkURL   = 2000
	statusMaxGoal      = 300
	statusMaxDecisions = 20
	statusMaxPoints    = 20
	statusMaxText      = 300
	statusMaxMessageID = 100
)

func checkStatusV1(c *checker, data any) {
	obj, ok := c.object(data, []string{"title", "state"}, "steps", "link", "goal", "decisions", "open_points")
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
	if goal, ok := obj["goal"]; ok {
		c.at("goal", func(c *checker) { c.text(goal, 1, statusMaxGoal) })
	}
	if v, ok := obj["decisions"]; ok {
		c.at("decisions", func(c *checker) {
			list, ok := c.array(v, 1, statusMaxDecisions)
			if !ok {
				return
			}
			for i, d := range list {
				c.at(strconv.Itoa(i), func(c *checker) { checkStatusV1Decision(c, d) })
			}
		})
	}
	if v, ok := obj["open_points"]; ok {
		c.at("open_points", func(c *checker) {
			list, ok := c.array(v, 1, statusMaxPoints)
			if !ok {
				return
			}
			for i, p := range list {
				c.at(strconv.Itoa(i), func(c *checker) { checkStatusV1OpenPoint(c, p) })
			}
		})
	}
}

func checkStatusV1Decision(c *checker, v any) {
	d, ok := c.object(v, []string{"text"}, "message_id")
	if !ok {
		return
	}
	if text, ok := d["text"]; ok {
		c.at("text", func(c *checker) { c.text(text, 1, statusMaxText) })
	}
	if id, ok := d["message_id"]; ok {
		c.at("message_id", func(c *checker) { c.text(id, 1, statusMaxMessageID) })
	}
}

func checkStatusV1OpenPoint(c *checker, v any) {
	p, ok := c.object(v, []string{"text", "state"}, "owner")
	if !ok {
		return
	}
	if text, ok := p["text"]; ok {
		c.at("text", func(c *checker) { c.text(text, 1, statusMaxText) })
	}
	if state, ok := p["state"]; ok {
		c.at("state", func(c *checker) { c.oneOf(state, statusPointStates) })
	}
	if owner, ok := p["owner"]; ok {
		c.at("owner", func(c *checker) { checkApprovalV1Actor(c, owner) })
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
	if u, ok := link["url"]; ok {
		c.at("url", func(c *checker) { c.webURL(u, statusMaxLinkURL) })
	}
}

// statusV1Text renders the state and title, then one line per step with the states aligned, then the link:
//
//	working · #87 edit messages
//	  done     Spec and domain
//	  working  CLI and web
//	  pending  Review
//	  PR #92 (https://github.com/acme/web-app/pull/92)
//
// A goal, decisions and open points (#302) follow, each only when there is one:
//
//	Goal: Let people fix a typo in a message.
//	Decisions:
//	  - Only the author edits.
//	Open points:
//	  [open] Show an "edited" mark? (@anna)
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
	if s.Goal != "" {
		lines = append(lines, "  Goal: "+s.Goal)
	}
	if len(s.Decisions) > 0 {
		lines = append(lines, "  Decisions:")
		for _, d := range s.Decisions {
			lines = append(lines, "    - "+d.Text)
		}
	}
	if len(s.OpenPoints) > 0 {
		lines = append(lines, "  Open points:")
		for _, p := range s.OpenPoints {
			line := "    [" + p.State + "] " + p.Text
			if p.Owner != nil {
				line += " (@" + p.Owner.Handle + ")"
			}
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n"), nil
}
