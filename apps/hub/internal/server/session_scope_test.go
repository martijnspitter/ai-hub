package server_test

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/apispec"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Session tokens, slice 1 (ADR-0034 and its Amendment 1, #273): the scope check, with token fixtures that carry a
// scope, a thread and the trigger's actor. Nothing mints them yet.

// scopeWorld is a hub with Anna (and her agent), Bob, Carol and a few threads, and a way to make session tokens.
type scopeWorld struct {
	base        string
	databaseURL string
	dataDir     string // the hub's data directory (HUB_DATA_DIR)
	stop        func() // stops the hub, for a test that starts it again

	anna, bob, carol         *client.ClientWithResponses
	annaMe, bobMe, carolMe   client.Me
	annasAgent               *client.ClientWithResponses // a plain, unscoped agent token
	carolTokenPerson         string
	woke                     client.Message // Carol's message in #dev that woke Anna's agent: the session's thread
	elsewhere                client.Message // Bob's thread in #ops
	annaBobDM, carolAgentDM  string         // Anna ↔ Bob (the owner's other direct), Carol ↔ Anna's agent (the trigger is in it)
	bobCarolDM               string         // Bob ↔ Carol: the trigger sees it, the agent doesn't
	annaBobRoot, carolDMRoot client.Message
}

func newScopeWorld(t *testing.T) *scopeWorld {
	t.Helper()
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	dataDir := t.TempDir()
	base, stop := startServerWith(t, true, databaseURL, func(c *config.Config) { c.DataDir = dataDir })
	w := &scopeWorld{base: base, databaseURL: databaseURL, dataDir: dataDir, stop: stop}
	var annaToken, bobToken, carolToken string
	annaToken, w.annaMe = devUser(t, base, "anna@acme.test", "Anna")
	bobToken, w.bobMe = devUser(t, base, "bob@acme.test", "Bob")
	carolToken, w.carolMe = devUser(t, base, "carol@acme.test", "Carol")
	w.anna, w.bob, w.carol = api(t, base, client.Credentials{Token: annaToken}), api(t, base, client.Credentials{Token: bobToken}), api(t, base, client.Credentials{Token: carolToken})
	w.annasAgent = api(t, base, client.Credentials{Token: agentToken(t, base, annaToken)})
	w.carolTokenPerson = carolToken

	createChannel(t, w.anna, "dev")
	createChannel(t, w.anna, "ops")
	w.woke = post(t, w.carol, "dev", "@anna/agent what did we decide about the migration?")
	w.elsewhere = post(t, w.bob, "ops", "Deploy window is Friday.")

	direct := func(c *client.ClientWithResponses, with, body string) (string, client.Message) {
		dm, _ := c.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: key()},
			client.CreateDirectConversationRequest{Participants: []string{with}})
		conversation := dm.JSON201
		if conversation == nil {
			conversation = dm.JSON200
		}
		if conversation == nil {
			t.Fatalf("create_direct_conversation with %s: %s", with, dm.Body)
		}
		msg, _ := c.PostDirectMessageWithResponse(ctx, conversation.Id, &client.PostDirectMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: body})
		if msg.JSON201 == nil {
			t.Fatalf("post_direct_message: %s", msg.Body)
		}
		return conversation.Id, *msg.JSON201
	}
	w.annaBobDM, w.annaBobRoot = direct(w.anna, "bob", "Private: the salary review.")
	w.carolAgentDM, w.carolDMRoot = direct(w.carol, "anna/agent", "Can you look something up for me?")
	w.bobCarolDM, _ = direct(w.bob, "carol", "Between us.")
	return w
}

// devUser signs a person in and returns their person token and identity.
func devUser(t *testing.T, base, email, name string) (string, client.Me) {
	t.Helper()
	resp, err := api(t, base, client.Credentials{}).CreateDevTokenWithResponse(context.Background(),
		client.DevTokenRequest{Email: openapi_types.Email(email), DisplayName: ptr(name)})
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("sign in %s: %v %s", email, err, resp.Body)
	}
	return resp.JSON201.Token, resp.JSON201.Me
}

// sessionToken inserts a session token for Anna's agent and returns a client using it. Slice 2 mints these; the
// fixture writes the same columns. trigger is the actor id that triggered the turn (thread tokens).
func (w *scopeWorld) sessionToken(t *testing.T, scope, thread, trigger string) *client.ClientWithResponses {
	t.Helper()
	return api(t, w.base, client.Credentials{Token: w.sessionTokenValue(t, scope, thread, trigger)})
}

