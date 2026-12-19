package server_test

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func createAsk(t *testing.T, c *client.ClientWithResponses, req client.CreateAskRequest) client.Ask {
	t.Helper()
	resp, err := c.CreateAskWithResponse(context.Background(), &client.CreateAskParams{IdempotencyKey: key()}, completeAsk(req))
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("create_ask: %v %s", err, resp.Body)
	}
	return *resp.JSON201
}

// completeAsk gives an ask the context an agent must hand over when it asks a person (#609), where the test is about
// something else: it fills in what req leaves out (a context with a diagram and a code block, an analysis of every
// option, a recommendation). Tests of the requirement itself send their requests as they are.
func completeAsk(req client.CreateAskRequest) client.CreateAskRequest {
	if req.Context == nil {
		req.Context = ptr("The situation.\n\n```mermaid\ngraph LR; A-->B\n```\n\n```go\nfunc main() {}\n```")
	}
	if req.Recommendation == nil {
		req.Recommendation = ptr("The first option: it is the smallest change.")
	}
	if req.Analyses == nil {
		var analyses []client.AskOptionAnalysis
		switch {
		case req.Kind == client.CreateAskKindApprove:
			analyses = []client.AskOptionAnalysis{{Option: "approve", Analysis: "Does it."}}
		case req.Options != nil:
			for _, o := range *req.Options {
				analyses = append(analyses, client.AskOptionAnalysis{Option: o, Analysis: "Pros and cons of " + o + "."})
			}
		}
		req.Analyses = &analyses
	}
	return req
}

func answerAsk(c *client.ClientWithResponses, id, answer string) *client.AnswerAskResponse {
	resp, _ := c.AnswerAskWithResponse(context.Background(), id, &client.AnswerAskParams{IdempotencyKey: key()},
		client.AnswerAskRequest{Answer: answer})
	return resp
}

// itemOfKind returns the open item of this kind for messageID, or nil.
func itemOfKind(items []client.InboxItem, kind client.InboxItemKind, messageID string) *client.InboxItem {
	for i := range items {
		if items[i].Kind == kind && items[i].MessageId == messageID {
			return &items[i]
		}
	}
	return nil
}

func problem(status int, p *client.Problem) string {
	if p == nil {
		return http.StatusText(status)
	}
	return p.Code
}

