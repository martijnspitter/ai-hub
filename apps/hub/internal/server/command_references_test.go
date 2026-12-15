package server_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// A command's `reference` argument (#732): the hub resolves it against the thread's pull requests and issues when the invocation
// is recorded, and the invocation carries the item to the daemon that runs it.

func referenceOf(t *testing.T, inv *client.CommandInvocation, arg string) client.CommandReference {
	t.Helper()
	if inv == nil || inv.References == nil {
		t.Fatalf("no references in %+v", inv)
	}
	ref, ok := (*inv.References)[arg]
	if !ok {
		t.Fatalf("no reference %s in %+v", arg, *inv.References)
	}
	return ref
}

func TestAReferenceArgumentIsResolvedAgainstTheThreadsReferences(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	thread := w.woke.Id

	// The thread links a pull request (a link@1 card: its title and state) and mentions an issue.
	card := cardInput(t, "link", 1, `{"kind":"pull_request","title":"Fix login","url":"https://github.com/acme/web-app/pull/812","state":"open","repo":"acme/web-app","number":812}`)
	linked, err := w.annasAgent.ReplyToThreadWithResponse(ctx, thread, &client.ReplyToThreadParams{IdempotencyKey: key()},
		client.ReplyToThreadRequest{Body: "Opened the fix.", Cards: &[]client.CardInput{card}})
	if err != nil || linked.JSON201 == nil {
		t.Fatalf("reply with a link card: %v %s", err, linked.Body)
	}
	reply(t, w.bob, thread, "It is about acme/web-app#77 as well.")

	// However it is written, the thread's pull request comes with what the hub knows of it; args holds its short form.
	for _, typed := range []string{"acme/web-app#812", "#812", "https://github.com/acme/web-app/pull/812"} {
		r := runCommand(t, w.anna, "hub", "review", thread, map[string]string{"pr": typed})
		ref := referenceOf(t, r.JSON201, "pr")
		if !ref.InThread || ref.Kind != "pull_request" || ref.Label != "acme/web-app#812" || ref.Title == nil || *ref.Title != "Fix login" ||
			ref.State != "open" || ref.Url != "https://github.com/acme/web-app/pull/812" || r.JSON201.Args["pr"] != "acme/web-app#812" {
			t.Fatalf("%s: %d %s", typed, r.StatusCode(), r.Body)
		}
	}

	// One the thread doesn't reference is taken as typed, with state unknown; so is one of a thread a channel run starts (#769).
	for name, r := range map[string]*client.RunCommandResponse{
		"in the thread":   runCommand(t, w.anna, "hub", "review", thread, map[string]string{"pr": "acme/api#5"}),
		"in a new thread": startCommand(t, w.anna, "hub", "review", "dev", "", map[string]string{"pr": "acme/api#5"}),
	} {
		if ref := referenceOf(t, r.JSON201, "pr"); ref.InThread || ref.State != "unknown" || ref.Kind != "either" || ref.Title != nil || ref.Label != "acme/api#5" {
			t.Fatalf("%s: %s", name, r.Body)
		}
	}

	// A mention says neither pull request nor issue, so a pull request argument takes it; a URL that says issue is refused on its field.
	if ref := referenceOf(t, runCommand(t, w.anna, "hub", "ci", thread, map[string]string{"pr": "#77"}).JSON201, "pr"); !ref.InThread || ref.State != "unknown" {
		t.Fatalf("the mentioned #77: %+v", ref)
	}
	issue := runCommand(t, w.anna, "hub", "review", thread, map[string]string{"pr": "https://github.com/acme/web-app/issues/77"})
	wantExtProblem(t, "an issue for a pull request", http.StatusUnprocessableEntity, "invalid_argument", issue.StatusCode(), issue.ApplicationproblemJSONDefault)
	if p := issue.ApplicationproblemJSONDefault; p == nil || p.Errors == nil || len(*p.Errors) != 1 || (*p.Errors)[0].Field != "/args/pr" {
		t.Fatalf("the refusal names the argument: %s", issue.Body)
	}
	// No repo to put a bare number in, in a new thread of a channel that has none; the channel's repo is the one it takes (#769).
	bare := startCommand(t, w.anna, "hub", "review", "dev", "", map[string]string{"pr": "#812"})
	wantExtProblem(t, "a bare number in a channel with no repo", http.StatusUnprocessableEntity, "invalid_argument", bare.StatusCode(), bare.ApplicationproblemJSONDefault)

	// The daemon of Anna's agent gets the item with the invocation, in the list and when it takes it.
	queued := queuedFor(t, w.annasAgent)
	if len(queued) == 0 || queued[0].References == nil {
		t.Fatalf("list_command_invocations: %+v", queued)
	}
	s := startInvocation(w.annasAgent, queued[0].Id)
	if ref := referenceOf(t, s.JSON200, "pr"); ref.Label != "acme/web-app#812" || ref.State != "open" {
		t.Fatalf("start_command_invocation: %s", s.Body)
	}

	// The thread's references are read as the invoker: Carol can't read Anna and Bob's conversation, so it is not found, as before.
	hidden := runCommand(t, w.carol, "hub", "review", w.annaBobRoot.Id, map[string]string{"pr": "#812"})
	wantExtProblem(t, "a thread Carol can't read", http.StatusNotFound, "thread_not_found", hidden.StatusCode(), hidden.ApplicationproblemJSONDefault)
}