// sessionTokenValue is sessionToken's raw token, for tests that send the requests themselves.
func (w *scopeWorld) sessionTokenValue(t *testing.T, scope, thread, trigger string) string {
	t.Helper()
	ctx := context.Background()
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		t.Fatal(err)
	}
	token := "hubt_" + base64.RawURLEncoding.EncodeToString(raw)
	sum := sha256.Sum256([]byte(token))
	pool := openPool(t, w.databaseURL)
	var threadID, triggerID *string
	if thread != "" {
		threadID = &thread
	}
	if trigger != "" {
		triggerID = &trigger
	}
	if _, err := pool.Exec(ctx, `INSERT INTO api_tokens (id, user_id, kind, agent_id, token_hash, name, expires_at, scope, thread_id, trigger_actor_id)
		VALUES ($1, $2, 'agent', $3, $4, $5, $6, $7, $8, $9)`,
		kernel.NewID("tok"), w.annaMe.User.Id, w.annaMe.Agent.Id, hex.EncodeToString(sum[:]), "session "+scope, time.Now().Add(time.Hour), scope, threadID, triggerID); err != nil {
		t.Fatal(err)
	}
	return token
}

// woken is the token of a session Carol's message woke: `thread` scope on that thread, Carol as the trigger.
func (w *scopeWorld) woken(t *testing.T) *client.ClientWithResponses {
	return w.sessionToken(t, "thread", w.woke.ThreadId, w.carolMe.User.Id)
}

func wantScopeProblem(t *testing.T, what string, status int, p *client.Problem) {
	t.Helper()
	if status != http.StatusForbidden || p == nil || p.Code != "token_scope" || p.Hint == nil || *p.Hint == "" {
		t.Fatalf("%s: want 403 token_scope with a hint, got %d %+v", what, status, p)
	}
}

