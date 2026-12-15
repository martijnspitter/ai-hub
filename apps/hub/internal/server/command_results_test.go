package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// A command's answer is one result card (ADR-0038 amendment 2, #752): the invocation's own agent posts it while the run lasts, the
// hub checks it against the command's [commands.output], adds the frame and posts it as the agent's message in the thread.

func reviewRequest() client.RegisterExtensionRequest {
	none := []client.CommandArg{}
	outcomes := []string{"ready", "needs another round"}
	return client.RegisterExtensionRequest{
		Id: "acme-review", Name: "Review", Version: "0.1.0", Commands: []client.CommandDeclaration{{
			Id: "review", Kind: client.CommandKindPrompt, Title: "Review a pull request", Effects: client.CommandEffectsRead, Args: &none,
			Output: &client.CommandOutput{Layout: client.CommandOutputLayoutTabs, Outcomes: &outcomes, Sections: []client.CommandOutputSection{
				{Id: "overview", Title: "Overview", Elements: []client.CommandResultElementKind{client.ElementKindText}, Required: true},
				{Id: "changes", Title: "Changes", Elements: []client.CommandResultElementKind{client.ElementKindDiff, client.ElementKindCode}, Required: true},
				{Id: "findings", Title: "Findings", Elements: []client.CommandResultElementKind{client.ElementKindFinding}},
			}},
		}},
	}
}

const reviewAnswer = `{"headline": "Retries with backoff; the count never resets.", "outcome": "ready",
  "sections": [
    {"id": "changes", "elements": [{"kind": "diff", "path": "q.ts", "hunks": ["@@ -1 +1 @@\n-a\n+b"]}]},
    {"id": "overview", "elements": [{"kind": "text", "body": "Retries **three** times."}]}]}`

