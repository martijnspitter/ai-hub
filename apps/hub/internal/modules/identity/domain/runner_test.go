package domain

import (
	"encoding/base64"
	"fmt"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel/kerneltest"
)

// applyRunner folds runner events into a runner's state.
func applyRunner(r Runner, e kernel.Event) Runner {
	switch ev := e.(type) {
	case RunnerRegistered:
		r = Runner{Exists: true, ID: ev.RunnerID, AgentID: ev.AgentID, Presence: PresenceOffline}
	case RunnerPresenceChanged:
		r.Presence = ev.Presence
	case RunnerInventoryReported:
		r.Harnesses, r.Repos, r.Isolation, r.IsolationVersion = ev.Harnesses, ev.Repos, ev.Isolation, ev.IsolationVersion
	case RunnerRevoked:
		r.Revoked, r.Presence = true, PresenceOffline
	}
	return r
}

var (
	publicKey  = base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	registered = RunnerRegistered{RunnerID: "run_1", AgentID: "agt_anna", UserID: "usr_anna", Name: "hub daemon on anna-mbp", PublicKey: publicKey}
	connected  = RunnerPresenceChanged{RunnerID: "run_1", AgentID: "agt_anna", Presence: PresenceIdle}
)

func TestRegisterRunnerChecksItsNameAndKey(t *testing.T) {
	register := func(in NewRunner) func(Runner) ([]kernel.Event, error) {
		return func(Runner) ([]kernel.Event, error) { return RegisterRunner(in) }
	}
	in := NewRunner{RunnerID: "run_1", AgentID: "agt_anna", UserID: "usr_anna", Name: "  hub daemon on anna-mbp ", PublicKey: publicKey}
	kerneltest.Given(t, Runner{}, applyRunner).When(register(in)).Then(registered)

	bad := in
	bad.PublicKey = base64.RawURLEncoding.EncodeToString(make([]byte, 31))
	kerneltest.Given(t, Runner{}, applyRunner).When(register(bad)).ThenError("invalid_public_key")
	bad.PublicKey = base64.StdEncoding.EncodeToString(make([]byte, 32)) // padded
	kerneltest.Given(t, Runner{}, applyRunner).When(register(bad)).ThenError("invalid_public_key")
	bad = in
	bad.Name = "anna\x1b[2J"
	kerneltest.Given(t, Runner{}, applyRunner).When(register(bad)).ThenError("invalid_runner_name")
}

func report(presence string, inv Inventory) func(Runner) ([]kernel.Event, error) {
	return func(r Runner) ([]kernel.Event, error) { return ReportStatus(r, presence, inv) }
}

func TestReportStatusRecordsOnlyChanges(t *testing.T) {
	inv := Inventory{Harnesses: []string{"pi", "claude-code", "pi"}, Repos: []string{"github.com/acme/web-app"}}
	kerneltest.Given(t, Runner{}, applyRunner, registered).When(report(PresenceIdle, inv)).Then(
		RunnerInventoryReported{RunnerID: "run_1", AgentID: "agt_anna", Harnesses: []string{"claude-code", "pi"}, Repos: []string{"github.com/acme/web-app"}},
		connected,
	)
	reported := RunnerInventoryReported{RunnerID: "run_1", AgentID: "agt_anna", Harnesses: []string{"claude-code", "pi"}, Repos: []string{"github.com/acme/web-app"}}
	// A heartbeat: nothing changed.
	kerneltest.Given(t, Runner{}, applyRunner, registered, reported, connected).When(report(PresenceIdle, inv)).ThenNothing()
	kerneltest.Given(t, Runner{}, applyRunner, registered, reported, connected).When(report(PresenceIdle, Inventory{})).ThenNothing()
	kerneltest.Given(t, Runner{}, applyRunner, registered, reported, connected).When(report(PresenceWorking, Inventory{})).Then(
		RunnerPresenceChanged{RunnerID: "run_1", AgentID: "agt_anna", Presence: PresenceWorking},
	)
	kerneltest.Given(t, Runner{}, applyRunner, registered, connected).When(report("online", Inventory{})).ThenError("invalid_presence")
}

func TestReportStatusRefusesLocalPathsAndRevokedRunners(t *testing.T) {
	for _, repo := range []string{
		"/Users/anna/src/web-app", "~/src/web-app", "file:///srv/git/web-app", "https://github.com/acme/web-app",
		"git@github.com:acme/web-app.git", "github.com/acme/web-app.git", "github.com/acme/../web-app", "C:\\src\\web-app",
		"web-app", "localhost/acme/web-app", "anna:secret@github.com/acme/web-app",
	} {
		kerneltest.Given(t, Runner{}, applyRunner, registered).When(report(PresenceIdle, Inventory{Repos: []string{repo}})).ThenError("invalid_repo")
	}
	kerneltest.Given(t, Runner{}, applyRunner, registered).When(report(PresenceIdle, Inventory{Harnesses: []string{"Claude Code"}})).ThenError("invalid_harness")
	tooMany := make([]string, MaxRunnerRepos+1)
	for i := range tooMany {
		tooMany[i] = fmt.Sprintf("github.com/acme/repo-%d", i)
	}
	kerneltest.Given(t, Runner{}, applyRunner, registered).When(report(PresenceIdle, Inventory{Repos: tooMany})).ThenError("invalid_repo")
	kerneltest.Given(t, Runner{}, applyRunner, registered, RunnerRevoked{RunnerID: "run_1", AgentID: "agt_anna"}).
		When(report(PresenceIdle, Inventory{})).ThenError("runner_not_found")
}