func TestThreadTokenReadsWhatTriggerCanSee(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	session := w.woken(t)

	// Every channel, and the threads in them, with the catch-up reads too.
	for name, thread := range map[string]string{"its own thread": w.woke.ThreadId, "another channel's thread": w.elsewhere.ThreadId} {
		if r, _ := session.GetThreadWithResponse(ctx, thread, &client.GetThreadParams{}); r.JSON200 == nil {
			t.Fatalf("get_thread, %s: %d %s", name, r.StatusCode(), r.Body)
		}
		since := client.GetThreadParamsSince("me")
		if r, _ := session.GetThreadWithResponse(ctx, thread, &client.GetThreadParams{Tail: ptr(5), Since: &since}); r.JSON200 == nil {
			t.Fatalf("get_thread with tail and since=me, %s: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	if r, _ := session.GetMessageWithResponse(ctx, w.elsewhere.Id); r.JSON200 == nil {
		t.Fatalf("get_message in another channel: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := session.ListChannelsWithResponse(ctx, &client.ListChannelsParams{}); r.JSON200 == nil || len(r.JSON200.Data) != 2 {
		t.Fatalf("list_channels: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := session.GetChannelWithResponse(ctx, "ops"); r.JSON200 == nil {
		t.Fatalf("get_channel: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := session.ListThreadsWithResponse(ctx, "ops", &client.ListThreadsParams{}); r.JSON200 == nil || len(r.JSON200.Data) != 1 {
		t.Fatalf("list_threads: %d %s", r.StatusCode(), r.Body)
	}

	// The direct conversation the trigger is in (the agent was woken there, say) is open: it is visible to both.
	if r, _ := session.GetDirectConversationWithResponse(ctx, w.carolAgentDM); r.JSON200 == nil {
		t.Fatalf("get_direct_conversation the trigger is in: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := session.GetThreadWithResponse(ctx, w.carolDMRoot.Id, &client.GetThreadParams{}); r.JSON200 == nil {
		t.Fatalf("get_thread in the trigger's direct conversation: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := session.ListDirectConversationThreadsWithResponse(ctx, w.carolAgentDM, &client.ListDirectConversationThreadsParams{}); r.JSON200 == nil || len(r.JSON200.Data) != 1 {
		t.Fatalf("list_direct_conversation_threads: %d %s", r.StatusCode(), r.Body)
	}
	// The list of conversations is the intersection too: the one the trigger is in, not Anna's with Bob.
	list, _ := session.ListDirectConversationsWithResponse(ctx, &client.ListDirectConversationsParams{})
	if list.JSON200 == nil || len(list.JSON200.Data) != 1 || list.JSON200.Data[0].Id != w.carolAgentDM {
		t.Fatalf("list_direct_conversations: %d %s", list.StatusCode(), list.Body)
	}
	// The agent's own reach is wider (it also sees Anna's), which is what the intersection narrows.
	if r, _ := w.annasAgent.ListDirectConversationsWithResponse(ctx, &client.ListDirectConversationsParams{}); r.JSON200 == nil || len(r.JSON200.Data) != 2 {
		t.Fatalf("an ordinary agent token lists both its conversations: %d %s", r.StatusCode(), r.Body)
	}
}

func TestThreadTokenNeverReadsOwnersOtherDirects(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	session := w.woken(t)

	// Anna's conversation with Bob: the agent sees it, the trigger (Carol) doesn't.
	r1, _ := session.GetThreadWithResponse(ctx, w.annaBobRoot.Id, &client.GetThreadParams{Tail: ptr(3)})
	wantScopeProblem(t, "get_thread in the owner's other direct", r1.StatusCode(), r1.ApplicationproblemJSONDefault)
	r2, _ := session.GetMessageWithResponse(ctx, w.annaBobRoot.Id)
	wantScopeProblem(t, "get_message in the owner's other direct", r2.StatusCode(), r2.ApplicationproblemJSONDefault)
	r3, _ := session.GetDirectConversationWithResponse(ctx, w.annaBobDM)
	wantScopeProblem(t, "get_direct_conversation", r3.StatusCode(), r3.ApplicationproblemJSONDefault)
	r4, _ := session.ListDirectConversationThreadsWithResponse(ctx, w.annaBobDM, &client.ListDirectConversationThreadsParams{})
	wantScopeProblem(t, "list_direct_conversation_threads", r4.StatusCode(), r4.ApplicationproblemJSONDefault)
	// Bob ↔ Carol: the trigger sees it, the agent doesn't: not in the intersection either.
	r5, _ := session.GetDirectConversationWithResponse(ctx, w.bobCarolDM)
	wantScopeProblem(t, "get_direct_conversation of a conversation only the trigger is in", r5.StatusCode(), r5.ApplicationproblemJSONDefault)

	// The same reads work for the agent's ordinary token and for an `agent`-scoped session (the owner's own turn).
	owner := w.sessionToken(t, "agent", w.woke.ThreadId, "")
	for name, c := range map[string]*client.ClientWithResponses{"ordinary agent token": w.annasAgent, "agent-scoped session": owner} {
		if r, _ := c.GetThreadWithResponse(ctx, w.annaBobRoot.Id, &client.GetThreadParams{}); r.JSON200 == nil {
			t.Fatalf("%s reads the owner's direct: %d %s", name, r.StatusCode(), r.Body)
		}
	}
}

func TestThreadTokenCannotPostOutsideItsThread(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	session := w.woken(t)
	say := func(thread string) *client.ReplyToThreadResponse {
		r, _ := session.ReplyToThreadWithResponse(ctx, thread, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "hello"})
		return r
	}

	// Its own thread: by root id and by the id of any reply in it (the server resolves the thread).
	own := say(w.woke.ThreadId)
	if own.JSON201 == nil {
		t.Fatalf("reply in its own thread: %d %s", own.StatusCode(), own.Body)
	}
	if r := say(own.JSON201.Id); r.JSON201 == nil {
		t.Fatalf("reply by a reply's id in its own thread: %d %s", r.StatusCode(), r.Body)
	}
	// Anywhere else it is refused, whatever message of that thread the call names.
	elsewhereReply := reply(t, w.bob, w.elsewhere.ThreadId, "Friday evening.")
	for name, id := range map[string]string{"another channel's root": w.elsewhere.Id, "another channel's reply": elsewhereReply.Id, "a direct conversation": w.carolDMRoot.Id} {
		r := say(id)
		wantScopeProblem(t, "reply_to_thread in "+name, r.StatusCode(), r.ApplicationproblemJSONDefault)
	}
	// Other writes in other threads.
	theirs := reply(t, w.annasAgent, w.elsewhere.ThreadId, "Noted.") // the agent's own message, in another thread
	edit, _ := session.EditMessageWithResponse(ctx, theirs.Id, &client.EditMessageParams{IfMatch: "1", IdempotencyKey: key()}, client.EditMessageRequest{Body: ptr("edited")})
	wantScopeProblem(t, "edit_message in another thread", edit.StatusCode(), edit.ApplicationproblemJSONDefault)
	del, _ := session.DeleteMessageWithResponse(ctx, theirs.Id, &client.DeleteMessageParams{IdempotencyKey: key()})
	wantScopeProblem(t, "delete_message in another thread", del.StatusCode(), del.ApplicationproblemJSONDefault)
	mark, _ := session.MarkThreadReadWithResponse(ctx, w.elsewhere.ThreadId, &client.MarkThreadReadParams{IdempotencyKey: key()}, client.MarkThreadReadJSONRequestBody{})
	wantScopeProblem(t, "mark_thread_read in another thread", mark.StatusCode(), mark.ApplicationproblemJSONDefault)
	// Posting into channels, starting threads and conversations needs the `agent` scope.
	posted, _ := session.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "new thread"})
	wantScopeProblem(t, "post_message", posted.StatusCode(), posted.ApplicationproblemJSONDefault)
	dm, _ := session.PostDirectMessageWithResponse(ctx, w.carolAgentDM, &client.PostDirectMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "new thread"})
	wantScopeProblem(t, "post_direct_message", dm.StatusCode(), dm.ApplicationproblemJSONDefault)
	made, _ := session.CreateChannelWithResponse(ctx, &client.CreateChannelParams{IdempotencyKey: key()}, client.CreateChannelRequest{Name: "mine"})
	wantScopeProblem(t, "create_channel", made.StatusCode(), made.ApplicationproblemJSONDefault)
	// An ask is a message too: in its thread only, never in a new direct thread.
	ask := func(thread *string) *client.CreateAskResponse {
		r, _ := session.CreateAskWithResponse(ctx, &client.CreateAskParams{IdempotencyKey: key()},
			completeAsk(client.CreateAskRequest{Kind: client.CreateAskKindText, Question: "Which one?", For: []string{"carol"}, ThreadId: thread}))
		return r
	}
	if r := ask(&w.woke.ThreadId); r.JSON201 == nil {
		t.Fatalf("create_ask in its own thread: %d %s", r.StatusCode(), r.Body)
	}
	r := ask(&w.elsewhere.ThreadId)
	wantScopeProblem(t, "create_ask in another thread", r.StatusCode(), r.ApplicationproblemJSONDefault)
	r = ask(nil)
	wantScopeProblem(t, "create_ask without a thread", r.StatusCode(), r.ApplicationproblemJSONDefault)
	// Memory is in reach (ADR-0034 decision 6).
	if r, _ := session.AddMemoryEntryWithResponse(ctx, &client.AddMemoryEntryParams{IdempotencyKey: key()}, client.MemoryEntryRequest{Text: "Carol prefers short answers."}); r.JSON201 == nil {
		t.Fatalf("add_memory_entry: %d %s", r.StatusCode(), r.Body)
	}
	// Nothing leaked into the other threads.
	if got, _ := w.bob.GetThreadWithResponse(ctx, w.elsewhere.ThreadId, &client.GetThreadParams{}); got.JSON200 == nil || len(got.JSON200.Messages) != 3 {
		t.Fatalf("the other thread must hold only what was there before (root, Bob, the agent): %s", got.Body)
	}
}

func TestAgentTokenCannotAdministerTokensOrRunners(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	owner := w.sessionToken(t, "agent", w.woke.ThreadId, "")

	// Owner-only operations stay owner-only (an agent credential, whatever its scope).
	if r, _ := owner.CreateAgentTokenWithResponse(ctx, client.CreateAgentTokenRequest{}); r.StatusCode() != http.StatusForbidden || r.ApplicationproblemJSONDefault.Code != "person_only" {
		t.Fatalf("create_agent_token: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := owner.ListTokensWithResponse(ctx, &client.ListTokensParams{}); r.StatusCode() != http.StatusForbidden || r.ApplicationproblemJSONDefault.Code != "person_only" {
		t.Fatalf("list_tokens: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := owner.RegisterRunnerWithResponse(ctx, &client.RegisterRunnerParams{IdempotencyKey: key()}, client.RegisterRunnerRequest{Name: ptr("x"), PublicKey: "AAAA"}); r.StatusCode() != http.StatusForbidden || r.ApplicationproblemJSONDefault.Code != "person_only" {
		t.Fatalf("register_runner: %d %s", r.StatusCode(), r.Body)
	}
	// Token and runner operations no session token has a scope for.
	revoke, _ := owner.RevokeCurrentTokenWithResponse(ctx)
	wantScopeProblem(t, "revoke_current_token", revoke.StatusCode(), revoke.ApplicationproblemJSONDefault)
	runners, _ := owner.ListRunnersWithResponse(ctx, &client.ListRunnersParams{})
	wantScopeProblem(t, "list_runners", runners.StatusCode(), runners.ApplicationproblemJSONDefault)
	status, _ := owner.ReportRunnerStatusWithResponse(ctx, &client.ReportRunnerStatusParams{IdempotencyKey: key()}, client.RunnerStatusRequest{Presence: client.RunnerPresenceIdle})
	wantScopeProblem(t, "report_runner_status", status.StatusCode(), status.ApplicationproblemJSONDefault)
	sessions, _ := owner.ListThreadSessionsWithResponse(ctx, &client.ListThreadSessionsParams{})
	wantScopeProblem(t, "list_thread_sessions", sessions.StatusCode(), sessions.ApplicationproblemJSONDefault)

	// What the owner's own turn can do stays: everything else the agent can.
	if r, _ := owner.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "Starting."}); r.JSON201 == nil {
		t.Fatalf("post_message with an agent-scoped session: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := owner.GetBootstrapWithResponse(ctx, &client.GetBootstrapParams{}); r.JSON200 == nil {
		t.Fatalf("get_bootstrap: %d %s", r.StatusCode(), r.Body)
	}
	// The plain agent token, as before: no scope check applies.
	if r, _ := w.annasAgent.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "Hi."}); r.JSON201 == nil {
		t.Fatalf("an ordinary agent token still posts: %d %s", r.StatusCode(), r.Body)
	}
	// And a session token is an agent: a thread-scoped one is refused the same operations.
	thread := w.woken(t)
	if r, _ := thread.ListRunnersWithResponse(ctx, &client.ListRunnersParams{}); r.StatusCode() != http.StatusForbidden || r.ApplicationproblemJSONDefault.Code != "token_scope" {
		t.Fatalf("list_runners with a thread token: %d %s", r.StatusCode(), r.Body)
	}
}

func TestBriefTokenOnlyBriefThread(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	// The lead (an ordinary token, as the daemon starts it today) starts a swarm with one sub-agent.
	swarm := startSwarm(t, w.annasAgent, "Port the importer", nil)
	if r := addSubAgent(w.annasAgent, swarm.Id, "Port the CSV reader."); r.JSON201 == nil {
		t.Fatalf("add_sub_agent: %s", r.Body)
	}
	got, _ := w.annasAgent.GetSwarmWithResponse(ctx, swarm.Id, &client.GetSwarmParams{})
	briefThread := got.JSON200.SubAgents[0].ThreadId
	session := w.sessionToken(t, "brief", briefThread, "")

	if r, _ := session.GetThreadWithResponse(ctx, briefThread, &client.GetThreadParams{}); r.JSON200 == nil {
		t.Fatalf("get_thread on the brief thread: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := session.ReplyToThreadWithResponse(ctx, briefThread, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "Reader ported."}); r.JSON201 == nil {
		t.Fatalf("reply on the brief thread: %d %s", r.StatusCode(), r.Body)
	}
	// Nothing else: not a channel's thread, not the channels, not memory, not the directory, not the swarm itself.
	other, _ := session.GetThreadWithResponse(ctx, w.woke.ThreadId, &client.GetThreadParams{})
	wantScopeProblem(t, "get_thread in a channel", other.StatusCode(), other.ApplicationproblemJSONDefault)
	reachOther, _ := session.ReplyToThreadWithResponse(ctx, w.woke.ThreadId, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "x"})
	wantScopeProblem(t, "reply_to_thread in a channel", reachOther.StatusCode(), reachOther.ApplicationproblemJSONDefault)
	direct, _ := session.GetThreadWithResponse(ctx, w.carolDMRoot.Id, &client.GetThreadParams{})
	wantScopeProblem(t, "get_thread in a direct conversation the trigger is in", direct.StatusCode(), direct.ApplicationproblemJSONDefault)
	channels, _ := session.ListChannelsWithResponse(ctx, &client.ListChannelsParams{})
	wantScopeProblem(t, "list_channels", channels.StatusCode(), channels.ApplicationproblemJSONDefault)
	memory, _ := session.ListMemoryWithResponse(ctx, &client.ListMemoryParams{})
	wantScopeProblem(t, "list_memory", memory.StatusCode(), memory.ApplicationproblemJSONDefault)
	me, _ := session.GetMeWithResponse(ctx, &client.GetMeParams{})
	wantScopeProblem(t, "get_me", me.StatusCode(), me.ApplicationproblemJSONDefault)
	swarms, _ := session.ListSwarmsWithResponse(ctx, &client.ListSwarmsParams{})
	wantScopeProblem(t, "list_swarms", swarms.StatusCode(), swarms.ApplicationproblemJSONDefault)
	posted, _ := session.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "x"})
	wantScopeProblem(t, "post_message", posted.StatusCode(), posted.ApplicationproblemJSONDefault)
}

