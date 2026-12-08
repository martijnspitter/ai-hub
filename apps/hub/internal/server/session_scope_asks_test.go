package server_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Session tokens, slice 5 (ADR-0034 "Scope asks", #277): a narrow session asks its owner for one named widening; the
// owner's answer becomes a grant the hub checks on every request that misses the token's scope.

// askedSession is a session Carol's message woke (a `thread` token on that thread, Carol the trigger) and its client.
type askedSession struct {
	session client.ThreadSession
	thread  string
	token   *client.ClientWithResponses
}

func (w *mintWorld) carolSession(t *testing.T) askedSession {
	t.Helper()
	msg := post(t, w.carol, "dev", "@anna/agent what did you and Bob decide about the salary review? "+key())
	s := w.mustStart(t, msg.ThreadId, nil)
	c, _ := w.mustMint(t, s.Id)
	return askedSession{session: s, thread: msg.ThreadId, token: c}
}

// freshTurn ends the session's turn (an idle release) and starts the next one: the same session, held anew, with a
// token minted for the new turn's items.
func (w *mintWorld) freshTurn(t *testing.T, s askedSession) askedSession {
	t.Helper()
	if r := releaseSession(w.runner, s.session.Id, "daemon-1", client.ReleaseThreadSessionStateIdle); r.JSON200 == nil {
		t.Fatalf("release: %s", r.Body)
	}
	if r, _ := w.carol.ReplyToThreadWithResponse(context.Background(), s.thread, &client.ReplyToThreadParams{IdempotencyKey: key()},
		client.ReplyToThreadRequest{Body: "@anna/agent one more thing " + key()}); r.JSON201 == nil {
		t.Fatalf("carol's next message: %s", r.Body)
	}
	return w.nextTurn(t, s)
}

func (w *mintWorld) nextTurn(t *testing.T, s askedSession) askedSession {
	t.Helper()
	next := w.mustStart(t, s.thread, nil)
	c, _ := w.mustMint(t, next.Id)
	return askedSession{session: next, thread: s.thread, token: c}
}

func requestScope(c *client.ClientWithResponses, kind, target, duration string) *client.RequestScopeResponse {
	req := client.RequestScopeRequest{Kind: kind, Target: target, Reason: "Carol asked what was decided"}
	if duration != "" {
		d := client.ScopeDuration(duration)
		req.Duration = &d
	}
	r, _ := c.RequestScopeWithResponse(context.Background(), &client.RequestScopeParams{IdempotencyKey: key()}, req)
	return r
}

func answerScope(c *client.ClientWithResponses, id string, answer client.AnswerScopeRequestAnswer) *client.AnswerScopeRequestResponse {
	r, _ := c.AnswerScopeRequestWithResponse(context.Background(), id, &client.AnswerScopeRequestParams{IdempotencyKey: key()}, client.AnswerScopeRequest{Answer: answer})
	return r
}

func scopeState(t *testing.T, c *client.ClientWithResponses, id string) client.ScopeRequestState {
	t.Helper()
	r, _ := c.GetScopeRequestWithResponse(context.Background(), id)
	if r.JSON200 == nil {
		t.Fatalf("get_scope_request: %d %s", r.StatusCode(), r.Body)
	}
	return r.JSON200.State
}

func canRead(c *client.ClientWithResponses, thread string) bool {
	r, _ := c.GetThreadWithResponse(context.Background(), thread, &client.GetThreadParams{})
	return r.JSON200 != nil
}

func searchHits(t *testing.T, c *client.ClientWithResponses, q string) int {
	t.Helper()
	r, _ := c.SearchWithResponse(context.Background(), &client.SearchParams{Q: q})
	if r.JSON200 == nil {
		t.Fatalf("search: %d %s", r.StatusCode(), r.Body)
	}
	return len(r.JSON200.Data)
}

func TestARefusedReadBecomesAllowedAfterApprovalAndRefusedAgainAfterTheTurn(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newMintWorld(t)
	s := w.carolSession(t)
	other := w.annaBobRoot.ThreadId // the owner's direct conversation with Bob: only Anna can open it

	// Refused, and the hint names the command; search doesn't find it either.
	r, _ := s.token.GetThreadWithResponse(ctx, other, &client.GetThreadParams{})
	wantScopeProblem(t, "the owner's other direct conversation", r.StatusCode(), r.ApplicationproblemJSONDefault)
	if h := *r.ApplicationproblemJSONDefault.Hint; !strings.Contains(h, "hub scope ask --read-thread "+other) {
		t.Errorf("the hint should name the command: %q", h)
	}
	if n := searchHits(t, s.token, "Private"); n != 0 {
		t.Fatalf("search before the grant found %d", n)
	}

	// The ask: the owner gets an approval card that says what, why and whose turn.
	asked := requestScope(s.token, "read_thread", w.annaBobRoot.Id, "")
	if asked.JSON201 == nil || asked.JSON201.State != client.ScopeStateOpen || asked.JSON201.Duration != client.ScopeDurationTurn ||
		asked.JSON201.Kind != client.ScopeKindReadThread || asked.JSON201.Target != other {
		t.Fatalf("request_scope: %d %s", asked.StatusCode(), asked.Body)
	}
	req := *asked.JSON201
	if len(req.TriggerActors) != 1 || req.TriggerActors[0].Handle != "carol" || req.Owner.Handle != "anna" {
		t.Errorf("the request names its trigger and owner: %+v", req)
	}
	ask, _ := w.anna.GetAskWithResponse(ctx, req.AskId, &client.GetAskParams{})
	if ask.JSON200 == nil || ask.JSON200.State != client.AskStateOpen || len(ask.JSON200.AskedFor) != 1 || ask.JSON200.AskedFor[0].Handle != "anna" {
		t.Fatalf("the owner's ask: %d %s", ask.StatusCode(), ask.Body)
	}
	_, card := approvalOf(t, getMessage(t, w.anna, ask.JSON200.MessageId))
	if !strings.Contains(card.Consequence, "Carol (@carol)") || !strings.Contains(card.Consequence, other) || card.State != "open" {
		t.Errorf("the card shows what and whose turn: %+v", card)
	}
	if !strings.Contains(ask.JSON200.Question, "Carol (@carol)") || !strings.Contains(ask.JSON200.Question, "> Carol asked what was decided") {
		t.Errorf("the question carries the trigger and the reason: %q", ask.JSON200.Question)
	}
	// Anna's inbox has it as an ask to answer.
	if item := itemOfKind(inbox(t, w.anna), client.InboxItemKindAsk, ask.JSON200.MessageId); item == nil {
		t.Errorf("the owner's inbox has the ask")
	}
	// Asking again in the same turn reuses it.
	if again := requestScope(s.token, "read_thread", w.annaBobRoot.Id, ""); again.JSON201 == nil || again.JSON201.Id != req.Id {
		t.Errorf("a repeated ask reuses the open one: %d %s", again.StatusCode(), again.Body)
	}
	if canRead(s.token, other) {
		t.Fatal("an open request grants nothing")
	}

	// Anna approves for this turn: reading works at once, and so does search (they widen together), nothing else does.
	if r := answerScope(w.anna, req.Id, client.ScopeAnswerTurn); r.JSON200 == nil || r.JSON200.State != client.ScopeStateGranted ||
		r.JSON200.GrantedDuration == nil || *r.JSON200.GrantedDuration != client.ScopeDurationTurn {
		t.Fatalf("answer_scope_request: %d %s", r.StatusCode(), r.Body)
	}
	if !canRead(s.token, other) {
		t.Fatal("a granted thread should be readable")
	}
	if n := searchHits(t, s.token, "Private"); n != 1 {
		t.Errorf("search after the grant should find the thread like reading does: %d", n)
	}
	if canRead(s.token, w.bobCarolDM) { // a conversation id isn't a thread, and nothing else was granted
		t.Error("only the named thread was granted")
	}
	if r, _ := s.token.ReplyToThreadWithResponse(ctx, other, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "hi"}); r.StatusCode() != http.StatusForbidden {
		t.Errorf("a read grant is not a write grant: %d", r.StatusCode())
	}
	if _, card := approvalOf(t, getMessage(t, w.anna, ask.JSON200.MessageId)); card.State != "answered" || card.Answer != "this turn" {
		t.Errorf("the card shows the answer: %+v", card)
	}

	// The turn ends and the session is held again (idle, resumed): the grant is gone, token and search alike.
	next := w.freshTurn(t, s)
	if next.session.Id != s.session.Id {
		t.Logf("a new session id %s (was %s)", next.session.Id, s.session.Id)
	}
	if canRead(next.token, other) {
		t.Fatal("a turn grant must end with its turn")
	}
	if n := searchHits(t, next.token, "Private"); n != 0 {
		t.Errorf("search after the turn: %d", n)
	}
	if got := scopeState(t, w.anna, req.Id); got != client.ScopeStateExpired {
		t.Errorf("the request after its turn: %s", got)
	}
}

