package cards

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/apispec"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

const frame = `{"invocation_id":"cmi_1","extension_id":"hub","command_id":"review","command_title":"Review a pull request",
"invoker":{"id":"usr_1","handle":"anna","display_name":"Anna"},"agent":{"id":"agt_1","handle":"anna/agent","display_name":"Anna's agent"},
"references":[{"kind":"pull_request","label":"acme/web-app#812","url":"https://github.com/acme/web-app/pull/812","state":"open"}],
"state":"done","layout":"tabs","answered_at":"2026-12-15T17:20:00Z"}`

func result(sections string) Card {
	return card("command_result", `{"frame":`+frame+`,"headline":"Retries with backoff","outcome":"ready after small fixes","sections":`+sections+`}`)
}

// answerFields parses an answer and returns the field errors of its invalid_command_result error.
func answerFields(t *testing.T, raw string) []kernel.FieldError {
	t.Helper()
	_, err := ParseCommandResultAnswer([]byte(raw))
	var ke *kernel.Error
	if !errors.As(err, &ke) || ke.Code != "invalid_command_result" || ke.Kind != kernel.KindInvalid || len(ke.Fields) == 0 {
		t.Fatalf("want invalid_command_result, got %v", err)
	}
	return ke.Fields
}

func answer(elements string) string {
	return `{"headline":"h","sections":[{"id":"s","elements":[` + elements + `]}]}`
}

func TestEachElementIsCheckedAgainstItsSchema(t *testing.T) {
	t.Parallel()
	lines := func(n int) string { return strings.Repeat(`x\n`, n) }
	for name, tc := range map[string]struct{ element, field, code string }{
		"no kind":            {`{"body":"b"}`, "/sections/0/elements/0/kind", "required"},
		"unknown kind":       {`{"kind":"verdict","body":"b"}`, "/sections/0/elements/0/kind", "invalid_value"},
		"text without body":  {`{"kind":"text"}`, "/sections/0/elements/0/body", "required"},
		"text unknown field": {`{"kind":"text","body":"b","html":"<b>"}`, "/sections/0/elements/0/html", "unknown_field"},
		"text escape":        {`{"kind":"text","body":"a\u001b[31m"}`, "/sections/0/elements/0/body", "control_character"},
		"list no rows":       {`{"kind":"list","rows":[]}`, "/sections/0/elements/0/rows", "too_few"},
		"list row newline":   {`{"kind":"list","rows":[{"text":"a\nb"}]}`, "/sections/0/elements/0/rows/0/text", "control_character"},
		"diagram language":   {`{"kind":"diagram","language":"plantuml","source":"a","caption":"c"}`, "/sections/0/elements/0/language", "invalid_value"},
		"diagram no caption": {`{"kind":"diagram","source":"graph TD"}`, "/sections/0/elements/0/caption", "required"},
		"code too long":      {`{"kind":"code","path":"a.go","code":"` + lines(201) + `"}`, "/sections/0/elements/0/code", "too_many_lines"},
		"code start line":    {`{"kind":"code","path":"a.go","start_line":0,"code":"x"}`, "/sections/0/elements/0/start_line", "too_small"},
		"code language":      {`{"kind":"code","path":"a.go","language":"Go Lang","code":"x"}`, "/sections/0/elements/0/language", "invalid_value"},
		"diff no header":     {`{"kind":"diff","path":"a.go","hunks":["-a\n+b"]}`, "/sections/0/elements/0/hunks/0", "invalid_value"},
		"diff too long":      {`{"kind":"diff","path":"a.go","hunks":["@@ -1 +1 @@\n` + lines(150) + `","@@ -9 +9 @@\n` + lines(60) + `"]}`, "/sections/0/elements/0/hunks", "too_many_lines"},
		"finding severity":   {`{"kind":"finding","severity":"critical","path":"a.go","line":1,"title":"t","note":"n"}`, "/sections/0/elements/0/severity", "invalid_value"},
		"finding line":       {`{"kind":"finding","severity":"low","path":"a.go","line":"4","title":"t","note":"n"}`, "/sections/0/elements/0/line", "wrong_type"},
		"finding excerpt":    {`{"kind":"finding","severity":"low","path":"a.go","line":4,"title":"t","note":"n","excerpt":{}}`, "/sections/0/elements/0/excerpt/code", "required"},
		"facts no rows":      {`{"kind":"facts","title":"t"}`, "/sections/0/elements/0/rows", "required"},
		"facts bad link":     {`{"kind":"facts","rows":[{"label":"a","value":"b","link":"javascript:x"}]}`, "/sections/0/elements/0/rows/0/link", "invalid_url"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := answerFields(t, answer(tc.element))
			if f[0].Field != tc.field || f[0].Code != tc.code {
				t.Fatalf("want %s at %s, got %+v", tc.code, tc.field, f)
			}
		})
	}
}

