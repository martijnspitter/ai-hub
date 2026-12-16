package domain

import (
	"fmt"
	"strings"
	"time"
)

// The proof steps of the Get started checklist (#800): what the hub knows that proves a setup works. Like the items they
// derive from events other modules wrote and from the runners' own reports; the person's click is never a fact. The test
// message's stages are an `Attempt`, kept with the person's progress.

// FailurePrefix opens the message a failed turn leaves in its thread (the daemon's tellTurnFailed): the reason follows.
// It is a hub-wide convention (the hub binary can't import this package, so the daemon has its own copy of the words):
// such a message says why a turn failed, it is never the agent's answer.
const FailurePrefix = "My turn failed: "

// limitNote is how a session's note starts while its turn waits for a usage limit (the daemon's gate).
const limitNote = "paused: usage limit"

// reasonTurnFailed is the release reason of a turn that failed (sessions/domain).
const reasonTurnFailed = "turn_failed"

// Session states a holder reports (sessions/domain).
const (
	stateStarting = "starting"
	stateWorking  = "working"
	stateWaiting  = "waiting"
)

// Attempt is the first message a person sent their own agent, and how far the agent got with it. It is the person's
// latest top-level message to their agent until one of them is answered; the answer, once there, stays (a later message
// is an ordinary one).
type Attempt struct {
	ThreadID  string    `json:"thread_id"`
	MessageID string    `json:"message_id"`
	At        time.Time `json:"at"`
	// SessionID and RunnerID are the session a runner started for the thread (thread_session.started) and that runner.
	SessionID  string     `json:"session_id,omitempty"`
	RunnerID   string     `json:"runner_id,omitempty"`
	PickedUpAt *time.Time `json:"picked_up_at,omitempty"`
	WorkingAt  *time.Time `json:"working_at,omitempty"`
	// Failed: its turn failed, and nothing has picked it up since. Error is what the harness said, from the message the
	// daemon leaves in the thread.
	Failed bool   `json:"failed,omitempty"`
	Error  string `json:"error,omitempty"`
	// Limited: its turn waits for a usage limit. AskID is the latest choice the agent asked its owner since the message.
	Limited    bool       `json:"limited,omitempty"`
	AskID      string     `json:"ask_id,omitempty"`
	AnsweredAt *time.Time `json:"answered_at,omitempty"`
}

// open is the attempt of p that still waits for an answer, as a copy to change; ok is false when there is none.
func (p Progress) open() (Attempt, bool) {
	if p.Test == nil || p.Test.AnsweredAt != nil {
		return Attempt{}, false
	}
	return *p.Test, true
}

func (p Progress) withTest(t Attempt) Progress {
	p.Test = &t
	return p
}

// testMessage: the person posted in the conversation with their agent. A top-level message is a (new) test message while
// none is answered; a reply isn't one, it belongs to a thread that already has its own course.
func (p Progress) testMessage(f MessagePosted) Progress {
	if f.ThreadID != f.MessageID || (p.Test != nil && p.Test.AnsweredAt != nil) {
		return p
	}
	return p.withTest(Attempt{ThreadID: f.ThreadID, MessageID: f.MessageID, At: f.At})
}

// testReply: the agent posted in the conversation. In the test message's thread it answers it, unless it is the note a
// failed turn leaves, which says why instead.
func (p Progress) testReply(f MessagePosted) Progress {
	t, ok := p.open()
	if !ok || f.ThreadID != t.ThreadID {
		return p
	}
	if reason, failed := strings.CutPrefix(f.Body, FailurePrefix); failed {
		t.Failed, t.Limited, t.Error = true, false, strings.TrimSpace(reason)
		return p.withTest(t)
	}
	at := f.At
	t.AnsweredAt, t.Failed, t.Limited = &at, false, false
	return p.withTest(t)
}

func (p Progress) testSessionStarted(f SessionStarted) Progress {
	t, ok := p.open()
	if !ok || f.AgentID != p.AgentID || f.ThreadID != t.ThreadID {
		return p
	}
	at := f.At
	t.SessionID, t.RunnerID, t.Failed, t.Limited, t.Error = f.SessionID, f.RunnerID, false, false, ""
	if t.PickedUpAt == nil {
		t.PickedUpAt = &at
	}
	return p.withTest(t)
}

func (p Progress) testSessionHeld(f SessionHeld) Progress {
	t, ok := p.open()
	if !ok || f.AgentID != p.AgentID || t.SessionID == "" || f.SessionID != t.SessionID {
		return p
	}
	at := f.At
	switch {
	case f.State == stateWorking:
		if t.WorkingAt == nil {
			t.WorkingAt = &at
		}
		t.Failed, t.Limited, t.Error = false, false, ""
	case f.State == stateStarting:
		t.Failed, t.Limited, t.Error = false, false, ""
	case f.State == stateWaiting && strings.HasPrefix(f.Note, limitNote):
		t.Limited = true
	default:
		return p
	}
	return p.withTest(t)
}

