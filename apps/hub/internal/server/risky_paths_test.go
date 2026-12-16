package server_test

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/apispec"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Risky-path tests (#437): what the spec-driven walks in visibility_walk_test.go can't reach by id name. Each one
// compares what an outsider gets for a real hidden id with what they get for an id that doesn't exist: any
// difference is an oracle for the existence of a direct conversation (ADR-0007), and a body that repeats the
// content is a leak.

// asAnswer turns a typed response into the walker's answer, so the two can be compared the same way.
func asAnswer(status int, p *client.Problem, body []byte) answer {
	a := answer{status: status, body: string(body)}
	if p != nil {
		a.code = p.Code
	}
	return a
}

// sameAnswer fails unless the answer for the real hidden id is, ids and request ids aside, the one for an unknown id.
func sameAnswer(t *testing.T, what string, real, fake answer, realID, fakeID string, wantStatus int, wantCode string) {
	t.Helper()
	if fake.status != wantStatus || fake.code != wantCode {
		t.Errorf("%s: an unknown id gives %d %q, want %d %q (%s)", what, fake.status, fake.code, wantStatus, wantCode, fake.body)
	}
	if real.status != fake.status || real.code != fake.code ||
		real.normalized(map[string]string{"": realID}) != fake.normalized(map[string]string{"": fakeID}) {
		t.Errorf("%s: a hidden id answers differently from an unknown one:\n real %d %q %s\n fake %d %q %s",
			what, real.status, real.code, real.body, fake.status, fake.code, fake.body)
	}
	if strings.Contains(real.body, "secret") {
		t.Errorf("%s: the body leaks the content: %s", what, real.body)
	}
}

