package domain

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

const (
	agent   = "agt_anna"
	thread  = "msg_1"
	daemon  = "hub-daemon@laptop/1"
	another = "hub-daemon@desktop/2"
)

var now = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

// apply folds session events into the session's state.
func apply(s Session, e kernel.Event) Session {
	switch ev := e.(type) {
	case SessionStarted:
		return Session{Exists: true, ID: ev.SessionID, AgentID: ev.AgentID, State: StateStarting, Holder: ev.Holder, HeldUntil: ev.HeldUntil, UpdatedAt: now}
	case SessionHeld:
		s.Holder, s.HeldUntil, s.State = ev.Holder, ev.HeldUntil, ev.State
	case SessionReleased:
		s.Holder, s.HeldUntil, s.State = "", time.Time{}, ev.State
	}
	return s
}

var (
	started  = SessionStarted{SessionID: "ses_1", AgentID: agent, ThreadID: thread, Harness: "pi", ResumeID: "r1", Mode: ModeTalk, Holder: daemon, HeldUntil: now.Add(DefaultHold)}
	released = SessionReleased{SessionID: "ses_1", AgentID: agent, State: StateIdle}
)

func start(holder string, at time.Time) func(Session) ([]kernel.Event, error) {
	return func(s Session) ([]kernel.Event, error) {
		return StartSession(s, Start{
			SessionID: "ses_2", AgentID: agent, ThreadID: thread, Harness: "claude-code", ResumeID: "r2", Mode: ModeTalk, Holder: holder,
		}, at)
	}
}

func hold(holder, state string, at time.Time) func(Session) ([]kernel.Event, error) {
	return func(s Session) ([]kernel.Event, error) { return Hold(s, holder, state, "", 2*time.Minute, at) }
}

func release(holder, state string, at time.Time) func(Session) ([]kernel.Event, error) {
	return func(s Session) ([]kernel.Event, error) { return Release(s, holder, state, "", at) }
}

func TestAThreadGetsOneSessionAtATime(t *testing.T) {
	second := SessionStarted{SessionID: "ses_2", AgentID: agent, ThreadID: thread, Harness: "claude-code", ResumeID: "r2", Mode: ModeTalk, Holder: daemon, HeldUntil: now.Add(DefaultHold)}
	// The first session of a thread.
	kerneltest.Given(t, Session{}, apply).When(start(daemon, now)).Then(second)
	// A new session ends the thread's current one (long idle, restart).
	kerneltest.Given(t, Session{}, apply, started, released).When(start(daemon, now)).
		Then(SessionReleased{SessionID: "ses_1", AgentID: agent, State: StateEnded}, second)
	// After an end, the new one just starts.
	kerneltest.Given(t, Session{}, apply, started, SessionReleased{SessionID: "ses_1", AgentID: agent, State: StateEnded}).
		When(start(daemon, now)).Then(second)
}

// A session records the repo it works in and the runner that started it (#139).
func TestASessionRecordsItsRepoAndRunner(t *testing.T) {
	in := Start{
		SessionID: "ses_2", AgentID: agent, ThreadID: thread, Harness: "pi", ResumeID: "r2", Mode: ModeTalk, Holder: daemon,
		Repo: "github.com/acme/web-app", RunnerID: "run_1",
	}
	kerneltest.Given(t, Session{}, apply).When(func(s Session) ([]kernel.Event, error) { return StartSession(s, in, now) }).Then(
		SessionStarted{
			SessionID: "ses_2", AgentID: agent, ThreadID: thread, Harness: "pi", ResumeID: "r2", Mode: ModeTalk, Holder: daemon,
			HeldUntil: now.Add(DefaultHold), Repo: "github.com/acme/web-app", RunnerID: "run_1",
		},
	)
}

