package server_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/hubcommands"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The hub's own commands (ADR-0038 amendment 1, #737): every member has them with nothing linked, a linked command shares an id
// with them without hiding them, and the daemon that takes a hub command's invocation gets its prompt from the hub.

func hubExtension(t *testing.T) (version string, prompts map[string]string) {
	t.Helper()
	h, err := hubcommands.Load()
	if err != nil {
		t.Fatal(err)
	}
	return h.Version, h.Prompts
}

func TestEveryMemberHasTheHubsCommandsWithNothingLinked(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	_, prompts := hubExtension(t)

	for name, c := range map[string]*client.ClientWithResponses{"Bob": w.bob, "Anna's agent": w.annasAgent} {
		r, _ := c.ListCommandsWithResponse(ctx)
		if r.JSON200 == nil || len(r.JSON200.Data) != 11 {
			t.Fatalf("%s: list_commands: %d %s", name, r.StatusCode(), r.Body)
		}
		for _, cmd := range r.JSON200.Data {
			if cmd.Source != client.CommandSourceHub || cmd.ExtensionId != "hub" || cmd.Effects != client.CommandListedEffectsRead ||
				cmd.Prompt == nil || *cmd.Prompt != prompts[cmd.Id] {
				t.Fatalf("%s: a hub command: %+v", name, cmd)
			}
		}
		if r.JSON200.Data[0].Id != "gate" || r.JSON200.Data[8].Id != "show-me" {
			t.Fatalf("%s: the manifest's order: %s", name, r.Body)
		}
	}

	// Nobody links an extension under the hub's own id.
	taken := standupRequest()
	taken.Id = "hub"
	r, _ := w.bob.RegisterExtensionWithResponse(ctx, &client.RegisterExtensionParams{IdempotencyKey: key()}, taken)
	wantExtProblem(t, "linking the id hub", http.StatusUnprocessableEntity, "invalid_manifest", r.StatusCode(), r.ApplicationproblemJSONDefault)

	// A linked gate stands next to the hub's: the list holds both, the clients give the bare name to the linked one.
	gate := standupRequest()
	gate.Id, gate.Commands[1].Id = "acme-flow", "gate"
	linked, _ := w.anna.RegisterExtensionWithResponse(ctx, &client.RegisterExtensionParams{IdempotencyKey: key()}, gate)
	if linked.JSON201 == nil {
		t.Fatalf("link: %d %s", linked.StatusCode(), linked.Body)
	}
	list, _ := w.anna.ListCommandsWithResponse(ctx)
	var gates []string
	for _, c := range list.JSON200.Data {
		if c.Id == "gate" {
			gates = append(gates, c.ExtensionId+"/"+string(c.Source))
		}
	}
	if strings.Join(gates, " ") != "hub/hub acme-flow/linked" {
		t.Fatalf("both gates, the hub's first: %v", gates)
	}
}

func TestAHubCommandRunsWithThePromptFromTheHub(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	pool := openPool(t, w.databaseURL)
	version, prompts := hubExtension(t)

	// Anna runs one with nothing linked: queued for her agent, recorded against this version, no prompt in the answer.
	r := runCommand(t, w.anna, "hub", "summarize", w.woke.Id, nil)
	if r.JSON201 == nil || r.JSON201.Source != client.CommandSourceHub || r.JSON201.Prompt != nil || r.JSON201.Agent.Id != w.annaMe.Agent.Id {
		t.Fatalf("run_command: %d %s", r.StatusCode(), r.Body)
	}
	inv := r.JSON201
	var recorded string
	if err := pool.QueryRow(ctx, `SELECT extension_version FROM command_invocations WHERE id = $1`, inv.Id).Scan(&recorded); err != nil || recorded != version {
		t.Fatalf("the recorded version: %q %v", recorded, err)
	}
	// The log never holds a prompt's text: the hub has it, the event names the command.
	var leaked int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM events WHERE type = 'command.invoked' AND payload::text LIKE '%' || $1 || '%'`,
		"as it stands now").Scan(&leaked); err != nil || leaked != 0 {
		t.Fatalf("the prompt's text in command.invoked: %d %v", leaked, err)
	}

	// The daemon's list doesn't carry it either; taking the invocation does, for its own agent only.
	if got := queuedFor(t, w.annasAgent); len(got) != 1 || got[0].Source != client.CommandSourceHub || got[0].Prompt != nil {
		t.Fatalf("list_command_invocations: %+v", got)
	}
	s := startInvocation(w.annasAgent, inv.Id)
	if s.JSON200 == nil || s.JSON200.State != client.CommandInvocationStateRunning || s.JSON200.Prompt == nil || *s.JSON200.Prompt != prompts["summarize"] {
		t.Fatalf("start_command_invocation: %d %s", s.StatusCode(), s.Body)
	}

	// Anyone may run one; the arguments are checked as for any command.
	miss := runCommand(t, w.bob, "hub", "gate", w.woke.Id, nil)
	wantExtProblem(t, "gate without a subject", http.StatusUnprocessableEntity, "missing_argument", miss.StatusCode(), miss.ApplicationproblemJSONDefault)
	if ok := runCommand(t, w.bob, "hub", "gate", w.woke.Id, map[string]string{"subject": "#430"}); ok.JSON201 == nil {
		t.Fatalf("Bob running hub/gate: %d %s", ok.StatusCode(), ok.Body)
	}
	none := runCommand(t, w.bob, "hub", "nope", w.woke.Id, nil)
	wantExtProblem(t, "an unknown hub command", http.StatusNotFound, "command_not_found", none.StatusCode(), none.ApplicationproblemJSONDefault)

	// A session Carol's words started runs a hub command in its own thread: they all only read.
	if r := runCommand(t, w.woken(t), "hub", "summarize", w.woke.Id, nil); r.JSON201 == nil {
		t.Fatalf("a hub command in a talk session: %d %s", r.StatusCode(), r.Body)
	}
}

// An upgrade between run and start: the hub holds another version of the command, so the invocation ends instead of running
// other words than the invoker chose, and the daemon gets no prompt.
func TestAHubCommandRecordedAgainstAnotherVersionEndsWhenTaken(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	pool := openPool(t, w.databaseURL)
	inv := runCommand(t, w.anna, "hub", "summarize", w.woke.Id, nil).JSON201
	if inv == nil {
		t.Fatal("run_command failed")
	}
	// What a hub of an older release recorded (its read model, as a replay of its event would).
	if _, err := pool.Exec(ctx, `UPDATE command_invocations SET extension_version = '0.0.1' WHERE id = $1`, inv.Id); err != nil {
		t.Fatal(err)
	}
	s := startInvocation(w.annasAgent, inv.Id)
	if s.JSON200 == nil || s.JSON200.State != client.CommandInvocationStateFailed || s.JSON200.Prompt != nil ||
		s.JSON200.Reason == nil || !strings.Contains(*s.JSON200.Reason, "run it again") {
		t.Fatalf("start_command_invocation: %d %s", s.StatusCode(), s.Body)
	}
}
