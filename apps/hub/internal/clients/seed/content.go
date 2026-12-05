package seed

import (
	"net/http"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

type api = *client.ClientWithResponses

// channel creates a channel (a replayed create returns the same channel) and returns its id.
func (s *seeder) channel(c api, name, topic string) string {
	r, err := c.CreateChannelWithResponse(s.ctx, &client.CreateChannelParams{IdempotencyKey: key("channel-" + name)},
		client.CreateChannelRequest{Name: name, Topic: &topic})
	if err == nil && r.HTTPResponse != nil && r.HTTPResponse.StatusCode == http.StatusConflict {
		s.fail("channel #%s exists already, and the hub no longer remembers this seed's earlier run (7 days): `make db-reset` starts fresh", name)
	}
	s.check("create_channel "+name, r, err)
	return r.JSON201.Id
}

func (s *seeder) join(u *unit, channelID string) {
	r, err := u.api.JoinChannelWithResponse(s.ctx, channelID, &client.JoinChannelParams{IdempotencyKey: key("join-" + u.handle + "-" + channelID)})
	s.check("join_channel", r, err)
}

// post starts a thread in a channel.
func (s *seeder) post(c api, channelID, name, body string, cards ...client.CardInput) client.Message {
	req := client.PostMessageRequest{Body: body}
	if len(cards) > 0 {
		req.Cards = &cards
	}
	r, err := c.PostMessageWithResponse(s.ctx, channelID, &client.PostMessageParams{IdempotencyKey: key("post-" + name)}, req)
	s.check("post_message "+name, r, err)
	return *r.JSON201
}

// reply answers in a thread.
func (s *seeder) reply(c api, thread, name, body string, cards ...client.CardInput) client.Message {
	req := client.ReplyToThreadRequest{Body: body}
	if len(cards) > 0 {
		req.Cards = &cards
	}
	r, err := c.ReplyToThreadWithResponse(s.ctx, thread, &client.ReplyToThreadParams{IdempotencyKey: key("reply-" + name)}, req)
	s.check("reply_to_thread "+name, r, err)
	return *r.JSON201
}

func (s *seeder) card(typ string, set func(*client.CardInput_Data) error) client.CardInput {
	in := client.CardInput{Type: typ, Version: 1}
	if err := set(&in.Data); err != nil {
		s.fail("card %s: %v", typ, err)
	}
	return in
}

func (s *seeder) factsCard(c client.FactsCardV1) client.CardInput {
	return s.card("facts", func(d *client.CardInput_Data) error { return d.FromFactsCardV1(c) })
}

func (s *seeder) statusCard(c client.StatusCardV1) client.CardInput {
	return s.card("status", func(d *client.CardInput_Data) error { return d.FromStatusCardV1(c) })
}

func (s *seeder) linkCard(c client.LinkCardV1) client.CardInput {
	return s.card("link", func(d *client.CardInput_Data) error { return d.FromLinkCardV1(c) })
}

func (s *seeder) tableCard(c client.TableCardV1) client.CardInput {
	return s.card("table", func(d *client.CardInput_Data) error { return d.FromTableCardV1(c) })
}

const retryRoot = "## Flaky upload retries\n\n" +
	"The sync job gives up after one `503`. Proposal: honour `Retry-After`, back off exponentially and cap at five tries.\n\n" +
	"```go\n" +
	"delay := min(retryAfter, 250*time.Millisecond<<attempt, 8*time.Second)\n" +
	"time.Sleep(delay)\n" +
	"```\n\n" +
	"How a failed upload moves through the job:\n\n" +
	"```mermaid\nflowchart TD\n  A[Upload chunk] --> B{Response}\n  B -->|2xx| C[Next chunk]\n  B -->|503| D[Wait Retry-After]\n  D --> E{Tries left?}\n  E -->|yes| A\n  E -->|no| F[Mark the sync failed]\n```\n\n" +
	"@bob can you review the migration before I merge?"

// retryThread is the long thread: markdown, code, a diagram, people and agents answering each other.
func (s *seeder) retryThread(web string) client.Message {
	root := s.post(s.anna.api, web, "retry-root", retryRoot)
	t := root.ThreadId
	s.reply(s.bob.api, t, "retry-1", "Looks right. One question: does the cap include the first attempt?")
	s.reply(s.anna.api, t, "retry-2", "No, five *retries* after the first attempt. I'll say so in the doc comment.")
	s.reply(s.carla.api, t, "retry-3", "Support has three customers waiting on this. Can it go out with Thursday's release?")
	s.reply(s.anna.agent, t, "retry-4", "I read the sync job. The loop lives in `internal/sync/upload.go`; the `Retry-After` header is parsed but never used. Plan:\n\n"+
		"1. Use the header as the floor of the delay.\n2. Add jitter so two workers don't retry in step.\n3. Test with a fake server that answers `503` twice.",
		s.statusCard(client.StatusCardV1{Title: "#128 retry backoff", State: client.StatusCardV1StateWorking, Steps: &[]client.StatusCardV1Step{
			{Title: "Read the sync job", State: client.StatusCardV1StepStateDone},
			{Title: "Honour Retry-After", State: client.StatusCardV1StepStateWorking},
			{Title: "Test with a fake 503 server", State: client.StatusCardV1StepStatePending},
		}}))
	s.reply(s.bob.api, t, "retry-5", "Jitter, yes. Please keep the cap configurable.")
	return root
}

func (s *seeder) shortThreads(web, design, releases string) {
	s.post(s.carla.api, web, "short-1", "The checkout page shows prices without VAT for Dutch customers. Known?")
	q := s.post(s.bob.api, web, "short-2", "Who owns the staging database this week?")
	s.reply(s.anna.api, q.ThreadId, "short-2a", "I do. I'll reset it on Friday.")
	s.post(s.anna.api, design, "design-1", "The empty states feel cold. Proposal: one line saying what goes here and one button for the first step.")
	d := s.post(s.carla.api, design, "design-2", "Dark mode: the code blocks have too little contrast. Screenshots in the thread please.")
	s.reply(s.bob.api, d.ThreadId, "design-2a", "Checked in the browser: contrast is 3.4:1, it should be at least 4.5:1. I'll fix the token.")
	s.post(s.bob.api, releases, "rel-1", "v2.4 is cut. Changelog draft:\n\n- Faster sync\n- Fewer duplicate notifications\n- A fix for the VAT display")
}

func (s *seeder) cardThreads(web string) {
	pr := s.post(s.bob.agent, web, "cards-1", "Opened the fix for the flaky checkout test.",
		s.linkCard(client.LinkCardV1{
			Kind: client.LinkCardV1KindPullRequest, Title: "fix: wait for the cart before asserting the total", Url: "https://github.com/acme/web-app/pull/131",
			Repo: ptr("acme/web-app"), Number: ptr(131), State: ptr(client.LinkCardV1StateOpen),
		}),
		s.factsCard(client.FactsCardV1{Title: ptr("Pull request"), Rows: []client.FactsCardV1Row{
			{Label: "Checks", Value: "all green"},
			{Label: "Reviewer", Value: "@carla"},
			{Label: "Flaky before", Value: "1 in 8 runs"},
		}}))
	s.reply(s.carla.api, pr.ThreadId, "cards-1a", "Approved. Merge when you like.")
	s.post(s.anna.agent, web, "cards-2", "Test timings after the change:",
		s.tableCard(client.TableCardV1{Caption: ptr("go test ./internal/sync"), Columns: []string{"Test", "Before", "After"}, Rows: [][]string{
			{"TestUploadRetry", "1.9s", "0.4s"}, {"TestUploadGivesUp", "8.2s", "1.1s"}, {"TestResume", "0.3s", "0.3s"},
		}}))
}

func (s *seeder) directs() {
	conv := func(c api, name string, with ...string) string {
		r, err := c.CreateDirectConversationWithResponse(s.ctx, &client.CreateDirectConversationParams{IdempotencyKey: key("dm-" + name)},
			client.CreateDirectConversationRequest{Participants: with})
		s.check("create_direct_conversation "+name, r, err)
		if r.JSON201 != nil {
			return r.JSON201.Id
		}
		return r.JSON200.Id
	}
	msg := func(c api, convID, name, body string) client.Message {
		r, err := c.PostDirectMessageWithResponse(s.ctx, convID, &client.PostDirectMessageParams{IdempotencyKey: key("dmpost-" + name)}, client.PostMessageRequest{Body: body})
		s.check("post_direct_message "+name, r, err)
		return *r.JSON201
	}
	ab := conv(s.anna.api, "anna-bob", "bob")
	m := msg(s.anna.api, ab, "ab-1", "Lunch at 12:30?")
	s.reply(s.bob.api, m.ThreadId, "ab-1a", "Yes. Can we also go through the migration afterwards?")
	msg(s.carla.api, conv(s.carla.api, "carla-anna", "anna"), "ca-1", "Thanks for the quick look at the VAT bug.")
	// Anna to her own agent: a longer talk, answered by the agent.
	aa := conv(s.anna.api, "anna-agent", "anna/agent")
	m = msg(s.anna.api, aa, "aa-1", "Which tests cover the upload retry?")
	s.reply(s.anna.agent, m.ThreadId, "aa-1a", "`TestUploadRetry` and `TestUploadGivesUp` in `internal/sync`. Nothing covers a `Retry-After` longer than the cap.")
}

func (s *seeder) ask(c api, name string, req client.CreateAskRequest) client.Ask {
	r, err := c.CreateAskWithResponse(s.ctx, &client.CreateAskParams{IdempotencyKey: key("ask-" + name)}, req)
	s.check("create_ask "+name, r, err)
	return *r.JSON201
}

// asks makes one open and one answered ask.
func (s *seeder) asks(web string) {
	s.ask(s.bob.agent, "open", client.CreateAskRequest{
		Kind: client.CreateAskKindApprove, For: []string{"anna"}, Question: "May I rebase #131 on main and force-push my branch?",
		Consequence: ptr("Rewrites the history of bob/fix-flaky-checkout; nobody else works on it."),
	})
	a := s.ask(s.anna.agent, "answered", client.CreateAskRequest{
		Kind: client.CreateAskKindChoice, For: []string{"anna"}, Question: "The sync job has two fixes in flight. Which one first?",
		Options: &[]string{"Retry backoff (#128)", "Resumable uploads (#129)"},
	})
	r, err := s.anna.api.AnswerAskWithResponse(s.ctx, a.Id, &client.AnswerAskParams{IdempotencyKey: key("ask-answer")},
		client.AnswerAskRequest{Answer: "Retry backoff (#128)"})
	s.check("answer_ask", r, err)
}

func (s *seeder) handoff(web string) client.Handoff {
	root := s.post(s.anna.api, web, "handoff-root", "The date picker loses the selected day when the month changes. Reproduction is in the issue.")
	r, err := s.anna.api.CreateHandoffWithResponse(s.ctx, &client.CreateHandoffParams{IdempotencyKey: key("handoff")},
		client.CreateHandoffRequest{Agent: "bob/agent", ThreadId: root.ThreadId, What: "Fix the date picker and add a regression test.", Repo: ptr(repo)})
	s.check("create_handoff", r, err)
	return *r.JSON201
}

func (s *seeder) tasks(web string, retry client.Message, handoff client.Handoff) {
	task := func(c api, name, thread, title string, req client.CreateTaskRequest) client.Task {
		req.ThreadId, req.Title = thread, title
		r, err := c.CreateTaskWithResponse(s.ctx, &client.CreateTaskParams{IdempotencyKey: key("task-" + name)}, req)
		s.check("create_task "+name, r, err)
		return *r.JSON201
	}
	first := task(s.anna.api, "retry", retry.ThreadId, "Honour Retry-After in the sync job", client.CreateTaskRequest{
		Labels: &map[string]string{"area": "sync"}, Refs: &[]string{"ticket:ENG-128"}, AssigneeHint: ptr("anna/agent"),
	})
	// Anna's agent claims it: a task in progress.
	cl, err := s.anna.agent.ClaimTaskWithResponse(s.ctx, first.Id, &client.ClaimTaskParams{IdempotencyKey: key("task-retry-claim")}, client.ClaimTaskRequest{})
	s.check("claim_task", cl, err)

	other := s.post(s.carla.api, web, "task-root-2", "Add the VAT line to the order confirmation email.")
	second := task(s.carla.api, "vat", other.ThreadId, "VAT line in the order email", client.CreateTaskRequest{Labels: &map[string]string{"area": "email"}})
	done := s.post(s.bob.api, web, "task-root-3", "Update the checkout test fixtures.")
	third := task(s.bob.api, "fixtures", done.ThreadId, "Update the checkout test fixtures", client.CreateTaskRequest{})
	cl2, err := s.bob.agent.ClaimTaskWithResponse(s.ctx, third.Id, &client.ClaimTaskParams{IdempotencyKey: key("task-fixtures-claim")}, client.ClaimTaskRequest{})
	s.check("claim_task fixtures", cl2, err)
	comp, err := s.bob.agent.CompleteTaskWithResponse(s.ctx, third.Id, &client.CompleteTaskParams{IdempotencyKey: key("task-fixtures-done")},
		client.CompleteTaskRequest{Result: "Fixtures regenerated; the checkout tests pass.", Evidence: &[]client.TaskEvidence{{Kind: client.Pr, Ref: "acme/web-app#131"}}})
	s.check("complete_task", comp, err)
	// Blocked on the retry task: not ready until it is done.
	task(s.anna.api, "deploy", s.post(s.anna.api, web, "task-root-4", "Deploy the sync job once the retry fix has landed.").ThreadId,
		"Deploy the sync job", client.CreateTaskRequest{DependsOn: &[]string{first.Id}})
	_ = second
}

// sessionsAndSwarm gives Anna's agent a working session and a swarm, and Bob's agent an idle session.
func (s *seeder) sessionsAndSwarm(retry client.Message, handoff client.Handoff) {
	start := func(u *unit, name, thread, resume string, mode client.WakeMode, state client.HoldThreadSessionRequestState) {
		r, err := u.agent.StartThreadSessionWithResponse(s.ctx, &client.StartThreadSessionParams{IdempotencyKey: key("session-" + name)},
			client.StartThreadSessionRequest{ThreadId: thread, Harness: "claude-code", ResumeId: resume, Mode: &mode, Holder: holder, Repo: ptr(repo), HoldSeconds: ptr(300)})
		s.check("start_thread_session "+name, r, err)
		id := r.JSON201.Id
		h, err := u.agent.HoldThreadSessionWithResponse(s.ctx, id, &client.HoldThreadSessionParams{IdempotencyKey: key("session-hold-" + name)},
			client.HoldThreadSessionRequest{Holder: holder, State: state, HoldSeconds: ptr(300)})
		s.check("hold_thread_session "+name, h, err)
		u.sessions = append(u.sessions, heldSession{id: id, state: state})
	}
	// The hub grants a work session only to a turn it approved for work (ADR-0034): Anna asks her own agent, whose own
	// trigger is approved, and its runner's wake request for work records it.
	ask := s.reply(s.anna.api, retry.ThreadId, "retry-go-ahead", "@anna/agent go ahead with the retry fix.")
	items, err := s.anna.agent.ListInboxWithResponse(s.ctx, &client.ListInboxParams{})
	s.check("list_inbox anna-retry", items, err)
	for _, it := range items.JSON200.Data {
		if it.MessageId == ask.Id {
			woken, err := s.anna.agent.RequestWakeWithResponse(s.ctx, &client.RequestWakeParams{IdempotencyKey: key("wake-anna-retry")},
				client.RequestWakeRequest{ItemId: it.Id, Mode: client.WakeModeWork})
			s.check("request_wake anna-retry", woken, err)
		}
	}
	start(s.anna, "anna-retry", retry.ThreadId, "demo-session-anna-1", client.WakeModeWork, client.HoldThreadSessionStateWorking)
	start(s.bob, "bob-handoff", handoff.ThreadId, "demo-session-bob-1", client.WakeModeTalk, client.HoldThreadSessionStateIdle)

	// A swarm: the lead (Anna's agent) with the key of an owner's work-mode turn. The demo makes one for this run; the
	// hub keeps only its hash.
	// A run after the first leaves it alone: the key is gone with the first run.
	const title = "Migrate the billing tests"
	existing, err := s.anna.agent.ListSwarmsWithResponse(s.ctx, &client.ListSwarmsParams{})
	s.check("list_swarms", existing, err)
	for _, w := range existing.JSON200.Data {
		if w.Title == title {
			return
		}
	}
	swarmKey := randomKey()
	sw, err := s.anna.agent.StartSwarmWithResponse(s.ctx, &client.StartSwarmParams{IdempotencyKey: key("swarm"), HubSwarmKey: &swarmKey},
		client.StartSwarmRequest{Title: title, MaxSubAgents: ptr(3)})
	s.check("start_swarm", sw, err)
	id := sw.JSON201.Id
	for i, brief := range []string{
		"Port the invoice tests to the new fixtures. Claim tasks with `hub tasks claim`.",
		"Port the refund tests to the new fixtures.",
		"Remove the old billing fixtures once nothing uses them.",
	} {
		r, err := s.anna.agent.AddSubAgentWithResponse(s.ctx, id, &client.AddSubAgentParams{IdempotencyKey: key("sub-add-" + string(rune('1'+i))), HubSwarmKey: &swarmKey},
			client.AddSubAgentRequest{Brief: brief})
		s.check("add_sub_agent", r, err)
	}
	for n := 1; n <= 2; n++ {
		r, err := s.anna.agent.StartSubAgentWithResponse(s.ctx, id, n, &client.StartSubAgentParams{IdempotencyKey: key("sub-start-" + string(rune('0'+n)))})
		s.check("start_sub_agent", r, err)
	}
	fin, err := s.anna.agent.FinishSubAgentWithResponse(s.ctx, id, 1, &client.FinishSubAgentParams{IdempotencyKey: key("sub-finish-1")},
		client.FinishSubAgentRequest{State: client.SubAgentEndStateDone, CostUsd: ptr(0.42)})
	s.check("finish_sub_agent", fin, err)
}
