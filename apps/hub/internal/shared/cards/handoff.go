package cards

import (
	"encoding/json"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"
)

// HandoffV1 is the data of a handoff@1 card (schema HandoffCardV1): a handoff (#173) in the thread it was made in,
// where it stands, and its pull request once done. Only the hub attaches and updates it (HubOnly), in place, as
// the handoff moves from requested to accepted, working and done or failed (#187).
type HandoffV1 struct {
	HandoffID string         `json:"handoff_id"`
	State     string         `json:"state"`
	Mode      string         `json:"mode,omitempty"`
	What      string         `json:"what"`
	Repo      string         `json:"repo,omitempty"`
	Requester HandoffV1Actor `json:"requester"`
	Agent     HandoffV1Actor `json:"agent"`
	PRURL     string         `json:"pr_url,omitempty"`
	Summary   string         `json:"summary,omitempty"`
}

// HandoffV1Actor is who asked and which agent was asked.
type HandoffV1Actor struct {
	ID          string `json:"id"`
	Handle      string `json:"handle"`
	DisplayName string `json:"display_name"`
}

// States and modes of handoff@1, as in the schema.
var (
	handoffStates = []string{"requested", "accepted", "declined", "working", "done", "failed"}
	handoffModes  = []string{"talk", "work"}
)

// Limits of handoff@1, as in the schema. What and Summary are one-line gists: the handoff has them in full.
const (
	handoffMaxWhat    = 300
	handoffMaxRepo    = 200
	handoffMaxPRURL   = 500
	handoffMaxSummary = 300
	handoffMaxID      = 100
)

// Sanitized is the card data made to pass the check whatever the handoff holds: the text on one line and cut
// to its limit, and a pull request that is not an http(s) URL left off (a card must never make finishing fail).
func (h HandoffV1) Sanitized() HandoffV1 {
	h.What = oneLine(h.What, handoffMaxWhat)
	h.Summary = oneLine(h.Summary, handoffMaxSummary)
	if u, err := url.Parse(h.PRURL); err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" ||
		utf8.RuneCountInString(h.PRURL) > handoffMaxPRURL || oneLine(h.PRURL, handoffMaxPRURL) != h.PRURL {
		h.PRURL = ""
	}
	return h
}

// oneLine collapses whitespace and drops control and bidi control characters, then cuts s to max characters.
func oneLine(s string, max int) string {
	var b strings.Builder
	space := false
	for _, r := range s {
		switch {
		case unicode.IsSpace(r):
			space = b.Len() > 0
		case isControl(r) || unicode.Is(unicode.Bidi_Control, r):
		default:
			if space {
				b.WriteByte(' ')
				space = false
			}
			b.WriteRune(r)
		}
	}
	out := b.String()
	if utf8.RuneCountInString(out) > max {
		out = string([]rune(out)[:max-1]) + "…"
	}
	return out
}

// Card is the handoff card as a card to attach.
func (h HandoffV1) Card() (Card, error) {
	data, err := json.Marshal(h)
	if err != nil {
		return Card{}, err
	}
	return Card{Type: "handoff", Version: 1, Data: data}, nil
}

func checkHandoffV1(c *checker, data any) {
	obj, ok := c.object(data, []string{"handoff_id", "state", "what", "requester", "agent"}, "mode", "repo", "pr_url", "summary")
	if !ok {
		return
	}
	if id, ok := obj["handoff_id"]; ok {
		c.at("handoff_id", func(c *checker) {
			if s, ok := c.text(id, 1, handoffMaxID); ok && !strings.HasPrefix(s, "hnd_") {
				c.fail("invalid_value", "must be a handoff id (hnd_…)")
			}
		})
	}
	if state, ok := obj["state"]; ok {
		c.at("state", func(c *checker) { c.oneOf(state, handoffStates) })
	}
	if mode, ok := obj["mode"]; ok {
		c.at("mode", func(c *checker) { c.oneOf(mode, handoffModes) })
	}
	for key, max := range map[string]int{"what": handoffMaxWhat, "repo": handoffMaxRepo, "summary": handoffMaxSummary} {
		if v, ok := obj[key]; ok {
			c.at(key, func(c *checker) { c.text(v, 1, max) })
		}
	}
	if u, ok := obj["pr_url"]; ok {
		c.at("pr_url", func(c *checker) { c.webURL(u, handoffMaxPRURL) })
	}
	for _, key := range []string{"requester", "agent"} {
		if v, ok := obj[key]; ok {
			c.at(key, func(c *checker) { checkApprovalV1Actor(c, v) })
		}
	}
}

// handoffV1Text renders who asked which agent, the work, and how it stands.
//
//	Handoff · done · Anna (@anna) asks Bob's agent (@bob/agent)
//	  Add rate limiting to the export endpoint.
//	  Repo: github.com/acme/api
//	  Accepted as work
//	  Pull request: https://github.com/acme/api/pull/9
//	  Added a limiter.
func handoffV1Text(data []byte) (string, error) {
	var h HandoffV1
	if err := json.Unmarshal(data, &h); err != nil {
		return "", err
	}
	lines := []string{"Handoff · " + h.State + " · " + h.Requester.name() + " asks " + h.Agent.name(), "  " + h.What}
	if h.Repo != "" {
		lines = append(lines, "  Repo: "+h.Repo)
	}
	switch h.Mode {
	case "work":
		lines = append(lines, "  Accepted as work")
	case "talk":
		lines = append(lines, "  Accepted for talk only")
	}
	if h.PRURL != "" {
		lines = append(lines, "  Pull request: "+h.PRURL)
	}
	if h.Summary != "" {
		lines = append(lines, "  "+h.Summary)
	}
	return strings.Join(lines, "\n"), nil
}

func (p HandoffV1Actor) name() string { return p.DisplayName + " (@" + p.Handle + ")" }
