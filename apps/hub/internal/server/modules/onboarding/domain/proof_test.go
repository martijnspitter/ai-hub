package domain

import (
	"strings"
	"testing"
	"time"
)

func at(seconds int) time.Time { return t0.Add(time.Duration(seconds) * time.Second) }

func ptr[T any](v T) *T { return &v }

// laptop is Anna's runner: online, seen a moment ago, on this hub's release with every check passing.
func laptop(mods ...func(*Machine)) Machine {
	m := Machine{
		ID: "run_laptop", Name: "anna-laptop", Online: true, LastSeenAt: ptr(at(0)), Harness: "pi", SetupVersion: "0.4.36",
		Checks: []SetupCheck{{"skill", CheckOK, ""}, {"harness", CheckOK, ""}, {"daemon", CheckOK, ""}},
	}
	for _, mod := range mods {
		mod(&m)
	}
	return m
}

func proofCtx(machines ...Machine) ProofContext {
	return ProofContext{CLISignedIn: true, Machines: machines, HubURL: "https://hub.acme.test", Release: "0.4.36"}
}

// sent is Anna's first message to her agent: the root of thread msg_1, posted at second 10.
func sent(p Progress) Progress {
	return p.Apply(MessagePosted{SpaceID: "spc_dm", ThreadID: "msg_1", MessageID: "msg_1", AuthorID: "usr_anna", Body: SuggestedTestMessage, At: at(10)})
}

func started(p Progress, second int) Progress {
	return p.Apply(SessionStarted{SessionID: "ses_1", AgentID: "agt_anna", ThreadID: "msg_1", RunnerID: "run_laptop", At: at(second)})
}

func working(p Progress, second int) Progress {
	return p.Apply(SessionHeld{SessionID: "ses_1", AgentID: "agt_anna", State: "working", At: at(second)})
}

func answered(p Progress, second int) Progress {
	return p.Apply(MessagePosted{SpaceID: "spc_dm", ThreadID: "msg_1", MessageID: "msg_2", AuthorID: "agt_anna", Body: "Hello Anna!", At: at(second)})
}

func TestTheTestMessageGoesThroughItsStages(t *testing.T) {
	m := laptop()
	tests := []struct {
		name  string
		p     Progress
		stage string
		done  bool
	}{
		{"nothing sent", anna(false), StageNotStarted, false},
		{"sent, nobody picked it up", sent(anna(false)), StageWaitingForMachine, false},
		{"picked up by the runner", started(sent(anna(false)), 12), StagePickedUp, false},
		{"the agent is working", working(started(sent(anna(false)), 12), 13), StageWorking, false},
		{"answered", answered(working(started(sent(anna(false)), 12), 13), 17), StageAnswered, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildProof(tt.p, proofCtx(m)).Test
			if got.Stage != tt.stage || got.Done != tt.done || got.Stall != nil {
				t.Fatalf("%+v", got)
			}
		})
	}
}

func TestAnsweredInSecondsAndTheRunnerThatPickedItUp(t *testing.T) {
	p := answered(working(started(sent(anna(false)), 12), 13), 17)
	got := BuildProof(p, proofCtx(laptop())).Test
	if got.AnsweredInSeconds != 7 || got.Runner == nil || got.Runner.Name != "anna-laptop" {
		t.Fatalf("%+v", got)
	}
	// Before it was picked up, no runner is named.
	if got := BuildProof(sent(anna(false)), proofCtx(laptop())).Test; got.Runner != nil {
		t.Fatalf("a runner before pick-up: %+v", got.Runner)
	}
	// A runner that is gone isn't named.
	if got := BuildProof(p, proofCtx()).Test; got.Runner != nil || !got.Done {
		t.Fatalf("%+v", got)
	}
}

func TestTheAnswerStaysWhenLaterMessagesArrive(t *testing.T) {
	p := answered(started(sent(anna(false)), 12), 17)
	p = p.Apply(MessagePosted{SpaceID: "spc_dm", ThreadID: "msg_3", MessageID: "msg_3", AuthorID: "usr_anna", Body: "again", At: at(60)})
	got := BuildProof(p, proofCtx(laptop())).Test
	if got.Stage != StageAnswered || !got.Done || got.AnsweredInSeconds != 7 {
		t.Fatalf("%+v", got)
	}
}