func TestA24HourGrantCoversALaterSessionOnTheSameThread(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newMintWorld(t)
	s := w.carolSession(t)
	other := w.annaBobRoot.ThreadId

	asked := requestScope(s.token, "read_thread", w.annaBobRoot.Id, "thread_24h")
	if asked.JSON201 == nil {
		t.Fatalf("request_scope: %d %s", asked.StatusCode(), asked.Body)
	}
	if r := answerScope(w.anna, asked.JSON201.Id, client.ScopeAnswerThread24h); r.JSON200 == nil || r.JSON200.GrantExpiresAt == nil {
		t.Fatalf("answer: %d %s", r.StatusCode(), r.Body)
	}
	if !canRead(s.token, other) {
		t.Fatal("granted for the thread")
	}

	next := w.freshTurn(t, s)
	if !canRead(next.token, other) {
		t.Fatal("a later turn on the same thread keeps a 24 hour grant")
	}
	if n := searchHits(t, next.token, "Private"); n != 1 {
		t.Errorf("and search with it: %d", n)
	}
	// Another thread of the same agent doesn't get it.
	msg := post(t, w.carol, "dev", "@anna/agent a different question "+key())
	elsewhere := w.mustStart(t, msg.ThreadId, nil)
	c, _ := w.mustMint(t, elsewhere.Id)
	r, _ := c.GetThreadWithResponse(ctx, other, &client.GetThreadParams{})
	wantScopeProblem(t, "a grant of another thread", r.StatusCode(), r.ApplicationproblemJSONDefault)

	// After its 24 hours it is over.
	pool := openPool(t, w.databaseURL)
	if _, err := pool.Exec(ctx, `UPDATE scope_grants SET expires_at = now() - interval '1 second'`); err != nil {
		t.Fatal(err)
	}
	if canRead(next.token, other) {
		t.Fatal("a grant ends 24 hours after it was given")
	}
	if got := scopeState(t, w.anna, asked.JSON201.Id); got != client.ScopeStateExpired {
		t.Errorf("the request once its grant ran out: %s", got)
	}
}

