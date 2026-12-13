package domain

import (
	"slices"
	"strings"
	"unicode"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Watching a session live (#706). The owner asks the runner that ran a session to open a terminal view of it; the
// runner's daemon opens it (hub session tail --follow, in the viewer it found: Rex) and answers. The events name ids
// and a viewer, never a path, a command line or any transcript (ADR-0006, ADR-0013). Their scope is the owner's alone
// (owner:<id>): the runner reads its requests with its runner token, not from the stream.

// Event types of views.
const (
	TypeRunnerViewRequested = "runner.view_requested"
	TypeRunnerViewAnswered  = "runner.view_answered"
)

// States of a view request.
const (
	ViewRequested = "requested"
	ViewOpened    = "opened"
	ViewFailed    = "failed"
)

// Results a daemon answers with.
const (
	AnswerOpened  = "opened"  // a tab is open in the viewer
	AnswerFocused = "focused" // and the viewer's app was brought to it
	AnswerFailed  = "failed"
)

// MaxViewNotice is the longest notice a daemon's answer may carry, in characters.
const MaxViewNotice = 200

// RunnerViewRequested records that the owner asked the runner that ran a session to open a live view of it.
type RunnerViewRequested struct {
	RequestID string `json:"request_id"`
	SessionID string `json:"session_id"`
	ThreadID  string `json:"thread_id"`
	AgentID   string `json:"agent_id"`
	RunnerID  string `json:"runner_id"`
	OwnerID   string `json:"owner_id"`
	Viewer    string `json:"viewer"`
}

// EventType implements kernel.Event.
func (RunnerViewRequested) EventType() string { return TypeRunnerViewRequested }

// RunnerViewAnswered records what the runner did with a request: opened (or focused) the view, or failed, with a short
// sentence of the daemon's own.
type RunnerViewAnswered struct {
	RequestID string `json:"request_id"`
	SessionID string `json:"session_id"`
	RunnerID  string `json:"runner_id"`
	OwnerID   string `json:"owner_id"`
	Result    string `json:"result"`
	Notice    string `json:"notice,omitempty"`
}

// EventType implements kernel.Event.
func (RunnerViewAnswered) EventType() string { return TypeRunnerViewAnswered }

// ViewRequest is what an answer's decision needs to know about a request.
type ViewRequest struct {
	Exists    bool
	ID        string
	SessionID string
	RunnerID  string
	OwnerID   string
	State     string
}

// Errors of views.
var (
	ErrRunnerCannotOpenViews = kernel.Conflict("runner_cannot_open_views", "the machine that ran this session can't open a live view of it",
		"Its daemon opens one when it finds Rex there. Copy the terminal command instead (hub session tail <session> --follow) and run it on that machine.")
	ErrViewRequestNotFound = kernel.NotFound("view_request_not_found", "no view request with this id for your runner",
		"A daemon lists its own requests with GET /v1/runners/me/view-requests.")
	errInvalidViewAnswer = kernel.Invalid("invalid_view_answer", "answer opened, focused or failed, with a notice of at most 200 characters",
		"Say what happened in a short sentence of your own, without paths, command lines or the viewer's output.")
)

// RequestView is the owner's request to watch s live. s is the owner's agent's session (the caller checked); canOpen are
// the viewers its runner reports (a runner that is gone or offline reports none). The first viewer is the one asked.
func RequestView(s Session, canOpen []string, ownerID, requestID string) ([]kernel.Event, error) {
	switch {
	case !s.Exists:
		return nil, ErrNotFound
	case s.RunnerID == "" || len(canOpen) == 0:
		return nil, ErrRunnerCannotOpenViews
	}
	return []kernel.Event{RunnerViewRequested{
		RequestID: requestID, SessionID: s.ID, ThreadID: s.ThreadID, AgentID: s.AgentID, RunnerID: s.RunnerID, OwnerID: ownerID, Viewer: canOpen[0],
	}}, nil
}

// AnswerView is the runner's answer to a request. Only the request's own runner may; answering twice changes nothing.
func AnswerView(r ViewRequest, runnerID, result, notice string) ([]kernel.Event, error) {
	if !r.Exists || r.RunnerID != runnerID {
		return nil, ErrViewRequestNotFound
	}
	if !slices.Contains([]string{AnswerOpened, AnswerFocused, AnswerFailed}, result) || !printableNotice(notice) {
		return nil, errInvalidViewAnswer
	}
	if r.State != ViewRequested {
		return nil, nil
	}
	return []kernel.Event{RunnerViewAnswered{RequestID: r.ID, SessionID: r.SessionID, RunnerID: r.RunnerID, OwnerID: r.OwnerID, Result: result, Notice: strings.TrimSpace(notice)}}, nil
}

// printableNotice reports whether s is at most MaxViewNotice characters without control characters.
func printableNotice(s string) bool {
	n := 0
	for _, r := range s {
		if unicode.IsControl(r) {
			return false
		}
		n++
	}
	return n <= MaxViewNotice
}