// TestHiddenIdsInOtherShapesAnswerLikeUnknownOnes covers the shapes #494's walk doesn't: the `around` query of
// get_thread, search's `in:` operator, request_wake's item id and the Hub-Trigger header, for Carol and Carol's
// agent, who are outside Anna's direct conversation with Bob.
func TestHiddenIdsInOtherShapesAnswerLikeUnknownOnes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	carol, _ := signIn(t, base, "carol@acme.test", "Carol", false)
	carolsAgent, _ := signIn(t, base, "carol@acme.test", "Carol", true)
	createChannel(t, anna, "dev")
	open := post(t, carol, "dev", "an ordinary thread everyone sees")

	// Anna's conversation with Bob; Bob also writes to Anna's agent, which puts an item in its inbox.
	conv, _ := anna.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: key()},
		client.CreateDirectConversationRequest{Participants: []string{"bob"}})
	if conv.JSON201 == nil {
		t.Fatalf("create_direct_conversation: %s", conv.Body)
	}
	hidden := directPost(t, anna, conv.JSON201.Id, "The secret migration plan")
	hiddenReply := reply(t, bob, hidden.Id, "and the secret rollback")
	secretItem := dmItem(t, bob, "anna/agent", annasAgent, "A secret for your agent")

	fakeID := func(id string) string {
		prefix, _, _ := strings.Cut(id, "_")
		return prefix + "_01jd7k6n9fexbr5q2w8y3zt4hr"
	}
	for who, c := range map[string]*client.ClientWithResponses{"carol": carol, "carol's agent": carolsAgent} {
		get := func(thread string, p client.GetThreadParams) answer {
			r, err := c.GetThreadWithResponse(ctx, thread, &p)
			if err != nil {
				t.Fatal(err)
			}
			return asAnswer(r.StatusCode(), r.ApplicationproblemJSONDefault, r.Body)
		}
		// get_thread?around=: a hidden message id on a thread the caller can read is "not in this thread", like an unknown one.
		for _, id := range []string{hidden.Id, hiddenReply.Id} {
			sameAnswer(t, who+": around a hidden message", get(open.ThreadId, client.GetThreadParams{Around: &id}),
				get(open.ThreadId, client.GetThreadParams{Around: ptr(fakeID(id))}), id, fakeID(id), http.StatusNotFound, "message_not_in_thread")
		}
		// ...and around on the hidden thread itself is a missing thread, as for an unknown thread.
		sameAnswer(t, who+": around on a hidden thread", get(hidden.ThreadId, client.GetThreadParams{Around: &hiddenReply.Id}),
			get(fakeID(hidden.ThreadId), client.GetThreadParams{Around: ptr(fakeID(hiddenReply.Id))}), hidden.ThreadId, fakeID(hidden.ThreadId), http.StatusNotFound, "thread_not_found")

		// search: the content is not found, with or without `in:`, and `in:` can't name a conversation.
		for _, q := range []string{"secret", "secret in:#dev", "from:@anna secret", "from:@bob secret", "rollback"} {
			if hits := search(t, c, q); len(hits) != 0 {
				t.Errorf("%s searching %q found %v", who, q, threadIDs(hits))
			}
		}
		searchAnswer := func(q string) answer {
			r, err := c.SearchWithResponse(ctx, &client.SearchParams{Q: q})
			if err != nil {
				t.Fatal(err)
			}
			return asAnswer(r.StatusCode(), r.ApplicationproblemJSONDefault, r.Body)
		}
		real, fake := searchAnswer("secret in:#"+conv.JSON201.Id), searchAnswer("secret in:#"+fakeID(conv.JSON201.Id))
		if real.status != fake.status || real.code != fake.code ||
			real.normalized(map[string]string{"": conv.JSON201.Id}) != fake.normalized(map[string]string{"": fakeID(conv.JSON201.Id)}) {
			t.Errorf("%s: in:#<hidden conversation> differs from in:#<unknown>:\n real %d %s\n fake %d %s", who, real.status, real.body, fake.status, fake.body)
		}
		if strings.Contains(real.body, "secret") {
			t.Errorf("%s: in:#<hidden conversation> leaks: %s", who, real.body)
		}

		// request_wake: an item of someone else's inbox is an unknown item.
		wake := func(item string) answer {
			r, err := c.RequestWakeWithResponse(ctx, &client.RequestWakeParams{IdempotencyKey: key()},
				client.RequestWakeRequest{ItemId: item, Mode: client.WakeModeTalk})
			if err != nil {
				t.Fatal(err)
			}
			return asAnswer(r.StatusCode(), r.ApplicationproblemJSONDefault, r.Body)
		}
		wantStatus, wantCode := http.StatusNotFound, "inbox_item_not_found"
		if who == "carol" {
			wantStatus, wantCode = http.StatusForbidden, "wake_agents_only" // refused before any lookup
		}
		sameAnswer(t, who+": request_wake for someone else's item", wake(secretItem.Id), wake(fakeID(secretItem.Id)),
			secretItem.Id, fakeID(secretItem.Id), wantStatus, wantCode)

		// Hub-Trigger: a message the caller can't see is no trigger, like an unknown one (it must not reset or raise a hop).
		trigger := func(id string) answer {
			r := replyAs(c, open.ThreadId, "my turn", id)
			return asAnswer(r.StatusCode(), r.ApplicationproblemJSONDefault, r.Body)
		}
		if who == "carol's agent" {
			sameAnswer(t, who+": a hidden Hub-Trigger", trigger(hidden.Id), trigger(fakeID(hidden.Id)), hidden.Id, fakeID(hidden.Id),
				http.StatusUnprocessableEntity, "invalid_trigger")
		}
	}
}

