package cards

import (
	"encoding/json"
	"fmt"
	"strings"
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
}

// Sources, kinds and states of external_event@1, as in the schema.
var (
	externalSources = []string{"github"}
	externalKinds   = []string{"pull_request", "issue"}
	externalStates  = []string{"open", "draft", "merged", "closed"}
)

// Limits of external_event@1, as in the schema.
const (
	externalMaxTitle  = 500
	externalMaxURL    = 500
	externalMaxRepo   = 200
	externalMaxChange = 50
)

// Card is the card to attach.
func (e ExternalEventV1) Card() (Card, error) {
	e.Title = oneLine(e.Title, externalMaxTitle)
	data, err := json.Marshal(e)
	if err != nil {
		return Card{}, err
	}
	return Card{Type: "external_event", Version: 1, Data: data}, nil
}

func checkExternalEventV1(c *checker, data any) {
	obj, ok := c.object(data, []string{"source", "kind", "repo", "number", "change", "state"}, "title", "url", "title_withheld")
	if !ok {
		return
	}
	for key, allowed := range map[string][]string{"source": externalSources, "kind": externalKinds, "state": externalStates} {
		if v, ok := obj[key]; ok {
			c.at(key, func(c *checker) { c.oneOf(v, allowed) })
		}
	}
	for key, max := range map[string]int{"repo": externalMaxRepo, "change": externalMaxChange, "title": externalMaxTitle} {
		if v, ok := obj[key]; ok {
			c.at(key, func(c *checker) { c.text(v, 1, max) })
		}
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
	if w, ok := obj["title_withheld"]; ok {
		c.at("title_withheld", func(c *checker) {
			if _, ok := w.(bool); !ok {
				c.fail("invalid_type", "must be true or false")
			}
		})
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
