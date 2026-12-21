package server_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The daemon picks up queued command invocations (ADR-0038, #430 slice 2): only its own agent's, once, and the thread's
// readers hear of every step. A command run's turn gets a token bound to the invocation, scoped by who asked.

func queuedFor(t *testing.T, c *client.ClientWithResponses) []client.CommandInvocation {
	t.Helper()
	r, err := c.ListCommandInvocationsWithResponse(context.Background(), &client.ListCommandInvocationsParams{})
	if err != nil || r.JSON200 == nil {
		t.Fatalf("list_command_invocations: %v %d %s", err, r.StatusCode(), r.Body)
	}
	return r.JSON200.Data
}

func startInvocation(c *client.ClientWithResponses, id string) *client.StartCommandInvocationResponse {
	r, err := c.StartCommandInvocationWithResponse(context.Background(), id, &client.StartCommandInvocationParams{IdempotencyKey: key()})
	if err != nil {
		panic(err)
	}
	return r
}

func finishInvocation(c *client.ClientWithResponses, id string, state client.FinishCommandInvocationRequestState, reason string) *client.FinishCommandInvocationResponse {
	body := client.FinishCommandInvocationRequest{State: state}
	if reason != "" {
		body.Reason = &reason
	}
	r, err := c.FinishCommandInvocationWithResponse(context.Background(), id, &client.FinishCommandInvocationParams{IdempotencyKey: key()}, body)
	if err != nil {
		panic(err)
	}
	return r
}

func TestAQueuedInvocationIsAWakeOfTheInvokersOwnAgentOnly(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	linkStandup(t, w.anna)
	inv := runCommand(t, w.anna, "acme-standup", "summary", w.woke.Id, nil).JSON201
	if inv == nil {
		t.Fatal("run_command failed")
	}
	bobsAgent := api(t, w.base, client.Credentials{Token: agentToken(t, w.base, bobToken(t, w))})

	// Anna's agent sees it, queued; Bob's agent sees nothing, and can neither take nor finish it (404, as if it didn't exist).
	if got := queuedFor(t, w.annasAgent); len(got) != 1 || got[0].Id != inv.Id || got[0].State != client.CommandInvocationStateQueued {
		t.Fatalf("Anna's agent: %+v", got)
	}
	if got := queuedFor(t, bobsAgent); len(got) != 0 {
		t.Fatalf("Bob's agent sees Anna's invocation: %+v", got)
	}
	r := startInvocation(bobsAgent, inv.Id)
	wantExtProblem(t, "Bob's agent taking it", http.StatusNotFound, "invocation_not_found", r.StatusCode(), r.ApplicationproblemJSONDefault)
	if f := finishInvocation(bobsAgent, inv.Id, client.CommandFinishStateDone, ""); f.StatusCode() != http.StatusNotFound {
		t.Fatalf("Bob's agent finishing it: %d %s", f.StatusCode(), f.Body)
	}

	// People and sessions are not the daemon: a person can't take an invocation, and a harness session can't either.
	lp, _ := w.anna.ListCommandInvocationsWithResponse(context.Background(), &client.ListCommandInvocationsParams{})
	wantExtProblem(t, "a person listing", http.StatusForbidden, "agent_only", lp.StatusCode(), lp.ApplicationproblemJSONDefault)
	rs := startInvocation(w.anna, inv.Id)
	wantExtProblem(t, "a person starting", http.StatusForbidden, "agent_only", rs.StatusCode(), rs.ApplicationproblemJSONDefault)
	owners := w.sessionToken(t, "agent", w.woke.ThreadId, "")
	rs = startInvocation(owners, inv.Id)
	wantScopeProblem(t, "a session starting", rs.StatusCode(), rs.ApplicationproblemJSONDefault)

	// Only a running invocation is finished; only a queued one is taken, by one process.
	f := finishInvocation(w.annasAgent, inv.Id, client.CommandFinishStateDone, "")
	wantExtProblem(t, "finishing a queued one", http.StatusConflict, "invocation_not_running", f.StatusCode(), f.ApplicationproblemJSONDefault)
	if s := startInvocation(w.annasAgent, inv.Id); s.JSON200 == nil || s.JSON200.State != client.CommandInvocationStateRunning {
		t.Fatalf("start: %d %s", s.StatusCode(), s.Body)
	}
	again := startInvocation(w.annasAgent, inv.Id)
	wantExtProblem(t, "taking it twice", http.StatusConflict, "invocation_taken", again.StatusCode(), again.ApplicationproblemJSONDefault)
	if got := queuedFor(t, w.annasAgent); len(got) != 0 {
		t.Fatalf("still queued after it was taken: %+v", got)
	}

	// It ends once; the reason is kept.
	d := finishInvocation(w.annasAgent, inv.Id, client.CommandFinishStateFailed, "the prompt file is missing")
	if d.JSON200 == nil || d.JSON200.State != client.CommandInvocationStateFailed || d.JSON200.Reason == nil || *d.JSON200.Reason != "the prompt file is missing" {
		t.Fatalf("finish: %d %s", d.StatusCode(), d.Body)
	}
	if d := finishInvocation(w.annasAgent, inv.Id, client.CommandFinishStateFailed, "the prompt file is missing"); d.JSON200 == nil {
		t.Fatalf("reporting the same end again must change nothing: %d %s", d.StatusCode(), d.Body)
	}
	late := finishInvocation(w.annasAgent, inv.Id, client.CommandFinishStateDone, "")
	wantExtProblem(t, "a different end", http.StatusConflict, "invocation_not_running", late.StatusCode(), late.ApplicationproblemJSONDefault)

	// Each step is an event of the thread, never the prompt.
	pool := openPool(t, w.databaseURL)
	var n int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM events WHERE type IN ('command.started','command.finished') AND subject = $1`, "thread:"+w.woke.ThreadId).Scan(&n); err != nil || n != 2 {
		t.Fatalf("started and finished events in the thread: %d %v", n, err)
	}
}

func TestACommandRunsInTheThreadAndSaysWhenItsRunnerIsOffline(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t) // no runner has reported: the agent's runner is offline
	linkStandup(t, w.anna)
	if r := runCommand(t, w.anna, "acme-standup", "summary", w.woke.Id, nil); r.JSON201 == nil {
		t.Fatalf("run: %d %s", r.StatusCode(), r.Body)
	}
	a := threadActivity(t, w.anna, w.woke.ThreadId).JSON200
	if a == nil || len(a.Agents) != 1 || a.Agents[0].State != client.AgentActivityStateQueued || !a.Agents[0].RunnerOffline {
		t.Fatalf("the thread should say the command waits for an offline runner: %+v", a)
	}

	// A run that ends before any session started leaves the thread saying so.
	inv := queuedFor(t, w.annasAgent)[0]
	startInvocation(w.annasAgent, inv.Id)
	if r := finishInvocation(w.annasAgent, inv.Id, client.CommandFinishStateFailed, "the prompt file is missing"); r.JSON200 == nil {
		t.Fatalf("finish: %s", r.Body)
	}
	if a := threadActivity(t, w.anna, w.woke.ThreadId).JSON200; a.Agents[0].State != client.AgentActivityStateFailed {
		t.Fatalf("after a failed run: %+v", a.Agents[0])
	}
	_ = ctx
}

func TestACommandRunsTokenIsBoundToItsInvocationAndScopedByWhoAskedForIt(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newMintWorld(t)
	linkStandup(t, w.anna)
	mintFor := func(sessionID, invocationID string) *client.CreateSessionTokenResponse {
		r, err := w.runner.CreateSessionTokenWithResponse(ctx, client.CreateSessionTokenRequest{SessionId: sessionID, CommandInvocationId: &invocationID})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}

	// Anna asks for it: the invocation is hers, so the turn is an owner-trigger turn (`agent`), in talk mode.
	inv := runCommand(t, w.anna, "acme-standup", "summary", w.woke.Id, nil).JSON201
	session := w.mustStart(t, w.woke.ThreadId, talk())
	r := mintFor(session.Id, inv.Id)
	wantExtProblem(t, "a mint for a queued invocation", http.StatusConflict, "session_trigger_unknown", r.StatusCode(), r.ApplicationproblemJSONDefault)
	startInvocation(w.runner, inv.Id)
	r = mintFor(session.Id, inv.Id)
	if r.JSON201 == nil || r.JSON201.Scope != client.SessionTokenScopeAgent || r.JSON201.Mode != client.WakeModeTalk || r.JSON201.ThreadId != w.woke.ThreadId {
		t.Fatalf("an owner's command run: %d %s", r.StatusCode(), r.Body)
	}
	// Another thread's session, or an invocation that isn't the agent's, gets no token.
	other := w.mustStart(t, w.elsewhere.ThreadId, talk())
	if r := mintFor(other.Id, inv.Id); r.StatusCode() != http.StatusConflict {
		t.Fatalf("a mint in another thread: %d %s", r.StatusCode(), r.Body)
	}
	if r := mintFor(session.Id, "cmi_nobody"); r.StatusCode() != http.StatusConflict {
		t.Fatalf("a mint for an unknown invocation: %d %s", r.StatusCode(), r.Body)
	}
	// A command run is never a work turn: no work mode is granted for it.
	finishInvocation(w.runner, inv.Id, client.CommandFinishStateDone, "")
	if r := mintFor(session.Id, inv.Id); r.StatusCode() != http.StatusConflict {
		t.Fatalf("a mint for a finished invocation: %d %s", r.StatusCode(), r.Body)
	}

	// The agent asked for it itself (a session someone else steers can): `thread` scope, never the owner's.
	byAgent := runCommand(t, w.annasAgent, "acme-standup", "summary", w.woke.Id, nil).JSON201
	startInvocation(w.runner, byAgent.Id)
	r = mintFor(session.Id, byAgent.Id)
	if r.JSON201 == nil || r.JSON201.Scope != client.SessionTokenScopeThread {
		t.Fatalf("the agent's own command run: %d %s", r.StatusCode(), r.Body)
	}
}

// The hub records which runner took an invocation and only that runner ends it (#848): a daemon that starts again ends the runs
// its previous process left running, and can't end another machine's.
func TestOnlyTheRunnerThatTookAnInvocationEndsIt(t *testing.T) {
	t.Parallel()
	w := newMintWorld(t)
	linkStandup(t, w.anna)
	inv := runCommand(t, w.anna, "acme-standup", "summary", w.woke.Id, nil).JSON201
	if got := queuedFor(t, w.runner)[0]; got.RunnerId != nil {
		t.Fatalf("a queued invocation names a runner: %+v", got)
	}
	if r := startInvocation(w.runner, inv.Id); r.JSON200 == nil || r.JSON200.RunnerId == nil || *r.JSON200.RunnerId != w.runnerID {
		t.Fatalf("a started invocation names its runner: %s", r.Body)
	}
	running := client.CommandInvocationStateRunning
	listed, err := w.runner.ListCommandInvocationsWithResponse(context.Background(), &client.ListCommandInvocationsParams{State: &running})
	if err != nil || listed.JSON200 == nil || len(listed.JSON200.Data) != 1 || listed.JSON200.Data[0].RunnerId == nil || *listed.JSON200.Data[0].RunnerId != w.runnerID {
		t.Fatalf("the running invocations name their runner: %v %s", err, listed.Body)
	}

	// The agent's token of no runner, and another runner of the same agent, are refused: 403, the invocation keeps running.
	r := finishInvocation(w.annasAgent, inv.Id, client.CommandFinishStateFailed, "the daemon stopped during the run; run it again")
	wantExtProblem(t, "a token of no runner ending it", http.StatusForbidden, "invocation_of_another_runner", r.StatusCode(), r.ApplicationproblemJSONDefault)
	desktop, priv := registerRunner(t, w.anna, "desktop")
	r = finishInvocation(runnerClient(t, w.base, desktop.Id, priv), inv.Id, client.CommandFinishStateFailed, "x")
	wantExtProblem(t, "another runner ending it", http.StatusForbidden, "invocation_of_another_runner", r.StatusCode(), r.ApplicationproblemJSONDefault)
	if got := queuedFor(t, w.runner); len(got) != 0 {
		t.Fatalf("queued after the start: %+v", got)
	}

	// The runner that took it ends it, with the reason.
	if r := finishInvocation(w.runner, inv.Id, client.CommandFinishStateFailed, "the daemon stopped during the run; run it again"); r.JSON200 == nil ||
		r.JSON200.State != client.CommandInvocationStateFailed || r.JSON200.Reason == nil || *r.JSON200.Reason != "the daemon stopped during the run; run it again" {
		t.Fatalf("the runner ending it: %d %s", r.StatusCode(), r.Body)
	}

	// Taken with a token of no runner, the agent's daemon ends it with whichever token it has.
	loose := runCommand(t, w.anna, "acme-standup", "summary", w.woke.Id, nil).JSON201
	if r := startInvocation(w.annasAgent, loose.Id); r.JSON200 == nil || r.JSON200.RunnerId != nil {
		t.Fatalf("taken with no runner: %s", r.Body)
	}
	if r := finishInvocation(w.runner, loose.Id, client.CommandFinishStateDone, ""); r.JSON200 == nil {
		t.Fatalf("a runner ending one taken with no runner: %d %s", r.StatusCode(), r.Body)
	}
}
