package server_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func onboardingProof(t *testing.T, c *client.ClientWithResponses) client.OnboardingProof {
	t.Helper()
	r, err := c.GetOnboardingProofWithResponse(context.Background())
	if err != nil || r.JSON200 == nil {
		t.Fatalf("get_onboarding_proof: %v %d %s", err, r.StatusCode(), r.Body)
	}
	return *r.JSON200
}

// reportSetup is what a daemon reports with its status: its version and its checks.
func reportSetup(t *testing.T, c *client.ClientWithResponses, presence client.RunnerPresence, version string, checks ...client.RunnerSetupCheck) {
	t.Helper()
	r, err := c.ReportRunnerStatusWithResponse(context.Background(), &client.ReportRunnerStatusParams{IdempotencyKey: key()},
		client.RunnerStatusRequest{Presence: presence, Harnesses: &[]string{"pi"}, Setup: &client.RunnerSetup{Version: version, Checks: checks}})
	if err != nil || r.JSON200 == nil {
		t.Fatalf("report_runner_status: %v %d %s", err, r.StatusCode(), r.Body)
	}
}

func setupChecks(skill client.RunnerSetupCheckStatus) []client.RunnerSetupCheck {
	skillCheck := client.RunnerSetupCheck{Id: "skill", Status: skill}
	if skill == client.RunnerSetupFail {
		skillCheck.Fix = "hub skill install"
	}
	return []client.RunnerSetupCheck{skillCheck, {Id: "harness", Status: client.RunnerSetupOk}, {Id: "daemon", Status: client.RunnerSetupOk}}
}

func checkOf(t *testing.T, p client.OnboardingProof, key string) client.OnboardingCheck {
	t.Helper()
	for _, c := range p.Agent.Checks {
		if c.Key == key {
			return c
		}
	}
	t.Fatalf("no check %q in %+v", key, p.Agent.Checks)
	return client.OnboardingCheck{}
}

