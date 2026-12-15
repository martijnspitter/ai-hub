package server_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// A command run from a channel starts its own thread (#769, ADR-0038): run_command with `space` posts the thread's root by the
// invoker and records the invocation in it, in one command.

// startCommand runs a command in a new thread of a channel (by id or name), with a title ("" for the command line).
func startCommand(t *testing.T, c *client.ClientWithResponses, ext, cmd, space, title string, args map[string]string) *client.RunCommandResponse {
	t.Helper()
	return startCommandKeyed(t, c, key(), ext, cmd, space, title, args)
}

func startCommandKeyed(t *testing.T, c *client.ClientWithResponses, idemKey, ext, cmd, space, title string, args map[string]string) *client.RunCommandResponse {
	t.Helper()
	body := client.RunCommandRequest{Args: &args, Space: &space}
	if title != "" {
		body.Title = &title
	}
	r, err := c.RunCommandWithResponse(context.Background(), ext, cmd, &client.RunCommandParams{IdempotencyKey: idemKey}, body)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// threadOf is a thread as its readers see it.
func threadOf(t *testing.T, c *client.ClientWithResponses, id string) *client.GetThreadResponse {
	t.Helper()
	r, err := c.GetThreadWithResponse(context.Background(), id, &client.GetThreadParams{})
	if err != nil || r.JSON200 == nil {
		t.Fatalf("get_thread %s: %v %d %s", id, err, r.StatusCode(), r.Body)
	}
	return r
}

func threadCount(t *testing.T, c *client.ClientWithResponses, channel string) int {
	t.Helper()
	r, err := c.ListThreadsWithResponse(context.Background(), channel, &client.ListThreadsParams{})
	if err != nil || r.JSON200 == nil {
		t.Fatalf("list_threads: %v %s", err, r.Body)
	}
	return len(r.JSON200.Data)
}

func TestARunFromAChannelPostsTheRootByTheInvokerAndQueuesInItInOneWrite(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	linkStandup(t, w.anna)
	pool := openPool(t, w.databaseURL)
	before := threadCount(t, w.anna, "dev")

	// Anna runs it: the root is hers, the command line is its body and so its title, the invocation is queued in the new thread.
	r := startCommand(t, w.anna, "acme-standup", "standup", "dev", "", map[string]string{"since": "monday", "note": "short"})
	inv := r.JSON201
	if inv == nil || inv.ThreadId == nil || inv.State != client.CommandInvocationStateQueued || inv.Invoker.Id != w.annaMe.User.Id || inv.Agent.Id != w.annaMe.Agent.Id {
		t.Fatalf("run_command with a space: %d %s", r.StatusCode(), r.Body)
	}
	thread := threadOf(t, w.anna, *inv.ThreadId)
	root := thread.JSON200.Thread.Root
	if root.Author.Id != w.annaMe.User.Id || root.Body != "/standup monday note=short" || thread.JSON200.Thread.ChannelName != "dev" || len(thread.JSON200.Messages) != 1 {
		t.Fatalf("the root: %+v", thread.JSON200)
	}
	if after := threadCount(t, w.anna, "dev"); after != before+1 {
		t.Fatalf("threads in #dev: %d, want %d", after, before+1)
	}
	// The root's events and the invocation are one write: next to each other in the log, in the thread's subject.
	rows, err := pool.Query(ctx, `SELECT type FROM events WHERE subject = $1 ORDER BY seq`, "thread:"+*inv.ThreadId)
	if err != nil {
		t.Fatal(err)
	}
	var types []string
	for rows.Next() {
		var ty string
		if err := rows.Scan(&ty); err != nil {
			t.Fatal(err)
		}
		types = append(types, ty)
	}
	rows.Close()
	if len(types) < 2 || strings.Join(types[:2], ",") != "message.posted,command.invoked" { // the policies' events follow
		t.Fatalf("the thread's events: %v", types)
	}
	// Nothing woke the agent: the daemon takes the invocation, in its thread.
	if got := queuedFor(t, w.annasAgent); len(got) != 1 || got[0].Id != inv.Id || got[0].ThreadId == nil || *got[0].ThreadId != *inv.ThreadId {
		t.Fatalf("queued: %+v", got)
	}

	// A title is the first line; the command line follows under it. By id as by name.
	chans, _ := w.anna.ListChannelsWithResponse(ctx, &client.ListChannelsParams{})
	var devID string
	for _, c := range chans.JSON200.Data {
		if c.Name == "dev" {
			devID = c.Id
		}
	}
	titled := startCommand(t, w.anna, "acme-standup", "summary", devID, "Standup for Monday", nil)
	if titled.JSON201 == nil || titled.JSON201.ThreadId == nil {
		t.Fatalf("with a title: %d %s", titled.StatusCode(), titled.Body)
	}
	if body := threadOf(t, w.anna, *titled.JSON201.ThreadId).JSON200.Thread.Root.Body; body != "Standup for Monday\n\n/summary" {
		t.Fatalf("the root with a title: %q", body)
	}
}

func TestTheAgentsRunFromAChannelHasTheAgentsRoot(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	linkStandup(t, w.anna)

	// An agent runs it for itself (ADR-0027): its root, not its owner's.
	r := startCommand(t, w.annasAgent, "acme-standup", "summary", "dev", "", nil)
	if r.JSON201 == nil || r.JSON201.ThreadId == nil || r.JSON201.Invoker.Id != w.annaMe.Agent.Id {
		t.Fatalf("an agent's run from a channel: %d %s", r.StatusCode(), r.Body)
	}
	if root := threadOf(t, w.anna, *r.JSON201.ThreadId).JSON200.Thread.Root; root.Author.Id != w.annaMe.Agent.Id || root.Author.Type != client.ActorTypeAgent {
		t.Fatalf("the root's author: %+v", root.Author)
	}
}

func TestARunFromAChannelIsIdempotentOnItsKey(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	linkStandup(t, w.anna)
	before := threadCount(t, w.anna, "dev")

	k := key()
	first := startCommandKeyed(t, w.anna, k, "acme-standup", "summary", "dev", "", nil)
	again := startCommandKeyed(t, w.anna, k, "acme-standup", "summary", "dev", "", nil)
	if first.JSON201 == nil || again.JSON201 == nil || first.JSON201.Id != again.JSON201.Id || *first.JSON201.ThreadId != *again.JSON201.ThreadId {
		t.Fatalf("a retry: %d %s / %d %s", first.StatusCode(), first.Body, again.StatusCode(), again.Body)
	}
	if after := threadCount(t, w.anna, "dev"); after != before+1 || len(queuedFor(t, w.annasAgent)) != 1 {
		t.Fatalf("a retry started a second thread: %d threads (was %d), %d queued", after, before, len(queuedFor(t, w.annasAgent)))
	}
	// The same key for another request is refused, as for any write.
	other := startCommandKeyed(t, w.anna, k, "acme-standup", "summary", "ops", "", nil)
	if other.StatusCode() != http.StatusConflict && other.StatusCode() != http.StatusUnprocessableEntity {
		t.Fatalf("a key reused for another request: %d %s", other.StatusCode(), other.Body)
	}
}

func TestARefusedRunFromAChannelLeavesNoThreadBehind(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	linkStandup(t, w.anna)
	before := threadCount(t, w.anna, "dev")

	// The invocation is refused (an argument, a command, a secret in the root): the root isn't posted either.
	secret := strings.Join([]string{"gh", "p_", strings.Repeat("Zq8Xv2Lm9T", 4)[:36]}, "")
	for name, r := range map[string]*client.RunCommandResponse{
		"a bad argument":       startCommand(t, w.anna, "acme-standup", "standup", "dev", "", map[string]string{"since": "tomorrow"}),
		"an unknown argument":  startCommand(t, w.anna, "acme-standup", "standup", "dev", "", map[string]string{"colour": "red"}),
		"an unknown command":   startCommand(t, w.anna, "acme-standup", "nope", "dev", "", nil),
		"a secret in the line": startCommand(t, w.anna, "acme-standup", "standup", "dev", "", map[string]string{"note": secret}),
		"a secret in a title":  startCommand(t, w.anna, "acme-standup", "summary", "dev", "use "+secret, nil),
	} {
		if r.JSON201 != nil {
			t.Fatalf("%s: run anyway: %s", name, r.Body)
		}
	}
	if after := threadCount(t, w.anna, "dev"); after != before || len(queuedFor(t, w.annasAgent)) != 0 {
		t.Fatalf("a refused run left a thread or an invocation: %d threads (was %d), %d queued", after, before, len(queuedFor(t, w.annasAgent)))
	}
	if r := startCommand(t, w.anna, "acme-standup", "standup", "dev", "", map[string]string{"note": secret}); r.StatusCode() != http.StatusUnprocessableEntity ||
		problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "secret_detected" {
		t.Fatalf("a secret in the command line: %d %s", r.StatusCode(), r.Body)
	}
}

func TestARunPostsWhereAPostWouldAndNowhereElse(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	linkStandup(t, w.anna)

	// No such channel, and what is no channel: a direct conversation.
	for name, space := range map[string]string{"an unknown channel": "nope", "an unknown id": "spc_01jd7k6n9fexbr5q2w8y3zt4hn", "a direct conversation": w.annaBobDM} {
		r := startCommand(t, w.anna, "hub", "summarize", space, "", nil)
		wantExtProblem(t, name, http.StatusNotFound, "channel_not_found", r.StatusCode(), r.ApplicationproblemJSONDefault)
	}

	// A swarm channel is its agent's alone: nobody else sees it (404, as post_message), not even its owner writes there (403).
	swarm := startSwarm(t, w.annasAgent, "Migrate the billing tests", nil)
	if r := startCommand(t, w.bob, "hub", "summarize", swarm.ChannelId, "", nil); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("Bob running in a swarm channel: %d %s", r.StatusCode(), r.Body)
	}
	if r := startCommand(t, w.anna, "hub", "summarize", swarm.ChannelId, "", nil); r.StatusCode() != http.StatusForbidden ||
		problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "swarm_channel_read_only" {
		t.Fatalf("the owner running in a swarm channel: %d %s", r.StatusCode(), r.Body)
	}
	if r := startCommand(t, w.annasAgent, "hub", "summarize", swarm.ChannelId, "", nil); r.JSON201 == nil || r.JSON201.ThreadId == nil {
		t.Fatalf("the swarm's agent running in its own channel: %d %s", r.StatusCode(), r.Body)
	}

	// Joining is what posting does: Bob isn't a member of #dev, and his run makes him one.
	if r := startCommand(t, w.bob, "hub", "summarize", "dev", "", nil); r.JSON201 == nil {
		t.Fatalf("Bob running in #dev: %d %s", r.StatusCode(), r.Body)
	}
}

