package server_test

import (
	"context"
	"slices"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func markThreadRead(t *testing.T, c *client.ClientWithResponses, thread string, upToSeq int64, idemKey string) *client.MarkThreadReadResponse {
	t.Helper()
	resp, err := c.MarkThreadReadWithResponse(context.Background(), thread, &client.MarkThreadReadParams{IdempotencyKey: idemKey},
		client.MarkThreadReadRequest{UpToSeq: upToSeq})
	if err != nil {
		t.Fatalf("mark_thread_read: %v", err)
	}
	return resp
}

func markedRead(t *testing.T, c *client.ClientWithResponses, thread string, upToSeq int64) int {
	t.Helper()
	resp := markThreadRead(t, c, thread, upToSeq, key())
	if resp.JSON200 == nil {
		t.Fatalf("mark_thread_read: %d %s", resp.StatusCode(), resp.Body)
	}
	return resp.JSON200.Completed
}

func TestMarkThreadReadCompletesOnlyYourOwnReadableItemsUpToSeq(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)
	carol, _ := signIn(t, base, "carol@acme.test", "Carol", false)

	createChannel(t, anna, "dev")
	root := post(t, bob, "dev", "Who can review the migration?")
	other := post(t, anna, "dev", "@bob something else, another thread")
	reply(t, anna, root.Id, "first")
	reply(t, anna, root.Id, "@bob/agent second")
	upTo := bootstrapSeq(t, bob) // what Bob has seen when he opens the thread
	reply(t, anna, root.Id, "later")

	open := func(c *client.ClientWithResponses) []string {
		return summary(withoutWakeAsks(inbox(t, c)))
	}
	if got, want := open(bob), []string{"reply:later", "reply:@bob/agent second", "reply:first", "mention:@bob something else, another thread"}; !slices.Equal(got, want) {
		t.Fatalf("bob's inbox before: got %q, want %q", got, want)
	}

	// Only up to the seq, only that thread, and a repeat with the same key gives the same answer without more work.
	idem := key()
	first := markThreadRead(t, bob, root.Id, upTo, idem)
	if first.JSON200 == nil || first.JSON200.Completed != 2 || first.JSON200.Seq == 0 {
		t.Fatalf("mark_thread_read: %d %s", first.StatusCode(), first.Body)
	}
	if again := markThreadRead(t, bob, root.Id, upTo, idem); again.JSON200 == nil || *again.JSON200 != *first.JSON200 {
		t.Fatalf("a retry with the same key answers the same: %s", again.Body)
	}
	if got, want := open(bob), []string{"reply:later", "mention:@bob something else, another thread"}; !slices.Equal(got, want) {
		t.Fatalf("bob's inbox after: got %q, want %q", got, want)
	}
	done := inbox(t, bob, client.InboxItemStateDone)
	if len(done) != 2 {
		t.Fatalf("the two items are done (the existing done event), got %q", summary(done))
	}
	// Nothing more to complete up to that seq; the thread can be named by any message in it.
	if r := markThreadRead(t, bob, root.Id, upTo, "other-key-"+root.Id); r.JSON200 == nil || r.JSON200.Completed != 0 || r.JSON200.Seq != 0 {
		t.Fatalf("a second read completes nothing: %s", r.Body)
	}

	// Only your own items: Bob's agent reading the thread leaves Bob's "later" alone, and Bob leaves his agent's.
	if got := open(bobsAgent); !slices.Equal(got, []string{"mention:@bob/agent second"}) {
		t.Fatalf("bob's agent's inbox: %q", got)
	}
	if n := markedRead(t, bobsAgent, root.Id, bootstrapSeq(t, bob)); n != 1 {
		t.Fatalf("the agent completes its own item, got %d", n)
	}
	if got := open(bob); !slices.Equal(got, []string{"reply:later", "mention:@bob something else, another thread"}) {
		t.Fatalf("an agent token never clears its owner's items: %q", got)
	}
	reply(t, anna, root.Id, "@bob/agent again")
	if n := markedRead(t, bob, root.Id, bootstrapSeq(t, bob)); n != 2 { // "later" and "@bob/agent again"
		t.Fatalf("Bob completes only his own, got %d", n)
	}
	if got := open(bobsAgent); !slices.Equal(got, []string{"mention:@bob/agent again"}) {
		t.Fatalf("a person never clears their agent's items: %q", got)
	}
	// Other threads keep theirs.
	if got := open(bob); !slices.Equal(got, []string{"mention:" + other.Body}) {
		t.Fatalf("another thread's item stays: %q", got)
	}

	// An ask stays: it needs an answer, whatever you have read.
	ask := createAsk(t, annasAgent, client.CreateAskRequest{Kind: client.CreateAskKindApprove, Question: "May I merge #12?", For: []string{"bob"}})
	reply(t, annasAgent, ask.ThreadId, "FYI the checks are green")
	if n := markedRead(t, bob, ask.ThreadId, bootstrapSeq(t, bob)); n != 1 {
		t.Fatalf("only the direct message completes, got %d", n)
	}
	if it := itemOfKind(inbox(t, bob), client.InboxItemKindAsk, ask.MessageId); it == nil {
		t.Fatalf("an ask stays open after the thread is read: %q", summary(inbox(t, bob)))
	}

	// A thread you can't see doesn't exist for you (ADR-0007), nor does an unknown one.
	for _, ref := range []string{ask.ThreadId, "msg_does_not_exist"} {
		if r := markThreadRead(t, carol, ref, bootstrapSeq(t, carol), key()); r.StatusCode() != 404 || r.ApplicationproblemJSONDefault == nil || r.ApplicationproblemJSONDefault.Code != "thread_not_found" {
			t.Fatalf("mark_thread_read of %s as carol: %d %s", ref, r.StatusCode(), r.Body)
		}
	}
}
