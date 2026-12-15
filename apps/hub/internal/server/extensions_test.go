package server_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Extensions and prompt commands (ADR-0038, #430): the catalog a person links from their machine, and the queued invocation of
// one of its commands for an agent.

func standupRequest() client.RegisterExtensionRequest {
	args := []client.CommandArg{
		{Id: "since", Title: "Since", Type: client.CommandArgTypeChoice, Options: &[]string{"yesterday", "monday"}, Default: ptr("yesterday")},
		{Id: "note", Title: "Note", Type: client.CommandArgTypeString},
	}
	nowrite := []client.CommandArg{}
	return client.RegisterExtensionRequest{
		Id: "acme-standup", Name: "Standup", Version: "0.1.0", Commands: []client.CommandDeclaration{
			{Id: "standup", Kind: client.CommandKindPrompt, Title: "Write my standup", Effects: client.CommandEffectsWrite, Args: &args},
			{Id: "summary", Kind: client.CommandKindPrompt, Title: "Summarise the thread", Effects: client.CommandEffectsRead, Args: &nowrite},
		},
	}
}

func linkStandup(t *testing.T, c *client.ClientWithResponses) {
	t.Helper()
	r, err := c.RegisterExtensionWithResponse(context.Background(), &client.RegisterExtensionParams{IdempotencyKey: key()}, standupRequest())
	if err != nil || r.JSON201 == nil {
		t.Fatalf("register_extension: %v %d %s", err, r.StatusCode(), r.Body)
	}
}

func runCommand(t *testing.T, c *client.ClientWithResponses, ext, cmd, thread string, args map[string]string) *client.RunCommandResponse {
	t.Helper()
	body := client.RunCommandRequest{Args: &args}
	if thread != "" {
		body.Thread = &thread
	}
	r, err := c.RunCommandWithResponse(context.Background(), ext, cmd, &client.RunCommandParams{IdempotencyKey: key()}, body)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// linkedOnly leaves out the hub's own commands (ADR-0038 amendment 1), which every member has: what a person linked.
func linkedOnly(cmds []client.Command) []client.Command {
	var out []client.Command
	for _, c := range cmds {
		if c.Source == client.CommandSourceLinked {
			out = append(out, c)
		}
	}
	return out
}

func wantExtProblem(t *testing.T, what string, status int, code string, got int, p *client.Problem) {
	t.Helper()
	if got != status || p == nil || p.Code != code || p.Hint == nil || *p.Hint == "" {
		t.Fatalf("%s: want %d %s with a hint, got %d %+v", what, status, code, got, p)
	}
}

func TestLinkingAnExtensionIsPersonalAndReplacesTheCatalog(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)

	linkStandup(t, w.anna)
	list, _ := w.anna.ListCommandsWithResponse(ctx)
	if list.JSON200 == nil || len(linkedOnly(list.JSON200.Data)) != 2 || linkedOnly(list.JSON200.Data)[0].Id != "standup" ||
		linkedOnly(list.JSON200.Data)[0].ExtensionName != "Standup" || linkedOnly(list.JSON200.Data)[0].Prompt != nil {
		t.Fatalf("list_commands: %d %s", list.StatusCode(), list.Body)
	}
	// Her agent lists them too (the owner's catalog); nobody else sees a thing.
	if r, _ := w.annasAgent.ListCommandsWithResponse(ctx); r.JSON200 == nil || len(linkedOnly(r.JSON200.Data)) != 2 {
		t.Fatalf("the agent's list_commands: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := w.annasAgent.ListExtensionsWithResponse(ctx); r.JSON200 == nil || len(r.JSON200.Data) != 1 || len(r.JSON200.Data[0].Commands) != 2 {
		t.Fatalf("the agent's list_extensions: %d %s", r.StatusCode(), r.Body)
	}
	for name, c := range map[string]*client.ClientWithResponses{"bob": w.bob, "carol": w.carol} {
		if r, _ := c.ListCommandsWithResponse(ctx); r.JSON200 == nil || len(linkedOnly(r.JSON200.Data)) != 0 {
			t.Fatalf("%s sees Anna's commands: %d %s", name, r.StatusCode(), r.Body)
		}
	}

	// Linking again replaces the catalog.
	again := standupRequest()
	again.Version = "0.2.0"
	again.Commands = again.Commands[:1]
	if r, _ := w.anna.RegisterExtensionWithResponse(ctx, &client.RegisterExtensionParams{IdempotencyKey: key()}, again); r.JSON201 == nil || len(r.JSON201.Commands) != 1 || r.JSON201.Version != "0.2.0" {
		t.Fatalf("link again: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := w.anna.ListCommandsWithResponse(ctx); len(linkedOnly(r.JSON200.Data)) != 1 {
		t.Fatalf("the catalog was not replaced: %s", r.Body)
	}

	// The hub checks the manifest rules itself.
	bad := standupRequest()
	bad.Commands[0].Effects = "sometimes"
	r, _ := w.anna.RegisterExtensionWithResponse(ctx, &client.RegisterExtensionParams{IdempotencyKey: key()}, bad)
	wantExtProblem(t, "a bad catalog", http.StatusUnprocessableEntity, "invalid_manifest", r.StatusCode(), r.ApplicationproblemJSONDefault)

	// Linking and unlinking are the person's: never an agent's (ADR-0027).
	ra, _ := w.annasAgent.RegisterExtensionWithResponse(ctx, &client.RegisterExtensionParams{IdempotencyKey: key()}, standupRequest())
	wantExtProblem(t, "an agent linking", http.StatusForbidden, "person_only", ra.StatusCode(), ra.ApplicationproblemJSONDefault)
	ru, _ := w.annasAgent.UnlinkExtensionWithResponse(ctx, "acme-standup", &client.UnlinkExtensionParams{IdempotencyKey: key()})
	wantExtProblem(t, "an agent unlinking", http.StatusForbidden, "person_only", ru.StatusCode(), ru.ApplicationproblemJSONDefault)

	// Bob can't unlink Anna's; Anna can unlink hers, once.
	rb, _ := w.bob.UnlinkExtensionWithResponse(ctx, "acme-standup", &client.UnlinkExtensionParams{IdempotencyKey: key()})
	wantExtProblem(t, "Bob unlinking Anna's", http.StatusNotFound, "extension_not_found", rb.StatusCode(), rb.ApplicationproblemJSONDefault)
	if r, _ := w.anna.UnlinkExtensionWithResponse(ctx, "acme-standup", &client.UnlinkExtensionParams{IdempotencyKey: key()}); r.StatusCode() != http.StatusNoContent {
		t.Fatalf("unlink: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := w.anna.ListCommandsWithResponse(ctx); len(linkedOnly(r.JSON200.Data)) != 0 {
		t.Fatalf("commands after unlinking: %s", r.Body)
	}
}

func TestRunningACommandQueuesAnInvocationForTheInvokersAgent(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	linkStandup(t, w.anna)
	pool := openPool(t, w.databaseURL)

	// Anna runs it: the invocation is for her own agent, in the thread, with the default filled in. Nothing wakes the agent.
	r := runCommand(t, w.anna, "acme-standup", "standup", w.woke.Id, map[string]string{"note": "short"})
	if r.JSON201 == nil {
		t.Fatalf("run_command: %d %s", r.StatusCode(), r.Body)
	}
	inv := r.JSON201
	if inv.State != client.CommandInvocationStateQueued || inv.Agent.Id != w.annaMe.Agent.Id || inv.Invoker.Id != w.annaMe.User.Id ||
		inv.ThreadId == nil || *inv.ThreadId != w.woke.ThreadId || inv.Args["since"] != "yesterday" || inv.Args["note"] != "short" {
		t.Fatalf("invocation: %+v", inv)
	}
	var queued int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM command_invocations WHERE state = 'queued' AND agent_id = $1`, w.annaMe.Agent.Id).Scan(&queued); err != nil || queued != 1 {
		t.Fatalf("queued invocations: %d %v", queued, err)
	}
	var events int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM events WHERE type = 'command.invoked'`).Scan(&events); err != nil || events != 1 {
		t.Fatalf("command.invoked events: %d %v", events, err)
	}
	if in, _ := w.annasAgent.ListInboxWithResponse(ctx, &client.ListInboxParams{}); in.JSON200 != nil {
		for _, it := range in.JSON200.Data {
			if it.State == "pending" && it.Kind == "command" {
				t.Fatalf("an invocation woke the agent: %+v", it)
			}
		}
	}

	// A command runs in a thread: with none named it is refused at once, not queued for the daemon to refuse (#769).
	if r := runCommand(t, w.anna, "acme-standup", "summary", "", nil); r.StatusCode() != http.StatusUnprocessableEntity {
		t.Fatalf("run without a thread: %d %s", r.StatusCode(), r.Body)
	}
	if got := queuedFor(t, w.annasAgent); len(got) != 1 {
		t.Fatalf("queued after a refused run: %+v", got)
	}

	// Each refusal says what to do.
	for name, c := range map[string]struct {
		args map[string]string
		code string
	}{
		"an unknown argument": {map[string]string{"colour": "red"}, "unknown_argument"},
		"a bad choice":        {map[string]string{"since": "tomorrow"}, "invalid_argument"},
	} {
		r := runCommand(t, w.anna, "acme-standup", "standup", w.woke.Id, c.args)
		wantExtProblem(t, name, http.StatusUnprocessableEntity, c.code, r.StatusCode(), r.ApplicationproblemJSONDefault)
	}
	r = runCommand(t, w.anna, "acme-standup", "nope", w.woke.Id, nil)
	wantExtProblem(t, "an unknown command", http.StatusNotFound, "command_not_found", r.StatusCode(), r.ApplicationproblemJSONDefault)
}

// An argument refusal names the argument it is about (#680): one field error, a JSON pointer into the request (`/args/<id>`),
// next to the code and the hint, so a form puts it on its field without reading the message.
func TestEachArgumentRefusalNamesItsField(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	args := []client.CommandArg{
		{Id: "ticket", Title: "Ticket", Type: client.CommandArgTypeInteger, Required: true},
		{Id: "depth", Title: "Depth", Type: client.CommandArgTypeChoice, Options: &[]string{"short", "long"}, Default: ptr("short")},
		{Id: "dry-run", Title: "Dry run", Type: client.CommandArgTypeBoolean},
	}
	r, err := w.anna.RegisterExtensionWithResponse(context.Background(), &client.RegisterExtensionParams{IdempotencyKey: key()}, client.RegisterExtensionRequest{
		Id: "acme-flow", Name: "Flow", Version: "0.1.0", Commands: []client.CommandDeclaration{
			{Id: "gate", Kind: client.CommandKindPrompt, Title: "Is this needed?", Effects: client.CommandEffectsRead, Args: &args},
		},
	})
	if err != nil || r.JSON201 == nil {
		t.Fatalf("register_extension: %v %d %s", err, r.StatusCode(), r.Body)
	}

	for name, c := range map[string]struct {
		args        map[string]string
		code, field string
	}{
		"a missing argument":                          {map[string]string{}, "missing_argument", "/args/ticket"},
		"an empty argument":                           {map[string]string{"ticket": ""}, "missing_argument", "/args/ticket"},
		"not an integer":                              {map[string]string{"ticket": "x1"}, "invalid_argument", "/args/ticket"},
		"not a boolean":                               {map[string]string{"ticket": "4", "dry-run": "maybe"}, "invalid_argument", "/args/dry-run"},
		"not one of the choices":                      {map[string]string{"ticket": "4", "depth": "deep"}, "invalid_argument", "/args/depth"},
		"an unknown argument":                         {map[string]string{"ticket": "4", "colour": "red"}, "unknown_argument", "/args/colour"},
		"an unknown argument with pointer characters": {map[string]string{"ticket": "4", "a/b~c": "red"}, "unknown_argument", "/args/a~1b~0c"},
	} {
		r := runCommand(t, w.anna, "acme-flow", "gate", w.woke.Id, c.args)
		p := r.ApplicationproblemJSONDefault
		wantExtProblem(t, name, http.StatusUnprocessableEntity, c.code, r.StatusCode(), p)
		if p.Errors == nil || len(*p.Errors) != 1 {
			t.Fatalf("%s: want one field error, got %s", name, r.Body)
		}
		if fe := (*p.Errors)[0]; fe.Field != c.field || fe.Code != c.code || fe.Detail == "" {
			t.Fatalf("%s: want the field %s (%s) with a detail, got %+v", name, c.field, c.code, fe)
		}
	}
}

func TestSomeoneElsesPersonalCommandIsInvisible(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	linkStandup(t, w.anna)
	bobsAgent := api(t, w.base, client.Credentials{Token: agentToken(t, w.base, bobToken(t, w))})

	for name, c := range map[string]*client.ClientWithResponses{"bob": w.bob, "carol": w.carol, "bob's agent": bobsAgent} {
		r := runCommand(t, c, "acme-standup", "summary", w.woke.Id, nil)
		wantExtProblem(t, name+" running Anna's command", http.StatusNotFound, "command_not_found", r.StatusCode(), r.ApplicationproblemJSONDefault)
	}
	// The same refusal for a command that doesn't exist: no way to probe.
	r := runCommand(t, w.bob, "acme-nothing", "summary", w.woke.Id, nil)
	wantExtProblem(t, "an unknown extension", http.StatusNotFound, "command_not_found", r.StatusCode(), r.ApplicationproblemJSONDefault)
}

func bobToken(t *testing.T, w *scopeWorld) string {
	t.Helper()
	token, _ := devUser(t, w.base, "bob@acme.test", "Bob")
	return token
}

func TestAnAgentRunsReadCommandsFreelyAndWriteCommandsOnlyInItsOwnersTurn(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	linkStandup(t, w.anna)
	mine := w.annaMe.Agent.Id

	// A plain agent token and an owner-trigger (`agent` scope) session run both kinds, for the agent itself.
	owners := w.sessionToken(t, "agent", w.woke.ThreadId, "")
	for name, c := range map[string]*client.ClientWithResponses{"agent token": w.annasAgent, "owner-trigger session": owners} {
		for _, cmd := range []string{"summary", "standup"} {
			r := runCommand(t, c, "acme-standup", cmd, w.woke.Id, nil)
			if r.JSON201 == nil || r.JSON201.Agent.Id != mine || r.JSON201.Invoker.Id != mine {
				t.Fatalf("%s running %s: %d %s", name, cmd, r.StatusCode(), r.Body)
			}
		}
	}

	// A session Carol's words started (thread scope, talk mode): read commands in its own thread, never a write command.
	talk := w.woken(t)
	if r := runCommand(t, talk, "acme-standup", "summary", w.woke.Id, nil); r.JSON201 == nil {
		t.Fatalf("a read command in a talk session: %d %s", r.StatusCode(), r.Body)
	}
	r := runCommand(t, talk, "acme-standup", "standup", w.woke.Id, nil)
	wantExtProblem(t, "a write command in a talk session", http.StatusForbidden, "command_write_needs_owner_turn", r.StatusCode(), r.ApplicationproblemJSONDefault)
	// ...and only in the session's own thread, naming one.
	r = runCommand(t, talk, "acme-standup", "summary", w.elsewhere.Id, nil)
	wantScopeProblem(t, "a read command in another thread", r.StatusCode(), r.ApplicationproblemJSONDefault)
	r = runCommand(t, talk, "acme-standup", "summary", "", nil)
	wantScopeProblem(t, "a command naming no thread", r.StatusCode(), r.ApplicationproblemJSONDefault)

	// A sub-agent's brief token is narrower still: it can't run commands.
	brief := w.sessionToken(t, "brief", w.woke.ThreadId, "")
	r = runCommand(t, brief, "acme-standup", "summary", w.woke.Id, nil)
	wantScopeProblem(t, "a brief token", r.StatusCode(), r.ApplicationproblemJSONDefault)
}

func TestRebuildingExtensionsReproducesTheCatalogAndTheInvocations(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	pool := openPool(t, w.databaseURL)
	linkStandup(t, w.anna)
	if r := runCommand(t, w.anna, "acme-standup", "standup", w.woke.Id, map[string]string{"note": "x"}); r.JSON201 == nil {
		t.Fatalf("run: %s", r.Body)
	}
	// A replaced catalog and an unlinked one are replayed too.
	again := standupRequest()
	again.Commands = again.Commands[:1]
	if r, _ := w.anna.RegisterExtensionWithResponse(context.Background(), &client.RegisterExtensionParams{IdempotencyKey: key()}, again); r.JSON201 == nil {
		t.Fatalf("relink: %s", r.Body)
	}
	other := standupRequest()
	other.Id = "acme-other"
	if r, _ := w.anna.RegisterExtensionWithResponse(context.Background(), &client.RegisterExtensionParams{IdempotencyKey: key()}, other); r.JSON201 == nil {
		t.Fatalf("link another: %s", r.Body)
	}
	if r, _ := w.anna.UnlinkExtensionWithResponse(context.Background(), "acme-other", &client.UnlinkExtensionParams{IdempotencyKey: key()}); r.StatusCode() != http.StatusNoContent {
		t.Fatalf("unlink: %s", r.Body)
	}

	before := readModels(t, pool)
	for _, table := range []string{"extensions", "extension_commands", "command_invocations"} {
		if before[table] == "[]" {
			t.Fatalf("%s is empty before the rebuild", table)
		}
	}
	if r := rebuild(t, w.anna, "extensions"); r.JSON200 == nil {
		t.Fatalf("rebuild: %d %s", r.StatusCode(), r.Body)
	}
	after := readModels(t, pool)
	for _, table := range []string{"extensions", "extension_commands", "command_invocations"} {
		if after[table] != before[table] {
			t.Fatalf("%s changed by a rebuild:\n%s\n%s", table, before[table], after[table])
		}
	}
}