func TestOnlyTheLatestTopLevelMessageIsTheTestUntilAnswered(t *testing.T) {
	p := sent(anna(false))
	// A reply of the person is no new test message.
	p = p.Apply(MessagePosted{SpaceID: "spc_dm", ThreadID: "msg_1", MessageID: "msg_x", AuthorID: "usr_anna", At: at(20)})
	if p.Test.MessageID != "msg_1" {
		t.Fatalf("a reply replaced the test: %+v", p.Test)
	}
	// A second try replaces the first, and what the first got doesn't count for it.
	p = started(p, 21)
	p = p.Apply(MessagePosted{SpaceID: "spc_dm", ThreadID: "msg_9", MessageID: "msg_9", AuthorID: "usr_anna", At: at(30)})
	got := BuildProof(p, proofCtx(laptop())).Test
	if p.Test.ThreadID != "msg_9" || got.Stage != StageWaitingForMachine {
		t.Fatalf("%+v %+v", p.Test, got)
	}
	// The answer to the first one is no answer to the second.
	if got := BuildProof(answered(p, 40), proofCtx(laptop())).Test; got.Stage != StageWaitingForMachine {
		t.Fatalf("%+v", got)
	}
}

func TestMessagesOutsideTheConversationWithTheAgentAreNotTheTest(t *testing.T) {
	p := anna(false).Apply(MessagePosted{SpaceID: "spc_other", ThreadID: "msg_5", MessageID: "msg_5", AuthorID: "usr_anna", At: at(5)})
	if p.Test != nil {
		t.Fatalf("%+v", p.Test)
	}
	// Another agent's session in the thread isn't this one.
	p = sent(anna(false)).Apply(SessionStarted{SessionID: "ses_9", AgentID: "agt_bob", ThreadID: "msg_1", RunnerID: "run_bob", At: at(11)})
	if p.Test.SessionID != "" {
		t.Fatalf("%+v", p.Test)
	}
}

func TestAStageThatStallsSaysWhy(t *testing.T) {
	failed := started(sent(anna(false)), 12).Apply(SessionReleased{SessionID: "ses_1", AgentID: "agt_anna", Reason: "turn_failed"})
	explained := failed.Apply(MessagePosted{SpaceID: "spc_dm", ThreadID: "msg_1", MessageID: "msg_2", AuthorID: "agt_anna", Body: FailurePrefix + "pi: 401 invalid key", At: at(15)})
	limited := working(started(sent(anna(false)), 12), 13).
		Apply(AskCreated{AskID: "ask_1", AskedBy: "agt_anna", Kind: "choice"}).
		Apply(SessionHeld{SessionID: "ses_1", AgentID: "agt_anna", State: "waiting", Note: "paused: usage limit until 14:30 (model=x)", At: at(16)})
	tests := []struct {
		name string
		p    Progress
		m    Machine
		want ProofStall
	}{
		{
			"the machine is offline before anything picked it up", sent(anna(false)), laptop(func(m *Machine) { m.Online = false }),
			ProofStall{Reason: StallMachineOffline, Stage: StageWaitingForMachine},
		},
		{
			"the machine went offline while it worked", working(started(sent(anna(false)), 12), 13), laptop(func(m *Machine) { m.Online = false }),
			ProofStall{Reason: StallMachineOffline, Stage: StageWorking},
		},
		{"the turn failed, the harness not heard yet", failed, laptop(), ProofStall{Reason: StallSessionFailed, Stage: StagePickedUp}},
		{"the turn failed and the daemon said why", explained, laptop(), ProofStall{Reason: StallSessionFailed, Stage: StagePickedUp, Error: "pi: 401 invalid key"}},
		{"a usage limit", limited, laptop(), ProofStall{Reason: StallUsageLimit, Stage: StageWorking, AskID: "ask_1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildProof(tt.p, proofCtx(tt.m)).Test
			if got.Stall == nil || *got.Stall != tt.want || got.Done {
				t.Fatalf("%+v %+v", got, got.Stall)
			}
		})
	}
}

func TestAFailureNoteIsNotTheAnswer(t *testing.T) {
	p := started(sent(anna(false)), 12).Apply(MessagePosted{SpaceID: "spc_dm", ThreadID: "msg_1", MessageID: "msg_2", AuthorID: "agt_anna", Body: FailurePrefix + "no key", At: at(15)})
	if got := BuildProof(p, proofCtx(laptop())).Test; got.Done || got.Stage == StageAnswered {
		t.Fatalf("%+v", got)
	}
}

