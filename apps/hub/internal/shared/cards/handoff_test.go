package cards

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/apispec"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

func requestedHandoff() HandoffV1 {
	return HandoffV1{
		HandoffID: "hnd_1", State: "requested", What: "Add rate limiting to the export endpoint.", Repo: "github.com/acme/api",
		Requester: HandoffV1Actor{ID: "usr_1", Handle: "anna", DisplayName: "Anna"},
		Agent:     HandoffV1Actor{ID: "agt_2", Handle: "bob/agent", DisplayName: "Bob's agent"},
	}
}

func TestHandoffTextSaysWhereItStands(t *testing.T) {
	c, err := requestedHandoff().Card()
	if err != nil {
		t.Fatal(err)
	}
	want := "Handoff · requested · Anna (@anna) asks Bob's agent (@bob/agent)\n" +
		"  Add rate limiting to the export endpoint.\n" +
		"  Repo: github.com/acme/api"
	if got := Text(c); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}

	done := requestedHandoff()
	done.State, done.Mode, done.PRURL, done.Summary = "done", "work", "https://github.com/acme/api/pull/9", "Added a limiter."
	c, err = done.Card()
	if err != nil {
		t.Fatal(err)
	}
	want = "Handoff · done · Anna (@anna) asks Bob's agent (@bob/agent)\n" +
		"  Add rate limiting to the export endpoint.\n" +
		"  Repo: github.com/acme/api\n" +
		"  Accepted as work\n" +
		"  Pull request: https://github.com/acme/api/pull/9\n" +
		"  Added a limiter."
	if got := Text(c); got != want {
		t.Fatalf("done: got\n%s\nwant\n%s", got, want)
	}
}

func TestOnlyTheHubAttachesHandoffCards(t *testing.T) {
	c, err := requestedHandoff().Card()
	if err != nil {
		t.Fatal(err)
	}
	_, err = Validate([]Card{c})
	var ke *kernel.Error
	if !errors.As(err, &ke) || ke.Code != "card_type_reserved" {
		t.Fatalf("a client's handoff card: %v", err)
	}
	if _, err := ValidateHub([]Card{c}); err != nil {
		t.Fatalf("the hub's: %v", err)
	}
}

// A pull request that is not an http(s) URL stays off the card (the finish command must not fail on it).
func TestHandoffCardIsSanitizedForTheCheck(t *testing.T) {
	h := requestedHandoff()
	h.State = "done"
	h.PRURL = "javascript:alert(1)"
	h = h.Sanitized()
	if h.PRURL != "" {
		t.Fatalf("kept %q", h.PRURL)
	}
	h.PRURL = "https://github.com/acme/api/pull/9"
	if h.Sanitized().PRURL == "" {
		t.Fatal("dropped an https url")
	}
	h.What = "Line one\n\x1b[2Jline two  " + strings.Repeat("x", 400)
	h.Summary = "a\r\nb"
	got := h.Sanitized()
	if strings.ContainsAny(got.What, "\n\x1b") || utf8.RuneCountInString(got.What) > handoffMaxWhat || !strings.HasPrefix(got.What, "Line one [2Jline two xxx") {
		t.Fatalf("what: %q", got.What)
	}
	if got.Summary != "a b" {
		t.Fatalf("summary: %q", got.Summary)
	}
	c, err := got.Card()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateHub([]Card{c}); err != nil {
		t.Fatalf("a sanitized card is valid: %v", err)
	}
}

func TestInvalidHandoffCardsNameTheField(t *testing.T) {
	actors := `"requester":{"id":"u","handle":"u","display_name":"U"},"agent":{"id":"a","handle":"a/agent","display_name":"A"}`
	for name, tc := range map[string]struct{ data, field, code string }{
		"not a handoff id": {`{"handoff_id":"ask_1","state":"requested","what":"x",` + actors + `}`, "/cards/0/data/handoff_id", "invalid_value"},
		"unknown state":    {`{"handoff_id":"hnd_1","state":"paused","what":"x",` + actors + `}`, "/cards/0/data/state", "invalid_value"},
		"unknown mode":     {`{"handoff_id":"hnd_1","state":"accepted","mode":"read","what":"x",` + actors + `}`, "/cards/0/data/mode", "invalid_value"},
		"not a web url":    {`{"handoff_id":"hnd_1","state":"done","what":"x","pr_url":"javascript:alert(1)",` + actors + `}`, "/cards/0/data/pr_url", "invalid_url"},
		"no what":          {`{"handoff_id":"hnd_1","state":"requested",` + actors + `}`, "/cards/0/data/what", "required"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ValidateHub([]Card{card("handoff", tc.data)})
			var ke *kernel.Error
			if !errors.As(err, &ke) || ke.Code != "invalid_card" || len(ke.Fields) == 0 ||
				ke.Fields[0].Field != tc.field || ke.Fields[0].Code != tc.code {
				t.Fatalf("want %s at %s, got %v", tc.code, tc.field, err)
			}
		})
	}
}

func TestHandoffEnumsAndLimitsMatchTheSpec(t *testing.T) {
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
	if got := enum(prop("HandoffCardV1", "state")); !slices.Equal(got, handoffStates) {
		t.Errorf("states: spec %v, Go %v", got, handoffStates)
	}
	if got := enum(prop("HandoffCardV1", "mode")); !slices.Equal(got, handoffModes) {
		t.Errorf("modes: spec %v, Go %v", got, handoffModes)
	}
	for _, c := range []struct {
		schema, field string
		want          int
	}{
		{"HandoffCardV1", "what", handoffMaxWhat},
		{"HandoffCardV1", "repo", handoffMaxRepo},
		{"HandoffCardV1", "pr_url", handoffMaxPRURL},
		{"HandoffCardV1", "summary", handoffMaxSummary},
	} {
		if got := prop(c.schema, c.field)["maxLength"]; got != float64(c.want) {
			t.Errorf("%s.%s maxLength: spec %v, Go %d", c.schema, c.field, got, c.want)
		}
	}
}
