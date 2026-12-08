package server_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

type threadRead struct {
	Thread       client.Thread
	Messages     []client.Message
	NextCursor   *string
	Skipped      *int
	SkippedAfter *string
}

func readThread(t *testing.T, c *client.ClientWithResponses, id string, p client.GetThreadParams) threadRead {
	t.Helper()
	r, err := c.GetThreadWithResponse(context.Background(), id, &p)
	if err != nil || r.JSON200 == nil {
		t.Fatalf("get_thread %+v: %v %d %s", p, err, r.StatusCode(), r.Body)
	}
	j := r.JSON200
	return threadRead{j.Thread, j.Messages, j.NextCursor, j.Skipped, j.SkippedAfter}
}

func bodies(ms []client.Message) []string {
	out := make([]string, len(ms))
	for i, m := range ms {
		out[i] = m.Body
	}
	return out
}

func TestAThreadIsReadFromTheTailOrSinceTheActorsLastReplyOrAck(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	createChannel(t, anna, "dev")
	limit := 200

	// A thread of 100 messages (the root and 99 replies) the agent never posted in.
	root := post(t, bob, "dev", "root")
	for i := 1; i <= 99; i++ {
		reply(t, bob, root.Id, fmt.Sprintf("r%d", i))
	}
	all := readThread(t, annasAgent, root.Id, client.GetThreadParams{Limit: &limit})
	if len(all.Messages) != 100 {
		t.Fatalf("plain read: %d messages", len(all.Messages))
	}

	// tail: the root and the last n, how many lie between, and the cursor that reads the gap.
	tail := 30
	got := readThread(t, annasAgent, root.Id, client.GetThreadParams{Tail: &tail})
	if len(got.Messages) != 31 || got.Messages[0].Id != root.Id || got.Messages[1].Body != "r70" || got.Messages[30].Body != "r99" {
		t.Fatalf("tail 30: %v", bodies(got.Messages))
	}
	if got.Skipped == nil || *got.Skipped != 69 || got.SkippedAfter == nil || got.NextCursor != nil {
		t.Fatalf("tail 30 skipped: %+v", got)
	}
	gap := 3
	page := readThread(t, annasAgent, root.Id, client.GetThreadParams{After: got.SkippedAfter, Limit: &gap})
	if bodies(page.Messages)[0] != "r1" {
		t.Fatalf("the gap starts at r1: %v", bodies(page.Messages))
	}
	big := 200
	whole := readThread(t, annasAgent, root.Id, client.GetThreadParams{Tail: &big})
	if len(whole.Messages) != 100 || whole.Skipped != nil {
		t.Fatalf("tail past the thread's size: %d, skipped %v", len(whole.Messages), whole.Skipped)
	}

	// since=me in a thread the agent never posted in: every reply after the root (the root is thread.root).
	me := client.GetThreadParamsSince("me")
	got = readThread(t, annasAgent, root.Id, client.GetThreadParams{Since: &me, Limit: &limit})
	if len(got.Messages) != 99 || got.Messages[0].Body != "r1" || got.Thread.Root.Id != root.Id {
		t.Fatalf("since=me, never posted: %d %v", len(got.Messages), bodies(got.Messages)[:2])
	}

	// The agent replies in the middle; Anna (its owner, a different actor) replying later does not count.
	reply(t, annasAgent, root.Id, "agent was here")
	for i := 100; i <= 109; i++ {
		reply(t, bob, root.Id, fmt.Sprintf("r%d", i))
	}
	reply(t, anna, root.Id, "anna later")
	got = readThread(t, annasAgent, root.Id, client.GetThreadParams{Since: &me})
	if len(got.Messages) != 11 || got.Messages[0].Body != "r100" || got.Messages[10].Body != "anna later" {
		t.Fatalf("since=me after the agent's reply: %v", bodies(got.Messages))
	}
	// The same read as Bob: his last reply was r109, so only what came after.
	got = readThread(t, bob, root.Id, client.GetThreadParams{Since: &me})
	if len(got.Messages) != 1 || got.Messages[0].Body != "anna later" {
		t.Fatalf("since=me for Bob: %v", bodies(got.Messages))
	}
	// since and tail together: the last two of what is new, and the gap's cursor.
	two := 2
	got = readThread(t, annasAgent, root.Id, client.GetThreadParams{Since: &me, Tail: &two})
	if len(got.Messages) != 2 || got.Messages[0].Body != "r109" || got.Skipped == nil || *got.Skipped != 9 {
		t.Fatalf("since=me with tail 2: %v %v", bodies(got.Messages), got.Skipped)
	}
	rest := readThread(t, annasAgent, root.Id, client.GetThreadParams{After: got.SkippedAfter, Limit: &limit})
	if len(rest.Messages) != 11 || rest.Messages[0].Body != "r100" {
		t.Fatalf("the gap after since=me: %v", bodies(rest.Messages))
	}

	// An ack without a reply moves "me" too: the agent is mentioned in the middle, acks it, never replies.
	t2 := post(t, bob, "dev", "second")
	reply(t, bob, t2.Id, "s1")
	mention := reply(t, bob, t2.Id, "@anna/agent look at this")
	reply(t, bob, t2.Id, "s3")
	item := nextItem(t, annasAgent, client.NextInboxItemParams{ThreadId: &t2.Id})
	if item == nil || item.MessageId != mention.Id {
		t.Fatalf("the agent's inbox item for the mention: %+v", item)
	}
	if r, _ := annasAgent.AckInboxItemWithResponse(ctx, item.Id, &client.AckInboxItemParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("ack: %s", r.Body)
	}
	got = readThread(t, annasAgent, t2.Id, client.GetThreadParams{Since: &me})
	if len(got.Messages) != 1 || got.Messages[0].Body != "s3" {
		t.Fatalf("since=me after an ack: %v", bodies(got.Messages))
	}
}

func TestCatchUpReadsKeepTheVisibilityOfAPlainRead(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	carol, _ := signIn(t, base, "carol@acme.test", "Carol", false)
	conv, _ := anna.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: key()},
		client.CreateDirectConversationRequest{Participants: []string{"bob"}})
	if conv.JSON201 == nil {
		t.Fatalf("create_direct_conversation: %s", conv.Body)
	}
	dm, _ := anna.PostDirectMessageWithResponse(ctx, conv.JSON201.Id, &client.PostDirectMessageParams{IdempotencyKey: key()},
		client.PostMessageRequest{Body: "private"})
	if dm.JSON201 == nil {
		t.Fatalf("post_direct_message: %s", dm.Body)
	}
	me, tail := client.GetThreadParamsSince("me"), 5
	for _, p := range []client.GetThreadParams{{}, {Since: &me}, {Tail: &tail}} {
		r, _ := carol.GetThreadWithResponse(ctx, dm.JSON201.ThreadId, &p)
		if r.StatusCode() != 404 {
			t.Fatalf("Carol reads Anna and Bob's conversation with %+v: %d %s", p, r.StatusCode(), r.Body)
		}
		if r, _ := bob.GetThreadWithResponse(ctx, dm.JSON201.ThreadId, &p); r.JSON200 == nil {
			t.Fatalf("Bob reads it with %+v: %d", p, r.StatusCode())
		}
	}
}
