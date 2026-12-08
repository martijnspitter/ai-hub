package server_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// handoffFixture is two owners with their agents, a channel, and Bob's runner (not yet reporting isolation).
type handoffFixture struct {
	base                          string
	anna, annasAgent, bob, bobsAg *client.ClientWithResponses
	carol                         *client.ClientWithResponses
	thread                        string // a message in #dev
	bobsRunner                    *client.ClientWithResponses
}

func newHandoffFixture(t *testing.T) handoffFixture {
	t.Helper()
	base := startServer(t, true)
	f := handoffFixture{base: base}
	f.anna, _ = signIn(t, base, "anna@acme.test", "Anna", false)
	f.annasAgent, _ = signIn(t, base, "anna@acme.test", "Anna", true)
	f.bob, _ = signIn(t, base, "bob@acme.test", "Bob", false)
	f.bobsAg, _ = signIn(t, base, "bob@acme.test", "Bob", true)
	f.carol, _ = signIn(t, base, "carol@acme.test", "Carol", false)
	createChannel(t, f.anna, "dev")
	f.thread = post(t, f.annasAgent, "dev", "The billing UI needs a retry column from the API.").Id
	runner, key := registerRunner(t, f.bob, "bob-laptop")
	f.bobsRunner = runnerClient(t, base, runner.Id, key)
	return f
}

func (f handoffFixture) isolate(t *testing.T, isolation client.RunnerIsolationName) {
	t.Helper()
	version := "1.0.0"
	r, err := f.bobsRunner.ReportRunnerStatusWithResponse(context.Background(), &client.ReportRunnerStatusParams{IdempotencyKey: key()},
		client.RunnerStatusRequest{Presence: client.RunnerPresenceIdle, Isolation: &client.RunnerIsolation{Name: isolation, Version: &version}})
	if err != nil || r.JSON200 == nil {
		t.Fatalf("report_runner_status: %v %s", err, r.Body)
	}
}

