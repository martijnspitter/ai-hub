package cards

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/apispec"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

func openApproval() ApprovalV1 {
	deadline := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	return ApprovalV1{
		AskID: "ask_1", Kind: "approve", State: "open", Consequence: "Merges #42 into main and deploys it.",
		AskedBy:   ApprovalV1Actor{ID: "agt_1", Handle: "anna/agent", DisplayName: "Anna's agent"},
		AskedFor:  []ApprovalV1Actor{{ID: "usr_1", Handle: "anna", DisplayName: "Anna"}},
		Options:   []ApprovalV1Option{{Answer: "approve", Confirm: true}, {Answer: "deny"}},
		ExpiresAt: &deadline,
	}
}

func mustCard(t *testing.T, a ApprovalV1) Card {
	t.Helper()
	c, err := a.Card()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestApprovalTextNamesTheAnswerCommand(t *testing.T) {
	want := "Approval · open · Anna's agent (@anna/agent) asks Anna (@anna)\n" +
		"  Anna's agent says: Merges #42 into main and deploys it.\n" +
		"  Options: Approve (can't be undone) · Deny\n" +
		"  Expires 2026-12-02T10:00:00Z\n" +
		"  Answer with: hub ask answer ask_1 approve|deny"
	if got := Text(mustCard(t, openApproval())); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}

	answered := openApproval()
	at := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	answered.State, answered.Answer, answered.AnsweredAt = "answered", "approve", &at
	answered.AnsweredBy = &answered.AskedFor[0]
	want = "Approval · answered · Anna's agent (@anna/agent) asks Anna (@anna)\n" +
		"  Anna's agent says: Merges #42 into main and deploys it.\n" +
		"  Approved by Anna (@anna) at 2026-12-02T09:00:00Z"
	if got := Text(mustCard(t, answered)); got != want {
		t.Fatalf("answered: got\n%s\nwant\n%s", got, want)
	}

	choice := openApproval()
	choice.Kind, choice.Consequence, choice.ExpiresAt = "choice", "", nil
	choice.Options = []ApprovalV1Option{{Answer: "Postgres"}, {Answer: "SQLite 3"}}
	want = "Approval · open · Anna's agent (@anna/agent) asks Anna (@anna)\n" +
		"  Options: “Postgres” · “SQLite 3”\n" +
		"  Answer with: hub ask answer ask_1 Postgres|\"SQLite 3\""
	if got := Text(mustCard(t, choice)); got != want {
		t.Fatalf("choice: got\n%s\nwant\n%s", got, want)
	}

	wake := openApproval()
	wake.Kind, wake.State, wake.Consequence = "wake", "expired", "Anna's agent wakes up in talk mode (read-only)."
	want = "Approval · expired · Anna's agent (@anna/agent) asks Anna (@anna)\n" +
		"  What happens: Anna's agent wakes up in talk mode (read-only).\n" +
		"  Expired without an answer"
	if got := Text(mustCard(t, wake)); got != want {
		t.Fatalf("wake: got\n%s\nwant\n%s", got, want)
	}
}

func TestOnlyTheHubAttachesApprovalCards(t *testing.T) {
	c := mustCard(t, openApproval())
	_, err := Validate([]Card{c})
	var ke *kernel.Error
	if !errors.As(err, &ke) || ke.Code != "card_type_reserved" || ke.Kind != kernel.KindInvalid {
		t.Fatalf("a client's approval card: %v", err)
	}
	if _, err := ValidateHub([]Card{c}); err != nil {
		t.Fatalf("the hub's: %v", err)
	}
	if !HubOnly("approval@1") || HubOnly("facts@1") {
		t.Fatal("HubOnly")
	}
}