func TestAStallClearsWhenTheTurnPicksUpAgainAndTheAnswerEndsIt(t *testing.T) {
	p := started(sent(anna(false)), 12).Apply(SessionReleased{SessionID: "ses_1", AgentID: "agt_anna", Reason: "turn_failed"})
	p = working(p, 20)
	if got := BuildProof(p, proofCtx(laptop())).Test; got.Stall != nil || got.Stage != StageWorking {
		t.Fatalf("working again: %+v %+v", got, got.Stall)
	}
	p = p.Apply(SessionReleased{SessionID: "ses_1", AgentID: "agt_anna", Reason: "turn_failed"})
	p = answered(p, 30)
	if got := BuildProof(p, proofCtx(laptop(func(m *Machine) { m.Online = false }))).Test; got.Stall != nil || !got.Done {
		t.Fatalf("answered: %+v %+v", got, got.Stall)
	}
}

func TestASessionOfAnotherThreadChangesNothing(t *testing.T) {
	p := sent(anna(false))
	other := p.Apply(SessionStarted{SessionID: "ses_7", AgentID: "agt_anna", ThreadID: "msg_77", RunnerID: "run_laptop", At: at(11)}).
		Apply(SessionHeld{SessionID: "ses_7", AgentID: "agt_anna", State: "working", At: at(12)}).
		Apply(SessionReleased{SessionID: "ses_7", AgentID: "agt_anna", Reason: "turn_failed"})
	if *other.Test != *p.Test {
		t.Fatalf("%+v", other.Test)
	}
}

func TestSetUpYourMachineNeedsTheCLIAndARunner(t *testing.T) {
	tests := []struct {
		name string
		c    ProofContext
		want ProofMachine
	}{
		{
			"nothing yet",
			ProofContext{HubURL: "https://hub.acme.test", Release: "0.4.36"},
			ProofMachine{InstallCommand: "curl -fsSL https://hub.acme.test/install | sh"},
		},
		{
			"signed in, no runner",
			ProofContext{CLISignedIn: true, HubURL: "https://hub.acme.test", Release: "0.4.36"},
			ProofMachine{CLISignedIn: true, InstallCommand: "curl -fsSL https://hub.acme.test/install | sh"},
		},
		{
			"a runner, never signed in with the CLI",
			ProofContext{Machines: []Machine{laptop()}, HubURL: "https://hub.acme.test/", Release: "0.4.36"},
			ProofMachine{RunnerRegistered: true, InstallCommand: "curl -fsSL https://hub.acme.test/install | sh"},
		},
		{
			"both", proofCtx(laptop()),
			ProofMachine{Done: true, CLISignedIn: true, RunnerRegistered: true, InstallCommand: "curl -fsSL https://hub.acme.test/install | sh"},
		},
		{
			"a dev build has nothing to install",
			ProofContext{CLISignedIn: true, Machines: []Machine{laptop()}, HubURL: "http://127.0.0.1:8080"},
			ProofMachine{Done: true, CLISignedIn: true, RunnerRegistered: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := BuildProof(anna(false), tt.c).Machine; got != tt.want {
				t.Fatalf("%+v, want %+v", got, tt.want)
			}
		})
	}
}

func checkKeys(cs []Check) string {
	var out []string
	for _, c := range cs {
		mark := "✓"
		if !c.OK {
			mark = "✗"
		}
		out = append(out, mark+c.Key)
	}
	return strings.Join(out, " ")
}

func TestYourAgentIsRunningIsLiveFromPresenceAndChecks(t *testing.T) {
	tests := []struct {
		name     string
		m        []Machine
		release  string
		done     bool
		presence string
		checks   string
	}{
		{"no runner", nil, "0.4.36", false, PresenceNeverSeen, ""},
		{"online and passing", []Machine{laptop()}, "0.4.36", true, PresenceOnline, "✓versions ✓skill ✓harness ✓daemon"},
		{"offline", []Machine{laptop(func(m *Machine) { m.Online = false })}, "0.4.36", false, PresenceOffline, "✓versions ✓skill ✓harness ✓daemon"},
		{"registered, never seen", []Machine{laptop(func(m *Machine) { m.Online, m.LastSeenAt = false, nil })}, "0.4.36", false, PresenceNeverSeen, "✓versions ✓skill ✓harness ✓daemon"},
		{"a failing check", []Machine{laptop(func(m *Machine) { m.Checks[0] = SetupCheck{"skill", CheckFail, "hub skill install"} })}, "0.4.36", false, PresenceOnline, "✓versions ✗skill ✓harness ✓daemon"},
		{"a skipped check isn't proof", []Machine{laptop(func(m *Machine) { m.Checks[1] = SetupCheck{"harness", "skipped", ""} })}, "0.4.36", false, PresenceOnline, "✓versions ✓skill ✗harness ✓daemon"},
		{"another version than the hub's", []Machine{laptop(func(m *Machine) { m.SetupVersion = "v0.4.30" })}, "0.4.36", false, PresenceOnline, "✗versions ✓skill ✓harness ✓daemon"},
		{"the same version with a v", []Machine{laptop(func(m *Machine) { m.SetupVersion = "v0.4.36" })}, "0.4.36", true, PresenceOnline, "✓versions ✓skill ✓harness ✓daemon"},
		{"a daemon that never reported its setup", []Machine{laptop(func(m *Machine) { m.SetupVersion, m.Checks = "", nil })}, "0.4.36", false, PresenceOnline, "✗versions"},
		{"a dev hub compares nothing", []Machine{laptop(func(m *Machine) { m.SetupVersion = "dev" })}, "", true, PresenceOnline, "✓versions ✓skill ✓harness ✓daemon"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := proofCtx(tt.m...)
			c.Release = tt.release
			got := BuildProof(anna(false), c).Agent
			if got.Done != tt.done || got.Presence != tt.presence || checkKeys(got.Checks) != tt.checks {
				t.Fatalf("done %v presence %s checks %s", got.Done, got.Presence, checkKeys(got.Checks))
			}
		})
	}
}