func (f handoffFixture) request(t *testing.T, c *client.ClientWithResponses, agent string) *client.CreateHandoffResponse {
	t.Helper()
	repo := "github.com/acme/api"
	r, err := c.CreateHandoffWithResponse(context.Background(), &client.CreateHandoffParams{IdempotencyKey: key()},
		client.CreateHandoffRequest{Agent: agent, ThreadId: f.thread, What: "Add the retry column and expose it in GET /v1/invoices.", Repo: &repo})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func handoffProblem(p *client.Problem) string {
	if p == nil {
		return ""
	}
	return p.Code
}

func getHandoff(t *testing.T, c *client.ClientWithResponses, id string) client.Handoff {
	t.Helper()
	r, err := c.GetHandoffWithResponse(context.Background(), id)
	if err != nil || r.JSON200 == nil {
		t.Fatalf("get_handoff: %v %d %s", err, r.StatusCode(), r.Body)
	}
	return *r.JSON200
}

// briefItem is the item in the agent's inbox for the hub's newest message that mentions the handoff.
func briefItem(t *testing.T, agent *client.ClientWithResponses, handoffID string) client.InboxItem {
	t.Helper()
	var found *client.InboxItem
	for _, it := range inbox(t, agent) {
		if strings.Contains(it.Message.Body, "handoff "+handoffID) && (found == nil || it.CreatedAt.After(found.CreatedAt)) {
			it := it
			found = &it
		}
	}
	if found == nil {
		t.Fatalf("no brief for %s in the agent's inbox", handoffID)
	}
	return *found
}

func openHandoffAsk(t *testing.T, owner *client.ClientWithResponses, askID string) client.Ask {
	t.Helper()
	r, err := owner.GetAskWithResponse(context.Background(), askID, &client.GetAskParams{})
	if err != nil || r.JSON200 == nil {
		t.Fatalf("get_ask: %v %s", err, r.Body)
	}
	return *r.JSON200
}

// The core scenario (#173): Anna's agent asks Bob's agent to implement the API part. Bob accepts through the
// approval card; work needs a connected isolated runner (#182), so first only talk, then the go-ahead.
func TestAHandoffIsAcceptedPlanFirstAndThenWorkedOnIsolated(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newHandoffFixture(t)

	if r := f.request(t, f.anna, "anna/agent"); handoffProblem(r.ApplicationproblemJSONDefault) != "handoff_own_agent" {
		t.Fatalf("a handoff to your own agent: %d %s", r.StatusCode(), r.Body)
	}
	h := f.request(t, f.annasAgent, "bob/agent")
	if h.JSON201 == nil {
		t.Fatalf("create_handoff: %d %s", h.StatusCode(), h.Body)
	}
	handoff := *h.JSON201
	if handoff.State != client.HandoffStateRequested || handoff.Agent.Handle != "bob/agent" || handoff.Requester.Handle != "anna/agent" || handoff.Mode != nil {
		t.Fatalf("the requested handoff: %+v", handoff)
	}

	// Bob's approval card: no work answer yet, because none of his runners reports isolation, and it says why.
	ask := openHandoffAsk(t, f.bob, handoff.AskId)
	if !slices.Equal(ask.Options, []string{"talk", "decline"}) || ask.Consequence == nil || !strings.Contains(*ask.Consequence, "isolation") {
		t.Fatalf("the approval card without isolation: options %v, consequence %v", ask.Options, ask.Consequence)
	}
	if r := answerAsk(f.bob, handoff.AskId, "work"); r.JSON200 != nil || handoffProblem(r.ApplicationproblemJSONDefault) != "invalid_answer" {
		t.Fatalf("answering work without isolation: %d %s", r.StatusCode(), r.Body)
	}
	if r := answerAsk(f.carol, handoff.AskId, "talk"); r.JSON200 != nil {
		t.Fatalf("someone else answered Bob's card: %s", r.Body)
	}
	if r, _ := f.carol.GetHandoffWithResponse(ctx, handoff.Id); r.StatusCode() != 404 {
		t.Fatalf("a stranger reads the handoff: %d", r.StatusCode())
	}

	// Plan first: Bob accepts for talk only. The brief wakes his agent in talk mode without a policy ask, and not in work.
	if r := answerAsk(f.bob, handoff.AskId, "talk"); r.JSON200 == nil {
		t.Fatalf("answer talk: %d %s", r.StatusCode(), r.Body)
	}
	if got := getHandoff(t, f.annasAgent, handoff.Id); got.State != client.HandoffStateAccepted || got.Mode == nil || *got.Mode != client.WakeModeTalk {
		t.Fatalf("after talk: %+v", got)
	}
	brief := briefItem(t, f.bobsAg, handoff.Id)
	if brief.Wake == nil || brief.Wake.State != client.InboxItemWakeApproved || brief.Wake.AskId != nil {
		t.Fatalf("the brief's wake decision: %+v", brief.Wake)
	}
	if r := requestWake(t, f.bobsAg, brief.Id, client.WakeModeTalk); r.Decision != client.WakeRuleAuto || r.Reason != client.WakeRequestReasonHandoff {
		t.Fatalf("talk wake for the brief: %+v", r)
	}
	if r := requestWake(t, f.bobsAg, brief.Id, client.WakeModeWork); r.Decision != client.WakeRuleDeny {
		t.Fatalf("work wake for a talk-only handoff: %+v", r)
	}

	// The go-ahead is the owner's, and needs isolation.
	if r, _ := f.bobsAg.GoAheadHandoffWithResponse(ctx, handoff.Id, &client.GoAheadHandoffParams{IdempotencyKey: key()}); r.StatusCode() != 403 {
		t.Fatalf("an agent gives the go-ahead: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := f.bob.GoAheadHandoffWithResponse(ctx, handoff.Id, &client.GoAheadHandoffParams{IdempotencyKey: key()}); handoffProblem(r.ApplicationproblemJSONDefault) != "isolated_runner_required" {
		t.Fatalf("the go-ahead without isolation: %d %s", r.StatusCode(), r.Body)
	}
	f.isolate(t, client.IsolationNone)
	if r, _ := f.bob.GoAheadHandoffWithResponse(ctx, handoff.Id, &client.GoAheadHandoffParams{IdempotencyKey: key()}); handoffProblem(r.ApplicationproblemJSONDefault) != "isolated_runner_required" {
		t.Fatalf("the go-ahead with a runner that reports no isolation: %d %s", r.StatusCode(), r.Body)
	}
	f.isolate(t, client.IsolationNono)
	if r, err := f.bob.GoAheadHandoffWithResponse(ctx, handoff.Id, &client.GoAheadHandoffParams{IdempotencyKey: key()}); err != nil || r.JSON200 == nil {
		t.Fatalf("go_ahead_handoff: %v %d %s", err, r.StatusCode(), r.Body)
	}
	if got := getHandoff(t, f.bob, handoff.Id); got.State != client.HandoffStateAccepted || got.Mode == nil || *got.Mode != client.WakeModeWork {
		t.Fatalf("after the go-ahead: %+v", got)
	}

	// The new brief wakes the agent in work mode, which makes the handoff working.
	work := briefItem(t, f.bobsAg, handoff.Id)
	if work.Id == brief.Id {
		t.Fatal("no new brief after the go-ahead")
	}
	if r := requestWake(t, f.bobsAg, work.Id, client.WakeModeWork); r.Decision != client.WakeRuleAuto || r.Reason != client.WakeRequestReasonHandoff {
		t.Fatalf("work wake for the accepted handoff: %+v", r)
	}
	if got := getHandoff(t, f.annasAgent, handoff.Id); got.State != client.HandoffStateWorking {
		t.Fatalf("while the agent works: %+v", got)
	}

	// Only the agent asked reports the outcome; Anna's agent is told in the thread.
	pr := "https://github.com/acme/api/pull/812"
	finish := func(c *client.ClientWithResponses, outcome client.FinishHandoffRequestOutcome) *client.FinishHandoffResponse {
		r, _ := c.FinishHandoffWithResponse(ctx, handoff.Id, &client.FinishHandoffParams{IdempotencyKey: key()},
			client.FinishHandoffRequest{Outcome: outcome, PrUrl: &pr, Summary: ptr("Added the column.")})
		return r
	}
	if r := finish(f.annasAgent, client.FinishHandoffOutcomeDone); handoffProblem(r.ApplicationproblemJSONDefault) != "handoff_agent_only" {
		t.Fatalf("the requester finishes it: %d %s", r.StatusCode(), r.Body)
	}
	if r := finish(f.bobsAg, client.FinishHandoffOutcomeDone); r.JSON200 == nil || r.JSON200.State != client.HandoffStateDone || r.JSON200.PrUrl == nil || *r.JSON200.PrUrl != pr {
		t.Fatalf("finish_handoff: %d %s", r.StatusCode(), r.Body)
	}
	told := false
	for _, it := range inbox(t, f.annasAgent) {
		told = told || strings.Contains(it.Message.Body, "finished handoff "+handoff.Id) && strings.Contains(it.Message.Body, pr)
	}
	if !told {
		t.Fatal("the requesting agent wasn't told the outcome in the thread")
	}
	if r := finish(f.bobsAg, client.FinishHandoffOutcomeDone); handoffProblem(r.ApplicationproblemJSONDefault) != "handoff_not_accepted" {
		t.Fatalf("finishing twice: %d %s", r.StatusCode(), r.Body)
	}
	list, err := f.annasAgent.ListHandoffsWithResponse(ctx, &client.ListHandoffsParams{})
	if err != nil || list.JSON200 == nil || len(list.JSON200.Data) != 1 || list.JSON200.Data[0].Id != handoff.Id {
		t.Fatalf("list_handoffs: %v %s", err, list.Body)
	}
}

// With isolation reported, Bob can accept as work at once; a decline is told to the requester.
func TestAHandoffAcceptedAsWorkWakesTheAgentInWorkModeAndDeclineIsReported(t *testing.T) {
	t.Parallel()
	f := newHandoffFixture(t)
	f.isolate(t, client.IsolationSrt)

	h := f.request(t, f.annasAgent, "bob/agent")
	if h.JSON201 == nil {
		t.Fatalf("create_handoff: %d %s", h.StatusCode(), h.Body)
	}
	if ask := openHandoffAsk(t, f.bob, h.JSON201.AskId); !slices.Equal(ask.Options, []string{"work", "talk", "decline"}) {
		t.Fatalf("the approval card with isolation: %v", ask.Options)
	}
	if r := answerAsk(f.bob, h.JSON201.AskId, "work"); r.JSON200 == nil {
		t.Fatalf("answer work: %d %s", r.StatusCode(), r.Body)
	}
	brief := briefItem(t, f.bobsAg, h.JSON201.Id)
	if r := requestWake(t, f.bobsAg, brief.Id, client.WakeModeWork); r.Decision != client.WakeRuleAuto || r.Reason != client.WakeRequestReasonHandoff {
		t.Fatalf("work wake: %+v", r)
	}
	if got := getHandoff(t, f.bob, h.JSON201.Id); got.State != client.HandoffStateWorking {
		t.Fatalf("working: %+v", got)
	}

	declined := f.request(t, f.annasAgent, "bob/agent")
	if declined.JSON201 == nil {
		t.Fatalf("create_handoff: %s", declined.Body)
	}
	if r := answerAsk(f.bob, declined.JSON201.AskId, "decline"); r.JSON200 == nil {
		t.Fatalf("answer decline: %s", r.Body)
	}
	if got := getHandoff(t, f.annasAgent, declined.JSON201.Id); got.State != client.HandoffStateDeclined {
		t.Fatalf("declined: %+v", got)
	}
	told := false
	for _, it := range inbox(t, f.annasAgent) {
		told = told || strings.Contains(it.Message.Body, "declined handoff "+declined.JSON201.Id)
	}
	if !told {
		t.Fatal("the requesting agent wasn't told the handoff was declined")
	}
}

// handoffCard is the handoff@1 card of the handoff, found in its thread; fails unless there is exactly one.
func handoffCard(t *testing.T, c *client.ClientWithResponses, thread, handoffID string) (client.HandoffCardV1, string) {
	t.Helper()
	r, err := c.GetThreadWithResponse(context.Background(), thread, &client.GetThreadParams{})
	if err != nil || r.JSON200 == nil {
		t.Fatalf("get_thread: %v %s", err, r.Body)
	}
	var found []client.HandoffCardV1
	var text string
	for _, m := range r.JSON200.Messages {
		for _, card := range ptrSlice(m.Cards) {
			if card.Type != "handoff" || card.Version != 1 {
				continue
			}
			raw, _ := json.Marshal(card.Data)
			var data client.HandoffCardV1
			if err := json.Unmarshal(raw, &data); err != nil {
				t.Fatalf("decode %s: %v", raw, err)
			}
			if data.HandoffId == handoffID {
				found, text = append(found, data), card.Text
			}
		}
	}
	if len(found) != 1 {
		t.Fatalf("want one handoff card for %s in the thread, got %d", handoffID, len(found))
	}
	return found[0], text
}

func ptrSlice[T any](p *[]T) []T {
	if p == nil {
		return nil
	}
	return *p
}

// The handoff's card is the requester's view of it (#187): hub-only, posted in the thread when the handoff is
// requested, and updated in place (one card, never a second message) as the handoff moves on.
func TestAHandoffCardInTheThreadFollowsTheHandoff(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newHandoffFixture(t)
	f.isolate(t, client.IsolationNono)

	// Clients can't attach one.
	forged := []client.CardInput{cardInput(t, "handoff", 1, `{}`)}
	r, err := f.anna.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()},
		client.PostMessageRequest{Body: "fake", Cards: &forged})
	if err != nil || r.JSON201 != nil || handoffProblem(r.ApplicationproblemJSONDefault) != "card_type_reserved" {
		t.Fatalf("a client's handoff card: %v %d %s", err, r.StatusCode(), r.Body)
	}

	h := f.request(t, f.annasAgent, "bob/agent")
	if h.JSON201 == nil {
		t.Fatalf("create_handoff: %d %s", h.StatusCode(), h.Body)
	}
	id := h.JSON201.Id
	card, text := handoffCard(t, f.anna, f.thread, id)
	if card.State != client.HandoffCardV1StateRequested || card.Agent.Handle != "bob/agent" || card.Requester.Handle != "anna/agent" ||
		card.Repo == nil || *card.Repo != "github.com/acme/api" || card.Mode != nil || card.PrUrl != nil || !strings.HasPrefix(text, "Handoff · requested") {
		t.Fatalf("requested: %+v\n%s", card, text)
	}

	if r := answerAsk(f.bob, h.JSON201.AskId, "talk"); r.JSON200 == nil {
		t.Fatalf("answer talk: %d %s", r.StatusCode(), r.Body)
	}
	if card, _ = handoffCard(t, f.anna, f.thread, id); card.State != client.HandoffCardV1StateAccepted || card.Mode == nil || *card.Mode != client.HandoffCardV1ModeTalk {
		t.Fatalf("accepted for talk: %+v", card)
	}

	if r, err := f.bob.GoAheadHandoffWithResponse(ctx, id, &client.GoAheadHandoffParams{IdempotencyKey: key()}); err != nil || r.JSON200 == nil {
		t.Fatalf("go_ahead_handoff: %v %s", err, r.Body)
	}
	if card, _ = handoffCard(t, f.anna, f.thread, id); card.State != client.HandoffCardV1StateAccepted || card.Mode == nil || *card.Mode != client.HandoffCardV1ModeWork {
		t.Fatalf("accepted as work: %+v", card)
	}

	work := briefItem(t, f.bobsAg, id)
	if r := requestWake(t, f.bobsAg, work.Id, client.WakeModeWork); r.Decision != client.WakeRuleAuto {
		t.Fatalf("work wake: %+v", r)
	}
	if card, _ = handoffCard(t, f.anna, f.thread, id); card.State != client.HandoffCardV1StateWorking {
		t.Fatalf("working: %+v", card)
	}

	// A summary with newlines and a pull request that isn't a web link still finish the handoff; only the link stays off.
	fin, err := f.bobsAg.FinishHandoffWithResponse(ctx, id, &client.FinishHandoffParams{IdempotencyKey: key()},
		client.FinishHandoffRequest{Outcome: client.FinishHandoffOutcomeDone, PrUrl: ptr("javascript:alert(1)"), Summary: ptr("Added the column.\n\nTested.")})
	if err != nil || fin.JSON200 == nil {
		t.Fatalf("finish_handoff: %v %d %s", err, fin.StatusCode(), fin.Body)
	}
	if card, _ = handoffCard(t, f.anna, f.thread, id); card.State != client.HandoffCardV1StateDone || card.PrUrl != nil ||
		card.Summary == nil || *card.Summary != "Added the column. Tested." {
		t.Fatalf("done: %+v", card)
	}

	// Declined, and a pull request link.
	d := f.request(t, f.annasAgent, "bob/agent")
	if d.JSON201 == nil {
		t.Fatalf("create_handoff: %s", d.Body)
	}
	if r := answerAsk(f.bob, d.JSON201.AskId, "decline"); r.JSON200 == nil {
		t.Fatalf("answer decline: %s", r.Body)
	}
	if card, _ = handoffCard(t, f.anna, f.thread, d.JSON201.Id); card.State != client.HandoffCardV1StateDeclined {
		t.Fatalf("declined: %+v", card)
	}
}
