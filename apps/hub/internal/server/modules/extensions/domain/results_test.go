package domain

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/extmanifest"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

var reviewOutput = &Output{
	Layout:   "tabs",
	Outcomes: []string{"ready", "ready after small fixes", "needs another round"},
	Sections: []extmanifest.OutputSection{
		{ID: "overview", Title: "Overview", Elements: []string{"text", "facts"}, Required: true},
		{ID: "changes", Title: "Changes", Elements: []string{"diff", "code"}, Required: true},
		{ID: "findings", Title: "Findings", Elements: []string{"finding"}},
	},
}

func running() Invocation {
	return Invocation{ID: "cmi_1", AgentID: "agt_anna", ThreadID: "msg_t", State: StateRunning, Output: reviewOutput}
}

func answerOf(t *testing.T, raw string) cards.CommandResultAnswer {
	t.Helper()
	a, err := cards.ParseCommandResultAnswer([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

const goodAnswer = `{"headline":"Retries with backoff","outcome":"ready after small fixes","sections":[
  {"id":"changes","elements":[{"kind":"diff","path":"q.ts","hunks":["@@ -1 +1 @@\n-a\n+b"]}]},
  {"id":"overview","elements":[{"kind":"text","body":"Retries three times."}]}]}`

var hubFrame = cards.CommandResultV1Frame{
	InvocationID: "cmi_1", ExtensionID: "acme-review", CommandID: "review", CommandTitle: "Review a pull request",
	Invoker: cards.ApprovalV1Actor{ID: "usr_anna", Handle: "anna", DisplayName: "Anna"},
	Agent:   cards.ApprovalV1Actor{ID: "agt_anna", Handle: "anna/agent", DisplayName: "Anna's agent"},
	// The hub sets the state and the layout from its record, whatever the caller put here.
	State: "done", Layout: "columns", AnsweredAt: time.Date(2026, 12, 15, 17, 20, 0, 0, time.UTC),
}

func TestAResultHoldsEveryDeclaredSectionInOrder(t *testing.T) {
	got, err := PostResult(running(), ResultPost{Answer: answerOf(t, goodAnswer), Frame: hubFrame, MessageID: "msg_r"})
	if err != nil {
		t.Fatal(err)
	}
	if got.MessageID != "msg_r" || got.Replaced || got.Event != (CommandResultPosted{
		InvocationID: "cmi_1", AgentID: "agt_anna", ThreadID: "msg_t", MessageID: "msg_r", Outcome: "ready after small fixes",
	}) {
		t.Fatalf("got %+v", got)
	}
	var r cards.CommandResultV1
	if err := json.Unmarshal(got.Card.Data, &r); err != nil {
		t.Fatal(err)
	}
	ids := []string{}
	for _, s := range r.Sections {
		ids = append(ids, s.ID+":"+s.Title)
	}
	if strings.Join(ids, ",") != "overview:Overview,changes:Changes,findings:Findings" || len(r.Sections[2].Elements) != 0 {
		t.Fatalf("sections: %v %+v", ids, r.Sections)
	}
	if r.Frame.State != "running" || r.Frame.Layout != "tabs" || r.Headline != "Retries with backoff" {
		t.Fatalf("frame: %+v", r)
	}
	if _, err := cards.ValidateHub([]cards.Card{got.Card}); err != nil {
		t.Fatalf("the card is valid: %v", err)
	}
}

// field returns the code and the first field error of a refusal.
func field(t *testing.T, err error) (string, kernel.FieldError) {
	t.Helper()
	var ke *kernel.Error
	if !errors.As(err, &ke) || ke.Kind != kernel.KindInvalid || len(ke.Fields) == 0 {
		t.Fatalf("want a 422 naming the field, got %v", err)
	}
	return ke.Code, ke.Fields[0]
}

func TestAResultIsCheckedAgainstTheDeclaredOutput(t *testing.T) {
	for name, tc := range map[string]struct{ answer, code, field string }{
		"missing required section": {
			`{"headline":"h","outcome":"ready","sections":[{"id":"overview","elements":[{"kind":"text","body":"b"}]}]}`,
			"command_result_section_missing", "/sections",
		},
		"required section empty": {
			`{"headline":"h","outcome":"ready","sections":[{"id":"overview","elements":[{"kind":"text","body":"b"}]},{"id":"changes","elements":[]}]}`,
			"command_result_section_missing", "/sections",
		},
		"element not allowed": {
			`{"headline":"h","outcome":"ready","sections":[{"id":"overview","elements":[{"kind":"text","body":"b"},{"kind":"diagram","source":"graph TD","caption":"c"}]}]}`,
			"command_result_element_not_allowed", "/sections/0/elements/1/kind",
		},
		"unknown section": {
			`{"headline":"h","outcome":"ready","sections":[{"id":"verdict","elements":[]}]}`,
			"command_result_section_unknown", "/sections/0/id",
		},
		"section twice": {
			`{"headline":"h","outcome":"ready","sections":[{"id":"findings","elements":[]},{"id":"findings","elements":[]}]}`,
			"command_result_section_unknown", "/sections/1/id",
		},
		"unknown outcome": {`{"headline":"h","outcome":"lgtm","sections":[]}`, "command_result_outcome_unknown", "/outcome"},
		"missing outcome": {`{"headline":"h","sections":[]}`, "command_result_outcome_missing", "/outcome"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := PostResult(running(), ResultPost{Answer: answerOf(t, tc.answer), Frame: hubFrame, MessageID: "msg_r"})
			code, f := field(t, err)
			if code != tc.code || f.Field != tc.field {
				t.Fatalf("want %s at %s, got %s %+v", tc.code, tc.field, code, f)
			}
		})
	}
	// A command without outcomes takes none.
	inv := running()
	inv.Output = &Output{Layout: "columns", Sections: []extmanifest.OutputSection{{ID: "today", Title: "Today", Elements: []string{"list"}}}}
	_, err := PostResult(inv, ResultPost{Answer: answerOf(t, `{"headline":"h","outcome":"ready","sections":[]}`), Frame: hubFrame})
	if code, _ := field(t, err); code != "command_result_outcome_unknown" {
		t.Fatalf("got %v", err)
	}
	if _, err := PostResult(inv, ResultPost{Answer: answerOf(t, `{"headline":"h","sections":[]}`), Frame: hubFrame}); err != nil {
		t.Fatalf("no required section, no outcome: %v", err)
	}
}

func TestAResultOverSixtyFourKiBIsRefused(t *testing.T) {
	text := `{"kind":"text","body":"` + strings.Repeat("x", 9000) + `"}`
	raw := `{"headline":"h","outcome":"ready","sections":[{"id":"overview","elements":[` + strings.TrimSuffix(strings.Repeat(text+",", 8), ",") +
		`]},{"id":"changes","elements":[{"kind":"code","path":"a","code":"x"}]}]}`
	_, err := PostResult(running(), ResultPost{Answer: answerOf(t, raw), Frame: hubFrame})
	if code, f := field(t, err); code != "command_result_too_large" || f.Field != "/sections" {
		t.Fatalf("got %s %+v", code, f)
	}
}

func TestOneResultPerRunningInvocationInItsThread(t *testing.T) {
	post := func(inv Invocation, replace bool) (PostedResult, error) {
		return PostResult(inv, ResultPost{Answer: answerOf(t, goodAnswer), Frame: hubFrame, Replace: replace, MessageID: "msg_new"})
	}
	for name, tc := range map[string]struct {
		edit func(*Invocation)
		code string
	}{
		"queued":      {func(i *Invocation) { i.State = StateQueued }, "invocation_not_running"},
		"done":        {func(i *Invocation) { i.State = StateDone }, "invocation_not_running"},
		"no thread":   {func(i *Invocation) { i.ThreadID = "" }, "invocation_has_no_thread"},
		"no output":   {func(i *Invocation) { i.Output = nil }, "command_has_no_output"},
		"second post": {func(i *Invocation) { i.ResultMessageID = "msg_r" }, "command_result_exists"},
	} {
		t.Run(name, func(t *testing.T) {
			inv := running()
			tc.edit(&inv)
			var ke *kernel.Error
			if _, err := post(inv, false); !errors.As(err, &ke) || ke.Code != tc.code {
				t.Fatalf("want %s, got %v", tc.code, err)
			}
		})
	}
	// Replacing keeps the message: it is edited in place.
	inv := running()
	inv.ResultMessageID = "msg_r"
	got, err := post(inv, true)
	if err != nil || !got.Replaced || got.MessageID != "msg_r" || !got.Event.Replaced || got.Event.MessageID != "msg_r" {
		t.Fatalf("replace: %+v %v", got, err)
	}
	// If-Match with nothing to replace posts the first result.
	if got, err := post(running(), true); err != nil || got.Replaced || got.MessageID != "msg_new" {
		t.Fatalf("first with If-Match: %+v %v", got, err)
	}
}

func TestDoneWithoutAResultIsFailedWhenOutputIsDeclared(t *testing.T) {
	finish := func(inv Invocation) func(state) ([]kernel.Event, error) {
		return func(state) ([]kernel.Event, error) { return Finish(inv, "", StateDone, "") }
	}
	kerneltest.Given(t, state{}, none).When(finish(running())).Then(CommandFinished{
		InvocationID: "cmi_1", AgentID: "agt_anna", State: StateFailed, Reason: ReasonNoResult, ThreadID: "msg_t",
	})
	answered := running()
	answered.ResultMessageID = "msg_r"
	kerneltest.Given(t, state{}, none).When(finish(answered)).Then(CommandFinished{InvocationID: "cmi_1", AgentID: "agt_anna", State: StateDone, ThreadID: "msg_t"})
	plain := running()
	plain.Output = nil // a command without [commands.output] answers with a message, as before
	kerneltest.Given(t, state{}, none).When(finish(plain)).Then(CommandFinished{InvocationID: "cmi_1", AgentID: "agt_anna", State: StateDone, ThreadID: "msg_t"})
	// A retry of an ended run changes nothing.
	failed := running()
	failed.State = StateFailed
	kerneltest.Given(t, state{}, none).When(func(state) ([]kernel.Event, error) { return Finish(failed, "", StateFailed, "x") }).Then()
}

func TestTheCardFollowsTheInvocationsEnd(t *testing.T) {
	posted, err := PostResult(running(), ResultPost{Answer: answerOf(t, goodAnswer), Frame: hubFrame, MessageID: "msg_r"})
	if err != nil {
		t.Fatal(err)
	}
	done, ok, err := FinishedCard(posted.Card, StateDone, "ignored when done")
	if err != nil || !ok || !strings.Contains(string(done.Data), `"state":"done"`) || strings.Contains(string(done.Data), "ignored") {
		t.Fatalf("done: %s %v %v", done.Data, ok, err)
	}
	if _, ok, _ := FinishedCard(done, StateDone, ""); ok {
		t.Fatal("no change, no update")
	}
	failed, ok, _ := FinishedCard(posted.Card, StateFailed, "the turn failed")
	if !ok || !strings.Contains(string(failed.Data), `"reason":"the turn failed"`) {
		t.Fatalf("failed: %s", failed.Data)
	}
	if _, ok, _ := FinishedCard(cards.Card{Type: "facts", Version: 1}, StateDone, ""); ok {
		t.Fatal("another card")
	}
}

func TestInvokeRecordsTheDeclaredOutput(t *testing.T) {
	cmd := &Command{ID: "review", Kind: "prompt", Title: "Review", Effects: "read", Output: reviewOutput}
	kerneltest.Given(t, state{}, none).When(run(cmd, Run{InvocationID: "cmi_1", UserID: "usr_anna", ExtensionID: "acme-review", AgentID: "agt_anna", InvokerID: "usr_anna", OwnerTurn: true})).
		Then(CommandInvoked{
			InvocationID: "cmi_1", UserID: "usr_anna", ExtensionID: "acme-review", CommandID: "review", Kind: "prompt", Effects: "read",
			AgentID: "agt_anna", InvokerID: "usr_anna", Args: map[string]string{}, Output: reviewOutput,
		})
}