func TestOneProcessHoldsASessionAtATime(t *testing.T) {
	// Held by another process: nobody else starts over it, takes it or releases it…
	kerneltest.Given(t, Session{}, apply, started).When(start(another, now)).ThenError("thread_session_held")
	kerneltest.Given(t, Session{}, apply, started).When(hold(another, StateWorking, now)).ThenError("thread_session_held")
	kerneltest.Given(t, Session{}, apply, started).When(release(another, StateEnded, now)).ThenError("thread_session_held")
	kerneltest.Given(t, Session{}, apply, started).When(release("", StateEnded, now)).ThenError("thread_session_held")
	// … while the holder renews it and reports its state.
	kerneltest.Given(t, Session{}, apply, started).When(hold(daemon, StateWorking, now.Add(time.Minute))).
		Then(SessionHeld{SessionID: "ses_1", AgentID: agent, Holder: daemon, HeldUntil: now.Add(3 * time.Minute), State: StateWorking})
	// Once the hold expires (the holder crashed), anyone may take it.
	expired := now.Add(DefaultHold)
	kerneltest.Given(t, Session{}, apply, started).When(hold(another, StateWorking, expired)).
		Then(SessionHeld{SessionID: "ses_1", AgentID: agent, Holder: another, HeldUntil: expired.Add(2 * time.Minute), State: StateWorking})
	// Released: free for anyone; ending it needs no holder (a restart by the owner).
	kerneltest.Given(t, Session{}, apply, started, released).When(release("", StateEnded, now)).
		Then(SessionReleased{SessionID: "ses_1", AgentID: agent, State: StateEnded})
}

func TestAnEndedSessionStaysEnded(t *testing.T) {
	ended := SessionReleased{SessionID: "ses_1", AgentID: agent, State: StateEnded}
	kerneltest.Given(t, Session{}, apply, started, ended).When(hold(daemon, StateWorking, now)).ThenError("thread_session_ended")
	kerneltest.Given(t, Session{}, apply, started, ended).When(release(daemon, StateIdle, now)).ThenNothing()
	kerneltest.Given(t, Session{}, apply).When(hold(daemon, StateWorking, now)).ThenError("thread_session_not_found")
}

func TestSessionInputsAreChecked(t *testing.T) {
	bad := func(in Start) func(Session) ([]kernel.Event, error) {
		return func(s Session) ([]kernel.Event, error) { return StartSession(s, in, now) }
	}
	ok := Start{SessionID: "ses_2", AgentID: agent, ThreadID: thread, Harness: "pi", ResumeID: "r", Mode: ModeTalk, Holder: daemon}
	with := func(f func(*Start)) Start { in := ok; f(&in); return in }
	kerneltest.Given(t, Session{}, apply).When(bad(with(func(s *Start) { s.Harness = "Claude Code" }))).ThenError("invalid_harness")
	kerneltest.Given(t, Session{}, apply).When(bad(with(func(s *Start) { s.ResumeID = "" }))).ThenError("invalid_resume_id")
	kerneltest.Given(t, Session{}, apply).When(bad(with(func(s *Start) { s.Holder = "a\nb" }))).ThenError("invalid_holder")
	kerneltest.Given(t, Session{}, apply).When(bad(with(func(s *Start) { s.Mode = "play" }))).ThenError("invalid_mode")
	kerneltest.Given(t, Session{}, apply).When(bad(with(func(s *Start) { s.Hold = time.Second }))).ThenError("invalid_hold_seconds")
	kerneltest.Given(t, Session{}, apply).When(bad(with(func(s *Start) { s.Repo = "/Users/anna/src/web-app" }))).ThenError("invalid_repo")
	kerneltest.Given(t, Session{}, apply, started).When(hold(daemon, StateEnded, now)).ThenError("invalid_thread_session_state")
	kerneltest.Given(t, Session{}, apply, started).When(release(daemon, StateWorking, now)).ThenError("invalid_thread_session_state")
}

func TestTheOwnerStopsARunningTurnByAskingItsHolder(t *testing.T) {
	stop := func(at time.Time) func(Session) ([]kernel.Event, error) {
		return func(s Session) ([]kernel.Event, error) { return RequestStop(s, at) }
	}
	// Held: the holder is asked.
	kerneltest.Given(t, Session{}, apply, started).When(stop(now)).Then(SessionStopRequested{SessionID: "ses_1", AgentID: agent})
	// Nobody holds it (released, or the hold expired): it ends at once.
	kerneltest.Given(t, Session{}, apply, started, released).When(stop(now)).Then(SessionReleased{SessionID: "ses_1", AgentID: agent, State: StateEnded})
	kerneltest.Given(t, Session{}, apply, started).When(stop(now.Add(DefaultHold))).Then(SessionReleased{SessionID: "ses_1", AgentID: agent, State: StateEnded})
	// Ended stays ended; a session that doesn't exist can't be stopped.
	kerneltest.Given(t, Session{}, apply, started, SessionReleased{SessionID: "ses_1", AgentID: agent, State: StateEnded}).When(stop(now)).ThenNothing()
	kerneltest.Given(t, Session{}, apply).When(stop(now)).ThenError("thread_session_not_found")
}

