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
	archived   = ThreadArchived{ThreadID: thr, SpaceID: dev}
)

func closeBy(actor string) func(Thread) ([]kernel.Event, error) {
	return func(t Thread) ([]kernel.Event, error) { return CloseThread(t, actor) }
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
	// An open ask, task, handoff or live session keeps it open, however long it has been quiet.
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