// The Get started checklist proves a setup works (#800): the machine, the agent live from its runner, and the test message
// through its stages, each decided by the hub from what the runner reports and what the events say.
func TestTheProofStepsFollowTheMachineTheAgentAndTheTestMessage(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	base, _ := startServerWith(t, true, databaseURL, func(c *config.Config) { c.HTTP.PublicURL = "https://hub.acme.test" })
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)

	// Day one: nothing is set up, and nothing is claimed. A dev build has no release to install.
	p := onboardingProof(t, anna)
	if p.Machine.Done || p.Machine.CliSignedIn || p.Machine.RunnerRegistered || p.Machine.InstallCommand != nil ||
		p.Agent.Done || p.Agent.Presence != client.OnboardingPresenceNeverSeen || p.Agent.Runner != nil || len(p.Agent.Checks) != 0 ||
		p.Test.Done || p.Test.Stage != client.OnboardingTestNotStarted || p.Test.Stall != nil || p.Test.SuggestedBody == "" || p.AllSet != nil {
		t.Fatalf("day one: %+v", p)
	}

	// The CLI signs in and a runner is registered: the machine step is done, though nothing runs yet.
	cliSignIn(t, base, "anna@acme.test")
	runner, priv := registerRunner(t, anna, "anna-laptop")
	p = onboardingProof(t, anna)
	if !p.Machine.Done || !p.Machine.CliSignedIn || !p.Machine.RunnerRegistered {
		t.Fatalf("a signed-in CLI and a registered runner: %+v", p.Machine)
	}
	if p.Agent.Done || p.Agent.Presence != client.OnboardingPresenceNeverSeen || p.Agent.Runner == nil || p.Agent.Runner.Name != "anna-laptop" ||
		len(p.Agent.Checks) != 1 || checkOf(t, p, "versions").Ok || checkOf(t, p, "versions").Detail == nil {
		t.Fatalf("a runner that never reported isn't proof: %+v", p.Agent)
	}

	// The daemon reports a broken setup: online, but the skill check fails with its fix, in the hub's words.
	daemon := runnerClient(t, base, runner.Id, priv)
	reportSetup(t, daemon, client.RunnerPresenceIdle, "0.4.36", setupChecks(client.RunnerSetupFail)...)
	p = onboardingProof(t, anna)
	skill := checkOf(t, p, "skill")
	if p.Agent.Done || p.Agent.Presence != client.OnboardingPresenceOnline || p.Agent.LastSeenAt == nil || p.Agent.Harness == nil || *p.Agent.Harness != "pi" ||
		skill.Ok || skill.Fix == nil || *skill.Fix != "hub skill install" || skill.Detail == nil || !checkOf(t, p, "versions").Ok {
		t.Fatalf("a failing check: %+v", p.Agent)
	}
	// Fixed: the step is done, and it was live.
	reportSetup(t, daemon, client.RunnerPresenceIdle, "0.4.36", setupChecks(client.RunnerSetupOk)...)
	if p = onboardingProof(t, anna); !p.Agent.Done || len(p.Agent.Checks) != 4 || p.Test.Stage != client.OnboardingTestNotStarted || p.AllSet != nil {
		t.Fatalf("a passing setup: %+v", p)
	}

	// The test message: a normal message to her agent. It waits for the machine, then is picked up, worked on, answered.
	hello := dmItem(t, anna, "anna/agent", annasAgent, "Hi! This is my first message to you.")
	if p = onboardingProof(t, anna); p.Test.Stage != client.OnboardingTestWaitingForMachine || p.Test.Stall != nil || p.Test.Runner != nil {
		t.Fatalf("sent: %+v", p.Test)
	}
	session := startSession(t, daemon, hello.ThreadId, "pi", "3f0c2a8e-6b1d-4c57-9a2e-0d4b7e1f5c93", "daemon-1")
	if p = onboardingProof(t, anna); p.Test.Stage != client.OnboardingTestPickedUp || p.Test.Runner == nil || p.Test.Runner.Name != "anna-laptop" {
		t.Fatalf("picked up: %+v", p.Test)
	}
	holdSession(daemon, session.Id, "daemon-1")
	if p = onboardingProof(t, anna); p.Test.Stage != client.OnboardingTestWorking || p.Test.Done {
		t.Fatalf("working: %+v", p.Test)
	}
	reply(t, annasAgent, hello.ThreadId, "Hello Anna!")
	p = onboardingProof(t, anna)
	if p.Test.Stage != client.OnboardingTestAnswered || !p.Test.Done || p.Test.AnsweredInSeconds == nil || *p.Test.AnsweredInSeconds < 1 || p.Test.Stall != nil {
		t.Fatalf("answered: %+v", p.Test)
	}
	if p.AllSet == nil || p.AllSet.RunnerName != "anna-laptop" || p.AllSet.HubVersion != "dev" || p.AllSet.Harness == nil || *p.AllSet.Harness != "pi" {
		t.Fatalf("all set: %+v", p.AllSet)
	}

	// It is live: the machine goes away and "all set" goes with it, but the answer stays.
	reportSetup(t, daemon, client.RunnerPresenceOffline, "0.4.36", setupChecks(client.RunnerSetupOk)...)
	if p = onboardingProof(t, anna); p.AllSet != nil || p.Agent.Done || p.Agent.Presence != client.OnboardingPresenceOffline || !p.Test.Done {
		t.Fatalf("the machine went offline: %+v", p)
	}

	// Only a person has proof steps (ADR-0027): the agent's token is refused.
	g, _ := annasAgent.GetOnboardingProofWithResponse(ctx)
	if g.StatusCode() != http.StatusForbidden || g.ApplicationproblemJSONDefault == nil || g.ApplicationproblemJSONDefault.Code != "person_only" {
		t.Fatalf("an agent's token: %d %s", g.StatusCode(), g.Body)
	}
	if r, _ := api(t, base, client.Credentials{}).GetOnboardingProofWithResponse(ctx); r.StatusCode() != http.StatusUnauthorized {
		t.Fatalf("anonymous: %d", r.StatusCode())
	}
}

