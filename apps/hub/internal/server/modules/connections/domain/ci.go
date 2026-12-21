package domain

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// CI state of a pull request (ADR-0037 decision 4, #424): what the checks of its head commit say. It comes from check_suite and
// check_run deliveries and from the reconciliation fetch of the commit's check suites and runs, through the one inbound path:
// both are a connection.event_received that holds the checks it saw, and one function (CIOf) decides what they add up to.

// GitHub event types for checks, recorded next to pull_request and issues.
const (
	GitHubCheckSuite = "check_suite"
	GitHubCheckRun   = "check_run"
	// GitHubChecks is the event a fetch records: all the checks of a commit as GitHub's API lists them. It never comes in as a
	// webhook; Recorded is false for it.
	GitHubChecks = "checks"
)

// States of a pull request's CI.
const (
	CIRunning = "running"
	CIPassed  = "passed"
	CIFailed  = "failed"
)

// Kinds of check: a suite (the checks one app runs on a commit) or a run (one check).
const (
	CheckSuite = "suite"
	CheckRun   = "run"
)

// maxChecks bounds the checks one event holds, so an outside system can't fill the log.
const maxChecks = 200

// Check is one check suite or check run of a commit, as GitHub says it. Key tells it apart from the others of the commit
// ("suite:<id>", "run:<app>:<name>"), so a re-run replaces what it re-ran and the hub never counts one check twice.
type Check struct {
	Key        string `json:"key"`
	Kind       string `json:"kind"`
	Name       string `json:"name,omitempty"`
	Status     string `json:"status"`               // queued, in_progress, completed, …
	Conclusion string `json:"conclusion,omitempty"` // success, failure, …; empty until completed
	// CompletedAt is when GitHub says it ended (RFC 3339), empty until then. It tells a fetch's old news from new, and is not kept.
	CompletedAt string `json:"completed_at,omitempty"`
	// Runs is how many check runs GitHub says a suite has (latest_check_runs_count); nil when unknown, and for runs. Optional so
	// events recorded before it still read (ADR-0015).
	Runs *int64 `json:"runs,omitempty"`
	// App is the slug of the app the check belongs to (#742); empty in events recorded before it (ADR-0015), where a run's key
	// still says it.
	App string `json:"app,omitempty"`
}

// Empty reports whether GitHub said the suite has no runs: an app with checks permission gets a suite on every commit, and one
// that has nothing to run (a deploy app on a repo it ignores) leaves it queued forever. GitHub also delivers a suite with no runs
// when it was just requested, before its first run starts.
func (c Check) Empty() bool { return c.Kind == CheckSuite && c.Runs != nil && *c.Runs == 0 }

// app is the slug of the app the check belongs to: what the event says, or for a run what its key ("run:<app>:<name>") says.
func (c Check) app() string {
	if c.App != "" || c.Kind != CheckRun {
		return c.App
	}
	if parts := strings.SplitN(c.Key, ":", 3); len(parts) == 3 {
		return parts[1]
	}
	return ""
}

// ignored reports whether a check doesn't count for CI: an empty suite of an app that runs nothing on the commit (#713). An empty
// suite of an app that does (GitHub Actions requests one suite per workflow) is a workflow that hasn't started yet: it holds CI
// (#742). running are the apps with a run, or a suite with runs, on the commit.
func (c Check) ignored(running map[string]bool) bool {
	return c.Empty() && (c.App == "" || !running[c.App])
}

// appsRunning are the apps that run checks on the commit: those with a run, or a suite GitHub says has runs.
func appsRunning(checks []Check) map[string]bool {
	out := map[string]bool{}
	for _, c := range checks {
		if app := c.app(); app != "" && (c.Kind == CheckRun || (c.Runs != nil && *c.Runs > 0)) {
			out[app] = true
		}
	}
	return out
}

// Done reports whether the check ended.
func (c Check) Done() bool { return c.Status == "completed" }

// Failed reports whether a finished check did not pass: skipped, neutral and success pass.
func (c Check) Failed() bool {
	return c.Done() && slices.Contains([]string{"failure", "timed_out", "cancelled", "action_required", "startup_failure", "stale"}, c.Conclusion)
}

// superseded reports whether a suite was cancelled: what a newer run of the same concurrency group does to it (#735).
func (c Check) superseded() bool { return c.Kind == CheckSuite && c.Conclusion == "cancelled" }

// CI is what the checks of a commit add up to.
type CI struct {
	State  string `json:"state"`  // running, passed or failed; empty without any check
	Done   int    `json:"done"`   // checks that ended
	Total  int    `json:"total"`  // checks
	Failed int    `json:"failed"` // checks that ended and didn't pass
}

// Finished reports whether the CI ended, with a verdict.
func (c CI) Finished() bool { return c.State == CIPassed || c.State == CIFailed }