func TestSessionTokenInboxIsThreadFiltered(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	// Two more items for Anna's agent: in the thread of the session, and in another thread.
	reply(t, w.carol, w.woke.ThreadId, "@anna/agent are you there?")
	other := post(t, w.bob, "ops", "@anna/agent can you check the deploy?")
	session := w.woken(t)

	own, _ := session.ListInboxWithResponse(ctx, &client.ListInboxParams{})
	if own.JSON200 == nil || len(own.JSON200.Data) == 0 {
		t.Fatalf("list_inbox: %d %s", own.StatusCode(), own.Body)
	}
	for _, it := range own.JSON200.Data {
		if it.ThreadId != w.woke.ThreadId {
			t.Errorf("the session's inbox holds an item of thread %s: %+v", it.ThreadId, it)
		}
	}
	all, _ := w.annasAgent.ListInboxWithResponse(ctx, &client.ListInboxParams{})
	var elsewhere client.InboxItem
	for _, it := range all.JSON200.Data {
		if it.ThreadId == other.ThreadId {
			elsewhere = it
		}
	}
	if elsewhere.Id == "" || len(all.JSON200.Data) <= len(own.JSON200.Data) {
		t.Fatalf("the agent's whole inbox must hold more than the session's: %d vs %d", len(all.JSON200.Data), len(own.JSON200.Data))
	}

	// next_inbox_item only hands out items of the thread, and the others can't be acted on.
	for range own.JSON200.Data {
		next := nextItem(t, session, client.NextInboxItemParams{})
		if next == nil || next.ThreadId != w.woke.ThreadId {
			t.Fatalf("next_inbox_item: %+v", next)
		}
	}
	if next := nextItem(t, session, client.NextInboxItemParams{}); next != nil {
		t.Fatalf("next_inbox_item handed out an item of another thread: %+v", next)
	}
	for name, call := range map[string]func() (int, *client.Problem){
		"ack": func() (int, *client.Problem) {
			r, _ := session.AckInboxItemWithResponse(ctx, elsewhere.Id, &client.AckInboxItemParams{IdempotencyKey: key()})
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		},
		"complete": func() (int, *client.Problem) {
			r, _ := session.CompleteInboxItemWithResponse(ctx, elsewhere.Id, &client.CompleteInboxItemParams{IdempotencyKey: key()})
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		},
		"dismiss": func() (int, *client.Problem) {
			r, _ := session.DismissInboxItemWithResponse(ctx, elsewhere.Id, &client.DismissInboxItemParams{IdempotencyKey: key()})
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		},
	} {
		if status, p := call(); status != http.StatusNotFound || p == nil || p.Code != "inbox_item_not_found" {
			t.Errorf("%s of an item in another thread: %d %+v", name, status, p)
		}
	}
	// It is untouched for the agent.
	if r, _ := w.annasAgent.AckInboxItemWithResponse(ctx, elsewhere.Id, &client.AckInboxItemParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("the ordinary agent token acks it: %d %s", r.StatusCode(), r.Body)
	}
}