func TestNeverAskableScopesAreRefusedUpFront(t *testing.T) {
	t.Parallel()
	w := newMintWorld(t)
	s := w.carolSession(t)
	for _, kind := range []string{"administer_tokens", "administer_runners", "answer_ask", "act_as_owner", "everything", ""} {
		r := requestScope(s.token, kind, w.annaBobRoot.Id, "")
		if r.StatusCode() != http.StatusForbidden || r.ApplicationproblemJSONDefault == nil || r.ApplicationproblemJSONDefault.Code != "scope_not_askable" {
			t.Errorf("%q: want 403 scope_not_askable, got %d %s", kind, r.StatusCode(), r.Body)
		}
	}
	// read_channel was dropped (Amendment 1): channels are readable already.
	if r := requestScope(s.token, "read_channel", "dev", ""); r.StatusCode() != http.StatusUnprocessableEntity || r.ApplicationproblemJSONDefault.Code != "scope_not_needed" {
		t.Errorf("read_channel: %d %s", r.StatusCode(), r.Body)
	}
	// No "always", and a reason is needed.
	if r := requestScope(s.token, "read_thread", w.annaBobRoot.Id, "always"); r.StatusCode() == http.StatusCreated {
		t.Error("there is no always")
	}
	empty, _ := s.token.RequestScopeWithResponse(context.Background(), &client.RequestScopeParams{IdempotencyKey: key()},
		client.RequestScopeRequest{Kind: "read_thread", Target: w.annaBobRoot.Id, Reason: "  "})
	if empty.StatusCode() != http.StatusUnprocessableEntity {
		t.Errorf("an empty reason: %d %s", empty.StatusCode(), empty.Body)
	}
	// Nothing owner-opaque to probe: a thread the owner can't open (Bob and Carol's) is simply not found.
	if r := requestScope(s.token, "read_thread", w.bobCarolDMRootID(t), ""); r.StatusCode() != http.StatusNotFound {
		t.Errorf("a thread neither the owner nor the agent can see: %d %s", r.StatusCode(), r.Body)
	}
	if r := requestScope(s.token, "read_thread", "msg_01jd7k6n9fexbr5q2w8y3zt4hq", ""); r.StatusCode() != http.StatusNotFound {
		t.Errorf("an unknown thread: %d %s", r.StatusCode(), r.Body)
	}
}

