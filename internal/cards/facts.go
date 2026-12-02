package cards

import (
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"
)

// FactsV1 is the data of a facts@1 card (schema FactsCardV1): labelled values.
type FactsV1 struct {
	Title string       `json:"title,omitempty"`
	Rows  []FactsV1Row `json:"rows"`
}

// FactsV1Row is one labelled value; Link, if set, is an http(s) URL the value links to.
type FactsV1Row struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Link  string `json:"link,omitempty"`
}

// Limits of facts@1, as in the schema.
const (
	factsMaxTitle = 200
	factsMaxRows  = 50
	factsMaxLabel = 100
	factsMaxValue = 1000
	factsMaxLink  = 2000
)

func checkFactsV1(c *checker, data any) {
	obj, ok := c.object(data, []string{"rows"}, "title")
	if !ok {
		return
	}
	if title, ok := obj["title"]; ok {
		c.at("title", func(c *checker) { c.text(title, 1, factsMaxTitle) })
	}
	rowsValue, ok := obj["rows"]
	if !ok {
		return
	}
	c.at("rows", func(c *checker) {
		rows, ok := c.array(rowsValue, 1, factsMaxRows)
		if !ok {
			return
		}
		for i, row := range rows {
			c.at(strconv.Itoa(i), func(c *checker) { checkFactsV1Row(c, row) })
		}
	})
}

func checkFactsV1Row(c *checker, v any) {
	row, ok := c.object(v, []string{"label", "value"}, "link")
	if !ok {
		return
	}
	if label, ok := row["label"]; ok {
		c.at("label", func(c *checker) { c.text(label, 1, factsMaxLabel) })
	}
	if value, ok := row["value"]; ok {
		c.at("value", func(c *checker) { c.text(value, 1, factsMaxValue) })
	}
	if link, ok := row["link"]; ok {
		c.at("link", func(c *checker) {
			s, ok := c.text(link, 1, factsMaxLink)
			if !ok {
				return
			}
			if u, err := url.Parse(s); err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
				c.fail("invalid_url", "must be an http or https URL")
			}
		})
	}
}

// factsV1Text renders the title, then one line per row with the values aligned:
//
//	Pull request
//	  PR      #42 agent CLI (https://github.com/acme/web-app/pull/42)
//	  Checks  all green
func factsV1Text(data []byte) (string, error) {
	var f FactsV1
	if err := json.Unmarshal(data, &f); err != nil {
		return "", err
	}
	width := 0
	for _, r := range f.Rows {
		width = max(width, utf8.RuneCountInString(r.Label))
	}
	var lines []string
	indent := ""
	if f.Title != "" {
		lines, indent = append(lines, f.Title), "  "
	}
	for _, r := range f.Rows {
		value := r.Value
		if r.Link != "" && r.Link != r.Value {
			value += " (" + r.Link + ")"
		}
		pad := strings.Repeat(" ", width-utf8.RuneCountInString(r.Label))
		lines = append(lines, indent+r.Label+pad+"  "+value)
	}
	return strings.Join(lines, "\n"), nil
}
