package server_test

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// #424: CI state per referenced pull request, and a finished CI waking the agent whose pull request it is.

const (
	sha1 = "1111111111111111111111111111111111111111"
	sha2 = "2222222222222222222222222222222222222222"
)

// prAt is prDelivery with a head commit.
func prAt(action string, number int, head, sha, updated string) []byte {
	return []byte(strings.Replace(string(prDelivery(action, number, "Fix the login", "open", false, false, head, updated)),
		`"head":{"ref":"`+head+`"`, `"head":{"ref":"`+head+`","sha":"`+sha+`"`, 1))
}

func checkRunBody(name, sha, status, conclusion string) []byte {
	return []byte(fmt.Sprintf(`{"action":"%s","check_run":{"id":1,"name":%q,"head_sha":%q,"status":%q,"conclusion":%q,"app":{"slug":"github-actions"}},"repository":{"full_name":"acme/web-app"}}`,
		map[bool]string{true: "completed", false: "created"}[status == "completed"], name, sha, status, conclusion))
}

func checkSuiteBody(id int, sha, status, conclusion string) []byte {
	return []byte(fmt.Sprintf(`{"action":"%s","check_suite":{"id":%d,"head_sha":%q,"status":%q,"conclusion":%q,"app":{"slug":"github-actions"}},"repository":{"full_name":"acme/web-app"}}`,
		map[bool]string{true: "completed", false: "requested"}[status == "completed"], id, sha, status, conclusion))
}

// ciWorld is a hub with the GitHub connection, Anna's agent with a runner, and a direct conversation in which Anna asked it
// to fix something: the thread the agent opened a pull request for.
type ciWorld struct {
	*connectionsWorld
	thread string
	agent  string
	n      int
}

func newCIWorld(t *testing.T) *ciWorld {
	t.Helper()
	w := &ciWorld{connectionsWorld: newConnectionsWorld(t, true)}
	w.connect(t)
	registerRunner(t, w.anna, "anna's laptop")
	w.thread = dmItem(t, w.anna, "anna/agent", w.annasAgent, "Fix the login, then open a pull request.").ThreadId
	w.agent = w.count0(t, `SELECT recipient_id FROM inbox_items WHERE thread_id = $1 LIMIT 1`, w.thread)
	return w
}