func (p Progress) testSessionReleased(f SessionReleased) Progress {
	t, ok := p.open()
	if !ok || f.AgentID != p.AgentID || t.SessionID == "" || f.SessionID != t.SessionID || f.Reason != reasonTurnFailed {
		return p
	}
	t.Failed, t.Limited = true, false
	return p.withTest(t)
}

// testAsk: the agent asked its owner to choose, which is how a usage limit is told. The latest such ask since the test
// message is the one a stalled test points to.
func (p Progress) testAsk(f AskCreated) Progress {
	t, ok := p.open()
	if !ok || f.AskedBy != p.AgentID || f.Kind != "choice" {
		return p
	}
	t.AskID = f.AskID
	return p.withTest(t)
}

// Presence of the runner as the proof tells it.
const (
	PresenceOnline    = "online"
	PresenceOffline   = "offline"
	PresenceNeverSeen = "never_seen"
)

// Stages of the test message.
const (
	StageNotStarted        = "not_started"
	StageWaitingForMachine = "waiting_for_machine"
	StagePickedUp          = "picked_up"
	StageWorking           = "working"
	StageAnswered          = "answered"
)

// Reasons a stage stalls.
const (
	StallMachineOffline = "machine_offline"
	StallSessionFailed  = "session_failed"
	StallUsageLimit     = "usage_limit"
)

// Statuses of a setup check a daemon reports (identity's RunnerSetup).
const (
	CheckOK   = "ok"
	CheckFail = "fail"
)

// SetupCheck is one check of the machine's setup as its daemon reported it: an id, a status and the command that fixes it.
type SetupCheck struct{ ID, Status, Fix string }

// Machine is a runner of the person's agent, as far as the proof needs it.
type Machine struct {
	ID, Name string
	// Online: the runner is connected (idle or working).
	Online     bool
	LastSeenAt *time.Time
	// Harness is the first the runner can run; "" when it reported none.
	Harness string
	// SetupVersion is the daemon's version and Checks its setup checks, as the runner reported them; empty before it did.
	SetupVersion string
	Checks       []SetupCheck
}

// ProofContext is what the proof needs besides the person's progress.
type ProofContext struct {
	// CLISignedIn: the person has a token from `hub login`.
	CLISignedIn bool
	// Machines are the person's agent's runners that aren't revoked.
	Machines []Machine
	// HubURL is this hub's public URL ("" when it has none); Release its release version, "" for a dev or untagged build,
	// which has no release to install and none to compare a daemon's version with.
	HubURL, Release string
}

// Check is one line of "Your agent is running".
type Check struct {
	Key, Detail, Fix string // Detail and Fix are "" when there is none
	OK               bool
}

// Proof is what the hub says about the three proof steps. The server decides every Done.
type Proof struct {
	Machine ProofMachine
	Agent   ProofAgent
	Test    ProofTest
	AllSet  *ProofAllSet
}

// ProofMachine is Set up your machine.
type ProofMachine struct {
	Done                          bool
	InstallCommand                string // "" for a hub that isn't a release build
	CLISignedIn, RunnerRegistered bool
}

// ProofAgent is Your agent is running.
type ProofAgent struct {
	Done       bool
	Runner     *Machine
	Presence   string
	LastSeenAt *time.Time
	Harness    string
	Checks     []Check
}

// ProofStall says why a stage doesn't move.
type ProofStall struct {
	Reason, Stage, Error, AskID string
}

// ProofTest is Test it.
type ProofTest struct {
	Done              bool
	Stage             string
	Stall             *ProofStall
	SuggestedBody     string
	Runner            *Machine
	AnsweredInSeconds int
}

// ProofAllSet is All set.
type ProofAllSet struct{ HubVersion, RunnerName, Harness string }

// SuggestedTestMessage is the first message the Test it step prefills, in the hub's words.
const SuggestedTestMessage = "Hi! This is my first message to you: answer with one line so I know you can hear me."