func TestAsksWaitForTheirPeopleAndTheAnswerReachesTheAsker(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, annaMe := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	carol, _ := signIn(t, base, "carol@acme.test", "Carol", false)
	dan, _ := signIn(t, base, "dan@acme.test", "Dan", false)

	// Anna's agent asks Anna, standalone: the question starts a thread in their direct conversation.
	approve := createAsk(t, annasAgent, client.CreateAskRequest{Kind: client.CreateAskKindApprove, Question: "May I merge #12?", For: []string{"anna"}})
	if approve.State != client.AskStateOpen || !slices.Equal(approve.Options, []string{"approve", "deny"}) || approve.AskedBy.Id != annaMe.Agent.Id ||
		len(approve.AskedFor) != 1 || approve.AskedFor[0].Id != annaMe.User.Id || approve.ThreadId != approve.MessageId || approve.Answer != nil {
		t.Fatalf("create_ask: %+v", approve)
	}
	item := itemOfKind(inbox(t, anna), client.InboxItemKindAsk, approve.MessageId)
	if item == nil || item.Ask == nil || item.Ask.Id != approve.Id || item.Message.Body != "May I merge #12?" {
		t.Fatalf("Anna's inbox has no ask item for it: %+v", inbox(t, anna))
	}

	// Bob asks Anna and Carol in a channel thread: they get ask items (ask wins over mention), Dan nothing.
	createChannel(t, bob, "dev")
	root := post(t, bob, "dev", "Which database for the spike?")
	choice := createAsk(t, bob, client.CreateAskRequest{
		Kind: client.CreateAskKindChoice, Question: "@anna @carol Postgres or SQLite?", For: []string{"anna", "@Carol"},
		ThreadId: &root.Id, Options: &[]string{"Postgres", "SQLite"},
	})
	if choice.ThreadId != root.Id || choice.ChannelId != root.ChannelId {
		t.Fatalf("an ask in a thread: %+v", choice)
	}
	for name, c := range map[string]*client.ClientWithResponses{"anna": anna, "carol": carol} {
		items := inbox(t, c)
		if itemOfKind(items, client.InboxItemKindAsk, choice.MessageId) == nil || itemOfKind(items, client.InboxItemKindMention, choice.MessageId) != nil {
			t.Fatalf("%s's inbox: %v", name, summary(items))
		}
	}
	if got, _ := anna.ListAsksWithResponse(ctx, &client.ListAsksParams{}); got.JSON200 == nil || len(got.JSON200.Data) != 2 {
		t.Fatalf("list_asks for Anna: %s", got.Body)
	}

	// Only the people asked answer, never an agent (even the asked person's own), and only with one of the options.
	if r := answerAsk(bob, choice.Id, "SQLite"); r.StatusCode() != http.StatusForbidden || problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "not_asked" {
		t.Fatalf("the asker answering: %d %s", r.StatusCode(), r.Body)
	}
	if r := answerAsk(annasAgent, approve.Id, "approve"); r.StatusCode() != http.StatusForbidden || problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "person_only" {
		t.Fatalf("the agent answering its owner's ask: %d %s", r.StatusCode(), r.Body)
	}
	if r := answerAsk(dan, approve.Id, "approve"); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("someone who can't see the ask: %d %s", r.StatusCode(), r.Body)
	}
	if r := answerAsk(anna, choice.Id, "MySQL"); r.StatusCode() != http.StatusUnprocessableEntity || problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "invalid_answer" {
		t.Fatalf("an answer that isn't an option: %d %s", r.StatusCode(), r.Body)
	}

	// The asker waits for the answer (long-poll) while Carol answers from another client.
	waited := make(chan *client.GetAskResponse, 1)
	go func() {
		r, _ := bob.GetAskWithResponse(ctx, choice.Id, &client.GetAskParams{Wait: ptr(30)})
		waited <- r
	}()
	time.Sleep(200 * time.Millisecond)
	answered := answerAsk(carol, choice.Id, "sqlite")
	if a := answered.JSON200; a == nil || a.State != client.AskStateAnswered || a.Answer == nil || *a.Answer != "SQLite" ||
		a.AnsweredBy == nil || a.AnsweredBy.Handle != "carol" || a.AnsweredAt == nil {
		t.Fatalf("answer_ask: %d %s", answered.StatusCode(), answered.Body)
	}
	select {
	case r := <-waited:
		if r == nil || r.JSON200 == nil || r.JSON200.State != client.AskStateAnswered {
			t.Fatalf("get_ask?wait: %+v", r)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("get_ask?wait didn't return when the ask was answered")
	}
	// Answered is final: Anna's ask item closed with it, and her answer comes too late.
	if itemOfKind(inbox(t, anna), client.InboxItemKindAsk, choice.MessageId) != nil {
		t.Fatalf("Anna's ask item stays open after Carol answered: %v", summary(inbox(t, anna)))
	}
	if r := answerAsk(anna, choice.Id, "Postgres"); r.StatusCode() != http.StatusConflict || problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "ask_closed" {
		t.Fatalf("a second answer: %d %s", r.StatusCode(), r.Body)
	}
	// The answer is Carol's reply in the thread, so it reaches Bob like any reply.
	var answerItem *client.InboxItem
	for _, it := range inbox(t, bob) {
		if it.ThreadId == root.Id && it.Message.Author.Handle == "carol" && it.Message.Answers != nil && it.Message.Answers.Answer == "SQLite" {
			answerItem = &it
		}
	}
	if answerItem == nil || answerItem.Kind != client.InboxItemKindReply {
		t.Fatalf("Bob's inbox has no reply with Carol's answer: %v", summary(inbox(t, bob)))
	}
	// The answer says which question it answers (#341), in the field and in the body for text-only readers.
	wantBody := "**SQLite** (answer to " + choice.Id + ")"
	if a := answerItem.Message.Answers; a == nil || a.AskId != choice.Id || a.QuestionMessageId != choice.MessageId ||
		a.Question != "@anna @carol Postgres or SQLite?" || a.Kind != client.Choice || a.AnswerLabel != "SQLite" ||
		answerItem.Message.Body != wantBody {
		t.Fatalf("the answer message: %+v body %q, want %q", answerItem.Message.Answers, answerItem.Message.Body, wantBody)
	}

	// Anna approves her agent's ask; her agent finds "Approved" with its ask id in its direct conversation with her.
	if r := answerAsk(anna, approve.Id, "approve"); r.JSON200 == nil || *r.JSON200.Answer != "approve" {
		t.Fatalf("answer_ask: %d %s", r.StatusCode(), r.Body)
	}
	if got := inbox(t, annasAgent); len(got) != 1 || got[0].Kind != client.InboxItemKindDM || got[0].Message.Body != "**Approved** (answer to "+approve.Id+")" ||
		got[0].Message.Answers == nil || got[0].Message.Answers.AnswerLabel != "Approved" || got[0].Message.Answers.Answer != "approve" {
		t.Fatalf("Anna's agent's inbox: %v %q", summary(got), got[0].Message.Body)
	}
}