func (w *connectionsWorld) count0(t *testing.T, query string, args ...any) string {
	t.Helper()
	var s string
	if err := w.pool.QueryRow(context.Background(), query, args...).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

func (w *ciWorld) deliverOK(t *testing.T, event string, body []byte) {
	t.Helper()
	w.n++
	if status, out := w.deliver(t, event, fmt.Sprintf("d-%d", w.n), body, testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatalf("%s: %d %s", event, status, out)
	}
}

// ciItems are the agent's inbox items that tell a CI finished.
func (w *ciWorld) ciItems(t *testing.T) []client.InboxItem {
	t.Helper()
	var out []client.InboxItem
	for _, it := range inbox(t, w.annasAgent) {
		if strings.HasPrefix(it.Message.Body, "CI ") {
			out = append(out, it)
		}
	}
	return out
}

func (w *ciWorld) ci(t *testing.T, label string) *client.ThreadReferenceCI {
	t.Helper()
	return overviewRefs(t, w.anna, w.thread)[label].Ci
}

func TestAFinishedCIOnTheAgentsOwnPullRequestWakesItOncePerCommitAndVerdict(t *testing.T) {
	t.Parallel()
	w := newCIWorld(t)
	reply(t, w.annasAgent, w.thread, "Opened https://github.com/acme/web-app/pull/812")
	w.deliverOK(t, "pull_request", prAt("opened", 812, "fix-login", sha1, "2026-12-10T10:00:00Z"))
	const label = "acme/web-app#812"

	// CI running: shown with its counts, nobody is woken.
	w.deliverOK(t, "check_run", checkRunBody("build", sha1, "in_progress", ""))
	w.deliverOK(t, "check_run", checkRunBody("test", sha1, "in_progress", ""))
	if ci := w.ci(t, label); ci == nil || ci.State != "running" || ci.Done != 0 || ci.Total != 2 {
		t.Fatalf("running: %+v refs %+v", ci, overviewRefs(t, w.anna, w.thread))
	}
	w.deliverOK(t, "check_run", checkRunBody("build", sha1, "completed", "success"))
	if ci := w.ci(t, label); ci == nil || ci.State != "running" || ci.Done != 1 || ci.Total != 2 {
		t.Fatalf("one done: %+v", ci)
	}
	if len(w.ciItems(t)) != 0 {
		t.Fatal("the agent was woken before CI finished")
	}

	// The last check fails: the CI finished. The agent gets one item, the thread one line, and the Overview says failed 1 of 2.
	w.deliverOK(t, "check_run", checkRunBody("test", sha1, "completed", "failure"))
	if ci := w.ci(t, label); ci == nil || ci.State != "failed" || ci.Done != 2 || ci.Total != 2 || ci.Failed != 1 {
		t.Fatalf("failed: %+v", ci)
	}
	items := w.ciItems(t)
	if len(items) != 1 || items[0].Message.Body != "CI failed on acme/web-app#812: 1 of 2 checks failed" || items[0].Kind != client.InboxItemKindMention {
		t.Fatalf("the agent's items: %+v", summary(items))
	}
	var lines []string
	for _, m := range eventLines(t, w.anna, w.thread) {
		lines = append(lines, m.Body)
	}
	if len(lines) != 2 || !strings.HasPrefix(lines[1], "CI failed on") || !strings.HasPrefix(lines[0], "GitHub · pull request acme/web-app#812 opened") {
		t.Fatalf("event lines: %q", lines)
	}

	// A repeated delivery is refused, the same news in a new delivery, and a re-run that fails again on the same commit: no second wake.
	if status, _ := w.deliver(t, "check_run", "d-5", checkRunBody("test", sha1, "completed", "failure"), testWebhookSecret, ""); status != http.StatusConflict {
		t.Fatalf("replay: %d", status)
	}
	w.deliverOK(t, "check_run", checkRunBody("test", sha1, "completed", "failure"))
	w.deliverOK(t, "check_suite", checkSuiteBody(5, sha1, "completed", "failure"))
	if n := len(w.ciItems(t)); n != 1 {
		t.Fatalf("%d CI items after the same verdict again, want 1", n)
	}

	// The same commit passing after a re-run is a new verdict: it wakes again.
	w.deliverOK(t, "check_run", checkRunBody("test", sha1, "in_progress", ""))
	w.deliverOK(t, "check_run", checkRunBody("test", sha1, "completed", "success"))
	// (the suite delivery above is completed too, so the CI is finished again only when it is)
	w.deliverOK(t, "check_suite", checkSuiteBody(5, sha1, "completed", "success"))
	if n := len(w.ciItems(t)); n != 2 {
		t.Fatalf("%d CI items after the re-run passed, want 2", n)
	}

	// A new commit's run wakes again.
	w.deliverOK(t, "pull_request", prAt("synchronize", 812, "fix-login", sha2, "2026-12-10T11:00:00Z"))
	w.deliverOK(t, "check_run", checkRunBody("build", sha2, "completed", "failure"))
	if n := len(w.ciItems(t)); n != 3 {
		t.Fatalf("%d CI items after a new commit's CI, want 3", n)
	}
	if ci := w.ci(t, label); ci == nil || ci.State != "failed" || ci.Total != 1 {
		t.Fatalf("the new commit's CI: %+v", ci)
	}
	// Every event is the hub's: the entries are by the hub, never a person.
	for _, m := range eventLines(t, w.anna, w.thread) {
		if m.Author.Type != "system" {
			t.Fatalf("an entry by %+v", m.Author)
		}
	}
}

// #713: a deploy app's check suite that stays queued with no runs (Vercel on #711) must not hold CI.
func TestASuiteWithoutRunsDoesNotHoldCIAndTheAgentIsWokenOnce(t *testing.T) {
	t.Parallel()
	w := newCIWorld(t)
	reply(t, w.annasAgent, w.thread, "Opened https://github.com/acme/web-app/pull/812")
	w.deliverOK(t, "pull_request", prAt("opened", 812, "fix-login", sha1, "2026-12-10T10:00:00Z"))
	const label = "acme/web-app#812"
	vercel := []byte(fmt.Sprintf(`{"action":"requested","check_suite":{"id":77,"head_sha":%q,"status":"queued","latest_check_runs_count":0,"app":{"slug":"vercel"}},"repository":{"full_name":"acme/web-app"}}`, sha1))

	// Only the empty suite: nothing runs, so no CI state and no wake.
	w.deliverOK(t, "check_suite", vercel)
	if ci := w.ci(t, label); ci != nil && ci.State != "" {
		t.Fatalf("only an empty suite: %+v", ci)
	}
	w.deliverOK(t, "check_run", checkRunBody("build", sha1, "in_progress", ""))
	if ci := w.ci(t, label); ci == nil || ci.State != "running" {
		t.Fatalf("a run started: %+v", ci)
	}
	if len(w.ciItems(t)) != 0 {
		t.Fatal("woken too early")
	}
	w.deliverOK(t, "check_run", checkRunBody("build", sha1, "completed", "success"))
	if ci := w.ci(t, label); ci == nil || ci.State != "passed" || ci.Total != 1 {
		t.Fatalf("the run ended, the empty suite still queued: %+v", ci)
	}
	// A repeat of the empty suite's delivery changes nothing: still one wake.
	w.deliverOK(t, "check_suite", vercel)
	if items := w.ciItems(t); len(items) != 1 || items[0].Message.Body != "CI passed on acme/web-app#812: 1 checks" {
		t.Fatalf("items: %+v", summary(items))
	}
}

// suiteOf is a check_suite delivery of app with the run count GitHub gives (latest_check_runs_count).
func suiteOf(app string, id int, sha, status, conclusion string, runs int) []byte {
	return []byte(fmt.Sprintf(`{"action":"%s","check_suite":{"id":%d,"head_sha":%q,"status":%q,"conclusion":%q,"latest_check_runs_count":%d,"app":{"slug":%q}},"repository":{"full_name":"acme/web-app"}}`,
		map[bool]string{true: "completed", false: "requested"}[status == "completed"], id, sha, status, conclusion, runs, app))
}

// #742 (PR #741): a fast workflow passed while the slow workflow's suite was only requested (no runs yet). The agent is woken
// once, when the slow one ends; Vercel's suite, which never runs, still holds nothing (#713).
func TestAFastWorkflowDoesNotPassCIWhileASlowOnesSuiteIsRequested(t *testing.T) {
	t.Parallel()
	w := newCIWorld(t)
	reply(t, w.annasAgent, w.thread, "Opened https://github.com/acme/web-app/pull/812")
	w.deliverOK(t, "pull_request", prAt("opened", 812, "fix-login", sha1, "2026-12-10T10:00:00Z"))
	const label = "acme/web-app#812"

	w.deliverOK(t, "check_suite", suiteOf("vercel", 77, sha1, "queued", "", 0))
	w.deliverOK(t, "check_suite", suiteOf("github-actions", 1, sha1, "queued", "", 0)) // the pr workflow
	w.deliverOK(t, "check_suite", suiteOf("github-actions", 2, sha1, "queued", "", 0)) // the ci workflow
	if ci := w.ci(t, label); ci != nil && ci.State != "" {
		t.Fatalf("only requested suites: %+v", ci)
	}
	w.deliverOK(t, "check_run", checkRunBody("roadmap", sha1, "in_progress", ""))
	w.deliverOK(t, "check_run", checkRunBody("roadmap", sha1, "completed", "success"))
	w.deliverOK(t, "check_suite", suiteOf("github-actions", 1, sha1, "completed", "success", 1))
	if ci := w.ci(t, label); ci == nil || ci.State != "running" || ci.Done != 1 || ci.Total != 1 {
		t.Fatalf("the fast workflow ended, the slow one's suite is requested: %+v", ci)
	}
	if len(w.ciItems(t)) != 0 {
		t.Fatal("woken when the fast workflow ended")
	}

	w.deliverOK(t, "check_run", checkRunBody("go-test", sha1, "in_progress", ""))
	w.deliverOK(t, "check_suite", suiteOf("github-actions", 2, sha1, "in_progress", "", 1))
	w.deliverOK(t, "check_run", checkRunBody("go-test", sha1, "completed", "success"))
	w.deliverOK(t, "check_suite", suiteOf("github-actions", 2, sha1, "completed", "success", 1))
	if ci := w.ci(t, label); ci == nil || ci.State != "passed" || ci.Total != 2 {
		t.Fatalf("both workflows ended, Vercel's suite still queued: %+v", ci)
	}
	if items := w.ciItems(t); len(items) != 1 || items[0].Message.Body != "CI passed on acme/web-app#812: 2 checks" {
		t.Fatalf("items: %+v", summary(items))
	}
}

// #742: a CI announced as finished is announced again when it finishes with more checks (an app whose suite GitHub requested
// after the others ended), never for the same total twice.
func TestAFinishedCIIsAnnouncedAgainWhenItFinishesWithMoreChecks(t *testing.T) {
	t.Parallel()
	w := newCIWorld(t)
	reply(t, w.annasAgent, w.thread, "Opened https://github.com/acme/web-app/pull/812")
	w.deliverOK(t, "pull_request", prAt("opened", 812, "fix-login", sha1, "2026-12-10T10:00:00Z"))
	late := func(name, status, conclusion string) []byte {
		return []byte(strings.Replace(string(checkRunBody(name, sha1, status, conclusion)), `"github-actions"`, `"acme-ci"`, 1))
	}

	w.deliverOK(t, "check_run", checkRunBody("build", sha1, "completed", "success"))
	w.deliverOK(t, "check_run", late("e2e", "queued", ""))
	w.deliverOK(t, "check_run", late("lint", "queued", ""))
	w.deliverOK(t, "check_run", late("e2e", "completed", "success"))
	w.deliverOK(t, "check_run", late("lint", "completed", "success"))
	// The same total again (a repeated delivery, a suite that doesn't change the count): no third line.
	w.deliverOK(t, "check_run", late("lint", "completed", "success"))
	w.deliverOK(t, "check_suite", suiteOf("acme-ci", 9, sha1, "completed", "success", 2))
	var bodies []string
	for _, it := range w.ciItems(t) {
		bodies = append(bodies, it.Message.Body)
	}
	slices.Sort(bodies)
	if len(bodies) != 2 || bodies[0] != "CI passed on acme/web-app#812: 1 checks" || bodies[1] != "CI passed on acme/web-app#812: 3 checks" {
		t.Fatalf("items: %q", bodies)
	}
	if n := len(eventLines(t, w.anna, w.thread)); n != 3 {
		t.Fatalf("%d event lines, want 3 (opened, passed 1, passed 3)", n)
	}
}

func TestTheCIWakeFollowsTheThreadsOwnTrigger(t *testing.T) {
	t.Parallel()
	w := newCIWorld(t)
	// Anna's own message started this thread: the CI wake is her own turn, in work mode too.
	reply(t, w.annasAgent, w.thread, "Opened https://github.com/acme/web-app/pull/812")
	w.deliverOK(t, "pull_request", prAt("opened", 812, "fix-login", sha1, "2026-12-10T10:00:00Z"))
	w.deliverOK(t, "check_run", checkRunBody("build", sha1, "completed", "failure"))
	item := w.ciItems(t)[0]
	for _, mode := range []client.WakeMode{client.WakeModeTalk, client.WakeModeWork} {
		if r := requestWake(t, w.annasAgent, item.Id, mode); r.Decision != client.WakeRuleAuto || r.Reason != client.WakeRequestReasonOwnTrigger {
			t.Fatalf("%s: %+v", mode, r)
		}
	}

	// A thread Bob started is Bob's trigger: the CI wake follows the policy for him (ask the owner), never her own.
	bobs := dmItem(t, w.bob, "anna/agent", w.annasAgent, "Can you fix the flaky test?")
	if r := requestWake(t, w.annasAgent, bobs.Id, client.WakeModeTalk); r.Decision != client.WakeRuleAskOwner || r.Ask == nil {
		t.Fatalf("Bob's message: %+v", r)
	}
	if r := answerAsk(w.anna, requestWake(t, w.annasAgent, bobs.Id, client.WakeModeTalk).Ask.Id, "approve"); r.JSON200 == nil {
		t.Fatalf("answer_ask: %s", r.Body)
	}
	reply(t, w.annasAgent, bobs.ThreadId, "Opened https://github.com/acme/web-app/pull/813")
	w.deliverOK(t, "pull_request", prAt("opened", 813, "fix-flaky", sha2, "2026-12-10T12:00:00Z"))
	w.deliverOK(t, "check_run", checkRunBody("build", sha2, "completed", "failure"))
	var bobsCI client.InboxItem
	for _, it := range w.ciItems(t) {
		if it.ThreadId == bobs.ThreadId {
			bobsCI = it
		}
	}
	if bobsCI.Id == "" {
		t.Fatal("no CI item in the thread Bob started")
	}
	for _, mode := range []client.WakeMode{client.WakeModeTalk, client.WakeModeWork} {
		if r := requestWake(t, w.annasAgent, bobsCI.Id, mode); r.Decision != client.WakeRuleAskOwner || r.Reason == client.WakeRequestReasonOwnTrigger {
			t.Fatalf("a thread Bob started, %s: %+v", mode, r)
		}
	}
}

func TestCIInAThreadWithNoApprovedTurnAsksNobody(t *testing.T) {
	t.Parallel()
	w := newCIWorld(t)
	// A sub-agent's brief thread (#730): the agent posts it and names its pull request there, but no wake ever started
	// a turn in it (a swarm started the sub-agent). CI fails on the pull request.
	createChannel(t, w.anna, "dev")
	brief := post(t, w.annasAgent, "dev", "sub-agent 1: fix the login")
	reply(t, w.annasAgent, brief.Id, "Opened https://github.com/acme/web-app/pull/814")
	w.deliverOK(t, "pull_request", prAt("opened", 814, "fix-login-2", sha1, "2026-12-10T10:00:00Z"))
	w.deliverOK(t, "check_run", checkRunBody("build", sha1, "completed", "failure"))
	var item client.InboxItem
	for _, it := range w.ciItems(t) {
		if it.ThreadId == brief.Id {
			item = it
		}
	}
	if item.Id == "" {
		t.Fatalf("no CI item in the brief thread: %+v", summary(w.ciItems(t)))
	}
	// The item stays in the agent's inbox, declined: nobody is asked and nobody is told.
	if item.Wake == nil || item.Wake.State != client.InboxItemWakeDeclined || item.Wake.AskId != nil {
		t.Fatalf("the CI item's wake: %+v", item.Wake)
	}
	if r := requestWake(t, w.annasAgent, item.Id, client.WakeModeTalk); r.Decision != client.WakeRuleDeny ||
		r.Reason != client.WakeRequestReasonNoThreadTurn || r.Ask != nil {
		t.Fatalf("request_wake: %+v", r)
	}
	if n := w.count(t, `SELECT count(*) FROM asks WHERE kind = 'wake'`); n != 0 {
		t.Fatalf("%d wake asks, want none", n)
	}
	for _, m := range eventLines(t, w.anna, brief.Id) {
		if strings.Contains(m.Body, "won't pick this up") {
			t.Fatalf("a deny notice in the brief thread: %q", m.Body)
		}
	}
}

func TestCIOnSomeoneElsesPullRequestWakesNobody(t *testing.T) {
	t.Parallel()
	w := newCIWorld(t)
	// Anna (a person) mentions Bob's pull request in the agent's thread; the agent only talks about it. CI fails on it.
	reply(t, w.anna, w.thread, "Bob's acme/web-app#900 is related")
	reply(t, w.annasAgent, w.thread, "I'll have a look at it")
	w.deliverOK(t, "pull_request", prAt("opened", 900, "bobs-feature", sha2, "2026-12-10T10:00:00Z"))
	w.deliverOK(t, "check_run", checkRunBody("build", sha2, "completed", "failure"))
	if n := len(w.ciItems(t)); n != 0 {
		t.Fatalf("the agent was woken for someone else's pull request: %d", n)
	}
	// The thread still shows the CI, and an event line says it finished: it just wakes nobody.
	if ci := w.ci(t, "acme/web-app#900"); ci == nil || ci.State != "failed" {
		t.Fatalf("the reference's CI: %+v", ci)
	}
	if w.count(t, `SELECT count(*) FROM inbox_items WHERE recipient_id = $1 AND kind = 'mention'`, w.agent) != 0 {
		t.Fatal("the hub mentioned the agent")
	}
}

func fetchedPR(sha string) string {
	return `{"number":812,"title":"Fix the login","state":"open","merged":false,"draft":false,"updated_at":"2026-12-10T10:00:00Z",
		"html_url":"https://github.com/acme/web-app/pull/812","user":{"login":"anna"},"requested_reviewers":[],"head":{"ref":"fix-login","sha":"` + sha + `"},"base":{"ref":"main"}}`
}

func fetchedChecks(w *ciWorld, sha, status, conclusion string, completed time.Time) {
	at := ""
	if status == "completed" {
		at = completed.UTC().Format(time.RFC3339)
	}
	w.github.setItem("/repos/acme/web-app/commits/"+sha+"/check-suites",
		fmt.Sprintf(`{"total_count":1,"check_suites":[{"id":5,"status":%q,"conclusion":%q,"updated_at":%q}]}`, status, conclusion, at))
	w.github.setItem("/repos/acme/web-app/commits/"+sha+"/check-runs",
		fmt.Sprintf(`{"total_count":2,"check_runs":[{"id":1,"name":"build","status":"completed","conclusion":"success","completed_at":%q,"app":{"slug":"github-actions"}},
		{"id":2,"name":"test","status":%q,"conclusion":%q,"completed_at":%q,"app":{"slug":"github-actions"}}]}`, completed.UTC().Format(time.RFC3339), status, conclusion, at))
}

func waitForCI(t *testing.T, w *ciWorld, label, state string) *client.ThreadReferenceCI {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		if ci := w.ci(t, label); ci != nil && ci.State == state {
			return ci
		}
		if time.Now().After(deadline) {
			t.Fatalf("no %s CI for %s: %+v", state, label, w.ci(t, label))
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestWithoutWebhooksTheFetchFindsCIAndWakesTheAgentOnce(t *testing.T) {
	t.Parallel()
	w := newCIWorld(t)
	w.github.setItem("/repos/acme/web-app/pulls/812", fetchedPR(sha1))
	fetchedChecks(w, sha1, "in_progress", "", time.Now())
	reply(t, w.annasAgent, w.thread, "Opened https://github.com/acme/web-app/pull/812")
	// The reference is fetched at once: the PR and its running checks.
	if ci := waitForCI(t, w, "acme/web-app#812", "running"); ci.Done != 1 || ci.Total != 2 {
		t.Fatalf("running: %+v", ci)
	}
	if reconcileNow(t, w.base); len(w.ciItems(t)) != 0 {
		t.Fatal("woken while CI runs")
	}

	// It finishes, failed; the five-minute pass finds it.
	fetchedChecks(w, sha1, "completed", "failure", time.Now())
	reconcileNow(t, w.base)
	if ci := w.ci(t, "acme/web-app#812"); ci == nil || ci.State != "failed" || ci.Failed != 1 {
		t.Fatalf("failed: %+v", ci)
	}
	if items := w.ciItems(t); len(items) != 1 || items[0].Message.Body != "CI failed on acme/web-app#812: 1 of 2 checks failed" {
		t.Fatalf("items: %v", summary(w.ciItems(t)))
	}
	// The next passes find nothing new, and a webhook for the same news (a hub that became public) wakes nobody a second time.
	reconcileNow(t, w.base)
	w.deliverOK(t, "check_run", checkRunBody("test", sha1, "completed", "failure"))
	if n := len(w.ciItems(t)); n != 1 {
		t.Fatalf("%d CI items, want 1", n)
	}
	if w.count(t, `SELECT count(*) FROM events WHERE type = 'connection.event_received' AND payload->>'event' = 'checks'`) != 2 {
		t.Fatal("a fetch that finds what the hub knows recorded something")
	}
}

func TestACIThatEndedLongAgoIsNoNewsForAFetchThatNeverSawItRun(t *testing.T) {
	t.Parallel()
	w := newCIWorld(t)
	w.github.setItem("/repos/acme/web-app/pulls/812", fetchedPR(sha1))
	fetchedChecks(w, sha1, "completed", "failure", time.Now().Add(-48*time.Hour))
	reply(t, w.annasAgent, w.thread, "Opened https://github.com/acme/web-app/pull/812")
	waitForCI(t, w, "acme/web-app#812", "failed")
	reconcileNow(t, w.base)
	if n := len(w.ciItems(t)); n != 0 {
		t.Fatalf("woken for a CI that ended two days ago: %d", n)
	}
	if len(eventLines(t, w.anna, w.thread)) != 0 {
		t.Fatal("an event line for a CI that ended two days ago")
	}
}