// bobCarolDMRootID is the root of Bob and Carol's direct conversation, which neither Anna nor her agent can open.
func (w *mintWorld) bobCarolDMRootID(t *testing.T) string {
	t.Helper()
	r, _ := w.bob.ListDirectConversationThreadsWithResponse(context.Background(), w.bobCarolDM, &client.ListDirectConversationThreadsParams{})
	if r.JSON200 == nil || len(r.JSON200.Data) == 0 {
		t.Fatalf("list threads of the conversation: %d %s", r.StatusCode(), r.Body)
	}
	return r.JSON200.Data[0].Id
}

func TestOnlyAPersonAnswersAScopeRequest(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newMintWorld(t)
	s := w.carolSession(t)
	asked := requestScope(s.token, "read_thread", w.annaBobRoot.Id, "")
	if asked.JSON201 == nil {
		t.Fatalf("request_scope: %d %s", asked.StatusCode(), asked.Body)
	}
	id, askID := asked.JSON201.Id, asked.JSON201.AskId

	for name, c := range map[string]*client.ClientWithResponses{"the session itself": s.token, "the owner's own agent": w.annasAgent, "the runner": w.runner} {
		r := answerScope(c, id, client.ScopeAnswerTurn)
		if r.StatusCode() != http.StatusForbidden || r.ApplicationproblemJSONDefault == nil || r.ApplicationproblemJSONDefault.Code != "person_only" {
			t.Errorf("%s answering the request: want 403 person_only, got %d %s", name, r.StatusCode(), r.Body)
		}
		if r := answerAsk(c, askID, "this turn"); r.StatusCode() != http.StatusForbidden {
			t.Errorf("%s answering its card: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	// Somebody else's person token: not theirs.
	if r := answerScope(w.bob, id, client.ScopeAnswerTurn); r.StatusCode() != http.StatusNotFound {
		t.Errorf("Bob answering Anna's request: %d %s", r.StatusCode(), r.Body)
	}
	if canRead(s.token, w.annaBobRoot.ThreadId) {
		t.Fatal("nobody but the owner granted anything")
	}
	// The owner can also answer with the card's own button.
	if r := answerAsk(w.anna, askID, "this turn"); r.JSON200 == nil {
		t.Fatalf("answer_ask: %d %s", r.StatusCode(), r.Body)
	}
	if !canRead(s.token, w.annaBobRoot.ThreadId) {
		t.Fatal("the card's answer is the grant")
	}
	_ = ctx
}

func TestADeniedScopeRequestStaysRefused(t *testing.T) {
	t.Parallel()
	w := newMintWorld(t)
	s := w.carolSession(t)
	asked := requestScope(s.token, "read_thread", w.annaBobRoot.Id, "")
	if asked.JSON201 == nil {
		t.Fatalf("request_scope: %d %s", asked.StatusCode(), asked.Body)
	}
	if r := answerScope(w.anna, asked.JSON201.Id, client.ScopeAnswerDeny); r.JSON200 == nil || r.JSON200.State != client.ScopeStateDenied {
		t.Fatalf("deny: %d %s", r.StatusCode(), r.Body)
	}
	if canRead(s.token, w.annaBobRoot.ThreadId) {
		t.Fatal("denied")
	}
	if r := answerScope(w.anna, asked.JSON201.Id, client.ScopeAnswerTurn); r.StatusCode() != http.StatusConflict {
		t.Errorf("answering twice: %d %s", r.StatusCode(), r.Body)
	}
}

func TestAnUnansweredScopeAskExpiresWithTheTurn(t *testing.T) {
	t.Parallel()
	w := newMintWorld(t)
	s := w.carolSession(t)
	asked := requestScope(s.token, "read_thread", w.annaBobRoot.Id, "")
	if asked.JSON201 == nil {
		t.Fatalf("request_scope: %d %s", asked.StatusCode(), asked.Body)
	}
	id := asked.JSON201.Id
	ask, _ := w.anna.GetAskWithResponse(context.Background(), asked.JSON201.AskId, &client.GetAskParams{})
	if expireNow(t, w.base) != 0 {
		t.Error("nothing to expire while the turn runs")
	}
	if scopeState(t, w.anna, id) != client.ScopeStateOpen {
		t.Fatal("open during the turn")
	}
	if r := releaseSession(w.runner, s.session.Id, "daemon-1", client.ReleaseThreadSessionStateIdle); r.JSON200 == nil {
		t.Fatalf("release: %s", r.Body)
	}
	if got := scopeState(t, w.anna, id); got != client.ScopeStateExpired {
		t.Fatalf("an unanswered request after its turn: %s", got)
	}
	if n := expireNow(t, w.base); n != 1 {
		t.Errorf("the sweep should end the request: %d", n)
	}
	// The card is closed, and it can't be answered any more.
	if _, card := approvalOf(t, getMessage(t, w.anna, ask.JSON200.MessageId)); card.State != "expired" {
		t.Errorf("the card after expiry: %+v", card)
	}
	if r := answerScope(w.anna, id, client.ScopeAnswerTurn); r.StatusCode() != http.StatusConflict {
		t.Errorf("answering an expired request: %d %s", r.StatusCode(), r.Body)
	}
	pool := openPool(t, w.databaseURL)
	var n int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM events WHERE type = 'scope.expired'`).Scan(&n); err != nil || n != 1 {
		t.Errorf("scope.expired events: %d %v", n, err)
	}
}

func TestScopeGrantsDieOnReleaseAndRunnerRevoke(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newMintWorld(t)
	s := w.carolSession(t)
	other := w.annaBobRoot.ThreadId
	asked := requestScope(s.token, "read_thread", w.annaBobRoot.Id, "thread_24h")
	if asked.JSON201 == nil || answerScope(w.anna, asked.JSON201.Id, client.ScopeAnswerTurn).JSON200 == nil {
		t.Fatalf("ask and grant: %d %s", asked.StatusCode(), asked.Body)
	}
	if !canRead(s.token, other) {
		t.Fatal("granted")
	}
	// Released: the session's token is dead (401), and the turn grant with it.
	if r := releaseSession(w.runner, s.session.Id, "daemon-1", client.ReleaseThreadSessionStateEnded); r.JSON200 == nil {
		t.Fatalf("release: %s", r.Body)
	}
	if r, _ := s.token.GetThreadWithResponse(ctx, other, &client.GetThreadParams{}); r.StatusCode() != http.StatusUnauthorized {
		t.Errorf("after release: %d", r.StatusCode())
	}
	if got := scopeState(t, w.anna, asked.JSON201.Id); got != client.ScopeStateExpired {
		t.Errorf("a turn grant after release: %s", got)
	}
	expireNow(t, w.base)
	pool := openPool(t, w.databaseURL)
	var live int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM scope_grants WHERE revoked_at IS NULL`).Scan(&live); err != nil || live != 0 {
		t.Errorf("live grants after the sweep: %d %v", live, err)
	}

	// A runner revoke ends its sessions' tokens, and every grant of the agent: a turn grant and a 24-hour one alike
	// (a lost or compromised machine must not leave a grant that a later session could use).
	w2 := newMintWorld(t)
	s2 := w2.carolSession(t)
	asked2 := requestScope(s2.token, "read_thread", w2.annaBobRoot.Id, "")
	if asked2.JSON201 == nil || answerScope(w2.anna, asked2.JSON201.Id, client.ScopeAnswerTurn).JSON200 == nil {
		t.Fatalf("ask and grant: %d %s", asked2.StatusCode(), asked2.Body)
	}
	asked24 := requestScope(s2.token, "post_in_channel", "ops", "thread_24h")
	if asked24.JSON201 == nil || answerScope(w2.anna, asked24.JSON201.Id, client.ScopeAnswerThread24h).JSON200 == nil {
		t.Fatalf("ask and grant for 24 h: %d %s", asked24.StatusCode(), asked24.Body)
	}
	if got := scopeState(t, w2.anna, asked24.JSON201.Id); got != client.ScopeStateGranted {
		t.Fatalf("the 24 h grant before the revoke: %s", got)
	}
	if r, _ := w2.anna.RevokeRunnerWithResponse(ctx, w2.runnerID); r.StatusCode() != http.StatusNoContent {
		t.Fatalf("revoke_runner: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := s2.token.GetThreadWithResponse(ctx, w2.annaBobRoot.ThreadId, &client.GetThreadParams{}); r.StatusCode() != http.StatusUnauthorized {
		t.Errorf("after the runner was revoked: %d", r.StatusCode())
	}
	// No sweep needed: the revoke itself ended the grants.
	for _, id := range []string{asked2.JSON201.Id, asked24.JSON201.Id} {
		if got := scopeState(t, w2.anna, id); got != client.ScopeStateExpired {
			t.Errorf("grant %s after the runner was revoked: %s", id, got)
		}
	}
	pool2 := openPool(t, w2.databaseURL)
	if err := pool2.QueryRow(ctx, `SELECT count(*) FROM scope_grants WHERE revoked_at IS NULL`).Scan(&live); err != nil || live != 0 {
		t.Errorf("live grants after the runner was revoked: %d %v", live, err)
	}
}

func TestAPostInChannelGrantLetsOnePostAndReplyThereOnly(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newMintWorld(t)
	s := w.carolSession(t)

	// Refused first, with the command in the hint.
	r, _ := s.token.PostMessageWithResponse(ctx, "ops", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "FYI from the session"})
	wantScopeProblem(t, "posting in another channel", r.StatusCode(), r.ApplicationproblemJSONDefault)
	if h := *r.ApplicationproblemJSONDefault.Hint; !strings.Contains(h, "hub scope ask --post-channel ops") {
		t.Errorf("the hint names the command: %q", h)
	}
	asked := requestScope(s.token, "post_in_channel", "ops", "")
	if asked.JSON201 == nil || asked.JSON201.TargetLabel == nil || *asked.JSON201.TargetLabel != "ops" {
		t.Fatalf("request_scope: %d %s", asked.StatusCode(), asked.Body)
	}
	if r := answerScope(w.anna, asked.JSON201.Id, client.ScopeAnswerTurn); r.JSON200 == nil {
		t.Fatalf("answer: %d %s", r.StatusCode(), r.Body)
	}
	posted, _ := s.token.PostMessageWithResponse(ctx, "ops", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "FYI from the session"})
	if posted.JSON201 == nil {
		t.Fatalf("a granted channel: %d %s", posted.StatusCode(), posted.Body)
	}
	if reply, _ := s.token.ReplyToThreadWithResponse(ctx, w.elsewhere.ThreadId, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "and a reply"}); reply.JSON201 == nil {
		t.Errorf("a reply in a thread of the granted channel: %d %s", reply.StatusCode(), reply.Body)
	}
	// Other channels, edits and deletes stay closed.
	createChannel(t, w.anna, "random")
	r, _ = s.token.PostMessageWithResponse(ctx, "random", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "elsewhere"})
	wantScopeProblem(t, "another channel", r.StatusCode(), r.ApplicationproblemJSONDefault)
	if e, _ := s.token.EditMessageWithResponse(ctx, w.elsewhere.Id, &client.EditMessageParams{IdempotencyKey: key(), IfMatch: "1"}, client.EditMessageRequest{Body: ptr("x")}); e.StatusCode() != http.StatusForbidden {
		t.Errorf("a post grant doesn't edit: %d", e.StatusCode())
	}
	// It ends with the turn.
	next := w.freshTurn(t, s)
	r, _ = next.token.PostMessageWithResponse(ctx, "ops", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "again"})
	wantScopeProblem(t, "after the turn", r.StatusCode(), r.ApplicationproblemJSONDefault)
}

