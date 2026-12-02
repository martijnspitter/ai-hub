package cli

import (
	"context"
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/martijnspitter/ai-hub/internal/client"
)

var itemID = regexp.MustCompile(`inb_[0-9a-z]{26}`)

// person signs someone in through the API and returns a client acting as them, for a second party running
// alongside the CLI (which reads its credentials from the environment).
func person(t *testing.T, email, name string) *client.ClientWithResponses {
	t.Helper()
	base := os.Getenv("HUB_SERVER") + "/v1"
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
	t.Setenv("HUB_CONFIG_DIR", t.TempDir())
	t.Setenv("HUB_SERVER", startHub(t))
	t.Setenv("HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	bob := person(t, "bob@acme.test", "Bob")
	if code, _, errOut := run(t, "channels", "create", "dev"); code != ExitOK {
		t.Fatalf("create: %s", errOut)
	}
	t.Setenv("HUB_TOKEN", mintAgentToken(t))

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
			client.PostMessageRequest{Body: "Yes, the backfill finished this morning."})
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
		client.PostMessageRequest{Body: "FYI the indexes are in place too."}); r.JSON201 == nil { // a reply for the agent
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
	if code, out, _ := run(t, "inbox"); code != ExitOK || !strings.Contains(out, "reply · pending") {
		t.Fatalf("the reply --mentions skipped stays pending: %d\n%s", code, out)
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