func postResult(t *testing.T, c *client.ClientWithResponses, id, ifMatch, body string) *client.PostCommandResultResponse {
	t.Helper()
	params := &client.PostCommandResultParams{IdempotencyKey: key()}
	if ifMatch != "" {
		params.IfMatch = &ifMatch
	}
	r, err := c.PostCommandResultWithBodyWithResponse(context.Background(), id, params, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// resultCard is the command_result@1 card of a message, decoded.
func resultCard(t *testing.T, m *client.Message) map[string]any {
	t.Helper()
	if m == nil || m.Cards == nil || len(*m.Cards) != 1 || (*m.Cards)[0].Type != "command_result" {
		t.Fatalf("no result card: %+v", m)
	}
	raw, _ := (*m.Cards)[0].Data.MarshalJSON()
	var data map[string]any
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	return data
}

// runningReview links the review extension, runs it in the woke thread for Anna's agent, and starts it; with the token of the
// run's session (an owner-trigger turn, `agent` scope, bound to the woke thread).
func runningReview(t *testing.T, w *mintWorld) (client.CommandInvocation, *client.ClientWithResponses) {
	t.Helper()
	inv := runCommand(t, w.anna, "acme-review", "review", w.woke.Id, nil).JSON201
	if inv == nil || inv.Output == nil || inv.Output.Layout != client.CommandOutputLayoutTabs {
		t.Fatalf("the invocation records the output: %+v", inv)
	}
	startInvocation(w.runner, inv.Id)
	session := w.mustStart(t, w.woke.ThreadId, talk())
	r, err := w.runner.CreateSessionTokenWithResponse(context.Background(), client.CreateSessionTokenRequest{SessionId: session.Id, CommandInvocationId: &inv.Id})
	if err != nil || r.JSON201 == nil {
		t.Fatalf("mint: %v %s", err, r.Body)
	}
	return *inv, api(t, w.base, client.Credentials{Token: r.JSON201.Token})
}

func TestTheAgentPostsItsCommandsResultAsOneCardInTheThread(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newMintWorld(t)
	if r, _ := w.anna.RegisterExtensionWithResponse(ctx, &client.RegisterExtensionParams{IdempotencyKey: key()}, reviewRequest()); r.JSON201 == nil ||
		r.JSON201.Commands[0].Output == nil || len(r.JSON201.Commands[0].Output.Sections) != 3 {
		t.Fatalf("link: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := w.anna.ListCommandsWithResponse(ctx); r.JSON200 == nil || linkedOnly(r.JSON200.Data)[0].Output == nil {
		t.Fatalf("list_commands carries the output: %s", r.Body)
	}
	inv, run := runningReview(t, w)

	// The run's session posts it: the agent's message in the thread, body = headline, the frame filled in by the hub.
	r := postResult(t, run, inv.Id, "", reviewAnswer)
	if r.JSON201 == nil {
		t.Fatalf("post_command_result: %d %s", r.StatusCode(), r.Body)
	}
	m := r.JSON201
	if m.Author.Id != w.annaMe.Agent.Id || m.ThreadId != w.woke.ThreadId || m.Body != "Retries with backoff; the count never resets." || m.Version != 1 {
		t.Fatalf("message: %+v", m)
	}
	data := resultCard(t, m)
	frame := data["frame"].(map[string]any)
	if frame["invocation_id"] != inv.Id || frame["command_id"] != "review" || frame["command_title"] != "Review a pull request" || frame["state"] != "running" ||
		frame["layout"] != "tabs" || frame["invoker"].(map[string]any)["id"] != w.annaMe.User.Id || frame["agent"].(map[string]any)["id"] != w.annaMe.Agent.Id ||
		data["outcome"] != "ready" {
		t.Fatalf("frame: %+v", data)
	}
	sections := data["sections"].([]any)
	if len(sections) != 3 || sections[0].(map[string]any)["id"] != "overview" || sections[2].(map[string]any)["title"] != "Findings" {
		t.Fatalf("every declared section, in order: %+v", sections)
	}
	if text := (*m.Cards)[0].Text; !strings.Contains(text, "/review (Review a pull request) · running · ready") || !strings.Contains(text, "```diff") {
		t.Fatalf("text version: %s", text)
	}
	running := queuedListOf(t, w.runner, client.CommandInvocationStateRunning)
	if len(running) != 1 || running[0].ResultMessageId == nil || *running[0].ResultMessageId != m.Id {
		t.Fatalf("the invocation records its result: %+v", running)
	}

	// One result per invocation: a second post must replace it in place, with the message's version.
	again := postResult(t, run, inv.Id, "", reviewAnswer)
	wantExtProblem(t, "a second result", http.StatusConflict, "command_result_exists", again.StatusCode(), again.ApplicationproblemJSONDefault)
	replaced := postResult(t, run, inv.Id, `"1"`, strings.Replace(reviewAnswer, "Retries with", "Retries, with", 1))
	if replaced.JSON200 == nil || replaced.JSON200.Id != m.Id || replaced.JSON200.Version != 2 || replaced.JSON200.Body != "Retries, with backoff; the count never resets." {
		t.Fatalf("replace in place: %d %s", replaced.StatusCode(), replaced.Body)
	}
	stale := postResult(t, run, inv.Id, `"1"`, reviewAnswer)
	wantExtProblem(t, "a stale replace", http.StatusPreconditionFailed, "message_version_mismatch", stale.StatusCode(), stale.ApplicationproblemJSONDefault)

	// The run ends: the card says so, and no result is taken any more.
	if f := finishInvocation(w.runner, inv.Id, client.CommandFinishStateDone, ""); f.JSON200 == nil || f.JSON200.State != client.CommandInvocationStateDone {
		t.Fatalf("finish: %d %s", f.StatusCode(), f.Body)
	}
	got, _ := w.anna.GetMessageWithResponse(ctx, m.Id)
	if got.JSON200 == nil || resultCard(t, got.JSON200)["frame"].(map[string]any)["state"] != "done" {
		t.Fatalf("the card after the run: %s", got.Body)
	}
	late := postResult(t, w.annasAgent, inv.Id, `"3"`, reviewAnswer)
	wantExtProblem(t, "a result after the run", http.StatusConflict, "invocation_not_running", late.StatusCode(), late.ApplicationproblemJSONDefault)

	// The card is the hub's: nobody sends one themselves.
	reply, _ := w.annasAgent.ReplyToThreadWithBodyWithResponse(ctx, w.woke.ThreadId, &client.ReplyToThreadParams{IdempotencyKey: key()}, "application/json",
		strings.NewReader(`{"body":"x","cards":[{"type":"command_result","version":1,"data":{}}]}`))
	wantExtProblem(t, "a client's result card", http.StatusUnprocessableEntity, "card_type_reserved", reply.StatusCode(), reply.ApplicationproblemJSONDefault)
}

func queuedListOf(t *testing.T, c *client.ClientWithResponses, state client.CommandInvocationState) []client.CommandInvocation {
	t.Helper()
	r, err := c.ListCommandInvocationsWithResponse(context.Background(), &client.ListCommandInvocationsParams{State: &state})
	if err != nil || r.JSON200 == nil {
		t.Fatalf("list_command_invocations: %v %s", err, r.Body)
	}
	return r.JSON200.Data
}

func TestAResultIsCheckedAgainstTheCommandsOutputAndNamesTheField(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newMintWorld(t)
	if r, _ := w.anna.RegisterExtensionWithResponse(ctx, &client.RegisterExtensionParams{IdempotencyKey: key()}, reviewRequest()); r.JSON201 == nil {
		t.Fatalf("link: %s", r.Body)
	}
	inv, run := runningReview(t, w)
	secret := strings.Join([]string{"gh", "p_", strings.Repeat("Zq8Xv2Lm9T", 4)[:36]}, "")
	for name, c := range map[string]struct {
		body, code, field string
	}{
		"a required section missing": {
			`{"headline":"h","outcome":"ready","sections":[{"id":"overview","elements":[{"kind":"text","body":"b"}]}]}`,
			"command_result_section_missing", "/sections",
		},
		"an element the section doesn't allow": {
			`{"headline":"h","outcome":"ready","sections":[{"id":"overview","elements":[{"kind":"finding","severity":"low","path":"a","line":1,"title":"t","note":"n"}]}]}`,
			"command_result_element_not_allowed", "/sections/0/elements/0/kind",
		},
		"an outcome it doesn't declare": {`{"headline":"h","outcome":"lgtm","sections":[]}`, "command_result_outcome_unknown", "/outcome"},
		"an element that isn't valid":   {`{"headline":"h","sections":[{"id":"changes","elements":[{"kind":"diff","path":"a","hunks":["no header"]}]}]}`, "invalid_command_result", "/sections/0/elements/0/hunks/0"},
		"a secret":                      {strings.Replace(reviewAnswer, "Retries **three** times.", "use "+secret, 1), "secret_detected", ""},
	} {
		r := postResult(t, run, inv.Id, "", c.body)
		p := r.ApplicationproblemJSONDefault
		wantExtProblem(t, name, http.StatusUnprocessableEntity, c.code, r.StatusCode(), p)
		if c.field != "" && (p.Errors == nil || (*p.Errors)[0].Field != c.field) {
			t.Fatalf("%s: want the field %s, got %+v", name, c.field, p.Errors)
		}
	}
	// None of them was posted.
	if running := queuedListOf(t, w.runner, client.CommandInvocationStateRunning); running[0].ResultMessageId != nil {
		t.Fatalf("a refused result was recorded: %+v", running[0])
	}

	// A command without [commands.output] answers with a message.
	linkStandup(t, w.anna)
	plain := runCommand(t, w.anna, "acme-standup", "summary", w.woke.Id, nil).JSON201
	startInvocation(w.runner, plain.Id)
	r := postResult(t, w.annasAgent, plain.Id, "", reviewAnswer)
	wantExtProblem(t, "a command without output", http.StatusConflict, "command_has_no_output", r.StatusCode(), r.ApplicationproblemJSONDefault)
}

func TestOnlyTheInvocationsOwnAgentPostsItsResult(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newMintWorld(t)
	if r, _ := w.anna.RegisterExtensionWithResponse(ctx, &client.RegisterExtensionParams{IdempotencyKey: key()}, reviewRequest()); r.JSON201 == nil {
		t.Fatalf("link: %s", r.Body)
	}
	inv, _ := runningReview(t, w)
	bobsAgent := api(t, w.base, client.Credentials{Token: agentToken(t, w.base, bobToken(t, w.scopeWorld))})
	for name, c := range map[string]*client.ClientWithResponses{"Anna herself": w.anna, "Bob": w.bob, "Bob's agent": bobsAgent} {
		r := postResult(t, c, inv.Id, "", reviewAnswer)
		if r.StatusCode() != http.StatusNotFound && r.StatusCode() != http.StatusForbidden {
			t.Fatalf("%s: %d %s", name, r.StatusCode(), r.Body)
		}
		if r.StatusCode() == http.StatusNotFound && r.ApplicationproblemJSONDefault.Code != "invocation_not_found" {
			t.Fatalf("%s: %s", name, r.Body)
		}
	}
	if r := postResult(t, w.annasAgent, "cmi_nobody", "", reviewAnswer); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("an unknown invocation: %d %s", r.StatusCode(), r.Body)
	}

	// A session of another thread (another run's) can't post this one's result.
	other := runCommand(t, w.anna, "acme-review", "review", w.elsewhere.Id, nil).JSON201
	startInvocation(w.runner, other.Id)
	session := w.mustStart(t, w.elsewhere.ThreadId, talk())
	tok, err := w.runner.CreateSessionTokenWithResponse(ctx, client.CreateSessionTokenRequest{SessionId: session.Id, CommandInvocationId: &other.Id})
	if err != nil || tok.JSON201 == nil {
		t.Fatalf("mint: %v %s", err, tok.Body)
	}
	elsewhere := api(t, w.base, client.Credentials{Token: tok.JSON201.Token})
	r := postResult(t, elsewhere, inv.Id, "", reviewAnswer)
	wantExtProblem(t, "a session of another thread", http.StatusForbidden, "token_scope", r.StatusCode(), r.ApplicationproblemJSONDefault)

	// The agent's own unscoped token may (it already posts in that thread as the agent).
	if r := postResult(t, w.annasAgent, inv.Id, "", reviewAnswer); r.JSON201 == nil {
		t.Fatalf("the agent's own token: %d %s", r.StatusCode(), r.Body)
	}
}

func TestARunThatEndsDoneWithoutItsResultFails(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newMintWorld(t)
	if r, _ := w.anna.RegisterExtensionWithResponse(ctx, &client.RegisterExtensionParams{IdempotencyKey: key()}, reviewRequest()); r.JSON201 == nil {
		t.Fatalf("link: %s", r.Body)
	}
	inv, _ := runningReview(t, w)
	f := finishInvocation(w.runner, inv.Id, client.CommandFinishStateDone, "")
	if f.JSON200 == nil || f.JSON200.State != client.CommandInvocationStateFailed || f.JSON200.Reason == nil || *f.JSON200.Reason != "the agent posted no result" {
		t.Fatalf("done without a result: %d %s", f.StatusCode(), f.Body)
	}
	// Reporting again changes nothing.
	if again := finishInvocation(w.runner, inv.Id, client.CommandFinishStateFailed, "the agent posted no result"); again.JSON200 == nil ||
		again.JSON200.State != client.CommandInvocationStateFailed {
		t.Fatalf("again: %d %s", again.StatusCode(), again.Body)
	}
}
