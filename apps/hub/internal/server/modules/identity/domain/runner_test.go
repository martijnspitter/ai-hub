package domain

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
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
		r.CanServe, r.ManagedBytes, r.CanOpenViews = ev.CanServe, ev.ManagedClonesBytes, ev.CanOpenViews
		r.Setup = RunnerSetup{}
		if ev.Setup != nil {
			r.Setup = *ev.Setup
		}
	case RunnerRevoked:
		r.Revoked, r.Presence, r.KeepingAwake = true, PresenceOffline, false
	case RunnerKeepAwakeSet:
		r.KeepAwake = ev.KeepAwake
	case RunnerKeepingAwakeChanged:
		r.KeepingAwake = ev.KeepingAwake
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
	return reportKnowing(nil, presence, inv)
}

// reportKnowing reports when the hub already knows the repos known; new repos get ids repo_1, repo_2, …
func reportKnowing(known []string, presence string, inv Inventory) func(Runner) ([]kernel.Event, error) {
	return func(r Runner) ([]kernel.Event, error) {
		n := 0
		return ReportStatus(r, presence, inv, Discovery{Known: known, NewRepoID: func() string { n++; return fmt.Sprintf("repo_%d", n) }})
	}
}

func TestReportStatusDiscoversEachRepoOnce(t *testing.T) {
	inv := Inventory{Repos: []string{"github.com/acme/web-app", "github.com/acme/api"}}
	reported := RunnerInventoryReported{RunnerID: "run_1", AgentID: "agt_anna", Harnesses: []string{}, Repos: []string{"github.com/acme/api", "github.com/acme/web-app"}}
	// First sighting: both are recorded, sorted like the inventory.
	kerneltest.Given(t, Runner{}, applyRunner, registered).When(report(PresenceIdle, inv)).Then(
		reported,
		RepoDiscovered{RepoID: "repo_1", Remote: "github.com/acme/api", AgentID: "agt_anna"},
		RepoDiscovered{RepoID: "repo_2", Remote: "github.com/acme/web-app", AgentID: "agt_anna"},
		connected,
	)
	// Another runner already reported one: only the other is new.
	kerneltest.Given(t, Runner{}, applyRunner, registered).When(reportKnowing([]string{"github.com/acme/api"}, PresenceIdle, inv)).Then(
		reported,
		RepoDiscovered{RepoID: "repo_1", Remote: "github.com/acme/web-app", AgentID: "agt_anna"},
		connected,
	)
	// Both known: nothing is discovered, and a heartbeat records nothing.
	known := []string{"github.com/acme/api", "github.com/acme/web-app"}
	kerneltest.Given(t, Runner{}, applyRunner, registered, reported, connected).When(reportKnowing(known, PresenceIdle, inv)).ThenNothing()
	// A repo reported before repo.discovered existed is recorded by the next report, even without a change.
	kerneltest.Given(t, Runner{}, applyRunner, registered, reported, connected).When(reportKnowing(known[:1], PresenceIdle, Inventory{})).Then(
		RepoDiscovered{RepoID: "repo_1", Remote: "github.com/acme/web-app", AgentID: "agt_anna"},
	)
	// A repo that is refused is never discovered.
	kerneltest.Given(t, Runner{}, applyRunner, registered).When(report(PresenceIdle, Inventory{Repos: []string{"/Users/anna/src/web-app"}})).ThenError("invalid_repo")
}

