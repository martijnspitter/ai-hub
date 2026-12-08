package domain

import (
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

const thr = "msg_1"

var t0 = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

// applyThread folds events into a thread's state, at the times the test says (the events carry no time).
func applyThread(t Thread, e kernel.Event) Thread {
	switch e.(type) {
	case MessagePosted:
		t.Exists, t.ID, t.SpaceID, t.State, t.LastActivityAt = true, thr, dev, ThreadOpen, t0
	case ThreadClosed:
		t.State, t.ClosedAt = ThreadClosedState, t0.Add(time.Hour)
	case ThreadArchived:
		t.State = ThreadArchivedState
	case ThreadUnarchived:
		t.State = ThreadClosedState
	case ThreadReopened:
		t.State = ThreadOpen
	}
	return t
}

var (
	rootPosted = MessagePosted{MessageID: thr, ThreadID: thr, SpaceID: dev, AuthorID: anna, Body: "Starting"}
	closedBy   = ThreadClosed{ThreadID: thr, SpaceID: dev, Reason: CloseManual, ClosedBy: anna}
	archived   = ThreadArchived{ThreadID: thr, SpaceID: dev, Reason: ArchiveTimer}
)

func closeBy(actor string) func(Thread) ([]kernel.Event, error) {
	return func(t Thread) ([]kernel.Event, error) { return CloseThread(t, actor, nil, OpenAsksKeep) }
}

func TestAnyoneWhoSeesAThreadClosesIt(t *testing.T) {
	kerneltest.Given(t, Thread{}, applyThread, rootPosted).When(closeBy(agent)).
		Then(ThreadClosed{ThreadID: thr, SpaceID: dev, Reason: CloseManual, ClosedBy: agent})
}

func TestClosingAClosedOrArchivedThreadChangesNothing(t *testing.T) {
	kerneltest.Given(t, Thread{}, applyThread, rootPosted, closedBy).When(closeBy(anna)).ThenNothing()
	kerneltest.Given(t, Thread{}, applyThread, rootPosted, closedBy, archived).When(closeBy(anna)).ThenNothing()
}

func TestAThreadTheActorCannotSeeDoesNotExist(t *testing.T) {
	kerneltest.Given(t, Thread{}, applyThread).When(closeBy(anna)).ThenError("thread_not_found")
	kerneltest.Given(t, Thread{}, applyThread).When(func(th Thread) ([]kernel.Event, error) { return ReopenThread(th, anna) }).
		ThenError("thread_not_found")
}

func TestReopenBringsBackAClosedOrArchivedThread(t *testing.T) {
	reopen := func(th Thread) ([]kernel.Event, error) { return ReopenThread(th, anna) }
	kerneltest.Given(t, Thread{}, applyThread, rootPosted, closedBy).When(reopen).
		Then(ThreadReopened{ThreadID: thr, SpaceID: dev, ReopenedBy: anna})
	kerneltest.Given(t, Thread{}, applyThread, rootPosted, closedBy, archived).When(reopen).
		Then(ThreadUnarchived{ThreadID: thr, SpaceID: dev}, ThreadReopened{ThreadID: thr, SpaceID: dev, ReopenedBy: anna})
	kerneltest.Given(t, Thread{}, applyThread, rootPosted).When(reopen).ThenNothing()
}

func TestANewMessageReopensAndUnarchives(t *testing.T) {
	reply := func(th Thread) ([]kernel.Event, error) { return ReopenedBy(th, agent, "msg_2"), nil }
	kerneltest.Given(t, Thread{}, applyThread, rootPosted).When(reply).ThenNothing()
	kerneltest.Given(t, Thread{}, applyThread, rootPosted, closedBy).When(reply).
		Then(ThreadReopened{ThreadID: thr, SpaceID: dev, ReopenedBy: agent, MessageID: "msg_2"})
	kerneltest.Given(t, Thread{}, applyThread, rootPosted, closedBy, archived).When(reply).
		Then(ThreadUnarchived{ThreadID: thr, SpaceID: dev}, ThreadReopened{ThreadID: thr, SpaceID: dev, ReopenedBy: agent, MessageID: "msg_2"})
}

func TestTheQuietRule(t *testing.T) {
	quiet := func(openWork bool, now time.Time) func(Thread) ([]kernel.Event, error) {
		return func(th Thread) ([]kernel.Event, error) {
			return CloseIfQuiet(th, openWork, DefaultInactiveClose, now), nil
		}
	}
	closed := ThreadClosed{ThreadID: thr, SpaceID: dev, Reason: CloseInactive}
	// 14 days of quiet: closed by the hub, with reason inactive.
	kerneltest.Given(t, Thread{}, applyThread, rootPosted).When(quiet(false, t0.Add(DefaultInactiveClose))).Then(closed)
	kerneltest.Given(t, Thread{}, applyThread, rootPosted).When(quiet(false, t0.Add(DefaultInactiveClose-time.Second))).ThenNothing()
	// An open ask, handoff or live session keeps it open, however long it has been quiet.
	kerneltest.Given(t, Thread{}, applyThread, rootPosted).When(quiet(true, t0.Add(100*24*time.Hour))).ThenNothing()
	// A closed thread isn't closed again.
	kerneltest.Given(t, Thread{}, applyThread, rootPosted, closedBy).When(quiet(false, t0.Add(100*24*time.Hour))).ThenNothing()
	// Reopened by hand 13 days in: the quiet counts from then.
	reopened := func(th Thread) ([]kernel.Event, error) {
		th.ReopenedAt = t0.Add(13 * 24 * time.Hour)
		return CloseIfQuiet(th, false, DefaultInactiveClose, t0.Add(15*24*time.Hour)), nil
	}
	kerneltest.Given(t, Thread{}, applyThread, rootPosted).When(reopened).ThenNothing()
	// Zero turns the rule off.
	off := func(th Thread) ([]kernel.Event, error) {
		return CloseIfQuiet(th, false, 0, t0.Add(1000*24*time.Hour)), nil
	}
	kerneltest.Given(t, Thread{}, applyThread, rootPosted).When(off).ThenNothing()
}

func TestArchiveAfterTheMovableClock(t *testing.T) {
	archiveAt := func(now time.Time) func(Thread) ([]kernel.Event, error) {
		return func(th Thread) ([]kernel.Event, error) { return ArchiveIfDue(th, DefaultArchiveAfter, now), nil }
	}
	closedAt := t0.Add(time.Hour) // applyThread closes the thread then
	kerneltest.Given(t, Thread{}, applyThread, rootPosted, closedBy).When(archiveAt(closedAt.Add(DefaultArchiveAfter))).Then(archived)
	kerneltest.Given(t, Thread{}, applyThread, rootPosted, closedBy).When(archiveAt(closedAt.Add(DefaultArchiveAfter - time.Second))).ThenNothing()
	// An open thread, or one already archived, is left alone.
	kerneltest.Given(t, Thread{}, applyThread, rootPosted).When(archiveAt(closedAt.Add(time.Hour * 1000))).ThenNothing()
	kerneltest.Given(t, Thread{}, applyThread, rootPosted, closedBy, archived).When(archiveAt(closedAt.Add(time.Hour * 1000))).ThenNothing()
}

func TestNothingOpenIsOnlyForOpenThreadsWithoutWork(t *testing.T) {
	if !NothingOpen(ThreadOpen, false) || NothingOpen(ThreadOpen, true) || NothingOpen(ThreadClosedState, false) || NothingOpen(ThreadArchivedState, false) {
		t.Fatal("nothing open means an open thread without open work")
	}
}

var openAsk = []OpenAsk{{ID: "ask_1", Question: "May I merge #12?"}}

func closeWith(onOpenAsks string, asks []OpenAsk) func(Thread) ([]kernel.Event, error) {
	return func(t Thread) ([]kernel.Event, error) { return CloseThread(t, anna, asks, onOpenAsks) }
}

func archiveWith(onOpenAsks string, asks []OpenAsk) func(Thread) ([]kernel.Event, error) {
	return func(t Thread) ([]kernel.Event, error) { return ArchiveThread(t, anna, asks, onOpenAsks) }
}

func TestCloseAnywayAsksForTheOpenAsksToBeCancelled(t *testing.T) {
	kerneltest.Given(t, Thread{}, applyThread, rootPosted).When(closeWith(OpenAsksCancel, openAsk)).
		Then(ThreadClosed{ThreadID: thr, SpaceID: dev, Reason: CloseManual, ClosedBy: anna, CancelOpenAsks: true})
	// Kept by default: the ask and its item stay, as before.
	kerneltest.Given(t, Thread{}, applyThread, rootPosted).When(closeWith(OpenAsksKeep, openAsk)).Then(closedBy)
}

func TestClosingRefusesWhileAnAskIsOpenForTheCloserWhenAskedTo(t *testing.T) {
	kerneltest.Given(t, Thread{}, applyThread, rootPosted).When(closeWith(OpenAsksRefuse, openAsk)).ThenError("thread_has_open_asks")
	kerneltest.Given(t, Thread{}, applyThread, rootPosted).When(archiveWith(OpenAsksRefuse, openAsk)).ThenError("thread_has_open_asks")
	// Nothing open for them, or nothing to close: nothing to refuse.
	kerneltest.Given(t, Thread{}, applyThread, rootPosted).When(closeWith(OpenAsksRefuse, nil)).Then(closedBy)
	kerneltest.Given(t, Thread{}, applyThread, rootPosted, closedBy).When(closeWith(OpenAsksRefuse, openAsk)).ThenNothing()

	err := ErrOpenAsks(openAsk)
	if len(err.Fields) != 1 || err.Fields[0].Field != "ask_1" || err.Fields[0].Detail != "May I merge #12?" || err.Hint == "" {
		t.Fatalf("the refusal names the open ask: %+v", err)
	}
}

func TestArchiveWorksFromAnyState(t *testing.T) {
	manual := ThreadArchived{ThreadID: thr, SpaceID: dev, Reason: ArchiveManual}
	// Open: closed first (with everything closing does), then archived.
	kerneltest.Given(t, Thread{}, applyThread, rootPosted).When(archiveWith(OpenAsksCancel, openAsk)).
		Then(ThreadClosed{ThreadID: thr, SpaceID: dev, Reason: CloseManual, ClosedBy: anna, CancelOpenAsks: true}, manual)
	// Closed: archived straight away.
	kerneltest.Given(t, Thread{}, applyThread, rootPosted, closedBy).When(archiveWith(OpenAsksKeep, nil)).Then(manual)
	// Archived: nothing, so a repeat changes nothing; and a thread the actor can't see isn't there.
	kerneltest.Given(t, Thread{}, applyThread, rootPosted, closedBy, archived).When(archiveWith(OpenAsksKeep, nil)).ThenNothing()
	kerneltest.Given(t, Thread{}, applyThread).When(archiveWith(OpenAsksKeep, nil)).ThenError("thread_not_found")
}

func TestANewMessageReopensAThreadArchivedByHand(t *testing.T) {
	manual := ThreadArchived{ThreadID: thr, SpaceID: dev, Reason: ArchiveManual}
	reply := func(th Thread) ([]kernel.Event, error) { return ReopenedBy(th, agent, "msg_2"), nil }
	kerneltest.Given(t, Thread{}, applyThread, rootPosted, closedBy, manual).When(reply).
		Then(ThreadUnarchived{ThreadID: thr, SpaceID: dev}, ThreadReopened{ThreadID: thr, SpaceID: dev, ReopenedBy: agent, MessageID: "msg_2"})
}
