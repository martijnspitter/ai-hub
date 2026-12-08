package server_test

import (
	"context"
	"net/http"
	"slices"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Session tokens, slice 3 (ADR-0034, #275): a token is bound to the items of the turn it is minted for, a lead wake
// to the hub's swarm record, and the runner ends the token itself when the turn ends.

func wantProblem(t *testing.T, what string, status int, code string, r interface {
	StatusCode() int
}, p *client.Problem,
) {
	t.Helper()
	if r.StatusCode() != status || p == nil || p.Code != code {
		t.Fatalf("%s: want %d %s, got %d %+v", what, status, code, r.StatusCode(), p)
	}
}

func TestAMintForSeveralItemsIsTheNarrowestAndReadsWhatEveryTriggerCanSee(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newMintWorld(t)
	// Carol wakes the agent in #dev; Bob and Anna reply to it, mentioning the agent: three authors, three items.
	woke := post(t, w.carol, "dev", "@anna/agent what is the plan?")
	for who, c := range map[string]*client.ClientWithResponses{"bob": w.bob, "anna": w.anna} {
		if r, _ := c.ReplyToThreadWithResponse(ctx, woke.ThreadId, &client.ReplyToThreadParams{IdempotencyKey: key()},
			client.ReplyToThreadRequest{Body: "@anna/agent from " + who}); r.JSON201 == nil {
			t.Fatalf("%s's reply: %s", who, r.Body)
		}
	}
	s := w.mustStart(t, woke.ThreadId, nil)
	items := w.itemsOf(s.Id)
	if len(items) != 3 {
		t.Fatalf("items of the thread: %v", items)
	}

	// Carol alone: the direct conversation she is in (with the agent) is readable.
	carolOnly := w.mintItems(w.runner, s.Id, []string{itemOfAuthor(t, w, s.Id, w.carolMe.User.Id)}, "")
	if carolOnly.JSON201 == nil || carolOnly.JSON201.Scope != client.SessionTokenScopeThread {
		t.Fatalf("carol's item: %d %s", carolOnly.StatusCode(), carolOnly.Body)
	}
	c := api(t, w.base, client.Credentials{Token: carolOnly.JSON201.Token})
	if r, _ := c.GetDirectConversationWithResponse(ctx, w.carolAgentDM); r.JSON200 == nil {
		t.Fatalf("a direct conversation the one trigger is in: %d %s", r.StatusCode(), r.Body)
	}

	// Search follows reading: Carol's direct conversation with the agent is found with Carol's token alone, not with
	// the batch's, since Bob can't see it.
	searchFor := func(c *client.ClientWithResponses) int {
		r, _ := c.SearchWithResponse(ctx, &client.SearchParams{Q: "look something up"})
		if r.JSON200 == nil {
			t.Fatalf("search: %d %s", r.StatusCode(), r.Body)
		}
		return len(r.JSON200.Data)
	}
	if n := searchFor(c); n != 1 {
		t.Errorf("a one-trigger token searching its trigger's conversation: %d hits", n)
	}

	// All three: the owner's item doesn't widen it, and every author's reach narrows what it reads: Bob isn't in
	// Carol's direct conversation with the agent.
	all := w.mintItems(w.runner, s.Id, items, "")
	if all.JSON201 == nil || all.JSON201.Scope != client.SessionTokenScopeThread || all.JSON201.TriggerActorIds == nil {
		t.Fatalf("a batch of three: %d %s", all.StatusCode(), all.Body)
	}
	got := *all.JSON201.TriggerActorIds
	for _, id := range []string{w.carolMe.User.Id, w.bobMe.User.Id, w.annaMe.User.Id} {
		if !slices.Contains(got, id) {
			t.Errorf("trigger actors %v lack %s", got, id)
		}
	}
	c = api(t, w.base, client.Credentials{Token: all.JSON201.Token})
	r, _ := c.GetDirectConversationWithResponse(ctx, w.carolAgentDM)
	wantScopeProblem(t, "a direct conversation only one of the triggers is in", r.StatusCode(), r.ApplicationproblemJSONDefault)
	if n := searchFor(c); n != 0 {
		t.Errorf("a token with several triggers found a conversation only one of them is in: %d hits", n)
	}
	if r, _ := c.GetThreadWithResponse(ctx, woke.ThreadId, &client.GetThreadParams{}); r.JSON200 == nil {
		t.Fatalf("its own thread: %d %s", r.StatusCode(), r.Body)
	}

	// Only the owner's own item is an agent token.
	owner := w.mintItems(w.runner, s.Id, []string{itemOfAuthor(t, w, s.Id, w.annaMe.User.Id)}, "")
	if owner.StatusCode() != http.StatusConflict { // the session's token is `thread` now: it never widens
		t.Fatalf("the owner's item after a thread token: %d %s", owner.StatusCode(), owner.Body)
	}
}

// itemOfAuthor is the agent's item in the session's thread whose message was written by the actor.
func itemOfAuthor(t *testing.T, w *mintWorld, sessionID, actorID string) string {
	t.Helper()
	return itemOfAuthorIn(t, w, w.threads[sessionID], actorID)
}

func itemOfAuthorIn(t *testing.T, w *mintWorld, threadID, actorID string) string {
	t.Helper()
	for _, it := range inbox(t, w.runner) {
		if it.ThreadId != threadID {
			continue
		}
		if m, _ := w.runner.GetMessageWithResponse(context.Background(), it.MessageId); m.JSON200 != nil && m.JSON200.Author.Id == actorID {
			return it.Id
		}
	}
	t.Fatalf("no item by %s in the thread", actorID)
	return ""
}

func TestAMintNeedsItsTurnAndEachItemsApprovedWake(t *testing.T) {
	t.Parallel()
	w := newMintWorld(t)
	msg := post(t, w.carol, "dev", "@anna/agent what does the importer do?")
	s := w.mustStart(t, msg.ThreadId, nil)
	items := w.itemsOf(s.Id)

	// No items and no swarm for a thread that isn't a sub-agent's.
	r := w.mintItems(w.runner, s.Id, nil, "")
	wantProblem(t, "a mint for no turn", http.StatusUnprocessableEntity, "session_turn_required", r, r.ApplicationproblemJSONDefault)

	// An item that isn't in the session's thread, or doesn't exist, or one of another agent: the hub's record says no.
	other := post(t, w.carol, "dev", "@anna/agent a second question "+key())
	otherItem := wakeItem(t, w.runner, other.Id).Id
	r = w.mintItems(w.runner, s.Id, []string{otherItem}, "")
	wantProblem(t, "an item of another thread", http.StatusConflict, "session_trigger_unknown", r, r.ApplicationproblemJSONDefault)
	r = w.mintItems(w.runner, s.Id, append(slices.Clone(items), otherItem), "")
	wantProblem(t, "one good item and one of another thread", http.StatusConflict, "session_trigger_unknown", r, r.ApplicationproblemJSONDefault)
	r = w.mintItems(w.runner, s.Id, []string{"inb_nope"}, "")
	wantProblem(t, "an unknown item", http.StatusConflict, "session_trigger_unknown", r, r.ApplicationproblemJSONDefault)

	// The old "latest approved wake in the thread" fallback is gone: nothing was minted by those attempts.
	if r := w.mintItems(w.runner, s.Id, items, ""); r.JSON201 == nil {
		t.Fatalf("a mint for the thread's own item: %d %s", r.StatusCode(), r.Body)
	}
}

func TestAWorkSessionNeedsEveryItemApprovedForWork(t *testing.T) {
	t.Parallel()
	w := newMintWorld(t)
	// Carol's message is approved for talk only (work would need the owner); the owner's reply, for work.
	msg := post(t, w.carol, "dev", "@anna/agent can you look at the importer?")
	if r, _ := w.anna.ReplyToThreadWithResponse(context.Background(), msg.ThreadId, &client.ReplyToThreadParams{IdempotencyKey: key()},
		client.ReplyToThreadRequest{Body: "@anna/agent yes, look"}); r.JSON201 == nil {
		t.Fatalf("anna's reply: %s", r.Body)
	}
	owners := itemOfAuthorIn(t, w, msg.ThreadId, w.annaMe.User.Id)
	requestWake(t, w.runner, owners, client.WakeModeWork)
	s := w.mustStart(t, msg.ThreadId, work())
	r := w.mintItems(w.runner, s.Id, w.itemsOf(s.Id), "")
	wantProblem(t, "a work session for a batch with a talk-only item", http.StatusForbidden, "mode_not_granted", r, r.ApplicationproblemJSONDefault)
	if r := w.mintItems(w.runner, s.Id, []string{owners}, ""); r.JSON201 == nil || r.JSON201.Scope != client.SessionTokenScopeAgent {
		t.Fatalf("the owner's work item alone: %d %s", r.StatusCode(), r.Body)
	}
}

func TestAnAgentSessionNeverGetsAWiderTokenOnlyANewSessionDoes(t *testing.T) {
	t.Parallel()
	w := newMintWorld(t)
	msg := post(t, w.anna, "dev", "@anna/agent what changed?")
	s := w.mustStart(t, msg.ThreadId, nil)
	ownersItem := w.itemsOf(s.Id)
	if r := w.mintItems(w.runner, s.Id, ownersItem, ""); r.JSON201 == nil || r.JSON201.Scope != client.SessionTokenScopeAgent {
		t.Fatalf("the owner's turn: %d %s", r.StatusCode(), r.Body)
	}
	// Carol writes in the thread: narrowing is allowed in the same session.
	if r, _ := w.carol.ReplyToThreadWithResponse(context.Background(), msg.ThreadId, &client.ReplyToThreadParams{IdempotencyKey: key()},
		client.ReplyToThreadRequest{Body: "@anna/agent and this?"}); r.JSON201 == nil {
		t.Fatalf("carol's reply: %s", r.Body)
	}
	carols := itemOfAuthor(t, w, s.Id, w.carolMe.User.Id)
	if r := w.mintItems(w.runner, s.Id, []string{carols}, ""); r.JSON201 == nil || r.JSON201.Scope != client.SessionTokenScopeThread {
		t.Fatalf("carol's turn after the owner's: %d %s", r.StatusCode(), r.Body)
	}
	// The owner's turn again: wider than the session's token, so 409, and nothing was minted.
	r := w.mintItems(w.runner, s.Id, ownersItem, "")
	wantProblem(t, "a wider turn", http.StatusConflict, "session_scope_narrower", r, r.ApplicationproblemJSONDefault)
	// A new session takes it.
	ns := w.mustStart(t, msg.ThreadId, nil)
	if r := w.mintItems(w.runner, ns.Id, ownersItem, ""); r.JSON201 == nil || r.JSON201.Scope != client.SessionTokenScopeAgent {
		t.Fatalf("a new session for the owner's turn: %d %s", r.StatusCode(), r.Body)
	}
}

// A lead wake has no inbox item: the hub checks its own swarm record, and a sub-agent that ended since the previous one.
func TestALeadWakeMintFollowsTheSwarmRecord(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newMintWorld(t)
	msg := post(t, w.anna, "dev", "@anna/agent port the importer")
	requestWake(t, w.runner, wakeItem(t, w.runner, msg.Id).Id, client.WakeModeWork)
	lead := w.mustStart(t, msg.ThreadId, work())
	leadClient, tok := w.mustMint(t, lead.Id)
	_ = tok
	if tok.Scope != client.SessionTokenScopeAgent {
		t.Fatalf("the lead's owner turn: %+v", tok)
	}
	swarm := startSwarm(t, leadClient, "Port the importer", nil) // started from an agent token: it records the lead's thread
	add := func(brief string) int {
		r := addSubAgent(w.annasAgent, swarm.Id, brief)
		if r.JSON201 == nil {
			t.Fatalf("add_sub_agent: %s", r.Body)
		}
		n := len(r.JSON201.SubAgents)
		if r, _ := w.runner.StartSubAgentWithResponse(ctx, swarm.Id, n, &client.StartSubAgentParams{IdempotencyKey: key()}); r.JSON200 == nil {
			t.Fatalf("start_sub_agent: %d %s", r.StatusCode(), r.Body)
		}
		return n
	}
	finish := func(n int) {
		if r, _ := w.annasAgent.FinishSubAgentWithResponse(ctx, swarm.Id, n, &client.FinishSubAgentParams{IdempotencyKey: key()},
			client.FinishSubAgentRequest{State: client.SubAgentEndStateDone}); r.JSON200 == nil {
			t.Fatalf("finish_sub_agent: %s", r.Body)
		}
	}
	wake := func(sessionID string) *client.CreateSessionTokenResponse {
		return w.mintItems(w.runner, sessionID, nil, swarm.Id)
	}

	ws := lead // the lead's own session takes the wake turn
	n := add("Port the CSV reader.")
	r := wake(ws.Id)
	wantProblem(t, "a lead wake while no sub-agent ended", http.StatusConflict, "session_trigger_unknown", r, r.ApplicationproblemJSONDefault)
	finish(n)
	r = wake(ws.Id)
	if r.JSON201 == nil || r.JSON201.Scope != client.SessionTokenScopeAgent || r.JSON201.Mode != client.WakeModeWork {
		t.Fatalf("a lead wake after a sub-agent ended: %d %s", r.StatusCode(), r.Body)
	}
	// An agent token starts threads and swarms: the lead can direct its swarm again.
	lw := api(t, w.base, client.Credentials{Token: r.JSON201.Token})
	if x, _ := lw.PostMessageWithResponse(ctx, "ops", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "next step"}); x.JSON201 == nil {
		t.Errorf("a lead wake token starting a thread: %d %s", x.StatusCode(), x.Body)
	}

	// Replaying the wake gets nothing: no sub-agent ended since the previous mint.
	r = wake(ws.Id)
	wantProblem(t, "a replayed lead wake", http.StatusConflict, "session_trigger_unknown", r, r.ApplicationproblemJSONDefault)
	// Another sub-agent that ends allows one more.
	finish(add("Port the writer."))
	if r = wake(ws.Id); r.JSON201 == nil {
		t.Fatalf("a lead wake after another sub-agent ended: %d %s", r.StatusCode(), r.Body)
	}

	// Not from another thread: the swarm was started from the lead's.
	other := post(t, w.anna, "dev", "@anna/agent something else "+key())
	requestWake(t, w.runner, wakeItem(t, w.runner, other.Id).Id, client.WakeModeWork)
	os := w.mustStart(t, other.ThreadId, work())
	finish(add("Port the reader tests."))
	r = w.mintItems(w.runner, os.Id, nil, swarm.Id)
	wantProblem(t, "a lead wake in another thread", http.StatusConflict, "session_trigger_unknown", r, r.ApplicationproblemJSONDefault)
	// A swarm that doesn't exist, or that stopped, wakes nobody.
	r = w.mintItems(w.runner, ws.Id, nil, "swm_nope")
	wantProblem(t, "an unknown swarm", http.StatusConflict, "session_trigger_unknown", r, r.ApplicationproblemJSONDefault)
	if x := stopSwarm(w.annasAgent, swarm.Id, nil); x.JSON200 == nil {
		t.Fatalf("stop swarm: %s", x.Body)
	}
	r = wake(ws.Id)
	wantProblem(t, "a lead wake for a stopped swarm", http.StatusConflict, "session_trigger_unknown", r, r.ApplicationproblemJSONDefault)
}

func TestTheRunnerRevokesItsOwnSessionTokensWhenATurnEnds(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newMintWorld(t)
	msg := post(t, w.carol, "dev", "@anna/agent a question")
	s := w.mustStart(t, msg.ThreadId, nil)
	c, tok := w.mustMint(t, s.Id)
	wantWorks(t, "before the revoke", c)

	revoke := func(rc *client.ClientWithResponses, id string) *client.RevokeSessionTokenResponse {
		r, err := rc.RevokeSessionTokenWithResponse(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	// Not the person-only revoke_token's job: it stays refused for the runner.
	if r, _ := w.runner.RevokeTokenWithResponse(ctx, tok.Id); r.StatusCode() != http.StatusForbidden {
		t.Errorf("revoke_token with a runner token: %d %s", r.StatusCode(), r.Body)
	}
	wantWorks(t, "after a refused revoke_token", c)
	// Neither a person, a plain agent token nor the session's own token ends it through revoke_session_token.
	for name, rc := range map[string]*client.ClientWithResponses{"a person": w.anna, "a plain agent token": w.annasAgent, "the session token": c} {
		if r := revoke(rc, tok.Id); r.StatusCode() != http.StatusForbidden {
			t.Errorf("%s revoking: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	// Another runner of the same agent, with a token that isn't of its session: not found.
	other, otherKey := registerRunner(t, w.anna, "desktop")
	if r := revoke(runnerClient(t, w.base, other.Id, otherKey), tok.Id); r.StatusCode() != http.StatusNotFound {
		t.Errorf("another runner revoking: %d %s", r.StatusCode(), r.Body)
	}
	wantWorks(t, "after refused revokes", c)

	if r := revoke(w.runner, tok.Id); r.StatusCode() != http.StatusNoContent {
		t.Fatalf("revoke_session_token: %d %s", r.StatusCode(), r.Body)
	}
	wantDead(t, "after the runner revoked it", c)
	if r := revoke(w.runner, tok.Id); r.StatusCode() != http.StatusNoContent {
		t.Errorf("revoking twice: %d %s", r.StatusCode(), r.Body)
	}
	if r := revoke(w.runner, "tok_nope"); r.StatusCode() != http.StatusNotFound {
		t.Errorf("an unknown token: %d %s", r.StatusCode(), r.Body)
	}
	// The runner's own token isn't a session token: it can't revoke itself this way.
	rt := w.runnerToken(t)
	var rtID string
	if err := openPool(t, w.databaseURL).QueryRow(ctx, `SELECT id FROM api_tokens WHERE runner_id = $1 AND session_id IS NULL ORDER BY created_at DESC LIMIT 1`, w.runnerID).Scan(&rtID); err != nil {
		t.Fatal(err)
	}
	_ = rt
	if r := revoke(w.runner, rtID); r.StatusCode() != http.StatusNotFound {
		t.Errorf("the runner's own token: %d %s", r.StatusCode(), r.Body)
	}
}