func TestReportStatusRecordsOnlyChanges(t *testing.T) {
	inv := Inventory{Harnesses: []string{"pi", "claude-code", "pi"}, Repos: []string{"github.com/acme/web-app"}}
	kerneltest.Given(t, Runner{}, applyRunner, registered).When(report(PresenceIdle, inv)).Then(
		RunnerInventoryReported{RunnerID: "run_1", AgentID: "agt_anna", Harnesses: []string{"claude-code", "pi"}, Repos: []string{"github.com/acme/web-app"}},
		RepoDiscovered{RepoID: "repo_1", Remote: "github.com/acme/web-app", AgentID: "agt_anna"},
		connected,
	)
	reported := RunnerInventoryReported{RunnerID: "run_1", AgentID: "agt_anna", Harnesses: []string{"claude-code", "pi"}, Repos: []string{"github.com/acme/web-app"}}
	// A heartbeat: nothing changed.
	known := []string{"github.com/acme/web-app"}
	kerneltest.Given(t, Runner{}, applyRunner, registered, reported, connected).When(reportKnowing(known, PresenceIdle, inv)).ThenNothing()
	kerneltest.Given(t, Runner{}, applyRunner, registered, reported, connected).When(reportKnowing(known, PresenceIdle, Inventory{})).ThenNothing()
	kerneltest.Given(t, Runner{}, applyRunner, registered, reported, connected).When(reportKnowing(known, PresenceWorking, Inventory{})).Then(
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

// A runner reports the viewers it can open a session's live view in (#706): recorded when it changes (Rex found or gone),
// kept when omitted, checked.
func TestReportStatusRecordsTheViewersARunnerCanOpen(t *testing.T) {
	rex := RunnerInventoryReported{RunnerID: "run_1", AgentID: "agt_anna", Harnesses: []string{}, Repos: []string{}, CanOpenViews: []string{"rex"}}
	kerneltest.Given(t, Runner{}, applyRunner, registered).When(report(PresenceIdle, Inventory{CanOpenViews: []string{"rex"}})).Then(rex, connected)
	kerneltest.Given(t, Runner{}, applyRunner, registered, rex, connected).When(report(PresenceIdle, Inventory{CanOpenViews: []string{"rex"}})).ThenNothing()
	kerneltest.Given(t, Runner{}, applyRunner, registered, rex, connected).When(report(PresenceIdle, Inventory{})).ThenNothing() // omitted: kept
	// Rex removed: an empty list says none.
	kerneltest.Given(t, Runner{}, applyRunner, registered, rex, connected).When(report(PresenceIdle, Inventory{CanOpenViews: []string{}})).Then(
		RunnerInventoryReported{RunnerID: "run_1", AgentID: "agt_anna", Harnesses: []string{}, Repos: []string{}},
	)
	kerneltest.Given(t, Runner{}, applyRunner, registered, connected).When(report(PresenceIdle, Inventory{CanOpenViews: []string{"Rex; ls"}})).ThenError("invalid_viewer")
	kerneltest.Given(t, Runner{}, applyRunner, registered, connected).When(report(PresenceIdle, Inventory{CanOpenViews: []string{"a", "b", "c", "d", "e", "f"}})).ThenError("invalid_viewer")
}

// A runner reports what its daemon found when it checked the machine's setup (#798): recorded when it changes, kept when
// omitted or the same, carried by later inventory events, checked.
func TestReportStatusRecordsTheSetupAndOnlyChanges(t *testing.T) {
	skillFails := RunnerSetup{Version: "0.4.36", Checks: []SetupCheck{{ID: "skill", Status: SetupFail, Fix: "hub skill install"}, {ID: "daemon", Status: SetupOK}}}
	fixed := RunnerSetup{Version: "0.4.36", Checks: []SetupCheck{{ID: "skill", Status: SetupOK}, {ID: "daemon", Status: SetupOK}}}
	first := RunnerInventoryReported{RunnerID: "run_1", AgentID: "agt_anna", Harnesses: []string{}, Repos: []string{}, Setup: &skillFails}
	kerneltest.Given(t, Runner{}, applyRunner, registered).When(report(PresenceIdle, Inventory{Setup: &skillFails})).Then(first, connected)
	kerneltest.Given(t, Runner{}, applyRunner, registered, first, connected).When(report(PresenceIdle, Inventory{Setup: &skillFails})).ThenNothing()
	kerneltest.Given(t, Runner{}, applyRunner, registered, first, connected).When(report(PresenceIdle, Inventory{})).ThenNothing() // omitted: kept
	kerneltest.Given(t, Runner{}, applyRunner, registered, first, connected).When(report(PresenceIdle, Inventory{Setup: &fixed})).Then(
		RunnerInventoryReported{RunnerID: "run_1", AgentID: "agt_anna", Harnesses: []string{}, Repos: []string{}, Setup: &fixed},
	)
	// Another change of the inventory carries the setup along.
	kerneltest.Given(t, Runner{}, applyRunner, registered, first, connected).When(report(PresenceIdle, Inventory{Harnesses: []string{"pi"}})).Then(
		RunnerInventoryReported{RunnerID: "run_1", AgentID: "agt_anna", Harnesses: []string{"pi"}, Repos: []string{}, Setup: &skillFails},
	)
	// A setup with no checks and no version is none: nothing to record for a runner that has none.
	kerneltest.Given(t, Runner{}, applyRunner, registered, connected).When(report(PresenceIdle, Inventory{Setup: &RunnerSetup{}})).ThenNothing()
}

func TestReportStatusRefusesAMalformedSetup(t *testing.T) {
	ok := SetupCheck{ID: "skill", Status: SetupOK}
	for name, setup := range map[string]RunnerSetup{
		"an id that isn't lowercase": {Checks: []SetupCheck{{ID: "Skill; rm", Status: SetupOK}}},
		"an unknown status":          {Checks: []SetupCheck{{ID: "skill", Status: "great"}}},
		"a duplicate id":             {Checks: []SetupCheck{ok, ok}},
		"too many checks":            {Checks: make([]SetupCheck, MaxSetupChecks+1)},
		"a version with spaces":      {Version: "v 1 !", Checks: []SetupCheck{ok}},
		"a fix with a newline":       {Checks: []SetupCheck{{ID: "skill", Status: SetupFail, Fix: "hub skill install\nrm -rf"}}},
		"a fix too long":             {Checks: []SetupCheck{{ID: "skill", Status: SetupFail, Fix: strings.Repeat("x", 201)}}},
	} {
		t.Run(name, func(t *testing.T) {
			kerneltest.Given(t, Runner{}, applyRunner, registered, connected).When(report(PresenceIdle, Inventory{Setup: &setup})).ThenError("invalid_setup")
		})
	}
}

func TestKeepAwakeIsOffByDefaultAndRecordsOnlyChanges(t *testing.T) {
	set := func(on bool) func(Runner) ([]kernel.Event, error) {
		return func(r Runner) ([]kernel.Event, error) { return SetKeepAwake(r, on) }
	}
	on := RunnerKeepAwakeSet{RunnerID: "run_1", AgentID: "agt_anna", KeepAwake: true}
	kerneltest.Given(t, Runner{}, applyRunner, registered).When(set(false)).ThenNothing()
	kerneltest.Given(t, Runner{}, applyRunner, registered).When(set(true)).Then(on)
	kerneltest.Given(t, Runner{}, applyRunner, registered, on).When(set(true)).ThenNothing()
	kerneltest.Given(t, Runner{}, applyRunner, registered, on).When(set(false)).Then(RunnerKeepAwakeSet{RunnerID: "run_1", AgentID: "agt_anna"})
	kerneltest.Given(t, Runner{}, applyRunner).When(set(true)).ThenError("runner_not_found")
	kerneltest.Given(t, Runner{}, applyRunner, registered, RunnerRevoked{RunnerID: "run_1", AgentID: "agt_anna"}).When(set(true)).ThenError("runner_not_found")
}

func TestAReportRecordsWhenTheDaemonStartsAndStopsKeepingAwake(t *testing.T) {
	yes, no := true, false
	taking := RunnerKeepingAwakeChanged{RunnerID: "run_1", AgentID: "agt_anna", KeepingAwake: true}
	releasing := RunnerKeepingAwakeChanged{RunnerID: "run_1", AgentID: "agt_anna"}
	working := RunnerPresenceChanged{RunnerID: "run_1", AgentID: "agt_anna", Presence: PresenceWorking}
	// A report that doesn't say keeps what there was; one that says the same is a heartbeat.
	kerneltest.Given(t, Runner{}, applyRunner, registered, connected).When(report(PresenceIdle, Inventory{})).ThenNothing()
	kerneltest.Given(t, Runner{}, applyRunner, registered, connected).When(report(PresenceWorking, Inventory{KeepingAwake: &yes})).Then(working, taking)
	kerneltest.Given(t, Runner{}, applyRunner, registered, connected, working, taking).When(report(PresenceWorking, Inventory{KeepingAwake: &yes})).ThenNothing()
	kerneltest.Given(t, Runner{}, applyRunner, registered, connected, working, taking).When(report(PresenceIdle, Inventory{KeepingAwake: &no})).Then(
		RunnerPresenceChanged{RunnerID: "run_1", AgentID: "agt_anna", Presence: PresenceIdle}, releasing)
	// Going offline releases it, whatever the report says.
	kerneltest.Given(t, Runner{}, applyRunner, registered, connected, working, taking).When(report(PresenceOffline, Inventory{})).Then(
		RunnerPresenceChanged{RunnerID: "run_1", AgentID: "agt_anna", Presence: PresenceOffline}, releasing)
	kerneltest.Given(t, Runner{}, applyRunner, registered, connected, working, taking).When(func(r Runner) ([]kernel.Event, error) { return MarkOffline(r), nil }).Then(
		RunnerPresenceChanged{RunnerID: "run_1", AgentID: "agt_anna", Presence: PresenceOffline}, releasing)
}

// #603: what a runner can serve and the disk its clones use are part of its inventory, recorded when they change.
func TestReportStatusRecordsWhatARunnerCanServeAndItsCloneSize(t *testing.T) {
	repos := []string{"github.com/acme/api", "github.com/acme/web-app"}
	bytes := int64(482344960)
	inv := Inventory{Repos: repos[1:], CanServe: []string{repos[1], repos[0], repos[1]}, ManagedBytes: &bytes}
	reported := RunnerInventoryReported{RunnerID: "run_1", AgentID: "agt_anna", Harnesses: []string{}, Repos: repos[1:], CanServe: repos, ManagedClonesBytes: bytes}
	known := repos
	kerneltest.Given(t, Runner{}, applyRunner, registered).When(reportKnowing(known, PresenceIdle, inv)).Then(reported, connected)
	// Nothing changed: a heartbeat. A smaller number is a change; an omitted field keeps what it was.
	kerneltest.Given(t, Runner{}, applyRunner, registered, reported, connected).When(reportKnowing(known, PresenceIdle, inv)).ThenNothing()
	kerneltest.Given(t, Runner{}, applyRunner, registered, reported, connected).When(reportKnowing(known, PresenceIdle, Inventory{})).ThenNothing()
	less := int64(1000)
	smaller := reported
	smaller.ManagedClonesBytes = less
	kerneltest.Given(t, Runner{}, applyRunner, registered, reported, connected).When(reportKnowing(known, PresenceIdle, Inventory{ManagedBytes: &less})).Then(smaller)
	// What it can serve doesn't make the hub discover repos, and must be remotes.
	kerneltest.Given(t, Runner{}, applyRunner, registered).When(report(PresenceIdle, Inventory{CanServe: []string{"/Users/anna/src/api"}})).ThenError("invalid_repo")
	negative := int64(-1)
	kerneltest.Given(t, Runner{}, applyRunner, registered).When(report(PresenceIdle, Inventory{ManagedBytes: &negative})).ThenError("invalid_repo")
}
