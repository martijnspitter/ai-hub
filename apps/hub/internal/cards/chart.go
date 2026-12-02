package cards

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// ChartV1 is the data of a chart@1 card (schema ChartCardV1): a Vega-Lite spec the web app draws, and the summary
// terminals and agents read instead.
type ChartV1 struct {
	Title   string          `json:"title,omitempty"`
	Summary string          `json:"summary"`
	Spec    json.RawMessage `json:"spec"`
}

// Limits of chart@1, as in the schema.
const (
	chartMaxTitle   = 200
	chartMaxSummary = 500
	// chartMaxString bounds every string in the spec (labels, values, expressions).
	chartMaxString = 1000
)

// chartRefusedKeys make Vega-Lite (or vega-embed) reach outside the message: remote data and images (url),
// loaders, embed options that would override the web app's own, and widgets bound to an element of the page. The
// web app refuses the same keys in ```vega-lite blocks (apps/web/src/shared/lib/visualizations.ts, #88).
var chartRefusedKeys = []string{"url", "loader", "embedOptions", "element"}

func checkChartV1(c *checker, data any) {
	obj, ok := c.object(data, []string{"summary", "spec"}, "title")
	if !ok {
		return
	}
	if title, ok := obj["title"]; ok {
		c.at("title", func(c *checker) { c.text(title, 1, chartMaxTitle) })
	}
	if summary, ok := obj["summary"]; ok {
		c.at("summary", func(c *checker) { c.text(summary, 1, chartMaxSummary) })
	}
	if spec, ok := obj["spec"]; ok {
		c.at("spec", func(c *checker) {
			if _, ok := spec.(map[string]any); !ok {
				c.fail("wrong_type", "must be an object (a Vega-Lite spec)")
				return
			}
			checkChartSpec(c, spec)
		})
	}
}

// checkChartSpec walks a Vega-Lite spec: inline data only (no refused keys anywhere), no script links, and its
// strings hold no control characters.
func checkChartSpec(c *checker, v any) {
	switch v := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			c.at(k, func(c *checker) {
				if slices.Contains(chartRefusedKeys, k) {
					c.fail("outside_data", "charts use inline data only: "+k+" would load or link to something outside the message")
					return
				}
				checkChartSpec(c, v[k])
			})
		}
	case []any:
		for i, item := range v {
			c.at(strconv.Itoa(i), func(c *checker) { checkChartSpec(c, item) })
		}
	case string:
		if _, ok := c.text(v, 0, chartMaxString); ok && isScriptURL(v) {
			c.fail("script_link", "must not be a javascript: or vbscript: link")
		}
	}
}

// isScriptURL reports a string that could become a script link, ignoring the whitespace and control characters
// browsers ignore in URLs.
func isScriptURL(s string) bool {
	compact := strings.ToLower(strings.Map(func(r rune) rune {
		if r <= ' ' || unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s))
	return strings.HasPrefix(compact, "javascript:") || strings.HasPrefix(compact, "vbscript:")
}

// chartV1Text renders the title (or "Chart") and the summary: terminals don't draw charts.
//
//	Chart: Build time
//	  Build time fell from 9 to 6 minutes this week.
func chartV1Text(data []byte) (string, error) {
	var ch ChartV1
	if err := json.Unmarshal(data, &ch); err != nil {
		return "", err
	}
	head := "Chart"
	if ch.Title != "" {
		head += ": " + ch.Title
	}
	return head + "\n  " + ch.Summary, nil
}
