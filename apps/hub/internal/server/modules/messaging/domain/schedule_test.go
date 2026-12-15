package domain

import (
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

// applyScheduled folds events into a scheduled message's state.
func applyScheduled(s Scheduled, e kernel.Event) Scheduled {
	switch ev := e.(type) {
	case MessageScheduled:
		s = Scheduled{
			Exists: true, ID: ev.ScheduledID, MessageID: ev.MessageID, ThreadID: ev.ThreadID, SpaceID: ev.SpaceID, AuthorID: ev.AuthorID,
			Body: ev.Body, State: ScheduledPending, Version: 1, SendAt: ev.SendAt,
		}
	case MessageScheduleEdited:
		s.Body, s.SendAt, s.Version = ev.Body, ev.SendAt, ev.Version
	case MessageScheduleCancelled:
		s.State, s.Body = ScheduledCancelled, ""
	case MessageScheduleFailed:
		s.State, s.FailureCode = ScheduledFailed, ev.Code
	case MessagePosted:
		s.State = ScheduledSent
	}
	return s
}

func newScheduled(at time.Time) NewScheduled {
	return NewScheduled{ScheduledID: "sch_1", MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: anna, Body: "Restart the swarm", SendAt: at}
}

func scheduledEvent(at time.Time) MessageScheduled {
	return MessageScheduled{ScheduledID: "sch_1", MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: anna, Body: "Restart the swarm", SendAt: at}
}

func TestScheduleRecordsAMessageForLater(t *testing.T) {
	at := t0.Add(5 * time.Hour)
	kerneltest.Given(t, Scheduled{}, applyScheduled).
		When(func(Scheduled) ([]kernel.Event, error) { return Schedule(newScheduled(at), t0, 0) }).
		Then(scheduledEvent(at))
}

func TestSchedulingRules(t *testing.T) {
	schedule := func(at time.Time, pending int) func(Scheduled) ([]kernel.Event, error) {
		return func(Scheduled) ([]kernel.Event, error) { return Schedule(newScheduled(at), t0, pending) }
	}
	// At least a minute ahead, at most 30 days.
	kerneltest.Given(t, Scheduled{}, applyScheduled).When(schedule(t0.Add(59*time.Second), 0)).ThenError("schedule_too_soon")
	kerneltest.Given(t, Scheduled{}, applyScheduled).When(schedule(t0.Add(-time.Hour), 0)).ThenError("schedule_too_soon")
	kerneltest.Given(t, Scheduled{}, applyScheduled).When(schedule(t0.Add(time.Minute), 0)).Then(scheduledEvent(t0.Add(time.Minute)))
	kerneltest.Given(t, Scheduled{}, applyScheduled).When(schedule(t0.Add(30*24*time.Hour), 0)).Then(scheduledEvent(t0.Add(30 * 24 * time.Hour)))
	kerneltest.Given(t, Scheduled{}, applyScheduled).When(schedule(t0.Add(30*24*time.Hour+time.Second), 0)).ThenError("schedule_too_far")
	// 50 pending is the limit.
	kerneltest.Given(t, Scheduled{}, applyScheduled).When(schedule(t0.Add(time.Hour), 49)).Then(scheduledEvent(t0.Add(time.Hour)))
	kerneltest.Given(t, Scheduled{}, applyScheduled).When(schedule(t0.Add(time.Hour), 50)).ThenError("too_many_scheduled_messages")
	// The content is checked like a post's.
	empty := newScheduled(t0.Add(time.Hour))
	empty.Body = "  "
	kerneltest.Given(t, Scheduled{}, applyScheduled).When(func(Scheduled) ([]kernel.Event, error) { return Schedule(empty, t0, 0) }).ThenError("empty_message")
}

func TestOnlyTheAuthorEditsOrCancelsAScheduledMessage(t *testing.T) {
	at := t0.Add(time.Hour)
	history := scheduledEvent(at)
	body := "Restart it now"
	edit := func(by string) func(Scheduled) ([]kernel.Event, error) {
		return func(s Scheduled) ([]kernel.Event, error) { return EditScheduled(s, by, 1, &body, nil, t0) }
	}
	cancel := func(by string) func(Scheduled) ([]kernel.Event, error) {
		return func(s Scheduled) ([]kernel.Event, error) { return CancelScheduled(s, by) }
	}
	kerneltest.Given(t, Scheduled{}, applyScheduled, history).When(edit(anna)).
		Then(MessageScheduleEdited{ScheduledID: "sch_1", MessageID: "msg_1", ThreadID: "msg_1", Body: body, SendAt: at, Version: 2})
	// Someone else, an agent as its owner included (ADR-0027), sees nothing to edit or cancel: not found, not forbidden.
	kerneltest.Given(t, Scheduled{}, applyScheduled, history).When(edit("usr_bob")).ThenError("scheduled_message_not_found")
	kerneltest.Given(t, Scheduled{}, applyScheduled, history).When(edit(agent)).ThenError("scheduled_message_not_found")
	kerneltest.Given(t, Scheduled{}, applyScheduled, history).When(cancel(agent)).ThenError("scheduled_message_not_found")
	kerneltest.Given(t, Scheduled{}, applyScheduled).When(cancel(anna)).ThenError("scheduled_message_not_found")
	kerneltest.Given(t, Scheduled{}, applyScheduled, history).When(cancel(anna)).
		Then(MessageScheduleCancelled{ScheduledID: "sch_1", MessageID: "msg_1", ThreadID: "msg_1"})
}

func TestEditingAScheduledMessage(t *testing.T) {
	at := t0.Add(time.Hour)
	later := t0.Add(3 * time.Hour)
	history := scheduledEvent(at)
	edit := func(ifMatch int, body *string, sendAt *time.Time) func(Scheduled) ([]kernel.Event, error) {
		return func(s Scheduled) ([]kernel.Event, error) { return EditScheduled(s, anna, ifMatch, body, sendAt, t0) }
	}
	same := "Restart the swarm"
	secret := "  "
	// Rescheduling keeps the body and bumps the version.
	kerneltest.Given(t, Scheduled{}, applyScheduled, history).When(edit(1, nil, &later)).
		Then(MessageScheduleEdited{ScheduledID: "sch_1", MessageID: "msg_1", ThreadID: "msg_1", Body: same, SendAt: later, Version: 2})
	// A stale version, a bad time, an empty body, nothing to change.
	kerneltest.Given(t, Scheduled{}, applyScheduled, history).When(edit(7, nil, &later)).ThenError("scheduled_message_version_mismatch")
	soon := t0.Add(time.Second)
	kerneltest.Given(t, Scheduled{}, applyScheduled, history).When(edit(1, nil, &soon)).ThenError("schedule_too_soon")
	far := t0.Add(31 * 24 * time.Hour)
	kerneltest.Given(t, Scheduled{}, applyScheduled, history).When(edit(1, nil, &far)).ThenError("schedule_too_far")
	kerneltest.Given(t, Scheduled{}, applyScheduled, history).When(edit(1, &secret, nil)).ThenError("empty_message")
	kerneltest.Given(t, Scheduled{}, applyScheduled, history).When(edit(1, nil, nil)).ThenError("nothing_to_edit")
	// An edit that changes nothing records nothing.
	kerneltest.Given(t, Scheduled{}, applyScheduled, history).When(edit(1, &same, &at)).ThenNothing()
}

func TestASentCancelledOrFailedMessageIsNotChangedAnymore(t *testing.T) {
	at := t0.Add(time.Hour)
	body := "x"
	edit := func(s Scheduled) ([]kernel.Event, error) { return EditScheduled(s, anna, 1, &body, nil, t0) }
	cancel := func(s Scheduled) ([]kernel.Event, error) { return CancelScheduled(s, anna) }
	sent := MessagePosted{MessageID: "msg_1", ThreadID: "msg_1", ScheduledID: "sch_1"}
	cancelled := MessageScheduleCancelled{ScheduledID: "sch_1", MessageID: "msg_1", ThreadID: "msg_1"}
	failed := MessageScheduleFailed{ScheduledID: "sch_1", MessageID: "msg_1", ThreadID: "msg_1", Code: "thread_not_found"}

	kerneltest.Given(t, Scheduled{}, applyScheduled, scheduledEvent(at), sent).When(edit).ThenError("scheduled_message_closed")
	kerneltest.Given(t, Scheduled{}, applyScheduled, scheduledEvent(at), sent).When(cancel).ThenError("scheduled_message_closed")
	kerneltest.Given(t, Scheduled{}, applyScheduled, scheduledEvent(at), cancelled).When(edit).ThenError("scheduled_message_closed")
	kerneltest.Given(t, Scheduled{}, applyScheduled, scheduledEvent(at), cancelled).When(cancel).ThenError("scheduled_message_closed")
	// A failed one is not sent any more, but its author may cancel it to get rid of the text.
	kerneltest.Given(t, Scheduled{}, applyScheduled, scheduledEvent(at), failed).When(edit).ThenError("scheduled_message_closed")
	kerneltest.Given(t, Scheduled{}, applyScheduled, scheduledEvent(at), failed).When(cancel).Then(cancelled)
}

func TestTheTimerPostsWhatIsDueAndNothingElse(t *testing.T) {
	at := t0.Add(time.Hour)
	pending := Scheduled{Exists: true, State: ScheduledPending, SendAt: at}
	cases := []struct {
		name  string
		s     Scheduled
		now   time.Time
		force bool
		want  ScheduledAction
	}{
		{"not yet", pending, at.Add(-time.Second), false, ActionNone},
		{"send now, before its time", pending, at.Add(-time.Hour), true, ActionPost},
		{"on time", pending, at, false, ActionPost},
		{"after downtime", pending, at.Add(23 * time.Hour), false, ActionPost},
		{"more than a day late", pending, at.Add(24*time.Hour + time.Second), false, ActionExpire},
		{"cancelled before", Scheduled{Exists: true, State: ScheduledCancelled, SendAt: at}, at.Add(time.Minute), false, ActionNone},
		{"already sent", Scheduled{Exists: true, State: ScheduledSent, SendAt: at}, at.Add(time.Minute), true, ActionNone},
		{"failed", Scheduled{Exists: true, State: ScheduledFailed, SendAt: at}, at.Add(time.Minute), false, ActionNone},
		{"unknown", Scheduled{}, at.Add(time.Minute), false, ActionNone},
	}
	for _, c := range cases {
		if got := DueAction(c.s, c.now, c.force); got != c.want {
			t.Errorf("%s: action %d, want %d", c.name, got, c.want)
		}
	}
}

func TestAPostedScheduledMessageSaysWhenItWasLate(t *testing.T) {
	at := t0.Add(time.Hour)
	posted := []kernel.Event{MemberJoined{SpaceID: dev, ActorID: anna}, MessagePosted{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: anna, Body: "x"}}

	// On time: it says which scheduled message it was, not when.
	got, err := WithScheduled(posted, "msg_1", "sch_1", at, at.Add(20*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if p := got[1].(MessagePosted); p.ScheduledID != "sch_1" || p.ScheduledFor != nil {
		t.Fatalf("posted on time: %+v", p)
	}
	// After the hub was down: it says what it was scheduled for.
	got, err = WithScheduled(posted, "msg_1", "sch_1", at, at.Add(3*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if p := got[1].(MessagePosted); p.ScheduledID != "sch_1" || p.ScheduledFor == nil || !p.ScheduledFor.Equal(at) {
		t.Fatalf("posted late: %+v", p)
	}
	// The events it was given stay as they were.
	if posted[1].(MessagePosted).ScheduledID != "" {
		t.Fatal("WithScheduled changed its input")
	}
	if _, err := WithScheduled(posted, "msg_2", "sch_1", at, at); err == nil {
		t.Fatal("marked a message that isn't among the events")
	}
}

func TestARefusedPostFailsTheScheduledMessage(t *testing.T) {
	at := t0.Add(time.Hour)
	failed := func(err *kernel.Error) func(Scheduled) ([]kernel.Event, error) {
		return func(s Scheduled) ([]kernel.Event, error) { return FailedBy(s, err), nil }
	}
	kerneltest.Given(t, Scheduled{}, applyScheduled, scheduledEvent(at)).When(failed(ErrThreadNotFound)).
		Then(MessageScheduleFailed{ScheduledID: "sch_1", MessageID: "msg_1", ThreadID: "msg_1", Code: "thread_not_found", Message: ErrThreadNotFound.Message})
	kerneltest.Given(t, Scheduled{}, applyScheduled, scheduledEvent(at)).When(func(s Scheduled) ([]kernel.Event, error) { return Expire(s), nil }).
		Then(MessageScheduleFailed{
			ScheduledID: "sch_1", MessageID: "msg_1", ThreadID: "msg_1", Code: CodeOverdue,
			Message: "the hub could not post it within 24 hours of its time (it was down), so it was not posted",
		})
}
