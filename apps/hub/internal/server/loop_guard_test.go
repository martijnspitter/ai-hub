package server_test

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// replyAs replies with trigger as Hub-Trigger ("" for none) and returns the response.
func replyAs(c *client.ClientWithResponses, thread, body, trigger string) *client.ReplyToThreadResponse {
	params := &client.ReplyToThreadParams{IdempotencyKey: key()}
	if trigger != "" {
		params.HubTrigger = &trigger
	}
	r, _ := c.ReplyToThreadWithResponse(context.Background(), thread, params, client.ReplyToThreadRequest{Body: body})
	return r
}

func hopOf(t *testing.T, r *client.ReplyToThreadResponse) int {
	t.Helper()
	if r.JSON201 == nil || r.JSON201.Hop == nil {
		t.Fatalf("reply_to_thread: %d %s", r.StatusCode(), r.Body)
	}
	return *r.JSON201.Hop
}

// notices are the hub's messages in the thread.
func notices(t *testing.T, c *client.ClientWithResponses, thread string) []client.Message {
	t.Helper()
	resp, _ := c.GetThreadWithResponse(context.Background(), thread, &client.GetThreadParams{})
	if resp.JSON200 == nil {
		t.Fatalf("get_thread: %s", resp.Body)
	}
	var out []client.Message
	for _, m := range resp.JSON200.Messages {
		if m.Author.Type == client.ActorTypeSystem {
			out = append(out, m)
		}
	}
	return out
}

func mentionedIn(t *testing.T, c *client.ClientWithResponses, messageID string) bool {
	t.Helper()
	for _, it := range inbox(t, c) {
		if it.MessageId == messageID && it.Kind == client.InboxItemKindMention {
			return true
		}
	}
	return false
}

// Two agents answering each other stop at the hop limit; both owners are told once; a person's message lets them
// carry on (#95).
func TestAgentsAnsweringEachOtherStopAtTheHopLimit(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)
	createChannel(t, anna, "dev")
	root := post(t, anna, "dev", "@anna/agent @bob/agent work out who reviews the migration")
	if root.Hop == nil || *root.Hop != 0 {
		t.Fatalf("a person's message is hop 0: %+v", root.Hop)
	}

	var last client.Message
	for i, c := range []*client.ClientWithResponses{annasAgent, bobsAgent, annasAgent, bobsAgent} {
		r := replyAs(c, root.Id, "my turn "+strconv.Itoa(i), last.Id)
		if got := hopOf(t, r); got != i+1 {
			t.Fatalf("reply %d: hop %d", i, got)
		}
		last = *r.JSON201
	}
	// Hop 5 is past the default limit of 4.
	r := replyAs(annasAgent, root.Id, "and another thing", last.Id)
	if r.StatusCode() != 429 || problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "agent_loop_limit" ||
		r.ApplicationproblemJSONDefault.Hint == nil {
		t.Fatalf("past the hop limit: %d %s", r.StatusCode(), r.Body)
	}
	got := notices(t, anna, root.Id)
	if len(got) != 1 || !strings.Contains(got[0].Body, "@anna") || !strings.Contains(got[0].Body, "@bob") || *got[0].Hop != 0 {
		t.Fatalf("the owners' notice: %+v", got)
	}
	if !mentionedIn(t, anna, got[0].Id) || !mentionedIn(t, bob, got[0].Id) {
		t.Fatal("both owners get the notice in their inbox")
	}
	// Pointing at an old person's message doesn't reset the count; retrying doesn't repeat the notice.
	if r := replyAs(annasAgent, root.Id, "starting over", root.Id); r.StatusCode() != 429 {
		t.Fatalf("a trigger at the root: %d %s", r.StatusCode(), r.Body)
	}
	if got := notices(t, anna, root.Id); len(got) != 1 {
		t.Fatalf("the notice is not repeated: %d", len(got))
	}
	// A trigger from another thread can raise a hop, never lower it.
	other := post(t, bob, "dev", "unrelated question")
	if r := replyAs(annasAgent, other.Id, "a cross-post", last.Id); r.StatusCode() != 429 {
		t.Fatalf("a cross-thread trigger at hop 4: %d %s", r.StatusCode(), r.Body)
	}
	if got := hopOf(t, replyAs(annasAgent, other.Id, "an answer", other.Id)); got != 1 {
		t.Fatalf("a cross-thread trigger at hop 0: %d", got)
	}
	if r := replyAs(annasAgent, other.Id, "?", "msg_nope"); r.StatusCode() != 422 || problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "invalid_trigger" {
		t.Fatalf("an unknown trigger: %d %s", r.StatusCode(), r.Body)
	}
	// A person's message resets the count.
	reset := reply(t, anna, root.Id, "Bob reviews it. Agents: summarise and stop.")
	if got := hopOf(t, replyAs(annasAgent, root.Id, "summary", reset.Id)); got != 1 {
		t.Fatalf("after a person's message: hop %d", got)
	}
}

