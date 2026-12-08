package domain

import (
	"fmt"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Closing and archiving threads (#287, glossary: Closed, Archived). A thread is open, closed or archived:
//
//	open ──close (a person or agent, or the quiet rule)──▶ closed ──48 h──▶ archived
//	  ▲                                                      │                 │
//	  └─────────────── a new message, or reopen ─────────────┴─────────────────┘
//
// Closing is about relevance, not privacy (ADR-0007): anyone who can see a thread may close or reopen it. Nothing is
// ever deleted. The hub itself closes a thread nobody has touched for a long time and has nothing open in
// (CloseIfQuiet), and archives one that has been closed for a while (ArchiveIfDue): both are timers the server runs.

// Event types.
const (
	TypeThreadClosed     = "thread.closed"
	TypeThreadReopened   = "thread.reopened"
	TypeThreadArchived   = "thread.archived"
	TypeThreadUnarchived = "thread.unarchived"
)

// Thread states, and the reasons a thread is closed.
const (
	ThreadOpen          = "open"
	ThreadClosedState   = "closed"
	ThreadArchivedState = "archived"
	CloseManual         = "manual"
	CloseInactive       = "inactive"
)

// Why a thread was archived (thread.archived's reason), and what closing does with an ask still open for the closer
// (the request's open_asks, #545).
const (
	ArchiveManual  = "manual" // someone archived it (archive_thread)
	ArchiveTimer   = "timer"  // it stayed closed for HUB_THREAD_ARCHIVE_AFTER
	OpenAsksKeep   = "keep"   // leave the ask and its inbox item open (the default)
	OpenAsksRefuse = "refuse" // close nothing: the caller is told which asks are open
	OpenAsksCancel = "cancel" // close anyway: the asks are cancelled with the thread
)

// Defaults of the timers (HUB_THREAD_INACTIVE_CLOSE, HUB_THREAD_ARCHIVE_AFTER).
const (
	DefaultInactiveClose = 14 * 24 * time.Hour
	DefaultArchiveAfter  = 48 * time.Hour
)

// ThreadClosed records that a thread was closed. Reason is manual (someone closed it) or inactive (the quiet rule).
// ClosedBy is the actor for a manual close, empty for the hub's.
type ThreadClosed struct {
	ThreadID string `json:"thread_id"`
	SpaceID  string `json:"space_id"`
	Reason   string `json:"reason"`
	ClosedBy string `json:"closed_by,omitempty"`
	// CancelOpenAsks: the closer chose to close anyway, so the asks still open for them in the thread are cancelled
	// (the asks module's policy, in the same transaction, #545).
	CancelOpenAsks bool `json:"cancel_open_asks,omitempty"`
}

// EventType implements kernel.Event.
func (ThreadClosed) EventType() string { return TypeThreadClosed }

// ThreadReopened records that a closed thread is open again: someone reopened it, or a new message did (ReopenedBy is
// then the message's author and MessageID the message).
type ThreadReopened struct {
	ThreadID   string `json:"thread_id"`
	SpaceID    string `json:"space_id"`
	ReopenedBy string `json:"reopened_by,omitempty"`
	MessageID  string `json:"message_id,omitempty"`
}

// EventType implements kernel.Event.
func (ThreadReopened) EventType() string { return TypeThreadReopened }

// ThreadArchived records that a thread was archived: it stayed closed for a while (Reason timer), or someone archived it
// (manual, #545). Events from before the reason existed are the timer's.
type ThreadArchived struct {
	ThreadID string `json:"thread_id"`
	SpaceID  string `json:"space_id"`
	Reason   string `json:"reason,omitempty"`
}

// EventType implements kernel.Event.
func (ThreadArchived) EventType() string { return TypeThreadArchived }

// ThreadUnarchived records that an archived thread is back among the others (it is reopened right after).
type ThreadUnarchived struct {
	ThreadID string `json:"thread_id"`
	SpaceID  string `json:"space_id"`
}

// EventType implements kernel.Event.
func (ThreadUnarchived) EventType() string { return TypeThreadUnarchived }

// Thread is what decisions about a thread's state need to know.
type Thread struct {
	Exists         bool
	ID             string
	SpaceID        string
	State          string // ThreadOpen, ThreadClosedState or ThreadArchivedState
	ClosedAt       time.Time
	LastActivityAt time.Time
	ReopenedAt     time.Time // when someone last reopened it without a message; zero for never
}

// visible is ErrThreadNotFound for a thread that doesn't exist for the actor (e.g. in a direct conversation they can't see).
func (t Thread) visible() error {
	if !t.Exists {
		return ErrThreadNotFound
	}
	return nil
}

// OpenAsk is an ask still open for the actor in a thread, as the refusal names it.
type OpenAsk struct {
	ID       string
	Question string // on one line
}

// CloseThread closes the thread for actorID. Closing a closed or archived thread changes nothing. openAsks are the
// asks still open for actorID in the thread, and what says what to do with them: with OpenAsksRefuse an open thread
// is not closed and the answer names them; with OpenAsksCancel the closed event asks for them to be cancelled with it.
func CloseThread(t Thread, actorID string, openAsks []OpenAsk, onOpenAsks string) ([]kernel.Event, error) {
	if err := t.visible(); err != nil {
		return nil, err
	}
	if t.State != ThreadOpen {
		return nil, nil
	}
	if onOpenAsks == OpenAsksRefuse && len(openAsks) > 0 {
		return nil, ErrOpenAsks(openAsks)
	}
	return []kernel.Event{manualClose(t, actorID, onOpenAsks == OpenAsksCancel)}, nil
}

// ArchiveThread archives the thread for actorID, from any state (#545): an open thread is closed first (as
// CloseThread does, asks included), a closed one is archived straight away, an archived one stays.
func ArchiveThread(t Thread, actorID string, openAsks []OpenAsk, onOpenAsks string) ([]kernel.Event, error) {
	if err := t.visible(); err != nil {
		return nil, err
	}
	if t.State == ThreadArchivedState {
		return nil, nil
	}
	events, err := CloseThread(t, actorID, openAsks, onOpenAsks)
	if err != nil {
		return nil, err
	}
	return append(events, ThreadArchived{ThreadID: t.ID, SpaceID: t.SpaceID, Reason: ArchiveManual}), nil
}

func manualClose(t Thread, actorID string, cancelAsks bool) ThreadClosed {
	return ThreadClosed{ThreadID: t.ID, SpaceID: t.SpaceID, Reason: CloseManual, ClosedBy: actorID, CancelOpenAsks: cancelAsks}
}

// ErrOpenAsks is the answer to closing with OpenAsksRefuse while asks are open for the closer: each is a field error
// (field: the ask's id, detail: its question), so a client can say "1 question for you is still open".
func ErrOpenAsks(asks []OpenAsk) *kernel.Error {
	e := kernel.Conflict("thread_has_open_asks", plural(len(asks)),
		"Answer it (hub asks lists them), or close anyway: open_asks cancel (hub close --cancel-asks, hub archive --cancel-asks). The asker sees it closed without an answer.")
	for _, a := range asks {
		e.Fields = append(e.Fields, kernel.FieldError{Field: a.ID, Code: "open_ask", Detail: a.Question})
	}
	return e
}

func plural(n int) string {
	if n == 1 {
		return "1 question for you is still open in this thread"
	}
	return fmt.Sprintf("%d questions for you are still open in this thread", n)
}

// ReopenThread reopens a closed or archived thread for actorID. Reopening an open thread changes nothing.
func ReopenThread(t Thread, actorID string) ([]kernel.Event, error) {
	if err := t.visible(); err != nil {
		return nil, err
	}
	return reopen(t, actorID, ""), nil
}

// ReopenedBy gives what a new message (messageID, by authorID) does to a thread: nothing in an open one; in a closed
// one it reopens it, in an archived one it unarchives it first.
func ReopenedBy(t Thread, authorID, messageID string) []kernel.Event {
	if !t.Exists {
		return nil
	}
	return reopen(t, authorID, messageID)
}

func reopen(t Thread, byID, messageID string) []kernel.Event {
	var events []kernel.Event
	switch t.State {
	case ThreadArchivedState:
		events = append(events, ThreadUnarchived{ThreadID: t.ID, SpaceID: t.SpaceID})
		fallthrough
	case ThreadClosedState:
		events = append(events, ThreadReopened{ThreadID: t.ID, SpaceID: t.SpaceID, ReopenedBy: byID, MessageID: messageID})
	}
	return events
}

// CloseIfQuiet is the quiet rule: an open thread with nothing open in it (openWork false: no live session, no open
// ask or handoff) that nobody wrote in, or reopened, for limit is closed by the hub, with reason inactive. It is
// decided again on the locked thread, so a thread that got a message since the timer looked is left alone. A limit of 0
// turns the rule off.
func CloseIfQuiet(t Thread, openWork bool, limit time.Duration, now time.Time) []kernel.Event {
	if !t.Exists || t.State != ThreadOpen || openWork || limit <= 0 {
		return nil
	}
	quietSince := t.LastActivityAt
	if t.ReopenedAt.After(quietSince) {
		quietSince = t.ReopenedAt
	}
	if now.Sub(quietSince) < limit {
		return nil
	}
	return []kernel.Event{ThreadClosed{ThreadID: t.ID, SpaceID: t.SpaceID, Reason: CloseInactive}}
}

// ArchiveIfDue archives a thread that has been closed for after. A thread that was reopened since the timer looked is
// left alone. An after of 0 turns archiving off.
func ArchiveIfDue(t Thread, after time.Duration, now time.Time) []kernel.Event {
	if !t.Exists || t.State != ThreadClosedState || after <= 0 || now.Sub(t.ClosedAt) < after {
		return nil
	}
	return []kernel.Event{ThreadArchived{ThreadID: t.ID, SpaceID: t.SpaceID, Reason: ArchiveTimer}}
}

// NothingOpen is the derived suggestion (the server decides, the web shows "Nothing open here · Close"): an open
// thread with no live session, open ask or handoff in it. Topics (#278) will count too once they exist.
func NothingOpen(state string, openWork bool) bool {
	return state == ThreadOpen && !openWork
}
