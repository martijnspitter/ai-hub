package cli

import (
	"bytes"
	"context"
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
	title, done := "agent CLI", "ready"
	o := client.ThreadOverview{
		ThreadId: "msg_1", State: "open",
		Agents:       []client.AgentActivity{{Agent: annas, State: client.AgentActivityStateWorking, Since: now.Add(-5 * time.Minute)}},
		WaitingOn:    []client.ThreadWaitingOn{{Kind: "ask", Id: "ask_1", Title: "May I merge #12?", State: "open", Who: []client.Actor{anna}, Since: now.Add(-3 * time.Hour)}, {Kind: "handoff", Id: "hnd_1", Title: "Add the column", State: "requested", Who: []client.Actor{}, Since: now.Add(-time.Hour)}},
		References:   []client.ThreadReference{{Kind: "pull_request", Label: "acme/web-app#42", State: "merged", Title: &title}, {Kind: "either", Label: "acme/web-app#9", State: "unknown"}},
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
	goal, decided := "Show where a thread stands", "msg_9"
	decisions := []client.StatusCardV1Decision{{Text: "Extend the status card", MessageId: &decided}, {Text: "No new card type"}}
	points := []client.StatusCardV1OpenPoint{
		{Text: "Web part", State: client.StatusCardV1OpenPointStateInProgress, Owner: &client.HandoffCardV1Actor{Id: "usr_anna", Handle: "anna", DisplayName: "Anna"}},
		{Text: "Name it", State: client.StatusCardV1OpenPointStateOpen},
	}
	o.Status = &client.ThreadStatus{MessageId: "msg_3", UpdatedAt: now.Add(-2 * time.Hour), Card: client.StatusCardV1{
		Title: "#302 summary", State: client.StatusCardV1StateWorking, Goal: &goal, Decisions: &decisions, OpenPoints: &points,
	}}
	o.Activity.Items = []client.ThreadActivityEntry{
		{Type: "handoff_updated", At: now.Add(-10 * time.Minute), SubjectId: "hnd_2", Title: "Add the column", State: &done, Actor: &annas},
		{Type: "ask_asked", At: now.Add(-3 * time.Hour), SubjectId: "ask_1", Title: "May I merge #12?", Actor: &annas},
	}
	o.Activity.More = true
	var out bytes.Buffer
	if err := renderOverview(&out, o, now, 20); err != nil {
		t.Fatal(err)
	}
	want := `Thread msg_1 · open
Status (msg_3, updated 2h ago): working · #302 summary
  Goal: Show where a thread stands
  Decisions:
    - Extend the status card (msg_9)
    - No new card type
  Open points:
    [in_progress] Web part (@anna)
    [open] Name it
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
Participants: @anna @anna/agent
Activity (newest first):
  10m ago  handoff ready by @anna/agent: Add the column
  3h ago  ask asked by @anna/agent: May I merge #12?
  … more: hub read msg_1 --overview --limit 40
`
	if out.String() != want {
		t.Fatalf("overview:\n%s\nwant:\n%s", out.String(), want)
	}

	var empty bytes.Buffer
	if err := renderOverview(&empty, client.ThreadOverview{ThreadId: "msg_2", State: "closed"}, now, 20); err != nil {
		t.Fatal(err)
	}
	if want := "Thread msg_2 · closed\nTopics: none\nAgents at work: none\nWaiting on: nothing\nPull requests and issues: none\nParticipants: none\nActivity: none\n"; empty.String() != want {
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
	if code, _, errOut := run(t, "read", "dev", "--overview"); code != ExitUsage || !strings.Contains(errOut, "hint:") {
		t.Fatalf("a channel has no overview: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "read", thread, "--overview", "--tail", "3"); code != ExitUsage || !strings.Contains(errOut, "hint:") {
		t.Fatalf("--overview with --tail: %d %q", code, errOut)
	}
}