func TestAnIdleSessionEndsWhenNobodyResumedItForTheLimit(t *testing.T) {
	const limit = 7 * 24 * time.Hour
	idleSince := now
	idle := Session{Exists: true, ID: "ses_1", AgentID: agent, State: StateIdle, UpdatedAt: idleSince}
	ended := []kernel.Event{SessionReleased{SessionID: "ses_1", AgentID: agent, State: StateEnded, Reason: ReasonIdleTimeout}}

	cases := []struct {
		name string
		s    Session
		at   time.Time
		want []kernel.Event
	}{
		{"idle past the limit ends", idle, idleSince.Add(limit), ended},
		{"idle within the limit stays", idle, idleSince.Add(limit - time.Second), nil},
		{"working never ends", Session{Exists: true, ID: "ses_1", AgentID: agent, State: StateWorking, UpdatedAt: idleSince}, idleSince.Add(2 * limit), nil},
		{"waiting never ends", Session{Exists: true, ID: "ses_1", AgentID: agent, State: StateWaiting, UpdatedAt: idleSince}, idleSince.Add(2 * limit), nil},
		{"starting never ends", Session{Exists: true, ID: "ses_1", AgentID: agent, State: StateStarting, UpdatedAt: idleSince}, idleSince.Add(2 * limit), nil},
		{"an ended session stays", Session{Exists: true, ID: "ses_1", AgentID: agent, State: StateEnded, UpdatedAt: idleSince}, idleSince.Add(2 * limit), nil},
		{
			"a hold that hasn't expired stays",
			Session{Exists: true, ID: "ses_1", AgentID: agent, State: StateIdle, UpdatedAt: idleSince, Holder: daemon, HeldUntil: idleSince.Add(limit + time.Minute)},
			idleSince.Add(limit), nil,
		},
		{
			"an expired hold doesn't count",
			Session{Exists: true, ID: "ses_1", AgentID: agent, State: StateIdle, UpdatedAt: idleSince, Holder: daemon, HeldUntil: idleSince.Add(time.Minute)},
			idleSince.Add(limit), ended,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := EndIfIdle(c.s, limit, c.at)
			if len(got) != len(c.want) || (len(got) == 1 && got[0] != c.want[0]) {
				t.Fatalf("EndIfIdle = %v, want %v", got, c.want)
			}
		})
	}
}

func TestAReleaseMayNameWhySessionEnded(t *testing.T) {
	idle := Session{Exists: true, ID: "ses_1", AgentID: agent, State: StateIdle, UpdatedAt: now}
	got, err := Release(idle, daemon, StateEnded, ReasonIdleTimeout, now)
	if err != nil || len(got) != 1 || got[0].(SessionReleased).Reason != ReasonIdleTimeout {
		t.Fatalf("got %v, %v", got, err)
	}
	for _, c := range []struct{ state, reason string }{{StateIdle, ReasonIdleTimeout}, {StateEnded, "because"}} {
		if _, err := Release(idle, daemon, c.state, c.reason, now); err == nil {
			t.Errorf("Release(%s, %q) was accepted", c.state, c.reason)
		}
	}
}

// A runner says a turn failed with turn_failed, on a session it leaves idle or ended (#279).
func TestAReleaseMayNameAFailedTurn(t *testing.T) {
	working := Session{Exists: true, ID: "ses_1", AgentID: agent, State: StateWorking, UpdatedAt: now}
	for _, state := range []string{StateIdle, StateEnded} {
		got, err := Release(working, daemon, state, ReasonTurnFailed, now)
		if err != nil || len(got) != 1 || got[0].(SessionReleased).Reason != ReasonTurnFailed {
			t.Fatalf("Release(%s, turn_failed) = %v, %v", state, got, err)
		}
	}
}

