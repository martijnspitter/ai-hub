package cli

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

var scheduledID = regexp.MustCompile(`sch_[0-9a-z]{26}`)

func signedInWithChannel(t *testing.T) {
	t.Helper()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	if code, _, errOut := run(t, "channels", "create", "dev"); code != ExitOK {
		t.Fatalf("channels create: %s", errOut)
	}
}

func scheduledList(t *testing.T) []client.ScheduledMessage {
	t.Helper()
	code, out, errOut := run(t, "scheduled", "--json")
	var items []client.ScheduledMessage
	if code != ExitOK || json.Unmarshal([]byte(out), &items) != nil {
		t.Fatalf("scheduled --json: %d %q %q", code, out, errOut)
	}
	return items
}

func TestScheduleAPostListEditSendAndCancelItThroughTheCLI(t *testing.T) {
	t.Parallel()
	signedInWithChannel(t)

	code, out, errOut := run(t, "post", "dev", "Restart", "the", "swarm", "--in", "2h")
	if code != ExitOK || !strings.Contains(out, "Scheduled sch_") || !strings.Contains(out, "(in 2 h) in #dev") || strings.Contains(out, "tomorrow") {
		t.Fatalf("post --in: %d %q %q", code, out, errOut)
	}
	posted := scheduledID.FindString(out)

	// The JSON is the ScheduledMessage, and nothing was posted yet.
	code, out, errOut = run(t, "post", "dev", "Second", "--at", time.Now().Add(3*time.Hour).Format(time.RFC3339), "--json")
	var sm client.ScheduledMessage
	if code != ExitOK || json.Unmarshal([]byte(out), &sm) != nil || sm.State != client.ScheduledMessageStatePending ||
		sm.Kind != client.ScheduledMessageKindNewThread || sm.Body != "Second" || sm.Version != 1 {
		t.Fatalf("post --at --json: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "read", "dev"); code != ExitOK || strings.Contains(out, sm.ThreadId) {
		t.Fatalf("a scheduled message is in the channel already: %d\n%s", code, out)
	}

	// The list: where, when, a snippet and the state.
	code, out, errOut = run(t, "scheduled")
	if code != ExitOK || !strings.Contains(out, posted) || !strings.Contains(out, "new thread in #dev") || !strings.Contains(out, "Restart the swarm") ||
		!strings.Contains(out, "pending") || !strings.Contains(out, "(in 2 h)") || !strings.Contains(out, sm.Id) {
		t.Fatalf("scheduled: %d\n%s%s", code, out, errOut)
	}

	// Edit the text and the time; the CLI reads the version itself.
	code, out, errOut = runIn(t, "Restart the swarm, please", "scheduled", "edit", posted, "-", "--in", "5h", "--json")
	var edited client.ScheduledMessage
	if code != ExitOK || json.Unmarshal([]byte(out), &edited) != nil || edited.Version != 2 || edited.Body != "Restart the swarm, please" || !edited.SendAt.After(time.Now().Add(4*time.Hour)) {
		t.Fatalf("scheduled edit: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "scheduled", "edit", posted, "--at", "Mon 09:00"); code != ExitOK || !strings.Contains(out, "Changed "+posted) {
		t.Fatalf("scheduled edit --at: %d %q", code, out)
	}
	if code, _, errOut := run(t, "scheduled", "edit", posted); code != ExitUsage || !strings.Contains(errOut, "nothing to change") {
		t.Fatalf("scheduled edit with nothing: %d %q", code, errOut)
	}

	// Send one now: it is a message, and gone from the list.
	code, out, errOut = run(t, "scheduled", "send", sm.Id)
	if code != ExitOK || !strings.Contains(out, "Sent "+sm.Id+" now as Anna") || !strings.Contains(out, sm.ThreadId) {
		t.Fatalf("scheduled send: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "read", sm.ThreadId); code != ExitOK || !strings.Contains(out, "Second") || strings.Contains(out, "scheduled for") {
		t.Fatalf("read the sent message: %d\n%s", code, out)
	}
	if code, _, errOut := run(t, "scheduled", "send", sm.Id); code != ExitConflict && code != ExitNotFound {
		t.Fatalf("sending twice: %d %q", code, errOut)
	}

	// Cancel the other: it is gone, and so is its text.
	code, out, errOut = run(t, "scheduled", "cancel", posted)
	if code != ExitOK || !strings.Contains(out, "Cancelled "+posted) {
		t.Fatalf("scheduled cancel: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "scheduled"); code != ExitOK || !strings.Contains(out, "Nothing scheduled") {
		t.Fatalf("scheduled after cancelling: %d %q", code, out)
	}
	if code, _, errOut := run(t, "scheduled", "edit", posted, "Too late"); code != ExitNotFound || !strings.Contains(errOut, "hint:") {
		t.Fatalf("editing a cancelled one: %d %q", code, errOut)
	}
	if code, _, _ := run(t, "scheduled", "cancel", "sch_01h455vb4pex5vsknk084sn02q"); code != ExitNotFound {
		t.Fatalf("cancelling an unknown one: %d", code)
	}
}

func TestScheduleAReplyAndADirectMessageThroughTheCLI(t *testing.T) {
	t.Parallel()
	signedInWithChannel(t)
	person(t, "bob@acme.test", "Bob")

	_, out, _ := run(t, "post", "dev", "Starting")
	thread := threadID.FindString(out)
	code, out, errOut := run(t, "reply", thread, "Check", "on", "the", "PR", "--in", "1d")
	if code != ExitOK || !strings.Contains(out, "Scheduled sch_") || !strings.Contains(out, "(in 1 d) in thread "+thread) {
		t.Fatalf("reply --in: %d %q %q", code, out, errOut)
	}
	code, out, errOut = run(t, "dm", "bob", "Morning!", "--at", "tomorrow 09:00")
	if code != ExitOK || !strings.Contains(out, "Scheduled sch_") || !strings.Contains(out, "to Anna (@anna), Bob (@bob)") {
		t.Fatalf("dm --at: %d %q %q", code, out, errOut)
	}

	code, out, errOut = run(t, "scheduled")
	if code != ExitOK || !strings.Contains(out, "reply in #dev · thread "+thread) || !strings.Contains(out, "new thread in conversation with Anna (@anna), Bob (@bob)") {
		t.Fatalf("scheduled: %d\n%s%s", code, out, errOut)
	}
	items := scheduledList(t)
	if len(items) != 2 {
		t.Fatalf("scheduled list: %+v", items)
	}
	if code, out, _ := run(t, "read", thread); code != ExitOK || strings.Contains(out, "Check on the PR") {
		t.Fatalf("a scheduled reply is in its thread already: %d\n%s", code, out)
	}
}

func TestSendLaterIsRefusedBeforeAnythingIsSent(t *testing.T) {
	t.Parallel()
	signedInWithChannel(t)
	secret := strings.Join([]string{"gh", "p_", strings.Repeat("Zq8Xv2Lm9T", 4)[:36]}, "")
	_, out, _ := run(t, "post", "dev", "Starting")
	thread := threadID.FindString(out)

	for _, tc := range []struct {
		name string
		args []string
		code int
		in   string
	}{
		{"both flags", []string{"post", "dev", "hi", "--at", "15:02", "--in", "2h"}, ExitUsage, "--at and --in don't go together"},
		{"an empty --at is not now", []string{"post", "dev", "hi", "--at", ""}, ExitUsage, "can't read that time"},
		{"a bad time", []string{"reply", thread, "hi", "--at", "whenever"}, ExitUsage, "hint: --at takes"},
		{"a bad delay", []string{"dm", "bob", "hi", "--in", "soon"}, ExitUsage, "hint: --in takes"},
		{"too soon", []string{"post", "dev", "hi", "--in", "10s"}, ExitUsage, "schedule_too_soon"},
		{"too far", []string{"post", "dev", "hi", "--in", "31d"}, ExitUsage, "schedule_too_far"},
		{"a secret", []string{"post", "dev", "token " + secret, "--in", "2h"}, ExitSecretDetected, "secret_detected"},
		{"no such channel", []string{"post", "nope", "hi", "--in", "2h"}, ExitNotFound, "hint:"},
	} {
		code, out, errOut := run(t, tc.args...)
		if code != tc.code || !strings.Contains(errOut, tc.in) || out != "" {
			t.Errorf("%s: %d %q %q; want %d and %q", tc.name, code, out, errOut, tc.code, tc.in)
		}
	}
	if items := scheduledList(t); len(items) != 0 {
		t.Fatalf("a refused message was scheduled: %+v", items)
	}
}

func TestAScheduledReplyDoesNotAnswerAnAsk(t *testing.T) {
	t.Parallel()
	signedInWithChannel(t)
	bob := person(t, "bob@acme.test", "Bob")
	r, err := bob.CreateAskWithResponse(context.Background(), &client.CreateAskParams{IdempotencyKey: "a1"},
		client.CreateAskRequest{Kind: client.CreateAskKindText, Question: "Lunch at noon?", For: []string{"anna"}})
	if err != nil || r.JSON201 == nil {
		t.Fatalf("create ask: %v %s", err, r.Body)
	}
	ask := *r.JSON201

	code, out, errOut := run(t, "reply", ask.ThreadId, "Yes", "--in", "2h")
	if code != ExitUsage || out != "" || !strings.Contains(errOut, "can't answer Bob's question "+ask.Id) || !strings.Contains(errOut, "--no-answer") {
		t.Fatalf("scheduled answer: %d %q %q", code, out, errOut)
	}
	if code, out, errOut := run(t, "reply", ask.ThreadId, "Looking", "--in", "2h", "--no-answer"); code != ExitOK || !strings.Contains(out, "Scheduled sch_") {
		t.Fatalf("scheduled plain reply: %d %q %q", code, out, errOut)
	}
	if code, _, errOut := run(t, "ask", "show", ask.Id, "--json"); code != ExitOK || strings.Contains(errOut, "error") {
		t.Fatalf("ask show: %d %q", code, errOut)
	}
}

func TestAnAgentSchedulesAsItselfAndOnlySeesItsOwn(t *testing.T) {
	t.Parallel()
	signedInWithChannel(t)
	setenv(t, "HUB_TOKEN", mintAgentToken(t))
	code, out, errOut := run(t, "post", "dev", "Agent reminder", "--in", "2h", "--json")
	var sm client.ScheduledMessage
	if code != ExitOK || json.Unmarshal([]byte(out), &sm) != nil || sm.State != client.ScheduledMessageStatePending {
		t.Fatalf("agent post --in: %d %q %q", code, out, errOut)
	}
	if got := scheduledList(t); len(got) != 1 || got[0].Id != sm.Id {
		t.Fatalf("the agent's list: %+v", got)
	}
	// Anna, its owner, has nothing scheduled: it is the agent's message, not hers (ADR-0027).
	setenv(t, "HUB_TOKEN", "")
	if got := scheduledList(t); len(got) != 0 {
		t.Fatalf("the owner sees the agent's scheduled message: %+v", got)
	}
	if code, _, _ := run(t, "scheduled", "cancel", sm.Id); code != ExitNotFound {
		t.Fatalf("cancelling the agent's scheduled message as its owner: %d", code)
	}
}

func TestRenderScheduledShowsFailuresAndTheirReason(t *testing.T) {
	t.Parallel()
	now := clockNow
	items := []client.ScheduledMessage{
		{
			Id: "sch_1", Kind: client.ScheduledMessageKindNewThread, State: client.ScheduledMessageStatePending, ChannelId: "spc_1", ThreadId: "msg_1",
			Body: "Restart the swarm\nnow", SendAt: now.Add(2 * time.Hour),
		},
		{
			Id: "sch_2", Kind: client.ScheduledMessageKindReply, State: client.ScheduledMessageStateFailed, ChannelId: "spc_2", ThreadId: "msg_9",
			Body: "Check the PR", SendAt: now.Add(-time.Hour), Failure: &client.ScheduledMessageFailure{Code: "thread_not_found", Message: "you can no longer see this thread"},
		},
	}
	var b strings.Builder
	if err := renderScheduled(&b, items, map[string]string{"spc_1": "#dev"}, now); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	for _, want := range []string{
		"new thread in #dev", "Restart the swarm …", "(in 2 h)", "reply in spc_2 · thread msg_9", "failed",
		"sch_2 was not posted: you can no longer see this thread (thread_not_found)", "hub scheduled cancel sch_2",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the list lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "Wed 16 Dec 13:00 (") {
		t.Errorf("a failed message shows a countdown:\n%s", out)
	}
}
