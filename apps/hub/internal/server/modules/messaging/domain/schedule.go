package domain

import (
	"fmt"
	"slices"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Send later (#309): a message written now and posted by the hub at a chosen time, as its author. Until then it is a
// scheduled message only its author sees. At its time the hub posts it through the ordinary write path, so the message is an
// ordinary message.posted (which says scheduled_id) and everything a live post does follows. Holding a message and posting it
// on time is coordination, not work (ADR-0006).

// Event types.
const (
	TypeMessageScheduled         = "message.scheduled"
	TypeMessageScheduleEdited    = "message.schedule_edited"
	TypeMessageScheduleCancelled = "message.schedule_cancelled"
	TypeMessageScheduleFailed    = "message.schedule_failed"
)

// States of a scheduled message. sent, cancelled and failed are final.
const (
	ScheduledPending   = "pending"
	ScheduledSent      = "sent"
	ScheduledCancelled = "cancelled"
	ScheduledFailed    = "failed"
)

// Limits.
const (
	// MinScheduleLead is how far ahead a message must be scheduled, so the timer can't have missed it.
	MinScheduleLead = time.Minute
	// MaxScheduleLead is how far ahead a message may be scheduled.
	MaxScheduleLead = 30 * 24 * time.Hour
	// MaxPendingScheduled is how many pending scheduled messages one author may have.
	MaxPendingScheduled = 50
	// MaxOverdue is how late the hub still posts a message (it was down at its time); older ones are not posted, the author is told.
	MaxOverdue = 24 * time.Hour
	// LateAfter is when a message posted by the timer counts as late: it then says what it was scheduled for.
	LateAfter = 2 * time.Minute
)

// CodeOverdue is the failure code of a scheduled message the hub did not post because it was more than MaxOverdue late.
const CodeOverdue = "schedule_overdue"

// MessageScheduled records a message written now to be posted later, as AuthorID. It holds content, so cancelling it, or
// deleting the message once posted, redacts it (ContentFields). The ids of the message and its thread are fixed now: a new
// thread's id is its root's.
type MessageScheduled struct {
	ScheduledID string       `json:"scheduled_id"`
	MessageID   string       `json:"message_id"`
	ThreadID    string       `json:"thread_id"`
	SpaceID     string       `json:"space_id"`
	AuthorID    string       `json:"author_id"`
	Body        string       `json:"body"`
	Cards       []cards.Card `json:"cards,omitempty"`
	// Repo is the repo the new thread works in (#291), as post_message takes it.
	Repo   string    `json:"repo,omitempty"`
	SendAt time.Time `json:"send_at"`
}

// EventType implements kernel.Event.
func (MessageScheduled) EventType() string { return TypeMessageScheduled }

// MessageScheduleEdited records a change of a pending scheduled message: what it says and when it is sent, now, and its
// version after the change. It holds content (ContentFields).
type MessageScheduleEdited struct {
	ScheduledID string    `json:"scheduled_id"`
	MessageID   string    `json:"message_id"`
	ThreadID    string    `json:"thread_id"`
	Body        string    `json:"body"`
	SendAt      time.Time `json:"send_at"`
	Version     int       `json:"version"`
}

// EventType implements kernel.Event.
func (MessageScheduleEdited) EventType() string { return TypeMessageScheduleEdited }

// MessageScheduleCancelled records that its author cancelled a scheduled message. What it said is redacted by the command.
type MessageScheduleCancelled struct {
	ScheduledID string `json:"scheduled_id"`
	MessageID   string `json:"message_id"`
	ThreadID    string `json:"thread_id"`
}

// EventType implements kernel.Event.
func (MessageScheduleCancelled) EventType() string { return TypeMessageScheduleCancelled }

// MessageScheduleFailed records that a scheduled message could not be posted at its time: Code and Message are the problem
// the write would have been (the author lost access, the loop guard, the secret check) or CodeOverdue.
type MessageScheduleFailed struct {
	ScheduledID string `json:"scheduled_id"`
	MessageID   string `json:"message_id"`
	ThreadID    string `json:"thread_id"`
	Code        string `json:"code"`
	Message     string `json:"message"`
}

// EventType implements kernel.Event.
func (MessageScheduleFailed) EventType() string { return TypeMessageScheduleFailed }

// Errors.
var (
	// ErrScheduleTooSoon is returned for a time less than MinScheduleLead ahead.
	ErrScheduleTooSoon = kernel.Invalid("schedule_too_soon", "send_at must be at least 1 minute from now",
		"Pick a later time, or post it now by leaving send_at out.")
	// ErrScheduleTooFar is returned for a time more than MaxScheduleLead ahead.
	ErrScheduleTooFar = kernel.Invalid("schedule_too_far", "send_at can be at most 30 days from now",
		"Pick an earlier time, and schedule it again when that comes closer.")
	// ErrTooManyScheduled is returned when an author already has MaxPendingScheduled pending scheduled messages.
	ErrTooManyScheduled = kernel.Conflict("too_many_scheduled_messages", "you already have 50 scheduled messages waiting",
		"Cancel or send one of them (hub scheduled), or wait until one is posted.")
	// ErrScheduledNotFound is returned for an unknown scheduled message, and for someone else's: nobody learns it exists.
	ErrScheduledNotFound = kernel.NotFound("scheduled_message_not_found", "no scheduled message of yours with this id",
		"List yours with GET /v1/scheduled-messages (hub scheduled).")
	// ErrScheduledClosed is returned when a scheduled message that was sent, cancelled or failed is changed.
	ErrScheduledClosed = kernel.Conflict("scheduled_message_closed", "this scheduled message is not waiting any more: it was sent, cancelled or could not be posted",
		"List the ones that still wait with GET /v1/scheduled-messages (hub scheduled). A message that was sent is a message: edit or delete that.")
	// ErrScheduleCannotAnswerAsk is returned for a scheduled reply that names an ask to answer.
	ErrScheduleCannotAnswerAsk = kernel.Invalid("schedule_cannot_answer_ask", "a scheduled reply can't answer an ask",
		"Answer the ask now (answer_ask, or a reply without send_at), or schedule a plain reply.")
)

// CheckSendAt checks that at is between MinScheduleLead and MaxScheduleLead after now.
func CheckSendAt(now, at time.Time) error {
	switch lead := at.Sub(now); {
	case lead < MinScheduleLead:
		return ErrScheduleTooSoon
	case lead > MaxScheduleLead:
		return ErrScheduleTooFar
	}
	return nil
}

// Scheduled is what deciding about a scheduled message needs to know.
type Scheduled struct {
	Exists      bool
	ID          string
	MessageID   string
	ThreadID    string
	SpaceID     string
	AuthorID    string
	Body        string
	State       string
	Version     int
	SendAt      time.Time
	FailureCode string
}

// NewScheduled is a message to schedule: ids the hub chose, who writes it and what.
type NewScheduled struct {
	ScheduledID string
	MessageID   string
	ThreadID    string
	SpaceID     string
	AuthorID    string
	Body        string
	Cards       []cards.Card
	Repo        string
	SendAt      time.Time
}

// Schedule schedules a message by its author: the content is checked like a post (body, cards), the time against now, and
// the author's pending ones against MaxPendingScheduled. Where it will be posted was checked by the caller, which decided
// the post itself without appending it.
func Schedule(n NewScheduled, now time.Time, pending int) ([]kernel.Event, error) {
	body, attached, err := checkContent(n.Body, n.Cards)
	if err != nil {
		return nil, err
	}
	if err := CheckSendAt(now, n.SendAt); err != nil {
		return nil, err
	}
	if pending >= MaxPendingScheduled {
		return nil, ErrTooManyScheduled
	}
	return []kernel.Event{MessageScheduled{
		ScheduledID: n.ScheduledID, MessageID: n.MessageID, ThreadID: n.ThreadID, SpaceID: n.SpaceID, AuthorID: n.AuthorID,
		Body: body, Cards: attached, Repo: n.Repo, SendAt: n.SendAt.UTC(),
	}}, nil
}

// ownScheduled is the scheduled message by's, or not found: someone else's is not found too.
func ownScheduled(s Scheduled, by string) error {
	if !s.Exists || s.AuthorID != by {
		return ErrScheduledNotFound
	}
	return nil
}

// EditScheduled changes the body and/or the time of by's own pending scheduled message, at the version they read
// (ifMatch). Both are checked as when scheduling. A change that changes nothing records nothing.
func EditScheduled(s Scheduled, by string, ifMatch int, body *string, sendAt *time.Time, now time.Time) ([]kernel.Event, error) {
	if err := ownScheduled(s, by); err != nil {
		return nil, err
	}
	if s.State != ScheduledPending {
		return nil, ErrScheduledClosed
	}
	if ifMatch != s.Version {
		return nil, kernel.PreconditionFailed("scheduled_message_version_mismatch",
			fmt.Sprintf("the scheduled message changed: it is at version %d, not %d", s.Version, ifMatch),
			`Read it again (hub scheduled) and retry with its version as If-Match ("`+fmt.Sprint(s.Version)+`").`)
	}
	if body == nil && sendAt == nil {
		return nil, errNothingToEdit
	}
	newBody, newAt := s.Body, s.SendAt
	if body != nil {
		var err error
		if newBody, err = checkBody(*body); err != nil {
			return nil, err
		}
	}
	if sendAt != nil {
		if err := CheckSendAt(now, *sendAt); err != nil {
			return nil, err
		}
		newAt = sendAt.UTC()
	}
	if newBody == s.Body && newAt.Equal(s.SendAt) {
		return nil, nil
	}
	return []kernel.Event{MessageScheduleEdited{
		ScheduledID: s.ID, MessageID: s.MessageID, ThreadID: s.ThreadID, Body: newBody, SendAt: newAt, Version: s.Version + 1,
	}}, nil
}

// CancelScheduled cancels by's own scheduled message: one that waits, or one that failed (to get rid of its text).
func CancelScheduled(s Scheduled, by string) ([]kernel.Event, error) {
	if err := ownScheduled(s, by); err != nil {
		return nil, err
	}
	if s.State != ScheduledPending && s.State != ScheduledFailed {
		return nil, ErrScheduledClosed
	}
	return []kernel.Event{MessageScheduleCancelled{ScheduledID: s.ID, MessageID: s.MessageID, ThreadID: s.ThreadID}}, nil
}

// ScheduledAction is what the timer, or send now, does with a scheduled message.
type ScheduledAction int

// The actions.
const (
	// ActionNone: it is not pending, or its time has not come.
	ActionNone ScheduledAction = iota
	// ActionPost: post it.
	ActionPost
	// ActionExpire: it is more than MaxOverdue late: don't post, tell the author.
	ActionExpire
)

// DueAction decides what the timer does with s at now. With force (send now: its author asked for it) a pending one is
// posted whatever its time.
func DueAction(s Scheduled, now time.Time, force bool) ScheduledAction {
	switch {
	case !s.Exists || s.State != ScheduledPending:
		return ActionNone
	case force:
		return ActionPost
	case now.Before(s.SendAt):
		return ActionNone
	case now.Sub(s.SendAt) > MaxOverdue:
		return ActionExpire
	}
	return ActionPost
}

// Expire records that s is too late to post.
func Expire(s Scheduled) []kernel.Event {
	return []kernel.Event{MessageScheduleFailed{
		ScheduledID: s.ID, MessageID: s.MessageID, ThreadID: s.ThreadID, Code: CodeOverdue,
		Message: "the hub could not post it within 24 hours of its time (it was down), so it was not posted",
	}}
}

// FailedBy records that s could not be posted because the write was refused with err (the author lost access, the loop
// guard, the secret check).
func FailedBy(s Scheduled, err *kernel.Error) []kernel.Event {
	return []kernel.Event{MessageScheduleFailed{
		ScheduledID: s.ID, MessageID: s.MessageID, ThreadID: s.ThreadID, Code: err.Code, Message: err.Message,
	}}
}

// WithScheduled marks the message messageID that events post as the posting of scheduled message scheduledID, which was
// due at sendAt: it says which it was, and for when only when it was posted late (LateAfter), e.g. after the hub was down.
func WithScheduled(events []kernel.Event, messageID, scheduledID string, sendAt, now time.Time) ([]kernel.Event, error) {
	out := slices.Clone(events)
	for i, e := range out {
		posted, ok := e.(MessagePosted)
		if !ok || posted.MessageID != messageID {
			continue
		}
		posted.ScheduledID = scheduledID
		if now.Sub(sendAt) > LateAfter {
			at := sendAt.UTC()
			posted.ScheduledFor = &at
		}
		out[i] = posted
		return out, nil
	}
	return nil, ErrThreadNotFound
}