// TestASessionTokenOutsideItsThreadIsRefusedByEveryOperationThatTakesAnId walks the spec (like the visibility walk):
// a `thread` session woken by a message in #dev gets 403 `token_scope` from every `thread` or `brief` operation that takes
// the id of a thread, message, conversation or ask outside its reach: writes outside its thread, reads of a direct conversation
// its trigger isn't in (ADR-0034, Amendment 1), never an answer about the thing.
func TestASessionTokenOutsideItsThreadIsRefusedByEveryOperationThatTakesAnId(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	creds := client.Credentials{Token: w.sessionTokenValue(t, "thread", w.woke.ThreadId, w.carolMe.User.Id)}

	ask, _ := w.annasAgent.CreateAskWithResponse(ctx, &client.CreateAskParams{IdempotencyKey: key()},
		completeAsk(client.CreateAskRequest{Kind: client.CreateAskKindApprove, Question: "May I merge?", For: []string{"anna"}, ThreadId: ptr(w.elsewhere.ThreadId)}))
	if ask.JSON201 == nil {
		t.Fatalf("create_ask: %d %s", ask.StatusCode(), ask.Body)
	}
	// Writes are limited to the session's thread (Amendment 1), so they get a thread of #ops, its message and an ask there.
	// Reads are what the agent and its trigger both see: every channel, but never the owner's other direct conversation,
	// so reads get Anna's conversation with Bob, its root and a thread of it.
	// An artifact is as reachable as its thread (ADR-0039): one in the owner's other direct conversation is out of reach.
	hiddenDesign := mustPostArtifact(t, w.anna, w.annaBobRoot.ThreadId, "Out of reach", "<p>out of reach</p>")
	writes := map[string]string{"thread": w.elsewhere.ThreadId, "message": w.elsewhere.Id, "conversation": w.annaBobDM, "ask": ask.JSON201.Id, "artifact": hiddenDesign.Id}
	reads := map[string]string{"thread": w.annaBobRoot.ThreadId, "message": w.annaBobRoot.Id, "conversation": w.annaBobDM, "ask": ask.JSON201.Id, "artifact": hiddenDesign.Id}

	doc, err := apispec.Document()
	if err != nil {
		t.Fatal(err)
	}
	scopes := map[string]string{}
	paths, _ := doc["paths"].(map[string]any)
	for _, item := range paths {
		ops, _ := item.(map[string]any)
		for _, raw := range ops {
			if op, _ := raw.(map[string]any); op != nil && op["operationId"] != nil {
				scopes[pascal(op["operationId"].(string))], _ = op["x-session-scope"].(string)
			}
		}
	}
	// Operations the session may call with these ids by design (sessionTargets has no thread filter for them), each with its reason.
	exceptions := map[string]string{
		"RequestScope":  "a session asks for the scope it lacks: its answer is the ask (session_scope_asks_test.go)",
		"GetAsk":        "an ask is the agent's own, whatever its thread (ADR-0034 decision 6)",
		"GetChannel":    "channels are visible to everyone (ADR-0007)",
		"ListThreads":   "channels are visible to everyone (ADR-0007); the listing is filtered by the session's reach",
		"NextInboxItem": "the inbox is filtered to the session's threads, not refused (ADR-0034 decision 4)",
	}
	walker := specWalker{doc: doc}
	var walked []string
	for _, op := range walker.operations() {
		if !op.takesIDs() || scopes[op.id] != "thread" && scopes[op.id] != "brief" {
			continue
		}
		if exceptions[op.id] != "" {
			continue
		}
		walked = append(walked, op.id)
		ids := writes
		if op.method == http.MethodGet {
			ids = reads
		}
		got := op.send(t, w.base, creds, ids)
		if got.status != http.StatusForbidden || got.code != "token_scope" {
			t.Errorf("%s with a session outside its reach: %d %q %s", op.id, got.status, got.code, got.body)
		}
		if strings.Contains(got.body, "Deploy window") || strings.Contains(got.body, "salary") {
			t.Errorf("%s: the refusal leaks the thread's content: %s", op.id, got.body)
		}
	}
	for _, id := range []string{"GetThread", "ReplyToThread", "GetMessage", "AddReaction", "EditMessage", "DeleteMessage", "CreateAsk", "GetDirectConversation", "GetThreadOverview", "GetArtifact", "GetArtifactContent", "PostArtifact"} {
		if !slices.Contains(walked, id) {
			t.Errorf("the walk doesn't cover %s (walked: %v)", id, walked)
		}
	}
}