func TestRevokeRunnerAndMarkOffline(t *testing.T) {
	revoked := RunnerRevoked{RunnerID: "run_1", AgentID: "agt_anna"}
	kerneltest.Given(t, Runner{}, applyRunner, registered, connected).When(RevokeRunner).Then(revoked)
	kerneltest.Given(t, Runner{}, applyRunner, registered, connected, revoked).When(RevokeRunner).ThenNothing()
	kerneltest.Given(t, Runner{}, applyRunner).When(RevokeRunner).ThenError("runner_not_found")

	markOffline := func(r Runner) ([]kernel.Event, error) { return MarkOffline(r), nil }
	kerneltest.Given(t, Runner{}, applyRunner, registered, connected).When(markOffline).Then(
		RunnerPresenceChanged{RunnerID: "run_1", AgentID: "agt_anna", Presence: PresenceOffline},
	)
	kerneltest.Given(t, Runner{}, applyRunner, registered).When(markOffline).ThenNothing()
	kerneltest.Given(t, Runner{}, applyRunner, registered, connected, revoked).When(markOffline).ThenNothing()
}

func TestAgentPresenceIsTheBestOfItsRunners(t *testing.T) {
	for want, runners := range map[string][]string{
		PresenceWorking: {PresenceIdle, PresenceWorking, PresenceOffline},
		PresenceIdle:    {PresenceOffline, PresenceIdle},
		PresenceOffline: nil,
	} {
		if got := AgentPresence(runners); got != want {
			t.Errorf("AgentPresence(%v) = %s, want %s", runners, got, want)
		}
	}
}

func TestDeactivateAndRevokeCredentialsRevokeTheAgentsRunners(t *testing.T) {
	p := with(1, "tok_cli")
	p.ActiveRunners = []Runner{{ID: "run_1", AgentID: "agt_bob"}, {ID: "run_2", AgentID: "agt_bob"}}
	runnersRevoked := []kernel.Event{RunnerRevoked{RunnerID: "run_1", AgentID: "agt_bob"}, RunnerRevoked{RunnerID: "run_2", AgentID: "agt_bob"}}
	kerneltest.Given(t, p, applyPerson, bobJoined).When(Deactivate).Then(append([]kernel.Event{
		UserDeactivated{UserID: "usr_bob"}, TokensRevoked{UserID: "usr_bob", TokenIDs: []string{"tok_cli"}},
	}, runnersRevoked...)...)
	kerneltest.Given(t, p, applyPerson, bobJoined).When(RevokeCredentials).Then(append([]kernel.Event{
		TokensRevoked{UserID: "usr_bob", TokenIDs: []string{"tok_cli"}},
	}, runnersRevoked...)...)
	kerneltest.Given(t, with(1), applyPerson, bobJoined).When(RevokeCredentials).ThenNothing()
}

// A runner reports the sandbox it wraps sessions in (#152): it is recorded when it changes, and checked.
func TestReportStatusRecordsTheRunnersIsolation(t *testing.T) {
	nono := Inventory{Isolation: IsolationNono, IsolationVersion: "0.83.0"}
	kerneltest.Given(t, Runner{}, applyRunner, registered).When(report(PresenceIdle, nono)).Then(
		RunnerInventoryReported{RunnerID: "run_1", AgentID: "agt_anna", Harnesses: []string{}, Repos: []string{}, Isolation: IsolationNono, IsolationVersion: "0.83.0"},
		connected,
	)
	reported := RunnerInventoryReported{RunnerID: "run_1", AgentID: "agt_anna", Harnesses: []string{}, Repos: []string{}, Isolation: IsolationNono, IsolationVersion: "0.83.0"}
	kerneltest.Given(t, Runner{}, applyRunner, registered, reported, connected).When(report(PresenceIdle, nono)).ThenNothing()
	kerneltest.Given(t, Runner{}, applyRunner, registered, reported, connected).When(report(PresenceIdle, Inventory{})).ThenNothing() // omitted: kept
	kerneltest.Given(t, Runner{}, applyRunner, registered, reported, connected).When(report(PresenceIdle, Inventory{Isolation: IsolationNone})).Then(
		RunnerInventoryReported{RunnerID: "run_1", AgentID: "agt_anna", Harnesses: []string{}, Repos: []string{}, Isolation: IsolationNone},
	)
	kerneltest.Given(t, Runner{}, applyRunner, registered, connected).When(report(PresenceIdle, Inventory{Isolation: "docker"})).ThenError("invalid_isolation")
	kerneltest.Given(t, Runner{}, applyRunner, registered, connected).When(report(PresenceIdle, Inventory{Isolation: IsolationNono, IsolationVersion: "v 1 !"})).ThenError("invalid_isolation")
}
