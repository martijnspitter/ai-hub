package cards

import (
	"encoding/json"
	"strings"
	"unicode"
)

// ExternalEventV1 is the data of an external_event@1 card (schema ExternalEventCardV1): a change of a pull request or an
// issue the thread references, told by an outside system (ADR-0037 decision 2). It marks the hub's own entry in the thread as an
// event line from its source, never a message by a person. Only the hub attaches it (HubOnly), as a notice. Its texts are
// the outside system's own: data, never instructions (decision 13).
type ExternalEventV1 struct {
	Source string `json:"source"`
	Kind   string `json:"kind"`
	Repo   string `json:"repo"`
	Number int    `json:"number"`
	Change string `json:"change"`
	State  string `json:"state"`
	Title  string `json:"title,omitempty"`
	URL    string `json:"url,omitempty"`
	// TitleWithheld is set when the title held a secret and was left out ("withheld: secret detected").
	TitleWithheld bool `json:"title_withheld,omitempty"`

	// Linear's (#425). Status is the issue's workflow status after a status change ("In progress"; Change says the same). A
	// comment has its Author, its Body in full (up to the limit, cut with an ellipsis), its CommentID (so an edit updates this
	// entry and a deletion removes it) and Edited once it was edited; BodyWithheld says the text held a secret.
	Status       string `json:"status,omitempty"`
	CommentID    string `json:"comment_id,omitempty"`
	Author       string `json:"author,omitempty"`
	Body         string `json:"body,omitempty"`
	BodyWithheld bool   `json:"body_withheld,omitempty"`
	Edited       bool   `json:"edited,omitempty"`
}

// Sources, kinds and states of external_event@1, as in the schema.
var (
	externalSources = []string{"github", "linear"}
	externalKinds   = []string{"pull_request", "issue"}
	externalStates  = []string{"open", "draft", "merged", "closed"}
)

// Limits of external_event@1, as in the schema.
const (
	externalMaxTitle  = 500
	externalMaxURL    = 500
	externalMaxRepo   = 200
	externalMaxChange = 50
	externalMaxName   = 255
	externalMaxBody   = 4000
)

// Card is the card to attach.
func (e ExternalEventV1) Card() (Card, error) {
	e.Title = oneLine(e.Title, externalMaxTitle)
	e.Body = multiLine(e.Body)
	data, err := json.Marshal(e)
	// A comment is kept in full until it no longer fits a card (MaxDataBytes of JSON): then it is cut, with an ellipsis.
	for err == nil && len(data) > MaxDataBytes && len([]rune(e.Body)) > 1 {
		r := []rune(strings.TrimSuffix(e.Body, "…"))
		e.Body = string(r[:len(r)*3/4]) + "…"
		data, err = json.Marshal(e)
	}
	if err != nil {
		return Card{}, err
	}
	return Card{Type: "external_event", Version: 1, Data: data}, nil
}

func checkExternalEventV1(c *checker, data any) {
	obj, ok := c.object(data, []string{"source", "kind", "repo", "number", "change", "state"}, "title", "url", "title_withheld",
		"status", "comment_id", "author", "body", "body_withheld", "edited")
	if !ok {
		return
	}
	for key, allowed := range map[string][]string{"source": externalSources, "kind": externalKinds, "state": externalStates} {
		if v, ok := obj[key]; ok {
			c.at(key, func(c *checker) { c.oneOf(v, allowed) })
		}
	}
	for key, max := range map[string]int{
		"repo": externalMaxRepo, "change": externalMaxChange, "title": externalMaxTitle,
		"status": externalMaxChange, "comment_id": externalMaxName, "author": externalMaxName,
	} {
		if v, ok := obj[key]; ok {
			c.at(key, func(c *checker) { c.text(v, 1, max) })
		}
	}
	if v, ok := obj["body"]; ok {
		c.at("body", func(c *checker) { c.lines(v, 1, externalMaxBody) })
	}
	if u, ok := obj["url"]; ok {
		c.at("url", func(c *checker) { c.webURL(u, externalMaxURL) })
	}
	if number, ok := obj["number"]; ok {
		c.at("number", func(c *checker) {
			n, ok := number.(json.Number)
			if v, err := n.Int64(); !ok || err != nil || v < 1 {
				c.fail("invalid_number", "must be a whole number of at least 1")
			}
		})
	}
	for _, key := range []string{"title_withheld", "body_withheld", "edited"} {
		if w, ok := obj[key]; ok {
			c.at(key, func(c *checker) {
				if _, ok := w.(bool); !ok {
					c.fail("invalid_type", "must be true or false")
				}
			})
		}
	}
}

// SourceName is how a source is named to people: "GitHub", "Linear". A source it doesn't know is named as given.
func SourceName(source string) string {
	switch source {
	case "github":
		return "GitHub"
	case "linear":
		return "Linear"
	}
	return source
}

// externalEventV1Text renders what the card adds to its entry. The entry's body already is the event line ("GitHub ·
// pull request acme/web-app#812 merged: Fix the login", or a comment's heading), and a client that doesn't know the card
// shows only that body, so the text repeats none of it: the URL below a status change, a comment's text (and that it was
// edited), which the body doesn't hold. It may be empty.
//
//	https://github.com/acme/web-app/pull/812
func externalEventV1Text(data []byte) (string, error) {
	var e ExternalEventV1
	if err := json.Unmarshal(data, &e); err != nil {
		return "", err
	}
	if e.CommentID == "" {
		return e.URL, nil
	}
	var lines []string
	if e.Edited {
		lines = append(lines, "(edited)")
	}
	switch {
	case e.BodyWithheld:
		lines = append(lines, "withheld: secret detected")
	case e.Body != "":
		lines = append(lines, e.Body)
	}
	return strings.Join(lines, "\n"), nil
}

// multiLine is a comment's text as the card keeps it: line breaks and tabs stay, other control and bidi control characters go.
func multiLine(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if isControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return -1
		}
		return r
	}, s)
}
