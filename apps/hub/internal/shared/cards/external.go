package cards

import (
	"encoding/json"
	"fmt"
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

// externalEventV1Text renders the event line, marked with its source:
//
//	GitHub · pull request acme/web-app#812 merged: Fix the login
//	  https://github.com/acme/web-app/pull/812
func externalEventV1Text(data []byte) (string, error) {
	var e ExternalEventV1
	if err := json.Unmarshal(data, &e); err != nil {
		return "", err
	}
	what := "issue"
	if e.Kind == "pull_request" {
		what = "pull request"
	}
	if e.Source == "linear" {
		return linearEventText(e), nil
	}
	line := fmt.Sprintf("%s · %s %s#%d %s", strings.ToUpper(e.Source[:1])+e.Source[1:], what, e.Repo, e.Number, e.Change)
	switch {
	case e.Title != "":
		line += ": " + e.Title
	case e.TitleWithheld:
		line += ": withheld: secret detected"
	}
	if e.URL != "" {
		line += "\n  " + e.URL
	}
	return line, nil
}

// linearEventText renders a Linear entry: a status change on one line, a comment with its text in full beneath its heading.
//
//	Linear · issue ENG-1234 → In progress: Fix the login
//	Linear · Bob commented on ENG-1234 (edited):
//	  the comment, as written
func linearEventText(e ExternalEventV1) string {
	id := fmt.Sprintf("%s-%d", e.Repo, e.Number)
	if e.CommentID == "" {
		line := fmt.Sprintf("Linear · issue %s → %s", id, e.Change)
		switch {
		case e.Title != "":
			line += ": " + e.Title
		case e.TitleWithheld:
			line += ": withheld: secret detected"
		}
		if e.URL != "" {
			line += "\n  " + e.URL
		}
		return line
	}
	head := "Linear · comment on " + id
	if e.Author != "" {
		head = fmt.Sprintf("Linear · %s commented on %s", e.Author, id)
	}
	if e.Edited {
		head += " (edited)"
	}
	switch {
	case e.BodyWithheld:
		return head + ":\n  withheld: secret detected"
	case e.Body != "":
		return head + ":\n  " + strings.ReplaceAll(e.Body, "\n", "\n  ")
	}
	return head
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