func TestOnlyASessionTokenAsksForScope(t *testing.T) {
	t.Parallel()
	w := newMintWorld(t)
	// A plain agent token isn't scoped: nothing to widen. A person has no scope either.
	if r := requestScope(w.annasAgent, "read_thread", w.annaBobRoot.Id, ""); r.StatusCode() != http.StatusForbidden || r.ApplicationproblemJSONDefault.Code != "session_token_only" {
		t.Errorf("an agent token: %d %s", r.StatusCode(), r.Body)
	}
	// A sub-agent's (brief) token can't call it: it is a `thread` operation.
	if r := requestScope(w.anna, "read_thread", w.annaBobRoot.Id, ""); r.StatusCode() != http.StatusForbidden {
		t.Errorf("a person: %d %s", r.StatusCode(), r.Body)
	}
	// An owner's own turn (`agent` scope) needs nothing.
	own := post(t, w.anna, "dev", "@anna/agent please do something "+key())
	s := w.mustStart(t, own.ThreadId, nil)
	c, tok := w.mustMint(t, s.Id)
	if tok.Scope != client.SessionTokenScopeAgent {
		t.Fatalf("the owner's turn: %s", tok.Scope)
	}
	if r := requestScope(c, "read_thread", w.annaBobRoot.Id, ""); r.StatusCode() != http.StatusUnprocessableEntity || r.ApplicationproblemJSONDefault.Code != "scope_not_needed" {
		t.Errorf("an agent-scoped session: %d %s", r.StatusCode(), r.Body)
	}
}

func TestScopeRequestsAreListedForTheSessionAndItsOwner(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newMintWorld(t)
	s := w.carolSession(t)
	asked := requestScope(s.token, "read_thread", w.annaBobRoot.Id, "")
	if asked.JSON201 == nil {
		t.Fatalf("request_scope: %d %s", asked.StatusCode(), asked.Body)
	}
	for name, c := range map[string]*client.ClientWithResponses{"the session": s.token, "the owner": w.anna} {
		list, _ := c.ListScopeRequestsWithResponse(ctx, &client.ListScopeRequestsParams{})
		if list.JSON200 == nil || len(list.JSON200.Data) != 1 || list.JSON200.Data[0].Id != asked.JSON201.Id {
			t.Errorf("%s lists its request: %d %s", name, list.StatusCode(), list.Body)
		}
	}
	// Other people don't see it.
	if r, _ := w.bob.GetScopeRequestWithResponse(ctx, asked.JSON201.Id); r.StatusCode() != http.StatusNotFound {
		t.Errorf("Bob reads Anna's request: %d", r.StatusCode())
	}
}