func TestARunNamesAThreadOrAChannelNeverNeitherNorBoth(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	linkStandup(t, w.anna)

	run := func(body client.RunCommandRequest) *client.RunCommandResponse {
		r, err := w.anna.RunCommandWithResponse(ctx, "acme-standup", "summary", &client.RunCommandParams{IdempotencyKey: key()}, body)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	for name, c := range map[string]struct {
		body client.RunCommandRequest
		code string
		want []string // the fields named
	}{
		"neither":                          {client.RunCommandRequest{}, "thread_or_space", []string{"/thread", "/space"}},
		"neither, with a title":            {client.RunCommandRequest{Title: ptr("Standup")}, "thread_or_space", []string{"/thread", "/space"}},
		"both":                             {client.RunCommandRequest{Thread: &w.woke.Id, Space: ptr("dev")}, "thread_or_space", []string{"/thread", "/space"}},
		"a title with a thread":            {client.RunCommandRequest{Thread: &w.woke.Id, Title: ptr("Standup")}, "title_needs_space", []string{"/title"}},
		"a title of two lines":             {client.RunCommandRequest{Space: ptr("dev"), Title: ptr("one\ntwo")}, "invalid_title", []string{"/title"}},
		"a title of only blanks":           {client.RunCommandRequest{Space: ptr("dev"), Title: ptr("   ")}, "invalid_title", []string{"/title"}},
		"a repo with a thread":             {client.RunCommandRequest{Thread: &w.woke.Id, Repo: ptr(repoWebApp)}, "repo_needs_space", []string{"/repo"}},
		"a repo with a title and a thread": {client.RunCommandRequest{Thread: &w.woke.Id, Repo: ptr(repoWebApp), Title: ptr("Standup")}, "title_needs_space", []string{"/title"}},
		"a repo that is no remote":         {client.RunCommandRequest{Space: ptr("dev"), Repo: ptr("/Users/anna/src/web-app")}, "invalid_repo", nil},
		"a title of more than 120 letters": {client.RunCommandRequest{Space: ptr("dev"), Title: ptr(strings.Repeat("x", 121))}, "invalid_title", []string{"/title"}},
	} {
		r := run(c.body)
		p := r.ApplicationproblemJSONDefault
		if r.StatusCode() != http.StatusUnprocessableEntity && r.StatusCode() != http.StatusBadRequest {
			t.Fatalf("%s: %d %s", name, r.StatusCode(), r.Body)
		}
		if name == "a title of more than 120 letters" && p != nil && p.Code != "invalid_title" {
			continue // the request's schema may refuse it first: still refused
		}
		wantExtProblem(t, name, http.StatusUnprocessableEntity, c.code, r.StatusCode(), p)
		if c.want == nil {
			continue
		}
		if p.Errors == nil || len(*p.Errors) != len(c.want) {
			t.Fatalf("%s: the fields named: %s", name, r.Body)
		}
		for i, f := range c.want {
			if (*p.Errors)[i].Field != f {
				t.Fatalf("%s: field %d is %s, want %s", name, i, (*p.Errors)[i].Field, f)
			}
		}
	}
	// Neither says what to do: both flags of the CLI.
	if p := run(client.RunCommandRequest{}).ApplicationproblemJSONDefault; p == nil || p.Hint == nil || !strings.Contains(*p.Hint, "--thread") || !strings.Contains(*p.Hint, "--channel") {
		t.Fatalf("the hint: %+v", p)
	}
	if len(queuedFor(t, w.annasAgent)) != 0 {
		t.Fatal("a refused run was queued")
	}
}

func TestASessionTokenCantStartAThreadWithACommand(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	linkStandup(t, w.anna)
	before := threadCount(t, w.anna, "dev")

	// Whatever its scope: it runs a command in a thread, or asks its owner.
	for scope, c := range map[string]*client.ClientWithResponses{
		"talk (thread)":       w.woken(t),
		"owner-trigger":       w.sessionToken(t, "agent", w.woke.ThreadId, ""),
		"a sub-agent's brief": w.sessionToken(t, "brief", w.woke.ThreadId, ""),
	} {
		r := startCommand(t, c, "acme-standup", "summary", "dev", "", nil)
		wantScopeProblem(t, scope+" with a space", r.StatusCode(), r.ApplicationproblemJSONDefault)
	}
	if after := threadCount(t, w.anna, "dev"); after != before || len(queuedFor(t, w.annasAgent)) != 0 {
		t.Fatalf("a refused session started a thread or queued: %d threads (was %d)", after, before)
	}
}

func TestAReferenceOfARunFromAChannelTakesTheChannelsRepo(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	addOrgRepos(t, w.anna, repoWebApp)
	if r, _ := w.anna.SetChannelRepoWithResponse(ctx, "dev", &client.SetChannelRepoParams{IdempotencyKey: key()}, client.SetChannelRepoRequest{Repo: repoWebApp}); r.JSON200 == nil {
		t.Fatalf("set_channel_repo: %s", r.Body)
	}

	// A bare number takes the channel's repo; one typed in full is as typed (state unknown, no thread to say otherwise).
	bare := startCommand(t, w.anna, "hub", "review", "dev", "", map[string]string{"pr": "#812"})
	if ref := referenceOf(t, bare.JSON201, "pr"); ref.Label != "acme/web-app#812" || ref.State != "unknown" || ref.InThread {
		t.Fatalf("a bare number: %d %s", bare.StatusCode(), bare.Body)
	}
	typed := startCommand(t, w.anna, "hub", "review", "dev", "", map[string]string{"pr": "acme/api#5"})
	if ref := referenceOf(t, typed.JSON201, "pr"); ref.Label != "acme/api#5" || ref.State != "unknown" || ref.InThread {
		t.Fatalf("a typed item: %d %s", typed.StatusCode(), typed.Body)
	}
	// The root says what was typed, so the thread references the item as any message of it would.
	if body := threadOf(t, w.anna, *bare.JSON201.ThreadId).JSON200.Thread.Root.Body; body != "/review #812" {
		t.Fatalf("the root: %q", body)
	}
}

func TestARunFromAChannelStartsTheThreadInTheRepoItNames(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	linkStandup(t, w.anna)
	addOrgRepos(t, w.anna, repoWebApp, repoAPI)
	if r, _ := w.anna.SetChannelRepoWithResponse(ctx, "dev", &client.SetChannelRepoParams{IdempotencyKey: key()}, client.SetChannelRepoRequest{Repo: repoWebApp}); r.JSON200 == nil {
		t.Fatalf("set_channel_repo: %s", r.Body)
	}
	start := func(c *client.ClientWithResponses, space string, repo *string, args map[string]string) *client.RunCommandResponse {
		r, err := c.RunCommandWithResponse(ctx, "hub", "review", &client.RunCommandParams{IdempotencyKey: key()}, client.RunCommandRequest{Space: &space, Repo: repo, Args: &args})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	repoOf := func(r *client.RunCommandResponse) string {
		t.Helper()
		if r.JSON201 == nil || r.JSON201.ThreadId == nil {
			t.Fatalf("run_command with a space and a repo: %d %s", r.StatusCode(), r.Body)
		}
		if repo := threadOf(t, w.anna, *r.JSON201.ThreadId).JSON200.Thread.Repo; repo != nil {
			return *repo
		}
		return ""
	}

	// The root's thread has the repo (#291): the thread's own, not the channel's, and a bare #12 takes it.
	other := start(w.anna, "dev", ptr(repoAPI), map[string]string{"pr": "#12"})
	if got := repoOf(other); got != repoAPI {
		t.Fatalf("the thread's repo: %q, want %s", got, repoAPI)
	}
	if ref := referenceOf(t, other.JSON201, "pr"); ref.Label != "acme/api#12" {
		t.Fatalf("a bare number against the repo named: %+v", ref)
	}
	// None: the channel's, as before.
	none := start(w.anna, "dev", nil, map[string]string{"pr": "#12"})
	if ref := referenceOf(t, none.JSON201, "pr"); ref.Label != "acme/web-app#12" || repoOf(none) != "" {
		t.Fatalf("no repo: thread repo %q, %+v", repoOf(none), none.JSON201.References)
	}

	// A repo that is not on the org's list is 422 unknown_repo with its hint, and leaves no thread.
	before, queued := threadCount(t, w.anna, "dev"), len(queuedFor(t, w.annasAgent))
	refused := start(w.anna, "dev", ptr("github.com/acme/elsewhere"), nil)
	wantExtProblem(t, "an unknown repo", http.StatusUnprocessableEntity, "unknown_repo", refused.StatusCode(), refused.ApplicationproblemJSONDefault)
	if after := threadCount(t, w.anna, "dev"); after != before || len(queuedFor(t, w.annasAgent)) != queued {
		t.Fatalf("a refused run left something: %d threads (was %d)", after, before)
	}
}

func TestARetryOfARunWithARepoFindsItsThread(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	linkStandup(t, w.anna)
	addOrgRepos(t, w.anna, repoWebApp, repoAPI)
	run := func(k, repo string) *client.RunCommandResponse {
		r, err := w.anna.RunCommandWithResponse(ctx, "acme-standup", "summary", &client.RunCommandParams{IdempotencyKey: k}, client.RunCommandRequest{Space: ptr("dev"), Repo: &repo})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	k := key()
	first, again := run(k, repoAPI), run(k, repoAPI)
	if first.JSON201 == nil || again.JSON201 == nil || *first.JSON201.ThreadId != *again.JSON201.ThreadId {
		t.Fatalf("a retry: %d %s / %d %s", first.StatusCode(), first.Body, again.StatusCode(), again.Body)
	}
	// The same key with another repo is another request.
	if r := run(k, repoWebApp); r.StatusCode() != http.StatusUnprocessableEntity || !contains(r.Body, "idempotency_key_reused") {
		t.Fatalf("the same key, another repo: %d %s", r.StatusCode(), r.Body)
	}
}
