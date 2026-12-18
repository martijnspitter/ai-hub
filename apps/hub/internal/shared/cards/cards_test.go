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

func facts(data string) Card { return Card{Type: "facts", Version: 1, Data: json.RawMessage(data)} }

const prCard = `{
  "title": "Pull request",
  "rows": [
    {"label": "PR", "value": "#42 agent CLI", "link": "https://github.com/acme/web-app/pull/42"},
    {"label": "Checks", "value": "all green"}
  ]
}`

func TestValidFactsCardIsCompacted(t *testing.T) {
	got, err := Validate([]Card{facts(prCard)})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"title":"Pull request","rows":[{"label":"PR","value":"#42 agent CLI","link":"https://github.com/acme/web-app/pull/42"},{"label":"Checks","value":"all green"}]}`
	if len(got) != 1 || got[0].Key() != "facts@1" || string(got[0].Data) != want {
		t.Fatalf("got %+v", got)
	}
	if got, err := Validate(nil); err != nil || len(got) != 0 {
		t.Fatalf("no cards: %v %v", got, err)
	}
}

// invalid returns the field errors of an invalid_card error.
func invalid(t *testing.T, cs ...Card) []kernel.FieldError {
	t.Helper()
	_, err := Validate(cs)
	var ke *kernel.Error
	if !errors.As(err, &ke) || ke.Code != "invalid_card" || ke.Kind != kernel.KindInvalid || !strings.Contains(ke.Hint, "FactsCardV1") {
		t.Fatalf("want invalid_card with a hint naming the schema, got %v", err)
	}
	return ke.Fields
}

func TestInvalidFactsCardsNameTheField(t *testing.T) {
	long := strings.Repeat("x", 101)
	for name, tc := range map[string]struct {
		data, field, code string
	}{
		"no data":                {`null`, "/cards/0/data", "required"},
		"not json":               {`{"rows": [`, "/cards/0/data", "invalid_json"},
		"not an object":          {`["a"]`, "/cards/0/data", "wrong_type"},
		"no rows":                {`{"title": "t"}`, "/cards/0/data/rows", "required"},
		"empty rows":             {`{"rows": []}`, "/cards/0/data/rows", "too_few"},
		"unknown field":          {`{"rows": [{"label": "a", "value": "b"}], "colour": "red"}`, "/cards/0/data/colour", "unknown_field"},
		"missing value":          {`{"rows": [{"label": "a", "value": "b"}, {"label": "c"}]}`, "/cards/0/data/rows/1/value", "required"},
		"label too long":         {`{"rows": [{"label": "` + long + `", "value": "b"}]}`, "/cards/0/data/rows/0/label", "too_long"},
		"empty label":            {`{"rows": [{"label": "", "value": "b"}]}`, "/cards/0/data/rows/0/label", "too_short"},
		"number value":           {`{"rows": [{"label": "a", "value": 3}]}`, "/cards/0/data/rows/0/value", "wrong_type"},
		"escape in label":        {`{"rows": [{"label": "\u001b[31mred", "value": "b"}]}`, "/cards/0/data/rows/0/label", "control_character"},
		"newline in value":       {`{"rows": [{"label": "a", "value": "b\nc"}]}`, "/cards/0/data/rows/0/value", "control_character"},
		"C1 control in title":    {`{"title": "a\u009bb", "rows": [{"label": "a", "value": "b"}]}`, "/cards/0/data/title", "control_character"},
		"bidi override in value": {`{"rows": [{"label": "a", "value": "user\u202e admin"}]}`, "/cards/0/data/rows/0/value", "bidi_control"},
		"bidi isolate in title":  {`{"title": "a\u2066b", "rows": [{"label": "a", "value": "b"}]}`, "/cards/0/data/title", "bidi_control"},
		"javascript link":        {`{"rows": [{"label": "a", "value": "b", "link": "javascript:alert(1)"}]}`, "/cards/0/data/rows/0/link", "invalid_url"},
		"too large":              {`{"rows": [{"label": "a", "value": "` + strings.Repeat("b", MaxDataBytes) + `"}]}`, "/cards/0/data", "too_long"},
	} {
		t.Run(name, func(t *testing.T) {
			fields := invalid(t, facts(tc.data))
			if len(fields) == 0 || fields[0].Field != tc.field || fields[0].Code != tc.code {
				t.Fatalf("want %s at %s, got %+v", tc.code, tc.field, fields)
			}
		})
	}

	// Every card is checked; the pointers say which one.
	fields := invalid(t, facts(prCard), facts(`{"rows": [{"label": "a"}]}`))
	if len(fields) != 1 || fields[0].Field != "/cards/1/data/rows/0/value" {
		t.Fatalf("second card: %+v", fields)
	}
}

func TestUnknownCardTypesAndTooManyCards(t *testing.T) {
	var ke *kernel.Error
	for _, c := range []Card{{Type: "progress", Version: 1, Data: json.RawMessage(`{}`)}, {Type: "facts", Version: 2, Data: json.RawMessage(prCard)}} {
		_, err := Validate([]Card{c})
		if !errors.As(err, &ke) || ke.Code != "unknown_card_type" || !strings.Contains(ke.Hint, "facts@1") {
			t.Fatalf("%s: %v", c.Key(), err)
		}
	}
	_, err := Validate(slices.Repeat([]Card{facts(prCard)}, MaxPerMessage+1))
	if !errors.As(err, &ke) || ke.Code != "too_many_cards" {
		t.Fatalf("six cards: %v", err)
	}
}

func TestFactsTextAlignsTheValues(t *testing.T) {
	want := "Pull request\n" +
		"  PR      #42 agent CLI (https://github.com/acme/web-app/pull/42)\n" +
		"  Checks  all green"
	if got := Text(facts(prCard)); got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	untitled := `{"rows": [{"label": "Ünïcode", "value": "ok"}, {"label": "Link", "value": "https://acme.test", "link": "https://acme.test"}]}`
	want = "Ünïcode  ok\n" +
		"Link     https://acme.test"
	if got := Text(facts(untitled)); got != want {
		t.Fatalf("without a title, rows aren't indented; a link equal to the value isn't repeated:\n%s", got)
	}
	if got := Text(Card{Type: "status", Version: 3}); got != "[status@3 card]" {
		t.Fatalf("unknown: %q", got)
	}
}

func TestLatestVersion(t *testing.T) {
	if Latest("facts") != 1 || Latest("nope") != 0 {
		t.Fatalf("facts %d nope %d", Latest("facts"), Latest("nope"))
	}
}

// TestCatalogMatchesTheSpec keeps the catalog in step with packages/api/openapi.yaml: every schema marked x-card is in the
// catalog under that schema name and the other way round, every example in those schemas is valid here, and the
// facts@1 limits are the schema's.
func TestCatalogMatchesTheSpec(t *testing.T) {
	doc, err := apispec.Document()
	if err != nil {
		t.Fatal(err)
	}
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	var inSpec []string
	for name, s := range schemas {
		key, ok := s.(map[string]any)["x-card"].(string)
		if !ok {
			continue
		}
		inSpec = append(inSpec, key)
		if schema, ok := Schema(key); !ok || schema != name {
			t.Errorf("%s (%s) is in the spec but the catalog has %q", key, name, schema)
			continue
		}
		examples, _ := s.(map[string]any)["examples"].([]any)
		if len(examples) == 0 {
			t.Errorf("%s has no examples", name)
		}
		typ, version, _ := strings.Cut(key, "@")
		for i, ex := range examples {
			raw, _ := json.Marshal(ex)
			v := 0
			_ = json.Unmarshal([]byte(version), &v)
			if _, err := ValidateHub([]Card{{Type: typ, Version: v, Data: raw}}); err != nil {
				t.Errorf("%s example %d: %v", name, i, err)
			}
		}
	}
	slices.Sort(inSpec)
	if !slices.Equal(inSpec, Keys()) {
		t.Errorf("spec has %v, catalog has %v", inSpec, Keys())
	}

	prop := func(schema string, path ...string) map[string]any {
		s := schemas[schema].(map[string]any)
		for _, p := range path {
			s = s["properties"].(map[string]any)[p].(map[string]any)
		}
		return s
	}
	for _, c := range []struct {
		schema, field, limit string
		want                 int
	}{
		{"FactsCardV1", "title", "maxLength", factsMaxTitle},
		{"FactsCardV1", "rows", "maxItems", factsMaxRows},
		{"FactsCardV1Row", "label", "maxLength", factsMaxLabel},
		{"FactsCardV1Row", "value", "maxLength", factsMaxValue},
		{"FactsCardV1Row", "link", "maxLength", factsMaxLink},
		{"StatusCardV1", "title", "maxLength", statusMaxTitle},
		{"StatusCardV1", "steps", "maxItems", statusMaxSteps},
		{"StatusCardV1Step", "title", "maxLength", statusMaxStepTitle},
		{"StatusCardV1Link", "label", "maxLength", statusMaxLinkLabel},
		{"StatusCardV1Link", "url", "maxLength", statusMaxLinkURL},
		{"LinkCardV1", "title", "maxLength", linkMaxTitle},
		{"LinkCardV1", "url", "maxLength", linkMaxURL},
		{"LinkCardV1", "repo", "maxLength", linkMaxRepo},
		{"TableCardV1", "caption", "maxLength", tableMaxCaption},
		{"TableCardV1", "columns", "maxItems", tableMaxColumns},
		{"TableCardV1", "rows", "maxItems", tableMaxRows},
		{"ChartCardV1", "title", "maxLength", chartMaxTitle},
		{"ChartCardV1", "summary", "maxLength", chartMaxSummary},
		{"DesignCardV1", "artifacts", "maxItems", designMaxArtifacts},
		{"DesignCardV1Artifact", "id", "maxLength", designMaxID},
		{"DesignCardV1Artifact", "name", "maxLength", designMaxName},
		{"DesignCardV1Artifact", "rationale", "maxLength", designMaxRationale},
		{"DiffCardV1", "title", "maxLength", diffMaxTitle},
		{"DiffCardV1", "files", "maxItems", diffMaxFiles},
		{"DiffCardV1Source", "repo", "maxLength", diffMaxName},
		{"DiffCardV1Revision", "ref", "maxLength", diffMaxName},
		{"DiffCardV1File", "path", "maxLength", diffMaxPath},
	} {
		if got := prop(c.schema, c.field)[c.limit]; got != float64(c.want) {
			t.Errorf("%s.%s %s: spec %v, Go %d", c.schema, c.field, c.limit, got, c.want)
		}
	}
	if got := schemas["PostMessageRequest"].(map[string]any)["properties"].(map[string]any)["cards"].(map[string]any)["maxItems"]; got != float64(MaxPerMessage) {
		t.Errorf("cards per message: spec %v, Go %d", got, MaxPerMessage)
	}
}

// The enums the Go checks accept are the spec's; the nested table limits match too.
func TestCardEnumsAndNestedLimitsMatchTheSpec(t *testing.T) {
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
	if got := enum(prop("LinkCardV1", "kind")); !slices.Equal(got, linkKinds) {
		t.Errorf("link kinds: spec %v, Go %v", got, linkKinds)
	}
	if got := enum(prop("LinkCardV1", "state")); !slices.Equal(got, linkStates) {
		t.Errorf("link states: spec %v, Go %v", got, linkStates)
	}
	for _, k := range linkKinds {
		if linkKindNames[k] == "" {
			t.Errorf("link kind %s has no name in the text version", k)
		}
	}
	if got := schemas["DiffSourceKind"].(map[string]any); !slices.Equal(enum(got), diffSourceKinds) {
		t.Errorf("diff source kinds: spec %v, Go %v", enum(got), diffSourceKinds)
	}
	if got := schemas["DiffFileStatus"].(map[string]any); !slices.Equal(enum(got), diffStatuses) {
		t.Errorf("diff statuses: spec %v, Go %v", enum(got), diffStatuses)
	}
	if got := schemas["DiffCollapsedReason"].(map[string]any); !slices.Equal(enum(got), diffCollapsed) {
		t.Errorf("diff collapsed reasons: spec %v, Go %v", enum(got), diffCollapsed)
	}
	column := prop("TableCardV1", "columns")["items"].(map[string]any)
	row := prop("TableCardV1", "rows")["items"].(map[string]any)
	cell := row["items"].(map[string]any)
	for _, c := range []struct {
		name string
		got  any
		want int
	}{
		{"column maxLength", column["maxLength"], tableMaxColumn},
		{"row maxItems", row["maxItems"], tableMaxColumns},
		{"cell maxLength", cell["maxLength"], tableMaxCell},
	} {
		if c.got != float64(c.want) {
			t.Errorf("table %s: spec %v, Go %d", c.name, c.got, c.want)
		}
	}
}