func TestAFailingCheckHasTheHubsWordsAndTheDaemonsFix(t *testing.T) {
	m := laptop(func(m *Machine) { m.Checks[0] = SetupCheck{"skill", CheckFail, "hub skill install"} })
	got := BuildProof(anna(false), proofCtx(m)).Agent.Checks
	if got[1].Fix != "hub skill install" || got[1].Detail == "" || strings.Contains(got[1].Detail, "/") {
		t.Fatalf("%+v", got[1])
	}
	if got[0].Detail != "" || got[0].Fix != "" {
		t.Fatalf("a passing check says nothing: %+v", got[0])
	}
	// A version that doesn't match is fixed by updating hub on that machine to this hub's release (#813).
	m = laptop(func(m *Machine) { m.SetupVersion = "0.4.30" })
	if v := BuildProof(anna(false), proofCtx(m)).Agent.Checks[0]; v.Fix != "hub update --version v0.4.36" || !strings.Contains(v.Detail, "0.4.30") {
		t.Fatalf("%+v", v)
	}
}

func TestThePrimaryRunnerIsTheOnlineOneThenTheOneSeenLast(t *testing.T) {
	old := laptop(func(m *Machine) { m.ID, m.Name, m.Online, m.LastSeenAt = "run_old", "old", false, ptr(at(-100)) })
	recent := laptop(func(m *Machine) { m.ID, m.Name, m.Online, m.LastSeenAt = "run_recent", "recent", false, ptr(at(-5)) })
	online := laptop(func(m *Machine) { m.ID, m.Name, m.LastSeenAt = "run_online", "online", ptr(at(-50)) })
	never := laptop(func(m *Machine) { m.ID, m.Name, m.Online, m.LastSeenAt = "run_never", "never", false, nil })
	for _, tt := range []struct {
		name string
		in   []Machine
		want string
	}{
		{"online wins", []Machine{old, recent, online, never}, "online"},
		{"else the one seen last", []Machine{old, recent, never}, "recent"},
		{"else the newest", []Machine{never}, "never"},
	} {
		if got := primary(tt.in); got == nil || got.Name != tt.want {
			t.Errorf("%s: %+v", tt.name, got)
		}
	}
	if primary(nil) != nil {
		t.Error("no machines")
	}
}

func TestAllSetOnlyWhenTheThreeStepsAreDone(t *testing.T) {
	done := answered(working(started(sent(anna(false)), 12), 13), 17)
	got := BuildProof(done, proofCtx(laptop()))
	if got.AllSet == nil || *got.AllSet != (ProofAllSet{HubVersion: "0.4.36", RunnerName: "anna-laptop", Harness: "pi"}) {
		t.Fatalf("%+v", got.AllSet)
	}
	// It goes when something breaks.
	if got := BuildProof(done, proofCtx(laptop(func(m *Machine) { m.Online = false }))); got.AllSet != nil || got.Agent.Done {
		t.Fatalf("%+v", got)
	}
	if got := BuildProof(done, ProofContext{Machines: []Machine{laptop()}}); got.AllSet != nil {
		t.Fatalf("the CLI never signed in: %+v", got.AllSet)
	}
	if got := BuildProof(sent(anna(false)), proofCtx(laptop())); got.AllSet != nil {
		t.Fatalf("not answered: %+v", got.AllSet)
	}
	// A dev hub says so.
	c := proofCtx(laptop(func(m *Machine) { m.SetupVersion = "dev" }))
	c.Release = ""
	if got := BuildProof(done, c); got.AllSet == nil || got.AllSet.HubVersion != "dev" {
		t.Fatalf("%+v", got.AllSet)
	}
}
