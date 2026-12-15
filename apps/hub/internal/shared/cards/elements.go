package cards

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// The elements of a command result (ADR-0038 amendment 2, point 2; ADR-0026 amendment 1): a second catalog the hub owns,
// from which a command_result@1 card's sections are built. An extension picks from it ([commands.output]) and never registers
// a schema; a new element is a spec change, like a new card type. Each element has a check that mirrors its schema in
// packages/api/openapi.yaml (CommandResultElement) and a text version, as a card type does.

// Element kinds, in the order of the catalog.
const (
	ElementText    = "text"
	ElementList    = "list"
	ElementDiagram = "diagram"
	ElementCode    = "code"
	ElementDiff    = "diff"
	ElementFinding = "finding"
	ElementFacts   = "facts"
)

// elementKinds is the element catalog: its check and text version by kind.
var elementKinds = []struct {
	kind  string
	check func(c *checker, obj map[string]any)
	text  func(raw []byte) (string, error)
}{
	{ElementText, checkTextElement, textElementText},
	{ElementList, checkListElement, listElementText},
	{ElementDiagram, checkDiagramElement, diagramElementText},
	{ElementCode, checkCodeElement, codeElementText},
	{ElementDiff, checkDiffElement, diffElementText},
	{ElementFinding, checkFindingElement, findingElementText},
	{ElementFacts, checkFactsElement, factsElementText},
}

// ElementKinds lists the element catalog's kinds, in its order: what a section of [commands.output] may allow.
func ElementKinds() []string {
	out := make([]string, len(elementKinds))
	for i, e := range elementKinds {
		out[i] = e.kind
	}
	return out
}

// Limits of the elements, as in the schemas.
const (
	ElementMaxLines     = 200 // a diff's or a code element's lines (ADR-0038 amendment 2, point 6)
	elementMaxText      = 10000
	elementMaxSource    = 20000
	elementMaxPath      = 300
	elementMaxCaption   = 200
	elementMaxRows      = 50
	elementMaxRowText   = 500
	elementMaxReference = 300
	elementMaxState     = 50
	elementMaxLanguage  = 40
	elementMaxHunks     = 20
	elementMaxTitle     = 200
	elementMaxNote      = 2000
)

// listRowFields are the one-line fields of a list row and their limits.
var listRowFields = []struct {
	key    string
	maxLen int
}{{"text", elementMaxRowText}, {"reference", elementMaxReference}, {"state", elementMaxState}}

// Severities of a finding, and diagram languages, as in the schemas.
var (
	findingSeverities = []string{"high", "medium", "low"}
	diagramLanguages  = []string{"mermaid", "vega-lite"}
	languagePattern   = regexp.MustCompile(`^[a-z0-9][a-z0-9+#._-]*$`)
)

// checkElement checks one element: an object whose kind is in the catalog, with that kind's fields. It returns the kind ("" when
// it has none the catalog knows).
func checkElement(c *checker, v any) string {
	obj, ok := v.(map[string]any)
	if !ok {
		c.fail("wrong_type", "must be an object")
		return ""
	}
	kind, _ := obj["kind"].(string)
	for _, e := range elementKinds {
		if e.kind == kind {
			e.check(c, obj)
			return kind
		}
	}
	c.at("kind", func(c *checker) {
		if _, ok := obj["kind"]; !ok {
			c.fail("required", "is required: one of "+strings.Join(ElementKinds(), ", "))
			return
		}
		c.fail("invalid_value", "must be one of: "+strings.Join(ElementKinds(), ", "))
	})
	return ""
}

func checkTextElement(c *checker, obj map[string]any) {
	if _, ok := c.object(obj, []string{"kind", "body"}); !ok {
		return
	}
	if body, ok := obj["body"]; ok {
		c.at("body", func(c *checker) { c.lines(body, 1, elementMaxText) })
	}
}

func checkListElement(c *checker, obj map[string]any) {
	if _, ok := c.object(obj, []string{"kind", "rows"}); !ok {
		return
	}
	rowsValue, ok := obj["rows"]
	if !ok {
		return
	}
	c.at("rows", func(c *checker) {
		rows, _ := c.array(rowsValue, 1, elementMaxRows)
		for i, r := range rows {
			c.at(strconv.Itoa(i), func(c *checker) {
				row, ok := c.object(r, []string{"text"}, "reference", "state")
				if !ok {
					return
				}
				for _, f := range listRowFields {
					if v, ok := row[f.key]; ok {
						c.at(f.key, func(c *checker) { c.text(v, 1, f.maxLen) })
					}
				}
			})
		}
	})
}

func checkDiagramElement(c *checker, obj map[string]any) {
	if _, ok := c.object(obj, []string{"kind", "source", "caption"}, "language"); !ok {
		return
	}
	if lang, ok := obj["language"]; ok {
		c.at("language", func(c *checker) { c.oneOf(lang, diagramLanguages) })
	}
	if source, ok := obj["source"]; ok {
		c.at("source", func(c *checker) { c.lines(source, 1, elementMaxSource) })
	}
	if caption, ok := obj["caption"]; ok {
		c.at("caption", func(c *checker) { c.text(caption, 1, elementMaxCaption) })
	}
}