func TestAnAnswerIsCheckedAndCompacted(t *testing.T) {
	t.Parallel()
	got, err := ParseCommandResultAnswer([]byte(`{"headline": "Two merged", "outcome": "ready",
	  "sections": [{"id": "y", "elements": [{"kind": "list", "rows": [{"text": "Login fixed", "reference": "acme/web-app#812", "state": "merged"}]},
	                                        {"kind": "code", "path": "a.go", "start_line": 3, "code": "x := 1\n"}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if got.Headline != "Two merged" || got.Outcome != "ready" || len(got.Sections) != 1 || !slices.Equal(got.Sections[0].Kinds, []string{"list", "code"}) {
		t.Fatalf("got %+v", got)
	}
	if string(got.Sections[0].Elements[1]) != `{"code":"x := 1\n","kind":"code","path":"a.go","start_line":3}` {
		t.Fatalf("compacted: %s", got.Sections[0].Elements[1])
	}
	for name, tc := range map[string]struct{ raw, field, code string }{
		"no headline":       {`{"sections":[]}`, "/headline", "required"},
		"headline newline":  {`{"headline":"a\nb","sections":[]}`, "/headline", "control_character"},
		"unknown field":     {`{"headline":"h","sections":[],"verdict":"ok"}`, "/verdict", "unknown_field"},
		"section no id":     {`{"headline":"h","sections":[{"elements":[]}]}`, "/sections/0/id", "required"},
		"not json":          {`{"headline":`, "", "invalid_json"},
		"too many sections": {`{"headline":"h","sections":[` + strings.TrimSuffix(strings.Repeat(`{"id":"s","elements":[]},`, MaxResultSections+1), ",") + `]}`, "/sections", "too_many"},
		"too many elements": {`{"headline":"h","sections":[{"id":"a","elements":[` + strings.TrimSuffix(strings.Repeat(`{"kind":"text","body":"b"},`, 30), ",") +
			`]},{"id":"b","elements":[` + strings.TrimSuffix(strings.Repeat(`{"kind":"text","body":"b"},`, 11), ",") + `]}]}`, "/sections", "too_many_elements"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := answerFields(t, tc.raw)
			if f[0].Field != tc.field || f[0].Code != tc.code {
				t.Fatalf("want %s at %q, got %+v", tc.code, tc.field, f)
			}
		})
	}
}

func TestOnlyCommandResultsGetSixtyFourKiB(t *testing.T) {
	t.Parallel()
	if MaxBytes("command_result@1") != 64<<10 || MaxBytes("facts@1") != MaxDataBytes || MaxBytes("approval@1") != MaxDataBytes {
		t.Fatal("limits")
	}
	big := strings.Repeat("x", 9000)
	text := `{"kind":"text","body":"` + big + `"}`
	five := result(`[{"id":"s","title":"S","elements":[` + strings.TrimSuffix(strings.Repeat(text+",", 5), ",") + `]}]`)
	if _, err := ValidateHub([]Card{five}); err != nil {
		t.Fatalf("45 KB of result: %v", err)
	}
	eight := result(`[{"id":"s","title":"S","elements":[` + strings.TrimSuffix(strings.Repeat(text+",", 8), ",") + `]}]`)
	_, err := ValidateHub([]Card{eight})
	var ke *kernel.Error
	if !errors.As(err, &ke) || ke.Fields[0].Field != "/cards/0/data" || ke.Fields[0].Code != "too_long" {
		t.Fatalf("72 KB: %v", err)
	}
	// Other cards keep 10,000 bytes.
	if _, err := ValidateHub([]Card{facts(`{"rows":[{"label":"a","value":"` + strings.Repeat("b", 990) + `"}` + strings.Repeat(`,{"label":"a","value":"`+strings.Repeat("b", 990)+`"}`, 10) + `]}`)}); err == nil {
		t.Fatal("a facts card over 10,000 bytes")
	}
	// Clients can't send one: only the hub attaches it.
	if _, err := Validate([]Card{five}); !errors.As(err, &ke) || ke.Code != "card_type_reserved" {
		t.Fatalf("a client's command result: %v", err)
	}
}

func TestCommandResultTextIsTheFrameThenEverySection(t *testing.T) {
	t.Parallel()
	c := result(`[
	  {"id":"overview","title":"Overview","elements":[{"kind":"text","body":"Retries **three** times.\n"},{"kind":"facts","rows":[{"label":"Files","value":"2"}]}]},
	  {"id":"diagrams","title":"Diagrams","elements":[{"kind":"diagram","caption":"After","source":"graph TD\n  A-->B"}]},
	  {"id":"changes","title":"Changes","elements":[{"kind":"diff","path":"q.ts","hunks":["@@ -1 +1 @@\n-a\n+b\n"]},{"kind":"code","path":"r.ts","start_line":6,"language":"ts","code":"x()"}]},
	  {"id":"findings","title":"Findings","elements":[{"kind":"finding","severity":"high","path":"q.ts","line":42,"title":"Never resets","note":"Keeps its attempts.","excerpt":{"code":"a()"}}]},
	  {"id":"standup","title":"Today","elements":[{"kind":"list","rows":[{"text":"Retries","reference":"acme/web-app#821","state":"open"},{"text":"Docs"}]}]},
	  {"id":"empty","title":"Needs you","elements":[]}
	]`)
	if _, err := ValidateHub([]Card{c}); err != nil {
		t.Fatal(err)
	}
	want := "/review (Review a pull request) · done · ready after small fixes\n" +
		"Asked by Anna (@anna) · answered by Anna's agent (@anna/agent) · acme/web-app#812 · cmi_1\n" +
		"\nOverview\n  Retries **three** times.\n  Files  2\n" +
		"\nDiagrams\n  After\n  ```mermaid\n  graph TD\n    A-->B\n  ```\n" +
		"\nChanges\n  q.ts\n  ```diff\n  @@ -1 +1 @@\n  -a\n  +b\n  ```\n  r.ts:6\n  ```ts\n  x()\n  ```\n" +
		"\nFindings\n  [high] q.ts:42 Never resets\n    Keeps its attempts.\n    ```\n    a()\n    ```\n" +
		"\nToday\n  - Retries (acme/web-app#821, open)\n  - Docs\n" +
		"\nNeeds you\n  (nothing)"
	if got := Text(c); got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	// A fence inside code gets a longer fence; an unknown element a placeholder.
	if got := fence("md", "```go\nx\n```"); got != "````md\n```go\nx\n```\n````" {
		t.Fatalf("fence: %q", got)
	}
	if got := elementText(json.RawMessage(`{"kind":"poll"}`)); got != "[poll element]" {
		t.Fatalf("unknown: %q", got)
	}
}

func TestInvalidCommandResultCardsNameTheField(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ data, field, code string }{
		"no frame":         {`{"headline":"h","sections":[]}`, "/cards/0/data/frame", "required"},
		"state":            {`{"frame":` + strings.Replace(frame, `"done"`, `"superseded"`, 1) + `,"headline":"h","sections":[]}`, "/cards/0/data/frame/state", "invalid_value"},
		"invocation id":    {`{"frame":` + strings.Replace(frame, `"cmi_1"`, `"inv_1"`, 1) + `,"headline":"h","sections":[]}`, "/cards/0/data/frame/invocation_id", "invalid_value"},
		"section no title": {`{"frame":` + frame + `,"headline":"h","sections":[{"id":"s","elements":[]}]}`, "/cards/0/data/sections/0/title", "required"},
		"element":          {`{"frame":` + frame + `,"headline":"h","sections":[{"id":"s","title":"S","elements":[{"kind":"text"}]}]}`, "/cards/0/data/sections/0/elements/0/body", "required"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := ValidateHub([]Card{card("command_result", tc.data)})
			var ke *kernel.Error
			if !errors.As(err, &ke) || ke.Fields[0].Field != tc.field || ke.Fields[0].Code != tc.code {
				t.Fatalf("want %s at %s, got %v %+v", tc.code, tc.field, err, ke)
			}
		})
	}
}

// The element kinds, enums and limits the Go checks use are the spec's.
func TestElementCatalogMatchesTheSpec(t *testing.T) {
	t.Parallel()
	doc, err := apispec.Document()
	if err != nil {
		t.Fatal(err)
	}
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	prop := func(schema, field string) map[string]any {
		return schemas[schema].(map[string]any)["properties"].(map[string]any)[field].(map[string]any)
	}
	enum := func(s map[string]any) []string {
		var out []string
		for _, v := range s["enum"].([]any) {
			out = append(out, v.(string))
		}
		return out
	}
	if got := enum(schemas["CommandResultElementKind"].(map[string]any)); !slices.Equal(got, ElementKinds()) {
		t.Errorf("element kinds: spec %v, Go %v", got, ElementKinds())
	}
	oneOf := schemas["CommandResultElement"].(map[string]any)["oneOf"].([]any)
	for i, kind := range ElementKinds() {
		ref := oneOf[i].(map[string]any)["$ref"].(string)
		name := ref[strings.LastIndex(ref, "/")+1:]
		if got := enum(prop(name, "kind")); !slices.Equal(got, []string{kind}) {
			t.Errorf("%s: kind %v, want %s", name, got, kind)
		}
	}
	for _, c := range []struct {
		name string
		got  []string
		want []string
	}{
		{"states", enum(prop("CommandResultCardV1Frame", "state")), commandResultStates},
		{"layouts", enum(prop("CommandResultCardV1Frame", "layout")), commandResultLayouts},
		{"severities", enum(prop("CommandResultFindingElement", "severity")), findingSeverities},
		{"diagram languages", enum(prop("CommandResultDiagramElement", "language")), diagramLanguages},
	} {
		if !slices.Equal(c.got, c.want) {
			t.Errorf("%s: spec %v, Go %v", c.name, c.got, c.want)
		}
	}
	for _, c := range []struct {
		schema, field, limit string
		want                 int
	}{
		{"CommandResultCardV1", "headline", "maxLength", ResultMaxHeadline},
		{"CommandResultCardV1", "outcome", "maxLength", ResultMaxOutcome},
		{"CommandResultCardV1", "sections", "maxItems", MaxResultSections},
		{"CommandResultCardV1Section", "elements", "maxItems", MaxResultElements},
		{"CommandResultCardV1Section", "title", "maxLength", resultMaxSectionTitle},
		{"PostCommandResultRequest", "headline", "maxLength", ResultMaxHeadline},
		{"PostCommandResultRequest", "sections", "maxItems", MaxResultSections},
		{"PostCommandResultSection", "elements", "maxItems", MaxResultElements},
		{"CommandResultTextElement", "body", "maxLength", elementMaxText},
		{"CommandResultListElement", "rows", "maxItems", elementMaxRows},
		{"CommandResultListRow", "text", "maxLength", elementMaxRowText},
		{"CommandResultListRow", "reference", "maxLength", elementMaxReference},
		{"CommandResultDiagramElement", "source", "maxLength", elementMaxSource},
		{"CommandResultDiagramElement", "caption", "maxLength", elementMaxCaption},
		{"CommandResultCodeElement", "path", "maxLength", elementMaxPath},
		{"CommandResultCodeElement", "language", "maxLength", elementMaxLanguage},
		{"CommandResultDiffElement", "hunks", "maxItems", elementMaxHunks},
		{"CommandResultFindingElement", "title", "maxLength", elementMaxTitle},
		{"CommandResultFindingElement", "note", "maxLength", elementMaxNote},
	} {
		if got := prop(c.schema, c.field)[c.limit]; got != float64(c.want) {
			t.Errorf("%s.%s %s: spec %v, Go %d", c.schema, c.field, c.limit, got, c.want)
		}
	}
}