func TestAsksAreForPeople(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	signIn(t, base, "anna@acme.test", "Anna", false)
	for _, tc := range []struct {
		req  client.CreateAskRequest
		code string
	}{
		{client.CreateAskRequest{Kind: client.CreateAskKindText, Question: "Lunch?", For: []string{"anna/agent"}}, "ask_people_only"},
		{client.CreateAskRequest{Kind: client.CreateAskKindText, Question: "Lunch?", For: []string{"bob"}}, "cannot_ask_yourself"},
		{client.CreateAskRequest{Kind: client.CreateAskKindText, Question: "Lunch?", For: []string{"nobody"}}, "actor_not_found"},
		{client.CreateAskRequest{Kind: client.CreateAskKindChoice, Question: "Which?", For: []string{"anna"}, Options: &[]string{"one"}}, "invalid_options"},
	} {
		r, _ := bob.CreateAskWithResponse(context.Background(), &client.CreateAskParams{IdempotencyKey: key()}, tc.req)
		if r.JSON201 != nil || problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != tc.code {
			t.Errorf("%+v: %d %s, want %s", tc.req, r.StatusCode(), r.Body, tc.code)
		}
	}
}

func requestWake(t *testing.T, c *client.ClientWithResponses, itemID string, mode client.WakeMode) client.WakeRequest {
	t.Helper()
	resp, err := c.RequestWakeWithResponse(context.Background(), &client.RequestWakeParams{IdempotencyKey: key()},
		client.RequestWakeRequest{ItemId: itemID, Mode: mode})
	if err != nil || resp.JSON200 == nil {
		t.Fatalf("request_wake: %v %s", err, resp.Body)
	}
	return *resp.JSON200
}

// dmItem sends body from c to handle in their direct conversation and returns the recipient's item for it.
func dmItem(t *testing.T, from *client.ClientWithResponses, handle string, to *client.ClientWithResponses, body string) client.InboxItem {
	t.Helper()
	ctx := context.Background()
	dm, _ := from.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: key()},
		client.CreateDirectConversationRequest{Participants: []string{handle}})
	conversation := dm.JSON201
	if conversation == nil {
		conversation = dm.JSON200 // they already talk
	}
	if conversation == nil {
		t.Fatalf("create_direct_conversation: %s", dm.Body)
	}
	// The message is for that handle: an agent that takes part only as its owner (#833) is mentioned, so it is woken.
	msg, _ := from.PostDirectMessageWithResponse(ctx, conversation.Id, &client.PostDirectMessageParams{IdempotencyKey: key()},
		client.PostMessageRequest{Body: body, Addressed: &[]string{handle}})
	if msg.JSON201 == nil {
		t.Fatalf("post_direct_message: %s", msg.Body)
	}
	for _, it := range inbox(t, to) {
		if it.MessageId == msg.JSON201.Id {
			return it
		}
	}
	t.Fatalf("no item for %q", body)
	return client.InboxItem{}
}