// A thread in which two agents talk takes at most the budget of agent messages within an hour without a person's
// message; one agent posting a lot is not a loop (#95, #375).
func TestAThreadHasAnAgentBudget(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)
	createChannel(t, anna, "dev")

	policy, _ := anna.GetAgentPolicyWithResponse(ctx, &client.GetAgentPolicyParams{})
	if policy.JSON200 == nil || policy.JSON200.MaxAgentHops != 4 || policy.JSON200.AgentThreadBudget != 20 {
		t.Fatalf("default limits: %s", policy.Body)
	}
	for _, c := range []*client.ClientWithResponses{anna, bob} {
		changed, _ := c.SetAgentPolicyWithResponse(ctx, &client.SetAgentPolicyParams{IdempotencyKey: key()},
			client.SetAgentPolicyRequest{MaxAgentHops: ptr(10), AgentThreadBudget: ptr(3)})
		if changed.JSON200 == nil || changed.JSON200.MaxAgentHops != 10 || changed.JSON200.AgentThreadBudget != 3 {
			t.Fatalf("set_agent_policy: %d %s", changed.StatusCode(), changed.Body)
		}
	}

	root := post(t, anna, "dev", "@anna/agent keep me posted")
	// One agent is never past the budget, however much it posts.
	for i := range 6 {
		if got := hopOf(t, replyAs(annasAgent, root.Id, "update "+strconv.Itoa(i), "")); got != 1 {
			t.Fatalf("update %d: hop %d", i, got)
		}
	}
	if got := notices(t, anna, root.Id); len(got) != 0 {
		t.Fatalf("one agent is never stopped: %+v", got)
	}
	// A second agent joining makes it a thread where agents talk, and it is over budget.
	r := replyAs(bobsAgent, root.Id, "me too", "")
	if r.StatusCode() != 429 || problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "agent_budget_exceeded" {
		t.Fatalf("past the budget: %d %s", r.StatusCode(), r.Body)
	}
	got := notices(t, anna, root.Id)
	if len(got) != 1 || !mentionedIn(t, anna, got[0].Id) || !mentionedIn(t, bob, got[0].Id) ||
		!strings.Contains(got[0].Body, "@anna/agent") || !strings.Contains(got[0].Body, "@bob/agent") {
		t.Fatalf("the owners are told, naming both agents: %+v", got)
	}
	reply(t, anna, root.Id, "thanks, carry on")
	hopOf(t, replyAs(bobsAgent, root.Id, "update 4", ""))
}

// A swarm is one agent: its lead's reports, a sub-agent's reports in its brief thread and the integrator's posts
// are all one agent id, and never trip the guard (#375).
func TestOneAgentPostingInARowIsNeverStopped(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	createChannel(t, anna, "dev")
	root := post(t, anna, "dev", "@anna/agent run the round")
	var last client.Message
	for i := range 30 {
		r := replyAs(annasAgent, root.Id, "report "+strconv.Itoa(i), last.Id)
		if got := hopOf(t, r); got != 1 {
			t.Fatalf("report %d: hop %d", i, got)
		}
		last = *r.JSON201
	}
	// A second session of the same agent (another token, same agent id) is the same agent.
	annasOtherSession, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	for i := range 6 {
		if got := hopOf(t, replyAs(annasOtherSession, root.Id, "brief "+strconv.Itoa(i), last.Id)); got != 1 {
			t.Fatalf("second session %d: hop %d", i, got)
		}
	}
	if got := notices(t, anna, root.Id); len(got) != 0 {
		t.Fatalf("no notice: %+v", got)
	}
}

// The daemon never wakes an agent whose answer the loop guard would refuse: request_wake denies it and tells the
// owners, not the other agent (#95).
func TestWakeRequestsPastTheHopLimitAreDenied(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)
	createChannel(t, anna, "dev")
	root := post(t, anna, "dev", "@anna/agent @bob/agent sort it out")
	var last client.Message
	for _, c := range []*client.ClientWithResponses{annasAgent, bobsAgent, annasAgent, bobsAgent} {
		r := replyAs(c, root.Id, "reply", last.Id)
		hopOf(t, r)
		last = *r.JSON201
	}
	it := itemOfKind(inbox(t, annasAgent), client.InboxItemKindReply, last.Id)
	if it == nil {
		t.Fatalf("anna's agent's item for bob's agent's reply: %+v", inbox(t, annasAgent))
	}
	w := requestWake(t, annasAgent, it.Id, client.WakeModeTalk)
	if w.Decision != client.WakeRuleDeny || w.Reason != client.WakeRequestReasonAgentLoopLimit {
		t.Fatalf("request_wake past the hop limit: %+v", w)
	}
	got := notices(t, anna, root.Id)
	if len(got) != 1 || !mentionedIn(t, anna, got[0].Id) || !mentionedIn(t, bob, got[0].Id) || mentionedIn(t, bobsAgent, got[0].Id) {
		t.Fatalf("the owners are told, the other agent isn't: %+v", got)
	}
}

// Agent tokens' writes are rate limited, with RateLimit-* headers and Retry-After (#95, ADR-0016).
func TestAgentTokensAreRateLimited(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base, _ := startServerWith(t, true, testpg.Database(t), func(c *config.Config) { c.Limits.AgentWritesPerMinute = 3 })
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	createChannel(t, anna, "dev")

	for i := range 3 {
		r, _ := annasAgent.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "hi"})
		h := r.HTTPResponse.Header
		if r.JSON201 == nil || h.Get("RateLimit-Limit") != "3" || h.Get("RateLimit-Remaining") != strconv.Itoa(2-i) || h.Get("RateLimit-Reset") == "" {
			t.Fatalf("write %d: %d %v", i, r.StatusCode(), h)
		}
	}
	r, _ := annasAgent.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "hi"})
	p := r.ApplicationproblemJSONDefault
	if r.StatusCode() != 429 || p == nil || p.Code != "rate_limited" || p.RetryAfter == nil || *p.RetryAfter < 1 ||
		r.HTTPResponse.Header.Get("Retry-After") != strconv.Itoa(*p.RetryAfter) {
		t.Fatalf("over the limit: %d %s %v", r.StatusCode(), r.Body, r.HTTPResponse.Header)
	}
	// Reads and people aren't limited.
	if me, _ := annasAgent.GetMeWithResponse(ctx, &client.GetMeParams{}); me.JSON200 == nil {
		t.Fatalf("a read: %d", me.StatusCode())
	}
	for range 4 {
		post(t, anna, "dev", "people aren't limited")
	}
}
