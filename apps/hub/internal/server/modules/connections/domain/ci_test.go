package domain

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func run(name, status, conclusion string) Check {
	return Check{Key: "run:actions:" + name, Kind: CheckRun, Name: name, Status: status, Conclusion: conclusion}
}

func TestWhatTheChecksOfACommitAddUpTo(t *testing.T) {
	suite := func(status, conclusion string) Check {
		return Check{Key: "suite:1", Kind: CheckSuite, Status: status, Conclusion: conclusion}
	}
	for _, tc := range []struct {
		name   string
		checks []Check
		want   CI
	}{
		{"no check, no state", nil, CI{}},
		{"all runs passed", []Check{run("a", "completed", "success"), run("b", "completed", "skipped"), suite("completed", "success")}, CI{State: CIPassed, Done: 2, Total: 2}},
		{"a run still going", []Check{run("a", "completed", "success"), run("b", "in_progress", ""), suite("in_progress", "")}, CI{State: CIRunning, Done: 1, Total: 2}},
		{"one failed, the rest ended", []Check{run("a", "completed", "failure"), run("b", "completed", "success")}, CI{State: CIFailed, Done: 2, Total: 2, Failed: 1}},
		{"a failure doesn't finish CI while another run goes", []Check{run("a", "completed", "failure"), run("b", "queued", "")}, CI{State: CIRunning, Done: 1, Total: 2, Failed: 1}},
		{"a suite that hasn't started its runs keeps it running", []Check{run("a", "completed", "success"), suite("queued", "")}, CI{State: CIRunning, Done: 1, Total: 1}},
		{"suites count when there are no runs", []Check{suite("completed", "failure")}, CI{State: CIFailed, Done: 1, Total: 1, Failed: 1}},
		{"an empty queued suite doesn't hold finished runs", []Check{run("a", "completed", "success"), emptySuite("queued")}, CI{State: CIPassed, Done: 1, Total: 1}},
		{"only empty suites: no state", []Check{emptySuite("queued"), emptySuite("completed")}, CI{}},
		{"a suite with runs but none known yet holds CI", []Check{run("a", "completed", "success"), suiteOf(2, "queued")}, CI{State: CIRunning, Done: 1, Total: 1}},
		{"a suite with a queued run is running", []Check{run("a", "queued", ""), emptySuite("queued")}, CI{State: CIRunning, Total: 1}},
		{"cancelled and timed out fail", []Check{run("a", "completed", "cancelled")}, CI{State: CIFailed, Done: 1, Total: 1, Failed: 1}},
		// #735: a newer workflow run cancelled the older one (concurrency); its suite stays cancelled, its runs were replaced.
		{"a suite a newer run cancelled doesn't fail passing runs", []Check{run("a", "completed", "success"), suiteOf(1, "completed", "cancelled"), suiteOf(1, "completed", "success")}, CI{State: CIPassed, Done: 1, Total: 1}},
		{"a cancelled run nothing replaced still fails", []Check{run("a", "completed", "cancelled"), suiteOf(1, "completed", "cancelled")}, CI{State: CIFailed, Done: 1, Total: 1, Failed: 1}},
		{"a failed suite still fails next to passing runs", []Check{run("a", "completed", "success"), suiteOf(1, "completed", "failure")}, CI{State: CIFailed, Done: 1, Total: 1, Failed: 1}},
		// #742 (PR #741): a fast workflow passed while the slow one's suites were only requested; Vercel's never runs (#713).
		{"a just requested suite of an app with runs holds CI", []Check{
			appSuite("vercel", 1, 0, "queued", ""), appSuite("github-actions", 2, 1, "completed", "success"), appRun("github-actions", "roadmap", "completed", "success"),
			appSuite("github-actions", 3, 0, "queued", ""), appSuite("github-actions", 4, 0, "queued", ""),
		}, CI{State: CIRunning, Done: 1, Total: 1}},
		{"a suite with runs makes its app's requested suites hold CI before any run is known", []Check{
			appSuite("github-actions", 2, 1, "completed", "success"), appSuite("github-actions", 3, 0, "queued", ""),
		}, CI{State: CIRunning, Done: 1, Total: 2}},
		{"an empty suite of an app that runs nothing doesn't hold", []Check{
			appSuite("vercel", 1, 0, "queued", ""), appSuite("github-actions", 2, 1, "completed", "success"), appRun("github-actions", "roadmap", "completed", "success"),
		}, CI{State: CIPassed, Done: 1, Total: 1}},
		{"the slow workflow ended: passed with all its runs", []Check{
			appSuite("vercel", 1, 0, "queued", ""), appSuite("github-actions", 2, 1, "completed", "success"), appRun("github-actions", "roadmap", "completed", "success"),
			appSuite("github-actions", 3, 1, "completed", "success"), appRun("github-actions", "go-test", "completed", "success"),
		}, CI{State: CIPassed, Done: 2, Total: 2}},
		{"only requested suites, nothing ran: no state", []Check{appSuite("github-actions", 3, 0, "queued", ""), appSuite("vercel", 1, 0, "queued", "")}, CI{}},
		{"an app's empty suite that ended doesn't hold", []Check{appRun("github-actions", "a", "completed", "success"), appSuite("github-actions", 3, 0, "completed", "cancelled")}, CI{State: CIPassed, Done: 1, Total: 1}},
	} {
		if got := CIOf(tc.checks); got != tc.want {
			t.Errorf("%s: %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

func suiteOf(runs int64, status string, conclusion ...string) Check {
	c := Check{Key: "suite:2", Kind: CheckSuite, Status: status, Runs: &runs}
	if len(conclusion) > 0 {
		c.Conclusion = conclusion[0]
	}
	return c
}

func emptySuite(status string) Check { return suiteOf(0, status) }

func appSuite(app string, id, runs int64, status, conclusion string) Check {
	return Check{Key: fmt.Sprintf("suite:%d", id), Kind: CheckSuite, App: app, Status: status, Conclusion: conclusion, Runs: &runs}
}

func appRun(app, name, status, conclusion string) Check {
	return Check{Key: "run:" + app + ":" + name, Kind: CheckRun, App: app, Name: name, Status: status, Conclusion: conclusion}
}

// Events recorded before #742 hold no app: a run's key still says it.
func TestARunsAppIsInItsKeyWhenTheEventDoesNotSay(t *testing.T) {
	old := Check{Key: "run:github-actions:build", Kind: CheckRun, Name: "build", Status: "completed", Conclusion: "success"}
	if got := CIOf([]Check{old, appSuite("github-actions", 3, 0, "queued", "")}); got.State != CIRunning {
		t.Fatalf("%+v", got)
	}
}

func TestAFetchedSuiteWithoutRunsIsEmpty(t *testing.T) {
	suites := `{"check_suites":[{"id":1,"status":"completed","conclusion":"success","latest_check_runs_count":3},{"id":2,"status":"queued","latest_check_runs_count":0},{"id":3,"status":"queued"}]}`
	e, err := ParseGitHubChecks("acme/web-app", 812, sha, []byte(suites), []byte(`{"check_runs":[]}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	if e.Checks[0].Empty() || !e.Checks[1].Empty() || e.Checks[2].Empty() || e.Checks[2].Runs != nil {
		t.Fatalf("%+v", e.Checks)
	}
}

func TestASuiteDeliveryKeepsItsRunCount(t *testing.T) {
	body := `{"action":"requested","check_suite":{"id":7,"head_sha":"` + sha + `","status":"queued","latest_check_runs_count":0,"app":{"slug":"vercel"}},"repository":{"full_name":"acme/web-app"}}`
	e, err := ParseGitHub(GitHubCheckSuite, []byte(body), nil)
	if err != nil || !e.Checks[0].Empty() || e.Checks[0].App != "vercel" {
		t.Fatalf("%+v %v", e, err)
	}
}

// #742: a check carries its app, from a delivery and from a fetch alike, and a fetch that learns it is news.
func TestACheckCarriesItsApp(t *testing.T) {
	run, err := ParseGitHub(GitHubCheckRun, []byte(`{"action":"created","check_run":{"id":9,"name":"build","head_sha":"`+sha+`","status":"queued","app":{"slug":"github-actions"}},"repository":{"full_name":"acme/web-app"}}`), nil)
	if err != nil || run.Checks[0].App != "github-actions" {
		t.Fatalf("%+v %v", run, err)
	}
	fetched, err := ParseGitHubChecks("acme/web-app", 812, sha,
		[]byte(`{"check_suites":[{"id":5,"status":"queued","latest_check_runs_count":0,"app":{"slug":"github-actions"}}]}`),
		[]byte(`{"check_runs":[{"id":9,"name":"build","status":"queued","app":{"slug":"github-actions"}}]}`), nil)
	if err != nil || fetched.Checks[0].App != "github-actions" || fetched.Checks[1].App != "github-actions" {
		t.Fatalf("%+v %v", fetched, err)
	}
	known := slices.Clone(fetched.Checks)
	known[0].App = ""
	if SameChecks(known, fetched.Checks) {
		t.Error("a suite whose app the hub didn't know is the same news")
	}
}

func TestTheLineOfAFinishedCI(t *testing.T) {
	if got := CILine("acme/web-app", 812, CI{State: CIFailed, Done: 5, Total: 5, Failed: 2}); got != "CI failed on acme/web-app#812: 2 of 5 checks failed" {
		t.Error(got)
	}
	if got := CILine("acme/web-app", 812, CI{State: CIPassed, Done: 5, Total: 5}); got != "CI passed on acme/web-app#812: 5 checks" {
		t.Error(got)
	}
	if got := CIChange(CI{State: CIPassed}); got != "CI passed" {
		t.Error(got)
	}
}

const sha = "0123456789abcdef0123456789abcdef01234567"

func TestACheckRunDeliveryHoldsTheOneCheckItTellsOf(t *testing.T) {
	body := `{"action":"completed","check_run":{"id":9,"name":"build","head_sha":"` + strings.ToUpper(sha) + `","status":"completed","conclusion":"failure","app":{"slug":"github-actions"}},"repository":{"full_name":"acme/web-app"}}`
	e, err := ParseGitHub(GitHubCheckRun, []byte(body), nil)
	if err != nil {
		t.Fatal(err)
	}
	if e.HeadSHA != sha || e.Repository != "acme/web-app" || len(e.Checks) != 1 || e.Checks[0].Key != "run:github-actions:build" || !e.Checks[0].Failed() {
		t.Fatalf("%+v", e)
	}
	if _, err := ParseGitHub(GitHubCheckRun, []byte(strings.Replace(body, strings.ToUpper(sha), "not-a-sha", 1)), nil); err == nil {
		t.Error("a head_sha that is no commit id was taken")
	}
}

func TestACheckSuiteDeliveryAndAFetchAgree(t *testing.T) {
	hook, err := ParseGitHub(GitHubCheckSuite, []byte(`{"action":"completed","check_suite":{"id":5,"head_sha":"`+sha+`","status":"completed","conclusion":"success"},"repository":{"full_name":"acme/web-app"}}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	fetched, err := ParseGitHubChecks("acme/web-app", 812, sha, []byte(`{"check_suites":[{"id":5,"status":"completed","conclusion":"success"}]}`), []byte(`{"check_runs":[]}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !SameChecks(hook.Checks, fetched.Checks) || fetched.Number != 812 || fetched.Event != GitHubChecks {
		t.Fatalf("%+v vs %+v", hook, fetched)
	}
}