func checkCodeElement(c *checker, obj map[string]any) {
	if _, ok := c.object(obj, []string{"kind", "path", "code"}, "start_line", "language"); !ok {
		return
	}
	if p, ok := obj["path"]; ok {
		c.at("path", func(c *checker) { c.text(p, 1, elementMaxPath) })
	}
	checkExcerpt(c, obj)
}

// checkExcerpt checks the lines of a code element or a finding's excerpt: code (at most ElementMaxLines lines), and optionally
// the number of its first line and its language.
func checkExcerpt(c *checker, obj map[string]any) {
	if line, ok := obj["start_line"]; ok {
		c.at("start_line", func(c *checker) { c.integer(line, 1, 10_000_000) })
	}
	if lang, ok := obj["language"]; ok {
		c.at("language", func(c *checker) { c.language(lang) })
	}
	if code, ok := obj["code"]; ok {
		c.at("code", func(c *checker) { c.maxLines(code, elementMaxSource) })
	}
}

func checkDiffElement(c *checker, obj map[string]any) {
	if _, ok := c.object(obj, []string{"kind", "path", "hunks"}); !ok {
		return
	}
	if p, ok := obj["path"]; ok {
		c.at("path", func(c *checker) { c.text(p, 1, elementMaxPath) })
	}
	hunksValue, ok := obj["hunks"]
	if !ok {
		return
	}
	c.at("hunks", func(c *checker) {
		hunks, ok := c.array(hunksValue, 1, elementMaxHunks)
		if !ok {
			return
		}
		total := 0
		for i, h := range hunks {
			c.at(strconv.Itoa(i), func(c *checker) {
				s, _ := h.(string)
				before := len(c.errs)
				c.lines(h, 1, elementMaxSource)
				if len(c.errs) > before {
					return
				}
				if !strings.HasPrefix(s, "@@ ") {
					c.fail("invalid_value", `a hunk starts with its header in unified form, e.g. "@@ -38,9 +38,17 @@"`)
				}
				total += lineCount(s)
			})
		}
		if total > ElementMaxLines {
			c.fail("too_many_lines", fmt.Sprintf("the hunks have %d lines, at most %d: keep to the hunks the answer is about", total, ElementMaxLines))
		}
	})
}

func checkFindingElement(c *checker, obj map[string]any) {
	if _, ok := c.object(obj, []string{"kind", "severity", "path", "line", "title", "note"}, "excerpt"); !ok {
		return
	}
	if severity, ok := obj["severity"]; ok {
		c.at("severity", func(c *checker) { c.oneOf(severity, findingSeverities) })
	}
	if p, ok := obj["path"]; ok {
		c.at("path", func(c *checker) { c.text(p, 1, elementMaxPath) })
	}
	if line, ok := obj["line"]; ok {
		c.at("line", func(c *checker) { c.integer(line, 1, 10_000_000) })
	}
	if title, ok := obj["title"]; ok {
		c.at("title", func(c *checker) { c.text(title, 1, elementMaxTitle) })
	}
	if note, ok := obj["note"]; ok {
		c.at("note", func(c *checker) { c.lines(note, 1, elementMaxNote) })
	}
	if excerpt, ok := obj["excerpt"]; ok {
		c.at("excerpt", func(c *checker) {
			if ex, ok := c.object(excerpt, []string{"code"}, "start_line", "language"); ok {
				checkExcerpt(c, ex)
			}
		})
	}
}

func checkFactsElement(c *checker, obj map[string]any) {
	rest := map[string]any{}
	for k, v := range obj {
		if k != "kind" {
			rest[k] = v
		}
	}
	checkFactsV1(c, rest)
}

// integer checks that v is a whole number from minimum to maximum.
func (c *checker) integer(v any, minimum, maximum int64) {
	n, ok := v.(json.Number)
	if !ok {
		c.fail("wrong_type", "must be a whole number")
		return
	}
	i, err := n.Int64()
	switch {
	case err != nil:
		c.fail("wrong_type", "must be a whole number")
	case i < minimum:
		c.fail("too_small", fmt.Sprintf("must be at least %d", minimum))
	case i > maximum:
		c.fail("too_large", fmt.Sprintf("must be at most %d", maximum))
	}
}

// language checks a code language: a short lower-case name such as go, typescript or c++.
func (c *checker) language(v any) {
	s, ok := c.text(v, 1, elementMaxLanguage)
	if ok && !languagePattern.MatchString(s) {
		c.fail("invalid_value", "must be a language's short name in lower case, such as go, typescript or diff")
	}
}