// CIOf adds the checks of one commit up. CI is finished when every run and every suite that counts ended. A suite GitHub says
// has no runs counts only when its app runs checks on the commit (a run, or another suite with runs): an app that never runs
// (Vercel) leaves its suite queued forever and must not hold CI (#713), while GitHub Actions requests one suite per workflow and
// a slow workflow's suite has no runs until its first job starts, so it must (#742). A suite whose runs aren't known yet keeps CI
// running. The counts are of runs, or of suites when GitHub told of no run. No check, or only ignored suites: no state.
//
// A newer workflow run cancels an older one of the same concurrency group (#735): the older run's suite stays cancelled while the
// newer run's runs replace its runs (same key). So when there are runs, a cancelled suite doesn't fail CI: its runs say whether
// it failed, and a cancelled run that nothing replaced still does.
//
// Delivery order: a suite is delivered "requested" with no runs before its first run. While no app runs anything, every such
// suite is ignored and CI has no state (nothing to announce); the first run (or a suite with runs) makes CI running, and from then
// on every requested suite of that app holds it until it ends. A suite with Runs unknown or > 0 always holds CI.
func CIOf(checks []Check) CI {
	running := appsRunning(checks)
	checks = slices.DeleteFunc(slices.Clone(checks), func(c Check) bool { return c.ignored(running) })
	var runs, suites []Check
	for _, c := range checks {
		if c.Kind == CheckRun {
			runs = append(runs, c)
		} else {
			suites = append(suites, c)
		}
	}
	counted := runs
	if len(counted) == 0 {
		counted = suites
	}
	out := CI{Total: len(counted)}
	for _, c := range counted {
		if c.Done() {
			out.Done++
		}
		if c.Failed() {
			out.Failed++
		}
	}
	switch {
	case len(checks) == 0:
		return CI{}
	case slices.ContainsFunc(checks, func(c Check) bool { return !c.Done() }):
		out.State = CIRunning
	case slices.ContainsFunc(checks, func(c Check) bool { return c.Failed() && (len(runs) == 0 || !c.superseded()) }):
		out.State = CIFailed
		out.Failed = max(out.Failed, 1)
	default:
		out.State = CIPassed
	}
	return out
}

// CILine is the text of the event line of a finished CI: "CI failed on acme/web-app#812: 2 of 5 checks failed".
func CILine(repo string, number int64, ci CI) string {
	line := fmt.Sprintf("CI %s on %s#%d", ci.State, repo, number)
	if ci.State == CIFailed {
		return fmt.Sprintf("%s: %d of %d checks failed", line, ci.Failed, ci.Total)
	}
	if ci.Total > 0 {
		return fmt.Sprintf("%s: %d checks", line, ci.Total)
	}
	return line
}

// CIChange is the card's and the wake's word for a finished CI: "CI failed", "CI passed".
func CIChange(ci CI) string { return "CI " + ci.State }

// IsChecksEvent reports whether the event type is one that carries checks.
func IsChecksEvent(event string) bool {
	return event == GitHubCheckSuite || event == GitHubCheckRun || event == GitHubChecks
}

type ghApp struct {
	Slug string `json:"slug"`
}

type ghCheck struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	HeadSHA     string `json:"head_sha"`
	Status      string `json:"status"`
	Conclusion  string `json:"conclusion"`
	App         ghApp  `json:"app"`
	CompletedAt string `json:"completed_at"`
	UpdatedAt   string `json:"updated_at"`
	// RunsCount is a suite's latest_check_runs_count; nil when GitHub doesn't say.
	RunsCount *int64 `json:"latest_check_runs_count"`
}

type ghCheckPayload struct {
	Action     string   `json:"action"`
	Suite      *ghCheck `json:"check_suite"`
	Run        *ghCheck `json:"check_run"`
	Repository struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
}

// ParseGitHubCheck trims a verified check_suite or check_run delivery to an EventReceived that holds the one check it tells of.
// Texts pass the secret guard as for pull requests.
func ParseGitHubCheck(event string, body []byte, containsSecret func(string) bool) (EventReceived, error) {
	var p ghCheckPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return EventReceived{}, ErrInvalidPayload
	}
	c := p.Suite
	if event == GitHubCheckRun {
		c = p.Run
	}
	if c == nil || !ValidSHA(c.HeadSHA) || p.Repository.FullName == "" {
		return EventReceived{}, ErrInvalidPayload
	}
	w := &withholder{contains: containsSecret, withheld: []string{}}
	e := EventReceived{
		Source: KindGitHub, Event: event, Action: w.text("action", p.Action, maxRefRunes),
		Repository: w.text("repository", p.Repository.FullName, maxRefRunes), HeadSHA: strings.ToLower(c.HeadSHA), Labels: []string{},
	}
	check := Check{
		Kind: CheckRun, Name: w.text("name", c.Name, maxRefRunes), Status: w.text("status", c.Status, maxRefRunes), Conclusion: w.text("conclusion", c.Conclusion, maxRefRunes),
		CompletedAt: completedAt(*c), App: w.text("app", c.App.Slug, maxRefRunes),
	}
	if event == GitHubCheckSuite {
		check.Kind, check.Key, check.Runs = CheckSuite, fmt.Sprintf("suite:%d", c.ID), c.RunsCount
	} else {
		check.Key = fmt.Sprintf("run:%s:%s", check.App, check.Name)
	}
	e.Checks = []Check{check}
	e.Withheld = w.withheld
	return e, nil
}

