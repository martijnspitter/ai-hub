package domain_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
)

func day(s string) *time.Time {
	d, _ := time.Parse(time.DateOnly, s)
	return &d
}

func TestParseSearch(t *testing.T) {
	cases := []struct {
		name, in string
		want     domain.SearchQuery
	}{
		{"words", "migration plan", domain.SearchQuery{Text: "migration plan", Terms: []string{"migration", "plan"}}},
		{"phrase", `"migration plan" friday`, domain.SearchQuery{Text: `"migration plan" friday`, Terms: []string{"migration", "plan", "friday"}}},
		{"excluded words and or are never marked", "deploy -rollback or release", domain.SearchQuery{Text: "deploy -rollback or release", Terms: []string{"deploy", "release"}}},
		{"ticket code", "ENG-1234 status", domain.SearchQuery{Text: "status", Codes: []string{"ENG-1234"}, Terms: []string{"ENG-1234", "status"}}},
		{"issue number", "#238", domain.SearchQuery{Codes: []string{"#238"}, Terms: []string{"#238"}}},
		{"message id", "msg_01jd7k6n9f", domain.SearchQuery{Codes: []string{"msg_01jd7k6n9f"}, Terms: []string{"msg_01jd7k6n9f"}}},
		{"file name, trailing dot", "see parser.go.", domain.SearchQuery{Text: "see", Codes: []string{"parser.go"}, Terms: []string{"see", "parser.go"}}},
		{"sentence end is not a code", "done.", domain.SearchQuery{Text: "done", Terms: []string{"done"}}},
		{"in", "retro in:#dev", domain.SearchQuery{Text: "retro", Terms: []string{"retro"}, In: "dev"}},
		{"in without hash", "in:dev", domain.SearchQuery{In: "dev"}},
		{"from person and agent", "from:@Anna from:@anna/agent", domain.SearchQuery{From: []string{"anna", "anna/agent"}}},
		{"dates", "x after:2026-12-01 before:2026-12-31", domain.SearchQuery{Text: "x", Terms: []string{"x"}, After: day("2026-12-01"), Before: day("2026-12-31")}},
		{"is and has", "is:Open has:card", domain.SearchQuery{Is: "open", HasCard: true}},
		{"quoted operator value", `from:"@anna"`, domain.SearchQuery{From: []string{"anna"}}},
		{"unknown key is text", "foo:bar", domain.SearchQuery{Text: "foo:bar", Terms: []string{"foo:bar"}}},
		{"url is a code", "https://acme.test/x", domain.SearchQuery{Codes: []string{"https://acme.test/x"}, Terms: []string{"https://acme.test/x"}}},
		{"unterminated quote", `"half open`, domain.SearchQuery{Text: `"half open"`, Terms: []string{"half", "open"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := domain.ParseSearch(c.in)
			if err != nil {
				t.Fatalf("ParseSearch(%q): %v", c.in, err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("ParseSearch(%q)\n got  %+v\n want %+v", c.in, got, c.want)
			}
		})
	}
}

func TestParseSearchRefusesWhatItCannotMean(t *testing.T) {
	for _, in := range []string{"", "   ", `""`, "after:yesterday", "before:2026-13-01", "is:done", "has:attachment", "from:@", "in:#"} {
		if _, err := domain.ParseSearch(in); err == nil {
			t.Errorf("ParseSearch(%q) should fail", in)
		}
	}
}