func TestInvalidApprovalCardsNameTheField(t *testing.T) {
	for name, tc := range map[string]struct {
		data, field, code string
	}{
		"not an ask id":   {`{"ask_id":"msg_1","kind":"approve","state":"open","asked_by":{"id":"a","handle":"a","display_name":"A"},"asked_for":[{"id":"u","handle":"u","display_name":"U"}],"options":[{"answer":"approve"},{"answer":"deny"}]}`, "/cards/0/data/ask_id", "invalid_value"},
		"unknown state":   {`{"ask_id":"ask_1","kind":"approve","state":"cancelled","asked_by":{"id":"a","handle":"a","display_name":"A"},"asked_for":[{"id":"u","handle":"u","display_name":"U"}],"options":[{"answer":"approve"},{"answer":"deny"}]}`, "/cards/0/data/state", "invalid_value"},
		"five options":    {`{"ask_id":"ask_1","kind":"choice","state":"open","asked_by":{"id":"a","handle":"a","display_name":"A"},"asked_for":[{"id":"u","handle":"u","display_name":"U"}],"options":[{"answer":"a"},{"answer":"b"},{"answer":"c"},{"answer":"d"},{"answer":"e"}]}`, "/cards/0/data/options", "too_many"},
		"bad date":        {`{"ask_id":"ask_1","kind":"approve","state":"open","asked_by":{"id":"a","handle":"a","display_name":"A"},"asked_for":[{"id":"u","handle":"u","display_name":"U"}],"options":[{"answer":"approve"},{"answer":"deny"}],"expires_at":"tomorrow"}`, "/cards/0/data/expires_at", "invalid_date_time"},
		"confirm string":  {`{"ask_id":"ask_1","kind":"approve","state":"open","asked_by":{"id":"a","handle":"a","display_name":"A"},"asked_for":[{"id":"u","handle":"u","display_name":"U"}],"options":[{"answer":"approve","confirm":"yes"},{"answer":"deny"}]}`, "/cards/0/data/options/0/confirm", "wrong_type"},
		"escape in label": {`{"ask_id":"ask_1","kind":"approve","state":"open","consequence":"\u001b[2J","asked_by":{"id":"a","handle":"a","display_name":"A"},"asked_for":[{"id":"u","handle":"u","display_name":"U"}],"options":[{"answer":"approve"},{"answer":"deny"}]}`, "/cards/0/data/consequence", "control_character"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ValidateHub([]Card{card("approval", tc.data)})
			var ke *kernel.Error
			if !errors.As(err, &ke) || ke.Code != "invalid_card" || len(ke.Fields) == 0 ||
				ke.Fields[0].Field != tc.field || ke.Fields[0].Code != tc.code {
				t.Fatalf("want %s at %s, got %v", tc.code, tc.field, err)
			}
		})
	}
}

// The kinds, states and limits the Go check uses are the spec's.
func TestApprovalEnumsAndLimitsMatchTheSpec(t *testing.T) {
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
	if got := enum(prop("ApprovalCardV1", "kind")); !slices.Equal(got, approvalKinds) {
		t.Errorf("kinds: spec %v, Go %v", got, approvalKinds)
	}
	if got := enum(prop("ApprovalCardV1", "state")); !slices.Equal(got, approvalStates) {
		t.Errorf("states: spec %v, Go %v", got, approvalStates)
	}
	for _, c := range []struct {
		schema, field, limit string
		want                 int
	}{
		{"ApprovalCardV1", "ask_id", "maxLength", approvalMaxAskID},
		{"ApprovalCardV1", "consequence", "maxLength", ApprovalMaxConsequence},
		{"ApprovalCardV1", "asked_for", "maxItems", approvalMaxAskedFor},
		{"ApprovalCardV1", "options", "minItems", approvalMinOptions},
		{"ApprovalCardV1", "options", "maxItems", ApprovalMaxOptions},
		{"ApprovalCardV1", "answer", "maxLength", approvalMaxAnswer},
		{"ApprovalCardV1Actor", "handle", "maxLength", approvalMaxHandle},
		{"ApprovalCardV1Actor", "display_name", "maxLength", approvalMaxName},
		{"ApprovalCardV1Option", "answer", "maxLength", approvalMaxAnswer},
		{"CreateAskRequest", "consequence", "maxLength", ApprovalMaxConsequence},
	} {
		if got := prop(c.schema, c.field)[c.limit]; got != float64(c.want) {
			t.Errorf("%s.%s %s: spec %v, Go %d", c.schema, c.field, c.limit, got, c.want)
		}
	}
}
