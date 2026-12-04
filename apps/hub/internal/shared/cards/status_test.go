package cards

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/apispec"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

func status(data string) Card { return Card{Type: "status", Version: 1, Data: json.RawMessage(data)} }

const workingCard = `{
  "title": "#87 edit messages",
  "state": "working",
  "steps": [
    {"title": "Spec and domain", "state": "done"},
    {"title": "CLI and web", "state": "working"},
    {"title": "Review", "state": "pending"}
  ],
  "link": {"label": "PR #92", "url": "https://github.com/acme/web-app/pull/92"}
}`

func TestStatusTextAlignsTheSteps(t *testing.T) {
	want := "working · #87 edit messages\n" +
		"  done     Spec and domain\n" +
		"  working  CLI and web\n" +
		"  pending  Review\n" +
		"  PR #92 (https://github.com/acme/web-app/pull/92)"
	if got := Text(status(workingCard)); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	if got := Text(status(`{"title": "Deploy", "state": "done"}`)); got != "done · Deploy" {
		t.Fatalf("without steps or link: %q", got)
	}
}

func TestInvalidStatusCardsNameTheField(t *testing.T) {
	for name, tc := range map[string]struct {
		data, field, code string
	}{
		"no state":         {`{"title": "t"}`, "/cards/0/data/state", "required"},
		"unknown state":    {`{"title": "t", "state": "paused"}`, "/cards/0/data/state", "invalid_value"},
		"unknown step":     {`{"title": "t", "state": "done", "steps": [{"title": "a", "state": "maybe"}]}`, "/cards/0/data/steps/0/state", "invalid_value"},
		"no steps":         {`{"title": "t", "state": "done", "steps": []}`, "/cards/0/data/steps", "too_few"},
		"link without url": {`{"title": "t", "state": "done", "link": {"label": "PR"}}`, "/cards/0/data/link/url", "required"},
		"ftp link":         {`{"title": "t", "state": "done", "link": {"label": "PR", "url": "ftp://e.test/x"}}`, "/cards/0/data/link/url", "invalid_url"},
		"escape in title":  {`{"title": "\u001b[2Jt", "state": "done"}`, "/cards/0/data/title", "control_character"},
		"bidi in step":     {`{"title": "t", "state": "done", "steps": [{"title": "a\u202eb", "state": "done"}]}`, "/cards/0/data/steps/0/title", "bidi_control"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Validate([]Card{status(tc.data)})
			var ke *kernel.Error
			if !errors.As(err, &ke) || ke.Code != "invalid_card" || len(ke.Fields) == 0 ||
				ke.Fields[0].Field != tc.field || ke.Fields[0].Code != tc.code {
				t.Fatalf("want %s at %s, got %v", tc.code, tc.field, err)
			}
		})
	}
}

// The states the Go check accepts are the spec's enums.
func TestStatusStatesMatchTheSpec(t *testing.T) {
	doc, err := apispec.Document()
	if err != nil {
		t.Fatal(err)
	}
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	enum := func(s map[string]any) []string {
		var out []string
		for _, v := range s["enum"].([]any) {
			out = append(out, v.(string))
		}
		return out
	}
	if got := enum(schemas["StatusCardV1State"].(map[string]any)); !slices.Equal(got, statusStates) {
		t.Errorf("card states: spec %v, Go %v", got, statusStates)
	}
	step := schemas["StatusCardV1Step"].(map[string]any)["properties"].(map[string]any)["state"].(map[string]any)
	if got := enum(step); !slices.Equal(got, statusStepStates) {
		t.Errorf("step states: spec %v, Go %v", got, statusStepStates)
	}
}
