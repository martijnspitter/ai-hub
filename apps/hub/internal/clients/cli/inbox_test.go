package cli

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"regexp"
	"strings"
	"testing"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

var itemID = regexp.MustCompile(`inb_[0-9a-z]{26}`)

// person signs someone in through the API and returns a client acting as them, for a second party running
// alongside the CLI (which reads its credentials from the environment).
func person(t *testing.T, email, name string) *client.ClientWithResponses {
	t.Helper()
	base := getenvFor(t)("HUB_SERVER") + "/v1"
	anon, err := client.NewClientWithResponses(base)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := anon.CreateDevTokenWithResponse(context.Background(), client.DevTokenRequest{Email: openapi_types.Email(email), DisplayName: &name})
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("sign in %s: %v", email, err)
	}
	c, err := client.NewClientWithResponses(base, client.WithCredentials(client.Credentials{Token: resp.JSON201.Token}))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// An agent asks a person a question, waits, and continues with the answer (#25).
func TestAgentAsksWaitsAndGetsTheAnswer(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	bob := person(t, "bob@acme.test", "Bob")
	if code, _, errOut := run(t, "channels", "create", "dev"); code != ExitOK {
		t.Fatalf("create: %s", errOut)
	}
	setenv(t, "HUB_TOKEN", mintAgentToken(t))

	code, out, errOut := run(t, "post", "dev", "@bob is the migration safe to run today?")
	if code != ExitOK {
		t.Fatalf("post: %d %s", code, errOut)
	}
	thread := threadID.FindString(out)

	// Bob answers a little later, without mentioning anyone.
	answered := make(chan error, 1)
	go func() {
		time.Sleep(300 * time.Millisecond)
		r, err := bob.ReplyToThreadWithResponse(context.Background(), thread, &client.ReplyToThreadParams{IdempotencyKey: "bob-answer"},
			client.ReplyToThreadRequest{Body: "Yes, the backfill finished this morning."})
		if err == nil && r.JSON201 == nil {
			err = problemError(r.ApplicationproblemJSONDefault, r.StatusCode())
		}
		answered <- err
	}()
	start := time.Now()
	code, out, errOut = run(t, "wait", "--thread", thread, "--timeout", "20s")
	if err := <-answered; err != nil {
		t.Fatalf("bob's reply: %v", err)
	}
	if code != ExitOK || !strings.Contains(out, "Reply in thread "+thread) || !strings.Contains(out, "Bob (@bob)") ||
		!strings.Contains(out, "  Yes, the backfill finished this morning.") || !strings.Contains(out, "hub reply "+thread) {
		t.Fatalf("wait: %d\n%s\n%s", code, out, errOut)
	}
	if time.Since(start) > 10*time.Second {
		t.Fatalf("wait took %s; it should return as soon as the answer arrives", time.Since(start))
	}

	// The answer was acknowledged; it stays in the open inbox until marked done.
	code, out, _ = run(t, "inbox")
	item := itemID.FindString(out)
	if code != ExitOK || item == "" || !strings.Contains(out, "reply · acked") || !strings.Contains(out, "Bob (@bob) in thread "+thread) {
		t.Fatalf("inbox: %d\n%s", code, out)
	}
	if code, out, _ := run(t, "inbox", "done", item); code != ExitOK || out != item+" is done\n" {
		t.Fatalf("inbox done: %d %q", code, out)
	}
	if code, out, _ := run(t, "inbox"); code != ExitOK || !strings.Contains(out, "Inbox zero") {
		t.Fatalf("inbox after done: %d %q", code, out)
	}
	code, out, _ = run(t, "inbox", "--all", "--json")
	var page struct {
		Data []client.InboxItem `json:"data"`
	}
	if code != ExitOK || json.Unmarshal([]byte(out), &page) != nil || len(page.Data) != 1 || page.Data[0].State != client.InboxItemStateDone {
		t.Fatalf("inbox --all --json: %d %q", code, out)
	}

	// --mentions ignores other items (they stay pending) and takes the mention.
	other, _ := bob.PostMessageWithResponse(context.Background(), "dev", &client.PostMessageParams{IdempotencyKey: "bob-other"},
		client.PostMessageRequest{Body: "Unrelated: lunch at noon."})
	if other.JSON201 == nil {
		t.Fatalf("bob post: %s", other.Body)
	}
	if r, _ := bob.ReplyToThreadWithResponse(context.Background(), thread, &client.ReplyToThreadParams{IdempotencyKey: "bob-fyi"},
		client.ReplyToThreadRequest{Body: "FYI the indexes are in place too."}); r.JSON201 == nil { // a reply for the agent
		t.Fatalf("bob reply: %s", r.Body)
	}
	if r, _ := bob.PostMessageWithResponse(context.Background(), "dev", &client.PostMessageParams{IdempotencyKey: "bob-mention"},
		client.PostMessageRequest{Body: "@anna/agent can you also rerun CI?"}); r.JSON201 == nil {
		t.Fatalf("bob mention: %s", r.Body)
	}
	code, out, _ = run(t, "wait", "--mentions", "--timeout", "5s", "--json")
	var got client.InboxItem
	if code != ExitOK || json.Unmarshal([]byte(out), &got) != nil || got.Kind != client.InboxItemKindMention ||
		got.State != client.InboxItemStateAcked || got.Message.Body != "@anna/agent can you also rerun CI?" {
		t.Fatalf("wait --mentions --json: %d %q", code, out)
	}
	code, out, _ = run(t, "inbox")
	skipped := regexp.MustCompile(`(inb_[0-9a-z]{26}) · reply · pending`).FindStringSubmatch(out)
	if code != ExitOK || skipped == nil {
		t.Fatalf("the reply --mentions skipped stays pending: %d\n%s", code, out)
	}
	// hub inbox ack takes it by hand (#61): it is never handed out again.
	if code, out, _ := run(t, "inbox", "ack", skipped[1]); code != ExitOK || out != skipped[1]+" is acked\n" {
		t.Fatalf("inbox ack: %d %q", code, out)
	}
	if code, _, _ := run(t, "wait", "--thread", thread, "--timeout", "1s"); code != ExitTimeout {
		t.Fatalf("an acked item isn't waited for again: %d", code)
	}

	// Nothing else is coming in this thread: wait gives up with its own exit code and a hint.
	code, out, errOut = run(t, "wait", "--thread", other.JSON201.Id, "--timeout", "1s")
	if code != ExitTimeout || out != "" || !strings.Contains(errOut, "nothing arrived within 1s") || !strings.Contains(errOut, "hint:") {
		t.Fatalf("wait timeout: %d %q %q", code, out, errOut)
	}
	if code, _, errOut := run(t, "wait", "--thread", "msg_nope"); code != ExitNotFound {
		t.Fatalf("wait on an unknown thread: %d %q", code, errOut)
	}
}