func TestAHolderReportsWhatATurnUsedAndOnlyNumbers(t *testing.T) {
	sess := Session{Exists: true, ID: "ses_1", AgentID: agent, ThreadID: thread, Harness: "claude-code", State: StateWorking, Holder: daemon, HeldUntil: now.Add(time.Minute)}
	n := func(v int64) *int64 { return &v }
	cost := 0.42
	in := Usage{Model: "claude-sonnet-4-5", InputTokens: n(81000), OutputTokens: n(6400), CostUSD: &cost, SwarmID: "swm_01jd7k6n9fexbr5q2w8y3zt4hs"}
	// The report names what it used, and nothing is made up for what the harness didn't say.
	kerneltest.Given(t, sess, apply).When(func(s Session) ([]kernel.Event, error) { return ReportUsage(s, daemon, in, now) }).Then(SessionUsageReported{
		SessionID: "ses_1", AgentID: agent, ThreadID: thread, Harness: "claude-code", SwarmID: "swm_01jd7k6n9fexbr5q2w8y3zt4hs", Model: "claude-sonnet-4-5",
		InputTokens: n(81000), OutputTokens: n(6400), CostUSD: &cost,
	})
	// Another process's hold refuses it; an ended session still takes it (the turn happened).
	kerneltest.Given(t, sess, apply).When(func(s Session) ([]kernel.Event, error) { return ReportUsage(s, another, in, now) }).ThenError("thread_session_held")
	ended := sess
	ended.State, ended.Holder = StateEnded, ""
	kerneltest.Given(t, ended, apply).When(func(s Session) ([]kernel.Event, error) { return ReportUsage(s, daemon, Usage{InputTokens: n(1)}, now) }).
		Then(SessionUsageReported{SessionID: "ses_1", AgentID: agent, ThreadID: thread, Harness: "claude-code", InputTokens: n(1)})
	kerneltest.Given(t, Session{}, apply).When(func(s Session) ([]kernel.Event, error) { return ReportUsage(s, daemon, in, now) }).ThenError("thread_session_not_found")
	// Text where an identifier goes, negative or absurd numbers: refused.
	nan := math.NaN()
	neg := -1.0
	for _, bad := range []Usage{
		{Model: "fix the failing billing test"},
		{Model: "/Users/anna/src/web-app"},
		{Model: strings.Repeat("a", 101)},
		{SwarmID: "billing"},
		{OutputTokens: n(-5)},
		{InputTokens: n(1 << 50)},
		{CostUSD: &neg},
		{CostUSD: &nan},
	} {
		kerneltest.Given(t, sess, apply).When(func(s Session) ([]kernel.Event, error) { return ReportUsage(s, daemon, bad, now) }).ThenError("invalid_usage")
	}
}

func TestAHolderReportsThatATurnActedBeforeSayingAndOnlyTheToolsName(t *testing.T) {
	sess := Session{Exists: true, ID: "ses_1", AgentID: agent, ThreadID: thread, Harness: "pi", State: StateWorking, Holder: daemon, HeldUntil: now.Add(time.Minute)}
	report := func(holder, tool string) func(Session) ([]kernel.Event, error) {
		return func(s Session) ([]kernel.Event, error) { return ReportActedBeforeSaying(s, holder, tool, now) }
	}
	kerneltest.Given(t, sess, apply).When(report(daemon, "Edit")).Then(SessionActedBeforeSaying{SessionID: "ses_1", AgentID: agent, ThreadID: thread, Tool: "Edit"})
	kerneltest.Given(t, sess, apply).When(report(another, "Edit")).ThenError("thread_session_held")
	kerneltest.Given(t, Session{}, apply).When(report(daemon, "Edit")).ThenError("thread_session_not_found")
	// A command, a path or a sentence is content, not a tool's name.
	for _, bad := range []string{"", "make check", "/Users/anna/web-app/main.go", "wipe the folder", strings.Repeat("a", 41), "Bash\n"} {
		kerneltest.Given(t, sess, apply).When(report(daemon, bad)).ThenError("invalid_tool")
	}
}
