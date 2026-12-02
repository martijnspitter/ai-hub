package cards

import "testing"

const buildChart = `{"title": "Build time", "summary": "Build time fell from 9 to 6 minutes this week.",
  "spec": {"data": {"values": [{"day": "Mon", "minutes": 9}, {"day": "Fri", "minutes": 6}]}, "mark": "bar",
           "encoding": {"x": {"field": "day", "type": "ordinal"}, "y": {"field": "minutes", "type": "quantitative"},
                        "href": {"value": "https://ci.acme.test/builds"}}}}`

func TestChartTextIsItsSummary(t *testing.T) {
	if got := Text(card("chart", buildChart)); got != "Chart: Build time\n  Build time fell from 9 to 6 minutes this week." {
		t.Fatalf("got %q", got)
	}
	if got := Text(card("chart", `{"summary": "Flat.", "spec": {"mark": "line"}}`)); got != "Chart\n  Flat." {
		t.Fatalf("without a title: %q", got)
	}
}

// Same rules as a ```vega-lite block (#88): inline data only, no script links.
func TestChartsUseInlineDataOnly(t *testing.T) {
	if _, err := Validate([]Card{card("chart", buildChart)}); err != nil {
		t.Fatalf("an inline chart: %v", err)
	}
	for name, tc := range map[string]struct{ spec, field, code string }{
		"remote data":      {`{"data": {"url": "https://e.test/data.csv"}, "mark": "bar"}`, "/cards/0/data/spec/data/url", "outside_data"},
		"a loader deep in": {`{"layer": [{"mark": "bar", "config": {"loader": {}}}]}`, "/cards/0/data/spec/layer/0/config/loader", "outside_data"},
		"embed options":    {`{"usermeta": {"embedOptions": {"ast": false}}}`, "/cards/0/data/spec/usermeta/embedOptions", "outside_data"},
		"a bound element":  {`{"params": [{"name": "p", "bind": {"input": "range", "element": "#x"}}]}`, "/cards/0/data/spec/params/0/bind/element", "outside_data"},
		"a script link":    {`{"mark": {"type": "bar", "href": " JaVa script:alert(1)"}}`, "/cards/0/data/spec/mark/href", "script_link"},
		"an escape":        {`{"title": "\u001b[2J"}`, "/cards/0/data/spec/title", "control_character"},
		"not an object":    {`[]`, "/cards/0/data/spec", "wrong_type"},
	} {
		t.Run(name, func(t *testing.T) {
			data := `{"summary": "s", "spec": ` + tc.spec + `}`
			if f := fieldError(t, card("chart", data)); f.Field != tc.field || f.Code != tc.code {
				t.Fatalf("want %s at %s, got %+v", tc.code, tc.field, f)
			}
		})
	}
	if f := fieldError(t, card("chart", `{"spec": {"mark": "bar"}}`)); f.Field != "/cards/0/data/summary" || f.Code != "required" {
		t.Fatalf("no summary: %+v", f)
	}
}