// hub wait rides out a hub restart: it reconnects with backoff and still gets the answer (#62).
func TestWaitSurvivesAHubRestart(t *testing.T) {
	// Not parallel: the restarted hub takes back the port it had, which a parallel test's hub could have taken meanwhile.
	databaseURL := testpg.Database(t)
	var sniff *sniffListener
	base, stopHub := serveHubWrapped(t, databaseURL, "127.0.0.1:0", func(ln net.Listener) net.Listener {
		sniff = &sniffListener{Listener: ln, needle: []byte("/v1/inbox/next")}
		return sniff
	})
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", base)
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	bob := person(t, "bob@acme.test", "Bob")
	run(t, "channels", "create", "dev")
	setenv(t, "HUB_TOKEN", mintAgentToken(t))
	_, out, _ := run(t, "post", "dev", "@bob is the migration safe to run today?")
	thread := threadID.FindString(out)

	waitOut, waitErr := &syncBuffer{}, &syncBuffer{}
	code := make(chan int, 1)
	go func() {
		code <- runWith(context.Background(), testSystem(t, false), []string{"wait", "--thread", thread, "--timeout", "60s"}, strings.NewReader(""), waitOut, waitErr)
	}()
	// Stop the hub only once wait is long-polling: before that a refused connection fails it at once, by design.
	waitForSniff(t, sniff, waitErr)

	stopHub()
	waitFor(t, waitErr, "lost the connection to "+base)
	waitFor(t, waitErr, "retrying in")
	serveHubAt(t, databaseURL, strings.TrimPrefix(base, "http://"))
	if r, err := bob.ReplyToThreadWithResponse(context.Background(), thread, &client.ReplyToThreadParams{IdempotencyKey: "bob-answer"},
		client.ReplyToThreadRequest{Body: "Yes, after the restart."}); err != nil || r.JSON201 == nil {
		t.Fatalf("bob's reply: %v", err)
	}

	select {
	case c := <-code:
		if c != ExitOK || !strings.Contains(waitOut.String(), "Reply in thread "+thread) || !strings.Contains(waitOut.String(), "  Yes, after the restart.") {
			t.Fatalf("wait: %d\n%s\n%s", c, waitOut.String(), waitErr.String())
		}
	case <-time.After(20 * time.Second):
		t.Fatalf("wait didn't return after the hub came back:\n%s\n%s", waitOut.String(), waitErr.String())
	}
}

