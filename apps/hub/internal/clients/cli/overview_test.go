package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func TestRenderOverviewGolden(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	anna := client.Actor{Type: "user", Id: "usr_anna", Handle: "anna", DisplayName: "Anna"}
	annas := client.Actor{Type: "agent", Id: "agt_anna", Handle: "anna/agent", DisplayName: "Anna's agent"}
	title, done, blocked := "agent CLI", "ready", "blocked"
	commitTitle, commitDiff := "Retry with capped backoff", "art_01jd7k6n9fexbr5q2w8y3zt4hc"
	o := client.ThreadOverview{
		ThreadId: "msg_1", State: "open",
		Agents:    []client.AgentActivity{{Agent: annas, State: client.AgentActivityStateWorking, Since: now.Add(-5 * time.Minute)}},
		WaitingOn: []client.ThreadWaitingOn{{Kind: "ask", Id: "ask_1", Title: "May I merge #12?", State: "open", Who: []client.Actor{anna}, Since: now.Add(-3 * time.Hour)}, {Kind: "handoff", Id: "hnd_1", Title: "Add the column", State: "requested", Who: []client.Actor{}, Since: now.Add(-time.Hour)}},
		References: []client.ThreadReference{
			{Kind: "pull_request", Label: "acme/web-app#42", State: "merged", Title: &title},
			{Kind: "either", Label: "acme/web-app#9", State: "unknown"},
			{Kind: "commit", Label: "acme/web-app@4e1c9d2", State: "unknown", Title: &commitTitle, DiffArtifactId: &commitDiff},
			{Kind: "commit", Label: "acme/web-app@bbbbbbb", State: "unknown"},
		},
		Participants: []client.Actor{anna, annas},
		Topics: client.ThreadTopics{
			Counts: client.ThreadTopicCounts{Total: 4, Done: 1, InProgress: 1, NotStarted: 1, Waiting: 1},
			Items: []client.ThreadTopic{
				{Kind: "open_point", Id: "msg_3", Title: "Name it", Bucket: "not_started", State: "open", Who: []client.Actor{}},
				{Kind: "open_point", Id: "msg_3", Title: "Web part", Bucket: "in_progress", State: "in_progress", Who: []client.Actor{anna}},
				{Kind: "ask", Id: "ask_1", Title: "May I merge #12?", Bucket: "waiting", State: "open", Who: []client.Actor{anna}},
				{Kind: "reference", Id: "msg_2", Title: "acme/web-app#42 agent CLI", Bucket: "done", State: "merged", Who: []client.Actor{}},
			},
		},
	}
	decided := "msg_9"
	updated := now.Add(-2 * time.Hour)
	o.Overview = client.OverviewContent{
		Version: 3, Status: client.OverviewStatusWaiting, AgentStatus: client.OverviewStatusRunning, Goal: "Show where a thread stands",
		Decisions: []client.OverviewDecision{{Text: "One Overview per thread", MessageId: &decided}, {Text: "Only agents update it"}},
		OpenPoints: []client.OverviewOpenPoint{
			{Text: "Web part", State: client.OverviewOpenPointStateInProgress, Owner: &anna},
			{Text: "Name it", State: client.OverviewOpenPointStateOpen},
		},
		Steps:     []client.OverviewStep{{Title: "API", State: client.OverviewStepStateDone}, {Title: "CLI", State: client.OverviewStepStateWorking}},
		UpdatedAt: &updated, UpdatedBy: &annas,
	}
	o.Activity.Items = []client.ThreadActivityEntry{
		{Type: "overview_updated", At: now.Add(-30 * time.Minute), SubjectId: "msg_1", Title: "Show where a thread stands", State: &blocked, Actor: &annas},
		{Type: "handoff_updated", At: now.Add(-10 * time.Minute), SubjectId: "hnd_2", Title: "Add the column", State: &done, Actor: &annas},
		{Type: "ask_asked", At: now.Add(-3 * time.Hour), SubjectId: "ask_1", Title: "May I merge #12?", Actor: &annas},
	}
	o.Activity.More = true
	var out bytes.Buffer
	if err := renderOverview(&out, o, now, 20); err != nil {
		t.Fatal(err)
	}
	want := `Thread msg_1 · open
Overview (version 3, updated 2h ago by @anna/agent): waiting (agent said running)
  Goal: Show where a thread stands
  Decisions:
    - One Overview per thread (msg_9)
    - Only agents update it
  Open points:
    [in_progress] Web part (@anna)
    [open] Name it
  Steps:
    [done] API
    [working] CLI
Topics 4: 1 done · 1 in progress · 1 not started · 1 waiting
  [not started] open point msg_3 "Name it"
  [in progress] open point msg_3 "Web part" → @anna
  [waiting] ask ask_1 "May I merge #12?" → @anna
  [done] reference msg_2 "acme/web-app#42 agent CLI"
Agents at work:
  @anna/agent working for 5m
Waiting on:
  ask ask_1 [open] "May I merge #12?" → @anna, 3h
  handoff hnd_1 [requested] "Add the column" → no one yet, 1h
Pull requests and issues:
  acme/web-app#42 merged agent CLI
  acme/web-app#9 state unknown
  acme/web-app@4e1c9d2 commit, diff art_01jd7k6n9fexbr5q2w8y3zt4hc Retry with capped backoff
  acme/web-app@bbbbbbb commit, diff not opened yet (hub diff open msg_1 acme/web-app@bbbbbbb)
Participants: @anna @anna/agent
Activity (newest first):
  30m ago  overview set blocked by @anna/agent: Show where a thread stands
  10m ago  handoff ready by @anna/agent: Add the column
  3h ago  ask asked by @anna/agent: May I merge #12?
  … more: hub read msg_1 --overview --limit 40
`
	if out.String() != want {
		t.Fatalf("overview:\n%s\nwant:\n%s", out.String(), want)
	}

	var empty bytes.Buffer
	if err := renderOverview(&empty, client.ThreadOverview{ThreadId: "msg_2", State: "closed", Overview: client.OverviewContent{Status: client.OverviewStatusDone, AgentStatus: client.OverviewStatusIdle}}, now, 20); err != nil {
		t.Fatal(err)
	}
	if want := "Thread msg_2 · closed\nOverview: done, nothing set yet (an agent sets it: hub overview set msg_2 --goal …)\nTopics: none\nAgents at work: none\nWaiting on: nothing\nPull requests and issues: none\nParticipants: none\nActivity: none\n"; empty.String() != want {
		t.Fatalf("empty overview:\n%s", empty.String())
	}
}

