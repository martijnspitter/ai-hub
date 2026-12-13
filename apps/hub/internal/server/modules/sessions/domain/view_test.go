package domain

import (
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

func applyView(s ViewRequest, e kernel.Event) ViewRequest {
	switch ev := e.(type) {
	case RunnerViewRequested:
		return ViewRequest{Exists: true, ID: ev.RequestID, SessionID: ev.SessionID, RunnerID: ev.RunnerID, OwnerID: ev.OwnerID, State: ViewRequested}
	case RunnerViewAnswered:
		s.State = ViewOpened
		if ev.Result == AnswerFailed {
			s.State = ViewFailed
		}
	}
	return s
}

var viewAsked = RunnerViewRequested{RequestID: "vwr_1", SessionID: "ses_1", ThreadID: thread, AgentID: agent, RunnerID: "run_1", OwnerID: "usr_anna", Viewer: "rex"}

// Watching live (#706): the viewer comes from the session's own runner, never from the request.
func TestWatchingLiveNeedsAViewerOnTheSessionsRunner(t *testing.T) {
	ran := Session{Exists: true, ID: "ses_1", AgentID: agent, ThreadID: thread, RunnerID: "run_1"}
	request := func(s Session, viewers ...string) func(Session) ([]kernel.Event, error) {
		return func(Session) ([]kernel.Event, error) { return RequestView(s, viewers, "usr_anna", "vwr_1") }
	}
	kerneltest.Given(t, Session{}, apply).When(request(ran, "rex")).Then(viewAsked)
	kerneltest.Given(t, Session{}, apply).When(request(ran, "rex", "other")).Then(viewAsked) // the first one is asked
	kerneltest.Given(t, Session{}, apply).When(request(ran)).ThenError("runner_cannot_open_views")
	ran.RunnerID = "" // started by a process that isn't a runner
	kerneltest.Given(t, Session{}, apply).When(request(ran, "rex")).ThenError("runner_cannot_open_views")
	kerneltest.Given(t, Session{}, apply).When(request(Session{}, "rex")).ThenError("thread_session_not_found")
}

func TestOnlyTheRequestsRunnerAnswersAndOnlyOnce(t *testing.T) {
	answer := func(runner, result, notice string) func(ViewRequest) ([]kernel.Event, error) {
		return func(r ViewRequest) ([]kernel.Event, error) { return AnswerView(r, runner, result, notice) }
	}
	opened := RunnerViewAnswered{RequestID: "vwr_1", SessionID: "ses_1", RunnerID: "run_1", OwnerID: "usr_anna", Result: AnswerOpened, Notice: "Opened in Rex: AI Hub"}
	kerneltest.Given(t, ViewRequest{}, applyView, viewAsked).When(answer("run_1", AnswerOpened, "Opened in Rex: AI Hub")).Then(opened)
	kerneltest.Given(t, ViewRequest{}, applyView, viewAsked).When(answer("run_2", AnswerOpened, "x")).ThenError("view_request_not_found")
	kerneltest.Given(t, ViewRequest{}, applyView).When(answer("run_1", AnswerOpened, "x")).ThenError("view_request_not_found")
	kerneltest.Given(t, ViewRequest{}, applyView, viewAsked).When(answer("run_1", "done", "x")).ThenError("invalid_view_answer")
	kerneltest.Given(t, ViewRequest{}, applyView, viewAsked).When(answer("run_1", AnswerFailed, strings.Repeat("x", MaxViewNotice+1))).ThenError("invalid_view_answer")
	kerneltest.Given(t, ViewRequest{}, applyView, viewAsked, opened).When(answer("run_1", AnswerFailed, "too late")).ThenNothing()
}