// With no hub to reach at all, hub wait fails at once instead of retrying until its timeout.
func TestWaitWithoutAHubFailsAtOnce(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_TOKEN", "not-a-real-token")
	start := time.Now()
	code, _, errOut := run(t, "wait", "--server", "http://127.0.0.1:9", "--timeout", "30s")
	if code != ExitUnavailable || !strings.Contains(errOut, "hint:") || strings.Contains(errOut, "retrying") {
		t.Fatalf("wait: %d %q", code, errOut)
	}
	if time.Since(start) > 5*time.Second {
		t.Fatalf("wait took %s; it should fail at once", time.Since(start))
	}
}

// If the hub is still gone when the timeout ends, hub wait says it can't reach the hub (not that nothing arrived).
func TestWaitWhileTheHubStaysDownEndsUnreachable(t *testing.T) {
	t.Parallel()
	var sniff *sniffListener
	base, stopHub := serveHubWrapped(t, testpg.Database(t), "127.0.0.1:0", func(ln net.Listener) net.Listener {
		sniff = &sniffListener{Listener: ln, needle: []byte("/v1/inbox/next")}
		return sniff
	})
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", base)
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	run(t, "channels", "create", "dev")
	_, out, _ := run(t, "post", "dev", "Anyone around?")
	thread := threadID.FindString(out)

	waitErr := &syncBuffer{}
	code := make(chan int, 1)
	go func() {
		code <- runWith(context.Background(), testSystem(t, false), []string{"wait", "--thread", thread, "--timeout", "3s"}, strings.NewReader(""), io.Discard, waitErr)
	}()
	waitForSniff(t, sniff, waitErr)
	stopHub()

	select {
	case c := <-code:
		if c != ExitUnavailable || !strings.Contains(waitErr.String(), "retrying in") || !strings.Contains(waitErr.String(), "cannot reach hub at "+base) {
			t.Fatalf("wait: %d\n%s", c, waitErr.String())
		}
	case <-time.After(15 * time.Second):
		t.Fatalf("wait didn't end at its timeout:\n%s", waitErr.String())
	}
}

// waitForSniff waits until the hub has received a long-poll: before that, a refused connection fails hub wait at once.
func waitForSniff(t *testing.T, sniff *sniffListener, waitErr *syncBuffer) {
	t.Helper()
	for deadline := time.Now().Add(30 * time.Second); !sniff.seen.Load(); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("wait never started long-polling:\n%s", waitErr.String())
		}
	}
}

// The item that says a scheduled message was not posted (#309) has no message to show: it says why, where it was going and
// what to do, and never prints the stand-in message as if someone had posted it.
func TestInboxRendersAFailedScheduledMessage(t *testing.T) {
	t.Parallel()
	created := time.Date(2026, 12, 2, 9, 0, 15, 0, time.UTC)
	sch := client.ScheduledMessage{
		Id: "sch_1", MessageId: "msg_new", Kind: client.ScheduledMessageKindReply, State: client.ScheduledMessageStateFailed,
		ChannelId: "spc_dev", ThreadId: "msg_root", Body: "Checking on the PR, is CI green yet?",
		Failure: &client.ScheduledMessageFailure{Code: "thread_not_found", Message: "no thread with this id is visible to you"},
	}
	item := client.InboxItem{
		Id: "inb_1", Kind: client.InboxItemKindScheduledMessageFailed, State: client.InboxItemStatePending, ThreadId: "msg_root",
		ChannelId: "spc_dev", CreatedAt: created, ScheduledMessage: &sch,
		Message: client.Message{Author: client.Actor{DisplayName: "Anna", Handle: "anna"}, Body: sch.Body},
	}
	var out strings.Builder
	if err := renderInbox(&out, []client.InboxItem{item}, nil, false); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"inb_1 · scheduled_message_failed · pending", "your scheduled message sch_1 was not posted (thread_not_found): no thread with this id is visible to you",
		"meant for thread msg_root: Checking on the PR", "hub scheduled cancel sch_1",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the item lacks %q:\n%s", want, out.String())
		}
	}
	if strings.Contains(out.String(), "Anna (@anna)") {
		t.Errorf("the stand-in message is printed as a post:\n%s", out.String())
	}
	sch.Kind, sch.Body = client.ScheduledMessageKindNewThread, ""
	out.Reset()
	if err := renderInbox(&out, []client.InboxItem{item}, nil, false); err != nil || !strings.Contains(out.String(), "meant for a new thread in spc_dev (cancelled)") {
		t.Errorf("a cancelled one: %v\n%s", err, out.String())
	}
}