// BuildProof derives the proof steps from the person's progress and their agent's runners at now.
func BuildProof(p Progress, c ProofContext) Proof {
	best := primary(c.Machines)
	install := installCommand(c.HubURL, c.Release)
	out := Proof{
		Machine: ProofMachine{
			CLISignedIn: c.CLISignedIn, RunnerRegistered: len(c.Machines) > 0,
			InstallCommand: install,
		},
		Agent: ProofAgent{Presence: PresenceNeverSeen, Checks: []Check{}},
	}
	out.Machine.Done = out.Machine.CLISignedIn && out.Machine.RunnerRegistered
	if best != nil {
		out.Agent.Runner, out.Agent.LastSeenAt, out.Agent.Harness = best, best.LastSeenAt, best.Harness
		switch {
		case best.Online:
			out.Agent.Presence = PresenceOnline
		case best.LastSeenAt != nil:
			out.Agent.Presence = PresenceOffline
		}
		out.Agent.Checks = checksOf(*best, c.Release, install)
	}
	out.Agent.Done = best != nil && best.Online && allOK(out.Agent.Checks)
	out.Test = testOf(p.Test, c.Machines, best)
	if out.Machine.Done && out.Agent.Done && out.Test.Done {
		out.AllSet = &ProofAllSet{HubVersion: "dev", RunnerName: best.Name, Harness: best.Harness}
		if c.Release != "" {
			out.AllSet.HubVersion = strings.TrimPrefix(c.Release, "v")
		}
	}
	return out
}

// primary is the runner the proof is about: one that is online, else the one seen last, else the newest registered
// (machines come oldest first). nil when there is none.
func primary(machines []Machine) *Machine {
	var best *Machine
	for i := range machines {
		m := &machines[i]
		switch {
		case best == nil:
		case m.Online != best.Online:
			if !m.Online {
				continue
			}
		case m.LastSeenAt != nil && (best.LastSeenAt == nil || m.LastSeenAt.After(*best.LastSeenAt)):
		case m.LastSeenAt == nil && best.LastSeenAt != nil:
			continue
		}
		best = m
	}
	return best
}

func installCommand(hubURL, release string) string {
	if release == "" || hubURL == "" {
		return ""
	}
	return "curl -fsSL " + shellQuote(strings.TrimRight(hubURL, "/")+"/install") + " | sh"
}

func allOK(checks []Check) bool {
	for _, c := range checks {
		if !c.OK {
			return false
		}
	}
	return true
}

// checksOf is the version check the hub derives, then the daemon's checks. A runner that never reported its setup has the
// version check only, failing: nothing proves the machine is set up until its daemon says so.
func checksOf(m Machine, release, install string) []Check {
	out := []Check{versionCheck(m.SetupVersion, release, install)}
	for _, c := range m.Checks {
		check := Check{Key: c.ID, OK: c.Status == CheckOK}
		if !check.OK {
			check.Detail, check.Fix = detailOf(c), c.Fix
		}
		out = append(out, check)
	}
	return out
}

func versionCheck(daemon, release, install string) Check {
	check := Check{Key: "versions", OK: true}
	switch {
	case daemon == "":
		check.OK, check.Detail = false, "Your daemon hasn't said which version it is yet. Update hub on that machine, then start its daemon again."
	case release != "" && strings.TrimPrefix(daemon, "v") != strings.TrimPrefix(release, "v"):
		check.OK, check.Detail = false, fmt.Sprintf("Your daemon is version %s and this hub is %s.", strings.TrimPrefix(daemon, "v"), strings.TrimPrefix(release, "v"))
	}
	if !check.OK {
		check.Fix = install
	}
	return check
}

// detailOf is the hub's own words for a failing check; never what the machine said.
func detailOf(c SetupCheck) string {
	if c.Status != CheckFail {
		return "Not checked: an earlier check on your machine failed."
	}
	switch c.ID {
	case "skill":
		return "The instructions hub gives your agent are missing or out of date on that machine."
	case "harness":
		return "Your agent's harness wasn't found, or doesn't start, on that machine."
	case "daemon":
		return "The daemon isn't set up to keep running on that machine, or it runs an older hub."
	}
	return "This check failed on your machine."
}

func testOf(t *Attempt, machines []Machine, best *Machine) ProofTest {
	out := ProofTest{Stage: StageNotStarted, SuggestedBody: SuggestedTestMessage}
	if t == nil {
		return out
	}
	switch {
	case t.AnsweredAt != nil:
		out.Stage, out.Done = StageAnswered, true
		out.AnsweredInSeconds = max(1, int(t.AnsweredAt.Sub(t.At).Round(time.Second)/time.Second))
	case t.WorkingAt != nil:
		out.Stage = StageWorking
	case t.PickedUpAt != nil:
		out.Stage = StagePickedUp
	default:
		out.Stage = StageWaitingForMachine
	}
	if t.PickedUpAt != nil {
		for i := range machines {
			if machines[i].ID == t.RunnerID {
				out.Runner = &machines[i]
			}
		}
	}
	if out.Done {
		return out
	}
	switch {
	case t.Failed:
		out.Stall = &ProofStall{Reason: StallSessionFailed, Stage: out.Stage, Error: t.Error}
	case t.Limited:
		out.Stall = &ProofStall{Reason: StallUsageLimit, Stage: out.Stage, AskID: t.AskID}
	case best == nil || !best.Online:
		out.Stall = &ProofStall{Reason: StallMachineOffline, Stage: out.Stage}
	}
	return out
}