// A stage that doesn't move says why: the machine is offline, the turn failed (with what the daemon said), and the
// stall goes when the turn picks the message up again.
func TestAStalledTestMessageSaysWhy(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	runner, priv := registerRunner(t, anna, "anna-laptop")
	daemon := runnerClient(t, base, runner.Id, priv)
	reportSetup(t, daemon, client.RunnerPresenceOffline, "0.4.36", setupChecks(client.RunnerSetupOk)...)

	// Sent while the machine is offline: waiting, and the machine is why.
	hello := dmItem(t, anna, "anna/agent", annasAgent, "Hi! This is my first message to you.")
	p := onboardingProof(t, anna)
	if p.Test.Stage != client.OnboardingTestWaitingForMachine || p.Test.Stall == nil || p.Test.Stall.Reason != client.OnboardingStallMachineOffline ||
		p.Test.Stall.Stage != client.OnboardingStallStageWaitingForMachine {
		t.Fatalf("offline: %+v %+v", p.Test, p.Test.Stall)
	}
	// It comes back, picks the message up, and the turn fails: the daemon says why in the thread.
	reportSetup(t, daemon, client.RunnerPresenceIdle, "0.4.36", setupChecks(client.RunnerSetupOk)...)
	if p = onboardingProof(t, anna); p.Test.Stall != nil {
		t.Fatalf("back online: %+v", p.Test.Stall)
	}
	session := startSession(t, daemon, hello.ThreadId, "pi", "3f0c2a8e-6b1d-4c57-9a2e-0d4b7e1f5c93", "daemon-1")
	rel, _ := daemon.ReleaseThreadSessionWithResponse(context.Background(), session.Id, &client.ReleaseThreadSessionParams{IdempotencyKey: key()},
		client.ReleaseThreadSessionRequest{Holder: ptr("daemon-1"), State: client.ReleaseThreadSessionStateIdle, Reason: ptr(client.ThreadSessionEndReasonTurnFailed)})
	if rel.JSON200 == nil {
		t.Fatalf("release: %d %s", rel.StatusCode(), rel.Body)
	}
	if p = onboardingProof(t, anna); p.Test.Stall == nil || p.Test.Stall.Reason != client.OnboardingStallSessionFailed || p.Test.Stall.Error != nil || p.Test.Done {
		t.Fatalf("failed: %+v %+v", p.Test, p.Test.Stall)
	}
	reply(t, annasAgent, hello.ThreadId, "My turn failed: pi: 401 invalid credentials")
	p = onboardingProof(t, anna)
	if p.Test.Done || p.Test.Stall == nil || p.Test.Stall.Reason != client.OnboardingStallSessionFailed || p.Test.Stall.Error == nil || *p.Test.Stall.Error != "pi: 401 invalid credentials" {
		t.Fatalf("the daemon said why: %+v %+v", p.Test, p.Test.Stall)
	}
	// The harness is fixed and the turn runs again: the stall is gone, and the answer ends it.
	holdSession(daemon, session.Id, "daemon-1")
	if p = onboardingProof(t, anna); p.Test.Stall != nil || p.Test.Stage != client.OnboardingTestWorking {
		t.Fatalf("picked up again: %+v %+v", p.Test, p.Test.Stall)
	}
	reply(t, annasAgent, hello.ThreadId, "Hello Anna!")
	if p = onboardingProof(t, anna); !p.Test.Done || p.Test.Stall != nil {
		t.Fatalf("answered: %+v", p.Test)
	}
}

// Someone else's runner, session or messages say nothing about your proof.
func TestTheProofIsYourOwn(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)
	runner, priv := registerRunner(t, bob, "bob-laptop")
	reportSetup(t, runnerClient(t, base, runner.Id, priv), client.RunnerPresenceIdle, "0.4.36", setupChecks(client.RunnerSetupOk)...)
	dmItem(t, anna, "bob/agent", bobsAgent, "Hello Bob's agent")

	if p := onboardingProof(t, anna); p.Machine.RunnerRegistered || p.Agent.Runner != nil || p.Test.Stage != client.OnboardingTestNotStarted {
		t.Fatalf("Anna's proof shows Bob's: %+v", p)
	}
	if p := onboardingProof(t, bob); !p.Machine.RunnerRegistered || p.Agent.Runner == nil || p.Agent.Runner.Name != "bob-laptop" || p.Test.Stage != client.OnboardingTestNotStarted {
		t.Fatalf("Bob's proof: %+v", p)
	}
}