func TestSwarmBriefThreadsAreInScope(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	// A lead session of the owner's own turn, in the woken thread, starts a swarm: the token's thread is recorded.
	lead := w.sessionToken(t, "agent", w.woke.ThreadId, "")
	swarm := startSwarm(t, lead, "Port the importer", nil)
	if r := addSubAgent(lead, swarm.Id, "Port the CSV reader."); r.JSON201 == nil {
		t.Fatalf("add_sub_agent: %s", r.Body)
	}
	got, _ := lead.GetSwarmWithResponse(ctx, swarm.Id, &client.GetSwarmParams{})
	brief := got.JSON200.SubAgents[0].ThreadId
	// A swarm started with an ordinary token isn't tied to any thread.
	unrelated := startSwarm(t, w.annasAgent, "Something else", nil)
	if r := addSubAgent(w.annasAgent, unrelated.Id, "Unrelated."); r.JSON201 == nil {
		t.Fatalf("add_sub_agent: %s", r.Body)
	}
	got2, _ := w.annasAgent.GetSwarmWithResponse(ctx, unrelated.Id, &client.GetSwarmParams{})
	unrelatedBrief := got2.JSON200.SubAgents[0].ThreadId

	// A later session woken in that thread reads and replies in the swarm's brief threads...
	session := w.woken(t)
	if r, _ := session.GetThreadWithResponse(ctx, brief, &client.GetThreadParams{}); r.JSON200 == nil {
		t.Fatalf("get_thread on a brief thread of a swarm started from its thread: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := session.ReplyToThreadWithResponse(ctx, brief, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "Thanks, merging."}); r.JSON201 == nil {
		t.Fatalf("reply on a brief thread: %d %s", r.StatusCode(), r.Body)
	}
	// ...but not in other swarms', and a session in another thread has none.
	closed, _ := session.GetThreadWithResponse(ctx, unrelatedBrief, &client.GetThreadParams{})
	wantScopeProblem(t, "get_thread on another swarm's brief thread", closed.StatusCode(), closed.ApplicationproblemJSONDefault)
	elsewhere := w.sessionToken(t, "thread", w.elsewhere.ThreadId, w.bobMe.User.Id)
	closed, _ = elsewhere.GetThreadWithResponse(ctx, brief, &client.GetThreadParams{})
	wantScopeProblem(t, "get_thread on a brief thread from a session in another thread", closed.StatusCode(), closed.ApplicationproblemJSONDefault)
	denied, _ := elsewhere.ReplyToThreadWithResponse(ctx, brief, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "x"})
	wantScopeProblem(t, "reply_to_thread on a brief thread from a session in another thread", denied.StatusCode(), denied.ApplicationproblemJSONDefault)
}