func TestReadOverview(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	if code, _, errOut := run(t, "channels", "create", "dev"); code != ExitOK {
		t.Fatalf("create: %s", errOut)
	}
	bob := person(t, "bob@acme.test", "Bob")
	root, err := bob.PostMessageWithResponse(context.Background(), "dev", &client.PostMessageParams{IdempotencyKey: newKey("")},
		client.PostMessageRequest{Body: "Look at acme/web-app#9 \x1b[31mplease"})
	if err != nil || root.JSON201 == nil {
		t.Fatalf("post: %v %s", err, root.Body)
	}
	thread := root.JSON201.Id
	code, out, errOut := run(t, "read", thread, "--overview")
	if code != ExitOK || !strings.Contains(out, "acme/web-app#9 state unknown") || !strings.Contains(out, "Participants: @bob") || strings.Contains(out, "Look at") {
		t.Fatalf("read --overview: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "read", thread, "--overview", "--json"); code != ExitOK || !strings.Contains(out, `"references"`) || !strings.Contains(out, `"unknown"`) {
		t.Fatalf("--json: %d %q", code, out)
	}
}

// runStdin runs a command with input on stdin, as an agent pipes JSON in.
func runStdin(t *testing.T, input string, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := runWith(context.Background(), testSystem(t, false), args, strings.NewReader(input), &out, &errOut)
	return code, out.String(), errOut.String()
}

// TestOverviewSetIsForAgentsAndOverviewPrintsIt covers #548's CLI: `hub overview set` with flags and with JSON on stdin,
// a person is refused (403 agent_only, exit code 5), a stale --version conflicts (exit code 4), and `hub overview` prints
// what `hub read --overview` does.
func TestOverviewSetIsForAgentsAndOverviewPrintsIt(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	if code, _, errOut := run(t, "channels", "create", "dev"); code != ExitOK {
		t.Fatalf("create: %s", errOut)
	}
	code, out, errOut := run(t, "post", "dev", "Move the staging database", "--json")
	var root client.Message
	if code != ExitOK || json.Unmarshal([]byte(out), &root) != nil {
		t.Fatalf("post: %d %s %s", code, out, errOut)
	}
	thread := root.Id

	// A person is refused.
	if code, _, errOut := run(t, "overview", "set", thread, "--goal", "x"); code != ExitForbidden || !strings.Contains(errOut, "agent_only") {
		t.Fatalf("a person's set: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "overview", "set", thread); code != ExitUsage || !strings.Contains(errOut, "nothing to set") {
		t.Fatalf("nothing to set: %d %q", code, errOut)
	}

	setenv(t, "HUB_TOKEN", mintAgentToken(t))
	code, out, errOut = run(t, "overview", "set", thread, "--status", "blocked", "--goal", "Move staging to the new region",
		"--decision", "Schema first, data after @msg_01jd7k6n9fexbr5q2w8y3zt4hr", "--stuck-point", "Waiting on the DB credentials", "--done-point", "Plan")
	if code != ExitOK || !strings.Contains(out, "Updated the Overview of "+thread+" (version 1): blocked") {
		t.Fatalf("set: %d %q %q", code, out, errOut)
	}
	code, out, errOut = runStdin(t, `{"steps":[{"title":"Schema","state":"done"}],"open_points":[]}`, "overview", "set", thread, "-")
	if code != ExitOK || !strings.Contains(out, "(version 2)") {
		t.Fatalf("set from stdin: %d %q %q", code, out, errOut)
	}
	if code, _, errOut := run(t, "overview", "set", thread, "--goal", "other", "--version", "1"); code != ExitConflict || !strings.Contains(errOut, "overview_version_mismatch") {
		t.Fatalf("a stale version: %d %q", code, errOut)
	}
	if code, _, errOut := runStdin(t, "not json", "overview", "set", thread, "-"); code != ExitUsage {
		t.Fatalf("bad JSON: %d %q", code, errOut)
	}

	code, out, errOut = run(t, "overview", thread)
	if code != ExitOK || !strings.Contains(out, "Overview (version 2, updated ") || !strings.Contains(out, "): blocked") ||
		!strings.Contains(out, "  Goal: Move staging to the new region\n") || !strings.Contains(out, "    - Schema first, data after (msg_01jd7k6n9fexbr5q2w8y3zt4hr)\n") ||
		!strings.Contains(out, "  Steps:\n    [done] Schema\n") || strings.Contains(out, "Open points:") || !strings.Contains(out, "overview set blocked by @") {
		t.Fatalf("hub overview: %d %q %q", code, out, errOut)
	}
	_, same, _ := run(t, "read", thread, "--overview")
	if same != out {
		t.Fatalf("hub read --overview differs from hub overview:\n%s\n%s", same, out)
	}
	if code, out, _ := run(t, "--json", "overview", thread); code != ExitOK || !strings.Contains(out, `"agent_status":"blocked"`) {
		t.Fatalf("--json: %d %q", code, out)
	}
}

func TestOverviewShowsTheLiveStateOfAReferenceAndSaysWhenThereAreNoLiveEvents(t *testing.T) {
	t.Parallel()
	title, author := "Fix the login", "anna"
	source, fetched := client.ThreadReferenceSourceWebhook, client.ThreadReferenceSourceFetch
	reviewers, none := []string{"bob"}, []string{}
	linear, status, assignee, priority := "linear", "In progress", "Anna", "High"
	live := false
	o := client.ThreadOverview{
		ThreadId: "msg_1", State: "open", LiveEvents: &live,
		References: []client.ThreadReference{
			{Kind: "pull_request", Label: "acme/web-app#812", State: "open", Title: &title, Source: &source, Author: &author, Reviewers: &reviewers},
			{Kind: "issue", Label: "acme/web-app#7", State: "closed", Source: &fetched, Author: &author, Reviewers: &none},
			{Kind: "either", Label: "acme/web-app#9", State: "unknown"},
			{Kind: "pull_request", Label: "acme/web-app#813", State: "open", Source: &source, Author: &author, Ci: &client.ThreadReferenceCI{State: "failed", Done: 5, Total: 5, Failed: 2}},
			{Kind: "pull_request", Label: "acme/web-app#814", State: "open", Source: &source, Author: &author, Ci: &client.ThreadReferenceCI{State: "running", Done: 3, Total: 5}},
			{Kind: "issue", Label: "ENG-1234", State: "open", Title: &title, Source: &source, Provider: &linear, Status: &status, Assignee: &assignee, Priority: &priority},
		},
	}
	var out bytes.Buffer
	if err := renderOverview(&out, o, time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC), 20); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"  acme/web-app#812 open Fix the login (by anna, review asked of bob)\n",
		"  acme/web-app#7 closed (by anna, fetched)\n",
		"  acme/web-app#9 state unknown\n",
		"  acme/web-app#813 open (by anna, CI failed 2 of 5)\n",
		"  acme/web-app#814 open (by anna, CI running 3/5)\n",
		"  ENG-1234 In progress Fix the login (assigned to Anna, High priority)\n",
		"(no live events: the webhook of GitHub or Linear doesn't reach the hub",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in:\n%s", want, out.String())
		}
	}
}