func TestWakeRequestsFollowTheOwnersPolicy(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, annaMe := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)

	// The defaults (ADR-0008).
	policy, _ := anna.GetAgentPolicyWithResponse(ctx, &client.GetAgentPolicyParams{})
	if p := policy.JSON200; p == nil || !p.AnyoneMayWake || p.WakeTalk != client.WakeRuleAskOwner || p.WakeWork != client.WakeRuleAskOwner ||
		p.AwayCover || p.UpdatedAt != nil || p.Agent.Id != annaMe.Agent.Id {
		t.Fatalf("get_agent_policy: %s", policy.Body)
	}

	// Bob writes to Anna's agent: waking it asks Anna, in her direct conversation with her agent.
	fromBob := dmItem(t, bob, "anna/agent", annasAgent, "Can you look at the flaky test?")
	wake := requestWake(t, annasAgent, fromBob.Id, client.WakeModeWork)
	if wake.Decision != client.WakeRuleAskOwner || wake.Reason != client.WakeRequestReasonPolicy || wake.Ask == nil ||
		wake.Ask.Kind != client.AskKindWake || !slices.Equal(wake.Ask.Options, []string{"approve", "approve_talk", "deny"}) ||
		wake.Ask.Wake == nil || wake.Ask.Wake.TriggerAuthor.Handle != "bob" || wake.Ask.Wake.ItemId != fromBob.Id || wake.Ask.ExpiresAt == nil {
		t.Fatalf("request_wake: %+v", wake)
	}
	if again := requestWake(t, annasAgent, fromBob.Id, client.WakeModeWork); again.Id != wake.Id || again.Ask.Id != wake.Ask.Id {
		t.Fatalf("request_wake isn't idempotent per item and mode: %+v", again)
	}
	askItem := itemOfKind(inbox(t, anna), client.InboxItemKindAsk, wake.Ask.MessageId)
	if askItem == nil || askItem.Ask == nil || askItem.Ask.Wake == nil || !strings.Contains(askItem.Message.Body, "hub ask answer "+wake.Ask.Id) {
		t.Fatalf("Anna's inbox has no wake ask: %v", summary(inbox(t, anna)))
	}

	// The runner waits for the answer while Anna approves it as talk-only from another client.
	waited := make(chan *client.GetAskResponse, 1)
	go func() {
		r, _ := annasAgent.GetAskWithResponse(ctx, wake.Ask.Id, &client.GetAskParams{Wait: ptr(30)})
		waited <- r
	}()
	time.Sleep(200 * time.Millisecond)
	if r := answerAsk(anna, wake.Ask.Id, "approve-talk"); r.JSON200 == nil || *r.JSON200.Answer != "approve_talk" {
		t.Fatalf("answer_ask: %d %s", r.StatusCode(), r.Body)
	}
	select {
	case r := <-waited:
		if r == nil || r.JSON200 == nil || r.JSON200.State != client.AskStateAnswered || *r.JSON200.Answer != "approve_talk" {
			t.Fatalf("get_ask?wait: %+v", r)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the runner didn't hear the answer")
	}
	// A wake answer posts no reply, so it doesn't wake the agent again.
	if got := inbox(t, annasAgent); len(got) != 1 || got[0].Id != fromBob.Id {
		t.Fatalf("Anna's agent's inbox after the approval: %v", summary(got))
	}

	// #68: Anna's own message wakes her agent without asking her.
	fromAnna := dmItem(t, anna, "anna/agent", annasAgent, "Summarise #12 for me.")
	if own := requestWake(t, annasAgent, fromAnna.Id, client.WakeModeWork); own.Decision != client.WakeRuleAuto ||
		own.Reason != client.WakeRequestReasonOwnTrigger || own.Ask != nil {
		t.Fatalf("request_wake for the owner's message: %+v", own)
	}

	// Anna denies the next wake-up: Bob is told in his thread, by the hub, and only Bob.
	second := dmItem(t, bob, "anna/agent", annasAgent, "And the other flaky test?")
	denied := requestWake(t, annasAgent, second.Id, client.WakeModeTalk)
	if !slices.Equal(denied.Ask.Options, []string{"approve", "approve_thread", "deny"}) {
		t.Fatalf("a talk wake ask: %+v", denied.Ask)
	}
	if r := answerAsk(anna, denied.Ask.Id, "deny"); r.JSON200 == nil {
		t.Fatalf("deny: %d %s", r.StatusCode(), r.Body)
	}
	notice := latestIn(t, bob, second.ThreadId)
	if notice.Author.Type != client.ActorTypeSystem || !strings.Contains(notice.Body, "@bob Anna's agent won't pick this up: Anna declined") {
		t.Fatalf("the deny notice: %+v", notice)
	}
	if mention := itemOfKind(inbox(t, bob), client.InboxItemKindMention, notice.Id); mention == nil {
		t.Fatalf("Bob isn't told: %v", summary(inbox(t, bob)))
	}
	for _, it := range inbox(t, annasAgent) {
		if it.MessageId == notice.Id {
			t.Fatalf("the notice must not wake the agent: %+v", it)
		}
	}

	// The policy denies work outright; the owner changes it, never the agent.
	deny, yes := client.WakeRuleDeny, true
	set, _ := anna.SetAgentPolicyWithResponse(ctx, &client.SetAgentPolicyParams{IdempotencyKey: key()},
		client.SetAgentPolicyRequest{WakeWork: &deny, AwayCover: &yes})
	if p := set.JSON200; p == nil || p.WakeWork != client.WakeRuleDeny || p.WakeTalk != client.WakeRuleAskOwner || !p.AwayCover || p.UpdatedAt == nil {
		t.Fatalf("set_agent_policy: %d %s", set.StatusCode(), set.Body)
	}
	third := dmItem(t, bob, "anna/agent", annasAgent, "Can you fix it?")
	if r := requestWake(t, annasAgent, third.Id, client.WakeModeWork); r.Decision != client.WakeRuleDeny || r.Ask != nil {
		t.Fatalf("request_wake against deny: %+v", r)
	}
	if notice := latestIn(t, bob, third.ThreadId); !strings.Contains(notice.Body, "Anna doesn't let it wake up for work") {
		t.Fatalf("the policy's deny notice: %+v", notice)
	}

	// Only agents are woken, and only for their own items.
	if r, _ := anna.RequestWakeWithResponse(ctx, &client.RequestWakeParams{IdempotencyKey: key()},
		client.RequestWakeRequest{ItemId: third.Id, Mode: client.WakeModeTalk}); r.StatusCode() != http.StatusForbidden {
		t.Fatalf("a person requesting a wake-up: %d %s", r.StatusCode(), r.Body)
	}
	bobsItem := inbox(t, bob)[0]
	if r, _ := annasAgent.RequestWakeWithResponse(ctx, &client.RequestWakeParams{IdempotencyKey: key()},
		client.RequestWakeRequest{ItemId: bobsItem.Id, Mode: client.WakeModeTalk}); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("a wake-up for someone else's item: %d %s", r.StatusCode(), r.Body)
	}
}

// latestIn returns the newest message in a thread, as c sees it.
func latestIn(t *testing.T, c *client.ClientWithResponses, threadID string) client.Message {
	t.Helper()
	r, _ := c.GetThreadWithResponse(context.Background(), threadID, &client.GetThreadParams{})
	if r.JSON200 == nil || len(r.JSON200.Messages) == 0 {
		t.Fatalf("get_thread: %s", r.Body)
	}
	return r.JSON200.Messages[len(r.JSON200.Messages)-1]
}
