package server_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Session tokens, slice 2 (ADR-0034, #274): the daemon mints, with its runner token, the token a session runs with.
// The hub decides the scope and the mode from its own wake and handoff records, and ends the token with its session.

// mintWorld is the scope world (Anna and her agent, Bob, Carol, #dev and #ops) with Anna's runner and a policy that
// lets anyone wake her agent for talk, so Carol's messages are approved wakes.
type mintWorld struct {
	*scopeWorld
	runnerID string
	key      ed25519.PrivateKey
	runner   *client.ClientWithResponses
	t        *testing.T
	threads  map[string]string // session id -> its thread, for the sessions this world started
}

func newMintWorld(t *testing.T) *mintWorld {
	t.Helper()
	w := &mintWorld{scopeWorld: newScopeWorld(t), t: t, threads: map[string]string{}}
	auto := client.WakeRuleAuto
	if r, _ := w.anna.SetAgentPolicyWithResponse(context.Background(), &client.SetAgentPolicyParams{IdempotencyKey: key()},
		client.SetAgentPolicyRequest{WakeTalk: &auto}); r.JSON200 == nil {
		t.Fatalf("set_agent_policy: %s", r.Body)
	}
	runner, priv := registerRunner(t, w.anna, "laptop")
	w.runnerID, w.key = runner.Id, priv
	w.runner = runnerClient(t, w.base, runner.Id, priv)
	repos := []string{"github.com/acme/web-app"}
	if r := reportStatus(w.runner, client.RunnerPresenceIdle, nil, &repos); r.JSON200 == nil {
		t.Fatalf("report_runner_status: %s", r.Body)
	}
	return w
}

// wakeItem is the agent's inbox item for a message.
func wakeItem(t *testing.T, c *client.ClientWithResponses, messageID string) client.InboxItem {
	t.Helper()
	for _, it := range inbox(t, c) {
		if it.MessageId == messageID {
			return it
		}
	}
	t.Fatalf("no inbox item for message %s", messageID)
	return client.InboxItem{}
}

func (w *mintWorld) start(c *client.ClientWithResponses, threadID string, mode *client.WakeMode, repo *string, extra ...client.RequestEditorFn) *client.StartThreadSessionResponse {
	r, _ := c.StartThreadSessionWithResponse(context.Background(), &client.StartThreadSessionParams{IdempotencyKey: key()},
		client.StartThreadSessionRequest{ThreadId: threadID, Harness: "pi", ResumeId: "r-" + key(), Mode: mode, Holder: "daemon-1", Repo: repo}, extra...)
	if r.JSON201 != nil {
		w.threads[r.JSON201.Id] = threadID
	}
	return r
}

// itemsOf are the ids of the agent's inbox items in the session's thread: what a daemon's turn for them runs for.
func (w *mintWorld) itemsOf(sessionID string) []string {
	var ids []string
	for _, it := range inbox(w.t, w.runner) {
		if thread, ok := w.threads[sessionID]; ok && it.ThreadId == thread {
			ids = append(ids, it.Id)
		}
	}
	return ids
}

// mintItems is a mint for these items (and a swarm, for a lead wake).
func (w *mintWorld) mintItems(c *client.ClientWithResponses, sessionID string, items []string, swarmID string, extra ...client.RequestEditorFn) *client.CreateSessionTokenResponse {
	req := client.CreateSessionTokenRequest{SessionId: sessionID}
	if len(items) > 0 {
		req.ItemIds = &items
	}
	if swarmID != "" {
		req.SwarmId = &swarmID
	}
	r, err := c.CreateSessionTokenWithResponse(context.Background(), req, extra...)
	if err != nil {
		panic(err)
	}
	return r
}

func (w *mintWorld) mustStart(t *testing.T, threadID string, mode *client.WakeMode) client.ThreadSession {
	t.Helper()
	r := w.start(w.runner, threadID, mode, nil)
	if r.JSON201 == nil {
		t.Fatalf("start_thread_session: %d %s", r.StatusCode(), r.Body)
	}
	return *r.JSON201
}

func (w *mintWorld) mint(c *client.ClientWithResponses, sessionID string, extra ...client.RequestEditorFn) *client.CreateSessionTokenResponse {
	return w.mintItems(c, sessionID, w.itemsOf(sessionID), "", extra...)
}

func (w *mintWorld) mustMint(t *testing.T, sessionID string) (*client.ClientWithResponses, client.SessionTokenResponse) {
	t.Helper()
	r := w.mint(w.runner, sessionID)
	if r.JSON201 == nil {
		t.Fatalf("create_session_token: %d %s", r.StatusCode(), r.Body)
	}
	return api(t, w.base, client.Credentials{Token: r.JSON201.Token}), *r.JSON201
}

func work() *client.WakeMode { m := client.WakeModeWork; return &m }
func talk() *client.WakeMode { m := client.WakeModeTalk; return &m }

// wantWorks and wantDead say whether a token still authenticates.
func wantWorks(t *testing.T, what string, c *client.ClientWithResponses) {
	t.Helper()
	if r, _ := c.GetMeWithResponse(context.Background(), &client.GetMeParams{}); r.JSON200 == nil {
		t.Fatalf("%s: the token should work: %d %s", what, r.StatusCode(), r.Body)
	}
}

func wantDead(t *testing.T, what string, c *client.ClientWithResponses) {
	t.Helper()
	if r, _ := c.GetMeWithResponse(context.Background(), &client.GetMeParams{}); r.StatusCode() != http.StatusUnauthorized {
		t.Fatalf("%s: the token should be dead (401), got %d %s", what, r.StatusCode(), r.Body)
	}
}

func TestSessionTokensAreMintedOnlyWithARunnerToken(t *testing.T) {
	t.Parallel()
	w := newMintWorld(t)
	msg := post(t, w.carol, "dev", "@anna/agent look at the importer")
	s := w.mustStart(t, msg.ThreadId, nil)

	// A person, a plain agent token, and a session token: all refused, and nothing is minted.
	_, session := w.mustMint(t, s.Id)
	sessionClient := api(t, w.base, client.Credentials{Token: session.Token})
	for name, c := range map[string]*client.ClientWithResponses{"a person": w.anna, "a plain agent token": w.annasAgent, "a session token": sessionClient} {
		r := w.mint(c, s.Id)
		if r.StatusCode() != http.StatusForbidden || r.ApplicationproblemJSONDefault == nil || r.ApplicationproblemJSONDefault.Code != "runner_only" {
			t.Errorf("%s minting: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	// The refused attempts didn't end the session's token.
	wantWorks(t, "after refused mints", sessionClient)

	// Another runner of the same agent can't mint for a session it didn't start; an unknown session is not found.
	other, otherKey := registerRunner(t, w.anna, "desktop")
	otherRunner := runnerClient(t, w.base, other.Id, otherKey)
	if r := w.mint(otherRunner, s.Id); r.StatusCode() != http.StatusNotFound {
		t.Errorf("another runner's mint: %d %s", r.StatusCode(), r.Body)
	}
	if r := w.mint(w.runner, "ses_nope"); r.StatusCode() != http.StatusNotFound {
		t.Errorf("an unknown session: %d %s", r.StatusCode(), r.Body)
	}
	// Nothing to mint for.
	if r, _ := w.runner.CreateSessionTokenWithResponse(context.Background(), client.CreateSessionTokenRequest{}); r.StatusCode() < 400 || r.StatusCode() >= 500 {
		t.Errorf("a mint for no session: %d %s", r.StatusCode(), r.Body)
	}
}

// The scope follows the trigger the hub recorded, never the request.
func TestSessionTokenScopeFollowsTheTrigger(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newMintWorld(t)
	say := func(c *client.ClientWithResponses, thread string) (int, *client.Problem) {
		r, _ := c.ReplyToThreadWithResponse(ctx, thread, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "on it"})
		return r.StatusCode(), r.ApplicationproblemJSONDefault
	}
	startsThread := func(c *client.ClientWithResponses) int {
		r, _ := c.PostMessageWithResponse(ctx, "ops", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "a new thread"})
		return r.StatusCode()
	}

	t.Run("someone else's message is a thread token, with the trigger's actor", func(t *testing.T) {
		msg := post(t, w.carol, "dev", "@anna/agent what did we decide about the migration?")
		s := w.mustStart(t, msg.ThreadId, nil)
		session, tok := w.mustMint(t, s.Id)
		if tok.Scope != client.SessionTokenScopeThread || tok.Mode != client.WakeModeTalk || tok.ThreadId != msg.ThreadId ||
			tok.TriggerActorId == nil || *tok.TriggerActorId != w.carolMe.User.Id || tok.SessionId != s.Id {
			t.Fatalf("the minted token: %+v", tok)
		}
		if code, _ := say(session, msg.ThreadId); code != http.StatusCreated {
			t.Errorf("reply in its thread: %d", code)
		}
		code, p := say(session, w.elsewhere.ThreadId)
		wantScopeProblem(t, "reply in another thread", code, p)
		if startsThread(session) != http.StatusForbidden {
			t.Error("a thread token started a new thread")
		}
		// The trigger's actor reached the token row, and the secret is only stored hashed.
		var scope, trigger, hash string
		if err := openPool(t, w.databaseURL).QueryRow(ctx, `SELECT scope, trigger_actor_id, token_hash FROM api_tokens WHERE id = $1`, tok.Id).Scan(&scope, &trigger, &hash); err != nil {
			t.Fatal(err)
		}
		if scope != "thread" || trigger != w.carolMe.User.Id || hash == tok.Token || strings.Contains(hash, "hubt_") {
			t.Errorf("stored token: scope %q trigger %q hash %q", scope, trigger, hash)
		}
	})

	t.Run("the owner's own message is an agent token, and an owner work wake too (a lead wake is a work turn)", func(t *testing.T) {
		msg := post(t, w.anna, "dev", "@anna/agent look at the importer")
		s := w.mustStart(t, msg.ThreadId, nil)
		session, tok := w.mustMint(t, s.Id)
		if tok.Scope != client.SessionTokenScopeAgent || tok.Mode != client.WakeModeTalk || tok.TriggerActorId != nil {
			t.Fatalf("the owner's talk token: %+v", tok)
		}
		if startsThread(session) != http.StatusCreated {
			t.Error("an agent token couldn't start a thread")
		}
		// Token and runner administration stay closed to it (slice 1), including minting.
		if r := w.mint(session, s.Id); r.StatusCode() != http.StatusForbidden {
			t.Errorf("an agent session token minting: %d", r.StatusCode())
		}

		requestWake(t, w.runner, wakeItem(t, w.runner, msg.Id).Id, client.WakeModeWork)
		ws := w.mustStart(t, msg.ThreadId, nil) // the hub's mode: work, as the wake was approved
		if ws.Mode != client.WakeModeWork {
			t.Fatalf("a mode left out takes the wake's: %s", ws.Mode)
		}
		_, tok = w.mustMint(t, ws.Id)
		if tok.Scope != client.SessionTokenScopeAgent || tok.Mode != client.WakeModeWork {
			t.Fatalf("the owner's work token: %+v", tok)
		}
	})

	t.Run("a client can't override the scope or the mode", func(t *testing.T) {
		msg := post(t, w.carol, "dev", "@anna/agent please fix the importer")
		s := w.mustStart(t, msg.ThreadId, talk())
		spoof := func(_ context.Context, req *http.Request) error {
			for _, h := range []string{"Hub-Scope", "Hub-Session-Scope", "Hub-Mode", "Hub-Session-Mode", "Hub-Trigger", "Hub-Trigger-Actor", "Hub-As"} {
				req.Header.Set(h, "agent")
			}
			req.Header.Set("Hub-Mode", "work")
			return nil
		}
		r := w.mint(w.runner, s.Id, spoof)
		if r.JSON201 == nil || r.JSON201.Scope != client.SessionTokenScopeThread || r.JSON201.Mode != client.WakeModeTalk {
			t.Fatalf("a mint with spoofed headers: %d %s", r.StatusCode(), r.Body)
		}
		// A scope, mode or thread in the body is ignored (the schema has no such fields): the token is still derived.
		for _, body := range []string{`{"session_id":"` + s.Id + `","item_ids":["` + w.itemsOf(s.Id)[0] + `"],"scope":"agent"}`, `{"session_id":"` + s.Id + `","item_ids":["` + w.itemsOf(s.Id)[0] + `"],"mode":"work","thread_id":"` + w.elsewhere.ThreadId + `"}`} {
			req, _ := http.NewRequestWithContext(ctx, http.MethodPost, w.base+"/v1/runner/session-tokens", bytes.NewBufferString(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+w.runnerToken(t))
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			var minted client.SessionTokenResponse
			err = json.NewDecoder(resp.Body).Decode(&minted)
			_ = resp.Body.Close()
			if err != nil || resp.StatusCode != http.StatusCreated || minted.Scope != client.SessionTokenScopeThread ||
				minted.Mode != client.WakeModeTalk || minted.ThreadId != msg.ThreadId {
				t.Errorf("a body that names a scope: %d %+v %v", resp.StatusCode, minted, err)
			}
		}
	})

	t.Run("a sub-agent is a brief token", func(t *testing.T) {
		swarm := startSwarm(t, w.annasAgent, "Port the importer", nil)
		if r := addSubAgent(w.annasAgent, swarm.Id, "Port the CSV reader."); r.JSON201 == nil {
			t.Fatalf("add_sub_agent: %s", r.Body)
		}
		sw := func(c *client.ClientWithResponses) client.Swarm {
			r, _ := c.GetSwarmWithResponse(ctx, swarm.Id, &client.GetSwarmParams{})
			return *r.JSON200
		}
		briefThread := sw(w.annasAgent).SubAgents[0].ThreadId
		// Not running yet: the hub grants it no work session.
		if r := w.start(w.runner, briefThread, work(), nil); r.StatusCode() != http.StatusForbidden {
			t.Fatalf("a session for a sub-agent nobody took: %d %s", r.StatusCode(), r.Body)
		}
		if r, _ := w.runner.StartSubAgentWithResponse(ctx, swarm.Id, 1, &client.StartSubAgentParams{IdempotencyKey: key()}); r.JSON200 == nil {
			t.Fatalf("start_sub_agent: %d %s", r.StatusCode(), r.Body)
		}
		s := w.mustStart(t, briefThread, work()) // no wake record: the brief thread is the hub's own record
		r := w.mint(w.runner, s.Id)
		if r.JSON201 == nil || r.JSON201.Scope != client.SessionTokenScopeBrief || r.JSON201.Mode != client.WakeModeWork || r.JSON201.ThreadId != briefThread || r.JSON201.TriggerActorId != nil {
			t.Fatalf("a sub-agent's token: %d %s", r.StatusCode(), r.Body)
		}
		brief := api(t, w.base, client.Credentials{Token: r.JSON201.Token})
		if code, _ := say(brief, r.JSON201.ThreadId); code != http.StatusCreated {
			t.Errorf("reply on its brief thread: %d", code)
		}
		code, p := say(brief, msgThread(t, w))
		wantScopeProblem(t, "a brief token in another thread", code, p)

		// It ends with the sub-agent.
		if r := stopSwarm(w.annasAgent, swarm.Id, ptr(1)); r.JSON200 == nil {
			t.Fatalf("stop sub-agent: %s", r.Body)
		}
		wantDead(t, "a stopped sub-agent", brief)
		if r := w.mint(w.runner, s.Id); r.StatusCode() != http.StatusConflict {
			t.Errorf("a mint for a sub-agent that was stopped: %d %s", r.StatusCode(), r.Body)
		}
	})
}

func msgThread(t *testing.T, w *mintWorld) string { return w.elsewhere.ThreadId }

// runnerToken is a fresh runner token for raw requests.
func (w *mintWorld) runnerToken(t *testing.T) string {
	t.Helper()
	r := exchange(t, w.base, assertion(t, w.key, w.runnerID, instanceID(t, w.base), time.Now()))
	if r.JSON201 == nil {
		t.Fatalf("create_runner_token: %s", r.Body)
	}
	return r.JSON201.Token
}

// A re-mint ends the previous token. A session's token is bound to the items of its turn: Anna's own reply in the
// thread is another item, and a turn that runs for it too is still `thread` (the narrowest), with both as triggers.
func TestReMintRevokesTheOldTokenAndBindsToTheTurnsItems(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newMintWorld(t)
	msg := post(t, w.carol, "dev", "@anna/agent what changed in the importer?")
	s := w.mustStart(t, msg.ThreadId, nil)
	carolsItem := w.itemsOf(s.Id)
	first, tok1 := w.mustMint(t, s.Id)
	wantWorks(t, "the first token", first)
	second, tok2 := w.mustMint(t, s.Id)
	wantDead(t, "the first token after a re-mint", first)
	wantWorks(t, "the second token", second)
	if tok1.Id == tok2.Id || tok1.Token == tok2.Token {
		t.Fatalf("a re-mint returned the same token")
	}

	// Anna answers in the thread, mentioning her agent: her message is a second item.
	if r, _ := w.anna.ReplyToThreadWithResponse(ctx, msg.ThreadId, &client.ReplyToThreadParams{IdempotencyKey: key()},
		client.ReplyToThreadRequest{Body: "@anna/agent go ahead"}); r.JSON201 == nil {
		t.Fatalf("anna's reply: %s", r.Body)
	}
	both := w.itemsOf(s.Id)
	if len(both) != 2 {
		t.Fatalf("items in the thread: %v", both)
	}
	r := w.mintItems(w.runner, s.Id, both, "")
	if r.JSON201 == nil || r.JSON201.Scope != client.SessionTokenScopeThread || r.JSON201.TriggerActorIds == nil {
		t.Fatalf("a batch with a non-owner item: %d %s", r.StatusCode(), r.Body)
	}
	if got := *r.JSON201.TriggerActorIds; len(got) != 2 || !slices.Contains(got, w.carolMe.User.Id) || !slices.Contains(got, w.annaMe.User.Id) {
		t.Fatalf("a batch's trigger actors: %v", got)
	}
	wantDead(t, "the second token", second)
	// Carol's item alone is just as narrow.
	third, tok3 := w.mintItems(w.runner, s.Id, carolsItem, ""), client.SessionTokenResponse{}
	if third.JSON201 == nil {
		t.Fatalf("carol's item alone: %d %s", third.StatusCode(), third.Body)
	}
	tok3 = *third.JSON201
	if tok3.Scope != client.SessionTokenScopeThread || tok3.TriggerActorId == nil || *tok3.TriggerActorId != w.carolMe.User.Id {
		t.Fatalf("carol's token: %+v", tok3)
	}
}

func TestStartThreadSessionModeComesFromTheHub(t *testing.T) {
	t.Parallel()
	w := newMintWorld(t)
	// Carol's message wakes the agent for talk (auto); work would need the owner (ask_owner).
	msg := post(t, w.carol, "dev", "@anna/agent can you change the importer?")
	item := wakeItem(t, w.runner, msg.Id)

	deny := func(r *client.StartThreadSessionResponse, what string) {
		t.Helper()
		if r.StatusCode() != http.StatusForbidden || r.ApplicationproblemJSONDefault == nil || r.ApplicationproblemJSONDefault.Code != "mode_not_granted" {
			t.Fatalf("%s: %d %s", what, r.StatusCode(), r.Body)
		}
	}
	deny(w.start(w.runner, msg.ThreadId, work(), nil), "work without a work approval")
	if r := requestWake(t, w.runner, item.Id, client.WakeModeWork); r.Decision != client.WakeRuleAskOwner {
		t.Fatalf("work for someone else's message: %+v", r)
	}
	deny(w.start(w.runner, msg.ThreadId, work(), nil), "work while the owner hasn't answered")
	// The same, with headers claiming work.
	claim := func(_ context.Context, req *http.Request) error {
		req.Header.Set("Hub-Mode", "work")
		req.Header.Set("Hub-Session-Mode", "work")
		return nil
	}
	if r := w.start(w.runner, msg.ThreadId, nil, nil, claim); r.JSON201 == nil || r.JSON201.Mode != client.WakeModeTalk {
		t.Fatalf("a start without a mode takes the wake's: %d %s", r.StatusCode(), r.Body)
	}
	// A plain agent token isn't trusted with a mode either.
	deny(w.start(w.annasAgent, msg.ThreadId, work(), nil), "a plain agent token asking for work")

	// The owner approves it for work: now work is granted, and the token copies the mode.
	asks, _ := w.anna.ListAsksWithResponse(context.Background(), &client.ListAsksParams{})
	approved := false
	if asks.JSON200 != nil {
		for _, a := range asks.JSON200.Data {
			if a.Kind == client.AskKindWake && a.State == client.AskStateOpen {
				if r := answerAsk(w.anna, a.Id, "approve"); r.JSON200 != nil {
					approved = true
				}
			}
		}
	}
	if !approved {
		t.Fatalf("no wake ask to approve: %s", asks.Body)
	}
	s := w.start(w.runner, msg.ThreadId, work(), nil)
	if s.JSON201 == nil || s.JSON201.Mode != client.WakeModeWork {
		t.Fatalf("work after the owner approved it: %d %s", s.StatusCode(), s.Body)
	}
	_, tok := w.mustMint(t, s.JSON201.Id)
	if tok.Mode != client.WakeModeWork || tok.Scope != client.SessionTokenScopeThread {
		t.Fatalf("the token of an approved work wake of someone else: %+v", tok)
	}
}

func TestMintChecksTheRunnersRepoInventoryAndATrigger(t *testing.T) {
	t.Parallel()
	w := newMintWorld(t)
	msg := post(t, w.carol, "dev", "@anna/agent what does the importer do?")
	repo := "github.com/acme/web-app"
	if r := w.start(w.runner, msg.ThreadId, talk(), ptr("github.com/acme/infra")); r.StatusCode() != http.StatusUnprocessableEntity {
		t.Fatalf("a session in a repo the runner never reported: %d %s", r.StatusCode(), r.Body)
	}
	s := w.start(w.runner, msg.ThreadId, talk(), &repo)
	if s.JSON201 == nil {
		t.Fatalf("start_thread_session: %s", s.Body)
	}
	if r := w.mint(w.runner, s.JSON201.Id); r.JSON201 == nil {
		t.Fatalf("mint with the repo in the inventory: %d %s", r.StatusCode(), r.Body)
	}
	// The runner stops reporting the repo: the session's token can't be minted again.
	none := []string{}
	if r := reportStatus(w.runner, client.RunnerPresenceIdle, nil, &none); r.JSON200 == nil {
		t.Fatalf("report_runner_status: %s", r.Body)
	}
	if r := w.mint(w.runner, s.JSON201.Id); r.StatusCode() != http.StatusUnprocessableEntity {
		t.Fatalf("mint after the repo left the inventory: %d %s", r.StatusCode(), r.Body)
	}

	// A thread nothing approved a wake for has no trigger to derive a scope from: no token.
	bobThread := post(t, w.bob, "ops", "A thread that never mentioned the agent.")
	loose := w.start(w.runner, bobThread.ThreadId, nil, nil)
	if loose.JSON201 == nil || loose.JSON201.Mode != client.WakeModeTalk {
		t.Fatalf("a session without a wake takes talk: %d %s", loose.StatusCode(), loose.Body)
	}
	if r := w.mintItems(w.runner, loose.JSON201.Id, []string{"inb_unknown"}, ""); r.StatusCode() != http.StatusConflict {
		t.Fatalf("a mint without a trigger: %d %s", r.StatusCode(), r.Body)
	}
}

// Every way a session or its token can end ends the token, and a dead token is the same 401 as any revoked one.
func TestEveryRevocationPathEndsTheToken(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newMintWorld(t)
	pool := openPool(t, w.databaseURL)
	fresh := func(t *testing.T) (client.ThreadSession, *client.ClientWithResponses, client.SessionTokenResponse) {
		t.Helper()
		msg := post(t, w.carol, "dev", "@anna/agent a new question "+key())
		s := w.mustStart(t, msg.ThreadId, nil)
		c, tok := w.mustMint(t, s.Id)
		wantWorks(t, "a fresh token", c)
		return s, c, tok
	}

	t.Run("release", func(t *testing.T) {
		s, c, _ := fresh(t)
		if r := releaseSession(w.runner, s.Id, "daemon-1", client.ReleaseThreadSessionStateIdle); r.JSON200 == nil {
			t.Fatalf("release: %s", r.Body)
		}
		wantDead(t, "after release", c)
	})
	t.Run("stop", func(t *testing.T) {
		s, c, _ := fresh(t)
		if r, _ := w.anna.StopThreadSessionWithResponse(ctx, s.Id, &client.StopThreadSessionParams{IdempotencyKey: key()}); r.JSON200 == nil || !r.JSON200.StopRequested {
			t.Fatalf("stop: %s", r.Body)
		}
		wantWorks(t, "while the holder winds the turn down", c)
		if r := releaseSession(w.runner, s.Id, "daemon-1", client.ReleaseThreadSessionStateEnded); r.JSON200 == nil {
			t.Fatalf("release ended: %s", r.Body)
		}
		wantDead(t, "after the stopped session ended", c)
	})
	t.Run("a new session ends the thread's old one", func(t *testing.T) {
		s, c, _ := fresh(t)
		got, _ := w.runner.ListThreadSessionsWithResponse(ctx, &client.ListThreadSessionsParams{})
		var thread string
		for _, x := range got.JSON200.Data {
			if x.Id == s.Id {
				thread = x.ThreadId
			}
		}
		if next := w.start(w.runner, thread, nil, nil); next.JSON201 == nil {
			t.Fatalf("a new session: %s", next.Body)
		}
		wantDead(t, "after the session ended", c)
	})
	t.Run("the hold expires", func(t *testing.T) {
		s, c, _ := fresh(t)
		if _, err := pool.Exec(ctx, `UPDATE thread_sessions SET held_until = now() - interval '1 second' WHERE id = $1`, s.Id); err != nil {
			t.Fatal(err)
		}
		wantDead(t, "after the hold expired", c)
	})
	t.Run("the token expires", func(t *testing.T) {
		_, c, tok := fresh(t)
		if time.Until(tok.ExpiresAt) > time.Hour+time.Minute || time.Until(tok.ExpiresAt) < 55*time.Minute {
			t.Errorf("a session token lives an hour: expires_at %s", tok.ExpiresAt)
		}
		if _, err := pool.Exec(ctx, `UPDATE api_tokens SET expires_at = now() - interval '1 second' WHERE id = $1`, tok.Id); err != nil {
			t.Fatal(err)
		}
		wantDead(t, "after expiry", c)
	})
	t.Run("the owner's credentials are revoked", func(t *testing.T) {
		_, c, _ := fresh(t)
		if r, _ := w.anna.RevokeUserTokensWithResponse(ctx, w.annaMe.User.Id); r.StatusCode() != http.StatusNoContent {
			t.Fatalf("revoke_user_tokens: %d %s", r.StatusCode(), r.Body)
		}
		wantDead(t, "after the owner's tokens were revoked", c)
	})
}

func TestARevokedRunnerOrDeactivatedOwnerEndsSessionTokens(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	t.Run("the runner is revoked", func(t *testing.T) {
		w := newMintWorld(t)
		msg := post(t, w.carol, "dev", "@anna/agent a question")
		_, c, _ := mintFor(t, w, msg.ThreadId)
		if r, _ := w.anna.RevokeRunnerWithResponse(ctx, w.runnerID); r.StatusCode() != http.StatusNoContent {
			t.Fatalf("revoke_runner: %d %s", r.StatusCode(), r.Body)
		}
		wantDead(t, "after the runner was revoked", c)
	})
	t.Run("the owner is deactivated", func(t *testing.T) {
		w := newMintWorld(t)
		// Bob's agent, Bob's runner, Bob's own message: an agent-scoped token; Anna (admin) deactivates Bob.
		bobAgent := api(t, w.base, client.Credentials{Token: agentToken(t, w.base, w.bobToken(t))})
		bobRunner, bobKey := registerRunner(t, w.bob, "bob's laptop")
		bobsRunner := runnerClient(t, w.base, bobRunner.Id, bobKey)
		msg := post(t, w.bob, "dev", "@bob/agent hello")
		s, err := bobsRunner.StartThreadSessionWithResponse(ctx, &client.StartThreadSessionParams{IdempotencyKey: key()},
			client.StartThreadSessionRequest{ThreadId: msg.ThreadId, Harness: "pi", ResumeId: "r", Holder: "daemon-1"})
		if err != nil || s.JSON201 == nil {
			t.Fatalf("bob's session: %v %s", err, s.Body)
		}
		var bobsItems []string
		for _, it := range inbox(t, bobAgent) {
			bobsItems = append(bobsItems, it.Id)
		}
		m, _ := bobsRunner.CreateSessionTokenWithResponse(ctx, client.CreateSessionTokenRequest{SessionId: s.JSON201.Id, ItemIds: &bobsItems})
		if m.JSON201 == nil || m.JSON201.Scope != client.SessionTokenScopeAgent {
			t.Fatalf("bob's token: %d %s", m.StatusCode(), m.Body)
		}
		c := api(t, w.base, client.Credentials{Token: m.JSON201.Token})
		wantWorks(t, "bob's token", c)
		if r, _ := w.anna.DeactivateUserWithResponse(ctx, w.bobMe.User.Id, &client.DeactivateUserParams{IdempotencyKey: key()}); r.JSON200 == nil {
			t.Fatalf("deactivate_user: %s", r.Body)
		}
		wantDead(t, "after the owner was deactivated", c)
	})
}

func (w *mintWorld) bobToken(t *testing.T) string {
	t.Helper()
	token, _ := devUser(t, w.base, "bob@acme.test", "Bob")
	return token
}

// mintFor starts a session on the thread and mints its token.
func mintFor(t *testing.T, w *mintWorld, threadID string) (client.ThreadSession, *client.ClientWithResponses, client.SessionTokenResponse) {
	t.Helper()
	s := w.mustStart(t, threadID, nil)
	c, tok := w.mustMint(t, s.Id)
	return s, c, tok
}

// The audit trail has ids only: never the token or its hash.
func TestMintingIsAuditedWithoutTheToken(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newMintWorld(t)
	msg := post(t, w.carol, "dev", "@anna/agent a question")
	_, _, tok := mintFor(t, w, msg.ThreadId)
	pool := openPool(t, w.databaseURL)
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM events WHERE type = 'session.token_issued' AND payload->>'token_id' = $1
		AND payload->>'scope' = 'thread' AND payload->>'trigger_actor_id' = $2`, tok.Id, w.carolMe.User.Id).Scan(&n); err != nil || n != 1 {
		t.Fatalf("session.token_issued events: %d %v", n, err)
	}
	var leaked int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM events WHERE payload::text LIKE '%' || $1 || '%' OR payload::text LIKE '%hubt_%'`, tok.Token).Scan(&leaked); err != nil || leaked != 0 {
		t.Fatalf("a token reached the event log: %d %v", leaked, err)
	}
	var stored string
	if err := pool.QueryRow(ctx, `SELECT token_hash FROM api_tokens WHERE id = $1`, tok.Id).Scan(&stored); err != nil || stored == tok.Token {
		t.Fatalf("the token is stored in the clear: %v", err)
	}
}

// A handoff's work is triggered by who handed it off: the token is `thread`, with the requester as the trigger.
func TestAHandoffsSessionTokenIsThreadScopedWithTheRequesterAsTrigger(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newHandoffFixture(t)
	h := f.request(t, f.annasAgent, "bob/agent")
	if h.JSON201 == nil {
		t.Fatalf("create_handoff: %d %s", h.StatusCode(), h.Body)
	}
	if r := answerAsk(f.bob, h.JSON201.AskId, "talk"); r.JSON200 == nil {
		t.Fatalf("answer talk: %d %s", r.StatusCode(), r.Body)
	}
	brief := briefItem(t, f.bobsAg, h.JSON201.Id)
	s, err := f.bobsRunner.StartThreadSessionWithResponse(ctx, &client.StartThreadSessionParams{IdempotencyKey: key()},
		client.StartThreadSessionRequest{ThreadId: brief.ThreadId, Harness: "pi", ResumeId: "r", Holder: "daemon-1"})
	if err != nil || s.JSON201 == nil || s.JSON201.Mode != client.WakeModeTalk {
		t.Fatalf("start_thread_session: %v %s", err, s.Body)
	}
	m, err := f.bobsRunner.CreateSessionTokenWithResponse(ctx, client.CreateSessionTokenRequest{SessionId: s.JSON201.Id, ItemIds: &[]string{brief.Id}})
	if err != nil || m.JSON201 == nil {
		t.Fatalf("create_session_token: %v %s", err, m.Body)
	}
	annasAgent, _ := f.annasAgent.GetMeWithResponse(ctx, &client.GetMeParams{})
	if m.JSON201.Scope != client.SessionTokenScopeThread || m.JSON201.ThreadId != brief.ThreadId ||
		m.JSON201.TriggerActorId == nil || *m.JSON201.TriggerActorId != annasAgent.JSON200.Agent.Id {
		t.Fatalf("a handoff's token: %+v (requester %s)", m.JSON201, annasAgent.JSON200.Agent.Id)
	}
	// A work session isn't granted by a talk-only handoff.
	work := client.WakeModeWork
	if r, _ := f.bobsRunner.StartThreadSessionWithResponse(ctx, &client.StartThreadSessionParams{IdempotencyKey: key()},
		client.StartThreadSessionRequest{ThreadId: brief.ThreadId, Harness: "pi", ResumeId: "r2", Mode: &work, Holder: "daemon-1"}); r.StatusCode() != http.StatusForbidden {
		t.Fatalf("work for a talk-only handoff: %d %s", r.StatusCode(), r.Body)
	}
}