// maxLines is lines for code: at most ElementMaxLines lines.
func (c *checker) maxLines(v any, maxLen int) {
	before := len(c.errs)
	c.lines(v, 1, maxLen)
	if s, _ := v.(string); len(c.errs) == before && lineCount(s) > ElementMaxLines {
		c.fail("too_many_lines", fmt.Sprintf("has %d lines, at most %d: keep to the lines the answer is about", lineCount(s), ElementMaxLines))
	}
}

// lineCount counts the lines of s; a final line break ends the last line and starts none.
func lineCount(s string) int {
	if s == "" {
		return 0
	}
	return strings.Count(strings.TrimSuffix(s, "\n"), "\n") + 1
}

// elementText is an element as plain text: its kind's text version, or a placeholder for one that doesn't decode.
func elementText(raw json.RawMessage) string {
	var head struct {
		Kind string `json:"kind"`
	}
	if json.Unmarshal(raw, &head) == nil {
		for _, e := range elementKinds {
			if e.kind == head.Kind {
				if s, err := e.text(raw); err == nil {
					return s
				}
			}
		}
	}
	return "[" + head.Kind + " element]"
}

func textElementText(raw []byte) (string, error) {
	var e struct {
		Body string `json:"body"`
	}
	err := json.Unmarshal(raw, &e)
	return strings.TrimRight(e.Body, "\n"), err
}

// listElementText renders one row per line: "- text (reference, state)".
func listElementText(raw []byte) (string, error) {
	var e struct {
		Rows []struct {
			Text      string `json:"text"`
			Reference string `json:"reference"`
			State     string `json:"state"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(raw, &e); err != nil {
		return "", err
	}
	lines := make([]string, len(e.Rows))
	for i, r := range e.Rows {
		var extra []string
		for _, s := range []string{r.Reference, r.State} {
			if s != "" {
				extra = append(extra, s)
			}
		}
		lines[i] = "- " + r.Text
		if len(extra) > 0 {
			lines[i] += " (" + strings.Join(extra, ", ") + ")"
		}
	}
	return strings.Join(lines, "\n"), nil
}

// diagramElementText renders the caption and the source as a fenced block, as a message body carries it.
func diagramElementText(raw []byte) (string, error) {
	var e struct {
		Language string `json:"language"`
		Source   string `json:"source"`
		Caption  string `json:"caption"`
	}
	if err := json.Unmarshal(raw, &e); err != nil {
		return "", err
	}
	if e.Language == "" {
		e.Language = "mermaid"
	}
	return e.Caption + "\n" + fence(e.Language, e.Source), nil
}

type excerpt struct {
	StartLine int    `json:"start_line"`
	Language  string `json:"language"`
	Code      string `json:"code"`
}

// codeElementText renders "path:line" and the lines as a fenced block.
func codeElementText(raw []byte) (string, error) {
	var e struct {
		Path string `json:"path"`
		excerpt
	}
	if err := json.Unmarshal(raw, &e); err != nil {
		return "", err
	}
	return location(e.Path, max(e.StartLine, 1)) + "\n" + fence(e.Language, e.Code), nil
}

// diffElementText renders the path and the hunks as a diff block.
func diffElementText(raw []byte) (string, error) {
	var e struct {
		Path  string   `json:"path"`
		Hunks []string `json:"hunks"`
	}
	if err := json.Unmarshal(raw, &e); err != nil {
		return "", err
	}
	hunks := make([]string, len(e.Hunks))
	for i, h := range e.Hunks {
		hunks[i] = strings.TrimRight(h, "\n")
	}
	return e.Path + "\n" + fence("diff", strings.Join(hunks, "\n")), nil
}

// findingElementText renders "[high] path:line title", the note indented, and the excerpt.
func findingElementText(raw []byte) (string, error) {
	var e struct {
		Severity string   `json:"severity"`
		Path     string   `json:"path"`
		Line     int      `json:"line"`
		Title    string   `json:"title"`
		Note     string   `json:"note"`
		Excerpt  *excerpt `json:"excerpt"`
	}
	if err := json.Unmarshal(raw, &e); err != nil {
		return "", err
	}
	lines := []string{"[" + e.Severity + "] " + location(e.Path, e.Line) + " " + e.Title}
	for _, l := range strings.Split(strings.TrimRight(e.Note, "\n"), "\n") {
		lines = append(lines, "  "+l)
	}
	if e.Excerpt != nil {
		for _, l := range strings.Split(fence(e.Excerpt.Language, e.Excerpt.Code), "\n") {
			lines = append(lines, "  "+l)
		}
	}
	return strings.Join(lines, "\n"), nil
}

func factsElementText(raw []byte) (string, error) { return factsV1Text(raw) }

func location(path string, line int) string { return path + ":" + strconv.Itoa(line) }

// fence wraps lines in a fenced block, longer than any run of backticks inside them.
func fence(language, body string) string {
	ticks := "```"
	for strings.Contains(body, ticks) {
		ticks += "`"
	}
	return ticks + language + "\n" + strings.TrimRight(body, "\n") + "\n" + ticks
}
