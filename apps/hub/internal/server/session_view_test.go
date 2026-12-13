package server_test

import (
	"context"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The owner's "Watch live" (#706): only the owner, only their own agent's sessions, only the runner that ran the session
// reads the request, and without a viewer on that machine the request is refused.
func TestWatchLiveIsTheOwnersAndReachesOnlyTheSessionsRunner(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)
	createChannel(t, anna, "dev")
	thread := post(t, anna, "dev", "@anna/agent what does the migration do?")

	laptop, laptopKey := registerRunner(t, anna, "laptop")
	laptopAPI := runnerClient(t, base, laptop.Id, laptopKey)
	desktop, desktopKey := registerRunner(t, anna, "desktop")
	desktopAPI := runnerClient(t, base, desktop.Id, desktopKey)
	bobs, bobsKey := registerRunner(t, bob, "bob's laptop")
	bobsRunner := runnerClient(t, base, bobs.Id, bobsKey)

	report := func(c *client.ClientWithResponses, presence client.RunnerPresence, views *[]string) *client.ReportRunnerStatusResponse {
		r, err := c.ReportRunnerStatusWithResponse(ctx, &client.ReportRunnerStatusParams{IdempotencyKey: key()}, client.RunnerStatusRequest{Presence: presence, CanOpenViews: views})
		if err != nil || r.JSON200 == nil {
			t.Fatalf("report_runner_status: %v %d %s", err, r.StatusCode(), r.Body)
		}
		return r
	}
	rex := &[]string{"rex"}
	if r := report(laptopAPI, client.RunnerPresenceIdle, nil); len(r.JSON200.CanOpenViews) != 0 {
		t.Fatalf("a runner that reported no viewer: %+v", r.JSON200.CanOpenViews)
	}
	report(desktopAPI, client.RunnerPresenceIdle, nil)
	report(bobsRunner, client.RunnerPresenceIdle, rex)

	// The session was run by the laptop.
	started, err := laptopAPI.StartThreadSessionWithResponse(ctx, &client.StartThreadSessionParams{IdempotencyKey: key()},
		client.StartThreadSessionRequest{ThreadId: thread.Id, Harness: "pi", ResumeId: "r-1", Mode: ptr(client.WakeModeTalk), Holder: "d1"})
	if err != nil || started.JSON201 == nil {
		t.Fatalf("start_thread_session: %v %s", err, started.Body)
	}
	sessionID := started.JSON201.Id
	open := func(c *client.ClientWithResponses, id string) *client.OpenSessionViewResponse {
		r, err := c.OpenSessionViewWithResponse(ctx, id, &client.OpenSessionViewParams{IdempotencyKey: key()})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}

	// Without a viewer on the machine that ran it: 409, whatever the other runners can do.
	report(desktopAPI, client.RunnerPresenceIdle, rex)
	if r := open(anna, sessionID); r.StatusCode() != 409 || !strings.Contains(string(r.Body), "runner_cannot_open_views") {
		t.Fatalf("a runner without a viewer: %d %s", r.StatusCode(), r.Body)
	}

	annaStream, annasAgentStream, bobStream := follow(t, anna, bootstrapSeq(t, anna)), follow(t, annasAgent, bootstrapSeq(t, annasAgent)), follow(t, bob, bootstrapSeq(t, bob))

	// An offline runner can't either, however it reported before.
	if r := report(laptopAPI, client.RunnerPresenceIdle, rex); len(r.JSON200.CanOpenViews) != 1 || r.JSON200.CanOpenViews[0] != "rex" {
		t.Fatalf("the runner's viewers: %+v", r.JSON200.CanOpenViews)
	}
	report(laptopAPI, client.RunnerPresenceOffline, nil)
	if r := open(anna, sessionID); r.StatusCode() != 409 {
		t.Fatalf("an offline runner: %d %s", r.StatusCode(), r.Body)
	}
	report(laptopAPI, client.RunnerPresenceIdle, nil)

	// Only the owner: an agent token is refused (ADR-0027), another person doesn't find the session.
	for name, c := range map[string]*client.ClientWithResponses{"anna's agent": annasAgent, "bob's agent": bobsAgent, "the runner": laptopAPI} {
		if r := open(c, sessionID); r.StatusCode() != 403 || !strings.Contains(string(r.Body), "person_only") {
			t.Errorf("%s opens a view: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	for _, id := range []string{sessionID, "ses_01jd7k6n9fexbr5q2w8y3zt4hq"} {
		if r := open(bob, id); r.StatusCode() != 404 || !strings.Contains(string(r.Body), "thread_session_not_found") {
			t.Errorf("another person opens %s: %d %s", id, r.StatusCode(), r.Body)
		}
	}

	// The owner asks; asking again at once joins the request that waits.
	asked := open(anna, sessionID)
	if asked.JSON202 == nil || asked.JSON202.State != client.SessionViewRequested || asked.JSON202.Viewer != "rex" || asked.JSON202.SessionId != sessionID || !strings.HasPrefix(asked.JSON202.Id, "vwr_") {
		t.Fatalf("open_session_view: %d %s", asked.StatusCode(), asked.Body)
	}
	if again := open(anna, sessionID); again.JSON202 == nil || again.JSON202.Id != asked.JSON202.Id {
		t.Fatalf("asking again: %d %s", again.StatusCode(), again.Body)
	}

	// Only the session's runner reads it: not the owner's other runner, not another person's, no person, no agent.
	list := func(c *client.ClientWithResponses) *client.ListRunnerViewRequestsResponse {
		r, err := c.ListRunnerViewRequestsWithResponse(ctx, &client.ListRunnerViewRequestsParams{})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if r := list(laptopAPI); r.JSON200 == nil || len(r.JSON200.Data) != 1 || r.JSON200.Data[0].Id != asked.JSON202.Id || r.JSON200.Data[0].ThreadId == nil || *r.JSON200.Data[0].ThreadId != thread.Id {
		t.Fatalf("the session's runner lists: %d %s", r.StatusCode(), r.Body)
	}
	for name, c := range map[string]*client.ClientWithResponses{"the owner's other runner": desktopAPI, "another person's runner": bobsRunner} {
		if r := list(c); r.JSON200 == nil || len(r.JSON200.Data) != 0 {
			t.Errorf("%s lists: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	for name, c := range map[string]*client.ClientWithResponses{"anna": anna, "anna's agent": annasAgent} {
		if r := list(c); r.StatusCode() != 403 {
			t.Errorf("%s lists: %d %s", name, r.StatusCode(), r.Body)
		}
	}

	// Nor answers it.
	answer := func(c *client.ClientWithResponses, id string, result client.AnswerSessionViewRequestResult, notice string) *client.AnswerRunnerViewRequestResponse {
		r, err := c.AnswerRunnerViewRequestWithResponse(ctx, id, &client.AnswerRunnerViewRequestParams{IdempotencyKey: key()}, client.AnswerSessionViewRequest{Result: result, Notice: &notice})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	for name, c := range map[string]*client.ClientWithResponses{"the owner's other runner": desktopAPI, "another person's runner": bobsRunner} {
		if r := answer(c, asked.JSON202.Id, client.ViewAnswerOpened, "Opened in Rex: AI Hub"); r.StatusCode() != 404 || !strings.Contains(string(r.Body), "view_request_not_found") {
			t.Errorf("%s answers: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	for name, c := range map[string]*client.ClientWithResponses{"anna": anna, "anna's agent": annasAgent} {
		if r := answer(c, asked.JSON202.Id, client.ViewAnswerOpened, "x"); r.StatusCode() != 403 {
			t.Errorf("%s answers: %d %s", name, r.StatusCode(), r.Body)
		}
	}

	// The session's runner answers; once.
	if r := answer(laptopAPI, asked.JSON202.Id, client.ViewAnswerFocused, "Opened in Rex: AI Hub"); r.JSON200 == nil || r.JSON200.State != client.SessionViewOpened || r.JSON200.Notice == nil || *r.JSON200.Notice != "Opened in Rex: AI Hub" {
		t.Fatalf("answer_runner_view_request: %d %s", r.StatusCode(), r.Body)
	}
	if r := answer(laptopAPI, asked.JSON202.Id, client.ViewAnswerFailed, "too late"); r.JSON200 == nil || r.JSON200.State != client.SessionViewOpened {
		t.Fatalf("answering again: %d %s", r.StatusCode(), r.Body)
	}
	if r := list(laptopAPI); r.JSON200 == nil || len(r.JSON200.Data) != 0 {
		t.Fatalf("an answered request is no longer waiting: %d %s", r.StatusCode(), r.Body)
	}

	// The stream: the owner's person token sees both events; her agent and others never.
	post(t, anna, "dev", "that was it")
	var types []string
	for _, e := range seenUntil(t, annaStream, "that was it") {
		if strings.HasPrefix(e.Type, "runner.view_") {
			types = append(types, e.Type)
		}
	}
	if strings.Join(types, ",") != "runner.view_requested,runner.view_answered" {
		t.Errorf("the owner's stream: %v", types)
	}
	for name, ch := range map[string]<-chan client.Event{"anna's agent": annasAgentStream, "bob": bobStream} {
		for _, e := range seenUntil(t, ch, "that was it") {
			if strings.HasPrefix(e.Type, "runner.view_") {
				t.Errorf("%s's stream carries %s", name, e.Type)
			}
		}
	}
}