// TestEverySpecRunnerOnlyOperationRefusesOtherTokens walks the spec for `x-runner-only`: nothing but a runner's token may
// call such an operation (ADR-0034 decision 2). create_session_token (slice 2) is the first operation marked; the
// middleware is also tested with a synthetic marker in api_internal_test.go.
func TestEverySpecRunnerOnlyOperationRefusesOtherTokens(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	doc, err := apispec.Document()
	if err != nil {
		t.Fatal(err)
	}
	pathParam := regexp.MustCompile(`\{[^}]+\}`)
	annaToken, _ := devUser(t, w.base, "anna@acme.test", "Anna")
	tokens := map[string]string{"person": annaToken}
	paths, _ := doc["paths"].(map[string]any)
	for path, item := range paths {
		ops, _ := item.(map[string]any)
		for method, raw := range ops {
			op, _ := raw.(map[string]any)
			if runnerOnly, _ := op["x-runner-only"].(bool); !runnerOnly {
				continue
			}
			id, _ := op["operationId"].(string)
			for kind, token := range tokens {
				t.Run(id+"/"+kind, func(t *testing.T) {
					url := w.base + "/v1" + pathParam.ReplaceAllString(path, "x")
					req, _ := http.NewRequestWithContext(ctx, strings.ToUpper(method), url, strings.NewReader("{}"))
					req.Header.Set("Authorization", "Bearer "+token)
					req.Header.Set("Content-Type", "application/json")
					req.Header.Set("Idempotency-Key", key())
					resp, err := http.DefaultClient.Do(req)
					if err != nil {
						t.Fatal(err)
					}
					defer func() { _ = resp.Body.Close() }()
					if resp.StatusCode != http.StatusForbidden {
						t.Fatalf("%s %s with a %s token: %d", method, path, kind, resp.StatusCode)
					}
				})
			}
		}
	}
}
