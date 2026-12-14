package domain

import (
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
	if err != nil || !e.Checks[0].Empty() {
		t.Fatalf("%+v %v", e, err)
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