// ParseGitHubChecks is the fetch's: the check suites and check runs of the head commit of repo, as GitHub's API lists them
// ({"check_suites": [...]}, {"check_runs": [...]}), as an event of type GitHubChecks for the pull request.
func ParseGitHubChecks(repo string, number int64, sha string, suites, runs []byte, containsSecret func(string) bool) (EventReceived, error) {
	if !ValidSHA(sha) {
		return EventReceived{}, ErrInvalidPayload
	}
	var ps struct {
		Suites []ghCheck `json:"check_suites"`
	}
	var pr struct {
		Runs []ghCheck `json:"check_runs"`
	}
	if err := json.Unmarshal(suites, &ps); err != nil {
		return EventReceived{}, ErrInvalidPayload
	}
	if err := json.Unmarshal(runs, &pr); err != nil {
		return EventReceived{}, ErrInvalidPayload
	}
	w := &withholder{contains: containsSecret, withheld: []string{}}
	e := EventReceived{
		Source: KindGitHub, Event: GitHubChecks, Action: "reconciled", Repository: w.text("repository", repo, maxRefRunes), Number: number,
		HeadSHA: strings.ToLower(sha), Labels: []string{},
	}
	for _, s := range ps.Suites {
		e.Checks = append(e.Checks, Check{
			Key: fmt.Sprintf("suite:%d", s.ID), Kind: CheckSuite, Status: w.text("status", s.Status, maxRefRunes), Conclusion: w.text("conclusion", s.Conclusion, maxRefRunes),
			CompletedAt: completedAt(s), Runs: s.RunsCount, App: w.text("app", s.App.Slug, maxRefRunes),
		})
	}
	for _, r := range pr.Runs {
		name, app := w.text("name", r.Name, maxRefRunes), w.text("app", r.App.Slug, maxRefRunes)
		e.Checks = append(e.Checks, Check{
			Key: fmt.Sprintf("run:%s:%s", app, name), Kind: CheckRun, Name: name, App: app,
			Status: w.text("status", r.Status, maxRefRunes), Conclusion: w.text("conclusion", r.Conclusion, maxRefRunes), CompletedAt: completedAt(r),
		})
	}
	if len(e.Checks) > maxChecks {
		e.Checks = e.Checks[:maxChecks]
	}
	e.Withheld = w.withheld
	return e, nil
}

// completedAt is when a finished check ended: a run says it, a suite's last change is the nearest GitHub tells.
func completedAt(c ghCheck) string {
	if c.Status != "completed" {
		return ""
	}
	if c.CompletedAt != "" {
		return c.CompletedAt
	}
	return c.UpdatedAt
}

// ValidSHA accepts a git object id: 40 (or 64) hex digits, so nothing else reaches a URL or a key.
func ValidSHA(s string) bool {
	if len(s) != 40 && len(s) != 64 {
		return false
	}
	return !strings.ContainsFunc(s, func(r rune) bool { return (r < '0' || r > '9') && (r < 'a' || r > 'f') && (r < 'A' || r > 'F') })
}

// ValidCommitRef accepts a commit as a link names it: 7 to 40 hex digits, a short or a full sha, so nothing else reaches a URL or a key (#850).
func ValidCommitRef(s string) bool {
	return len(s) >= 7 && len(s) <= 40 && !strings.ContainsFunc(s, func(r rune) bool { return (r < '0' || r > '9') && (r < 'a' || r > 'f') && (r < 'A' || r > 'F') })
}

// SameChecks says two lists of checks of a commit hold the same news: what a fetch finds the hub already knows records nothing.
func SameChecks(a, b []Check) bool {
	if len(a) != len(b) {
		return false
	}
	sa, sb := slices.Clone(a), slices.Clone(b)
	less := func(x, y Check) int { return strings.Compare(x.Key, y.Key) }
	slices.SortFunc(sa, less)
	slices.SortFunc(sb, less)
	return slices.EqualFunc(sa, sb, func(x, y Check) bool {
		return x.Key == y.Key && x.Status == y.Status && x.Conclusion == y.Conclusion && x.Empty() == y.Empty() && x.App == y.App
	})
}
