package server_test

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func reply(t *testing.T, c *client.ClientWithResponses, thread, body string) client.Message {
	t.Helper()
	resp, err := c.ReplyToThreadWithResponse(context.Background(), thread, &client.ReplyToThreadParams{IdempotencyKey: key()},
		client.ReplyToThreadRequest{Body: body})
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("reply_to_thread: %v %s", err, resp.Body)
	}
	return *resp.JSON201
}

func inbox(t *testing.T, c *client.ClientWithResponses, states ...client.InboxItemState) []client.InboxItem {
	t.Helper()
	params := &client.ListInboxParams{}
	if len(states) > 0 {
		params.State = &states
	}
	resp, err := c.ListInboxWithResponse(context.Background(), params)
	if err != nil || resp.JSON200 == nil {
		t.Fatalf("list_inbox: %v %s", err, resp.Body)
	}
	return resp.JSON200.Data
}

// summary describes items as "kind:body" (newest first), to compare inboxes at a glance.
func summary(items []client.InboxItem) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = string(it.Kind) + ":" + it.Message.Body
	}
	return out
}

// withoutWakeAsks leaves out the wake asks the hub asks owners as their agents' items arrive (#155).
func withoutWakeAsks(items []client.InboxItem) []client.InboxItem {
	return slices.DeleteFunc(items, func(it client.InboxItem) bool { return it.Ask != nil && it.Ask.Kind == client.AskKindWake })
}

func nextItem(t *testing.T, c *client.ClientWithResponses, params client.NextInboxItemParams) *client.InboxItem {
	t.Helper()
	resp, err := c.NextInboxItemWithResponse(context.Background(), &params)
	if err != nil {
		t.Fatalf("next_inbox_item: %v", err)
	}
	switch resp.StatusCode() {
	case 200:
		return resp.JSON200
	case 204:
		return nil
	}
	t.Fatalf("next_inbox_item: %d %s", resp.StatusCode(), resp.Body)
	return nil
}

func TestInboxCollectsMentionsDirectMessagesAndReplies(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)
	carol, _ := signIn(t, base, "carol@acme.test", "Carol", false)
	registerRunner(t, anna, "anna's laptop") // the hub asks owners about wake-ups only when the agent has a runner (#167)
	registerRunner(t, bob, "bob's laptop")
	from := bootstrapSeq(t, anna)
	annaStream, carolStream := follow(t, anna, from), follow(t, carol, from)

	createChannel(t, anna, "dev")
	// Anna's agent asks Bob; Bob answers without mentioning anyone; Carol chimes in addressing Bob's agent.
	question := post(t, annasAgent, "dev", "@bob can you review the migration?")
	reply(t, bob, question.Id, "Yes, the backfill finished.")
	reply(t, carol, question.Id, "@bob/agent please double-check the indexes.")
	// Anna's agent, in Anna's direct conversation with Bob: every participant but the author is pinged, Anna too.
	dm, _ := anna.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: key()},
		client.CreateDirectConversationRequest{Participants: []string{"bob"}})
	if dm.JSON201 == nil {
		t.Fatalf("create_direct_conversation: %s", dm.Body)
	}
	if r, _ := annasAgent.PostDirectMessageWithResponse(ctx, dm.JSON201.Id, &client.PostDirectMessageParams{IdempotencyKey: key()},
		client.PostMessageRequest{Body: "Anna asks: lunch?"}); r.JSON201 == nil {
		t.Fatalf("post_direct_message: %s", r.Body)
	}

	want := map[string]struct {
		c    *client.ClientWithResponses
		want []string
	}{
		// The asker gets the answers to her question (reply), whether or not they mention her.
		"anna's agent": {annasAgent, []string{"reply:@bob/agent please double-check the indexes.", "reply:Yes, the backfill finished."}},
		// Anna is a participant of the direct conversation her agent wrote in; she isn't pinged for her agent's
		// channel thread (silent participant, ADR-0008).
		"anna": {anna, []string{"dm:Anna asks: lunch?"}},
		"bob": {bob, []string{
			"dm:Anna asks: lunch?", "reply:@bob/agent please double-check the indexes.", "mention:@bob can you review the migration?",
		}},
		// Only the addressed actor: Bob's agent gets Carol's mention, not Anna's question to Bob.
		"bob's agent": {bobsAgent, []string{"mention:@bob/agent please double-check the indexes."}},
		// No items for your own messages.
		"carol": {carol, nil},
	}
	for name, tc := range want {
		items := withoutWakeAsks(inbox(t, tc.c)) // TestTheHubDecidesWakeUpsAsItemsArrive covers them
		if got := summary(items); !slices.Equal(got, tc.want) {
			t.Errorf("%s's inbox: got %q, want %q", name, got, tc.want)
		}
		for _, it := range items {
			if it.State != client.InboxItemStatePending || it.Message.Author.Handle == "" || it.Recipient.Handle == "" ||
				it.ThreadId != it.Message.ThreadId || it.MessageId != it.Message.Id {
				t.Errorf("%s's item is incomplete: %+v", name, it)
			}
		}
	}
	if boot, _ := bob.GetBootstrapWithResponse(ctx, &client.GetBootstrapParams{}); boot.JSON200 == nil || boot.JSON200.InboxPending != 4 { // 3 + the wake ask about Carol's message to his agent
		t.Fatalf("bootstrap inbox_pending for bob: %s", boot.Body)
	}

	// Item events stream to the recipient's unit only: Anna sees her agent's items; Carol sees none.
	created := func(ch <-chan client.Event, stopAt string) (recipients []string) {
		for {
			e := next(t, ch)
			if e.Type == "inbox.item_created" {
				recipients = append(recipients, e.Payload["recipient_id"].(string))
			}
			if e.Type == "message.posted" && e.Payload["body"] == stopAt {
				return recipients
			}
		}
	}
	post(t, anna, "dev", "done for today")
	if got := created(annaStream, "done for today"); len(got) != 5 {
		t.Errorf("anna should see her agent's two items, her own and the wake asks about her agent's being created, got %v", got)
	}
	if got := created(carolStream, "done for today"); len(got) != 0 {
		t.Errorf("carol must not see other people's inbox items, got %v", got)
	}
}

func TestNextInboxItemDeliversEachPendingItemOnce(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)
	createChannel(t, anna, "dev")

	// Bob's agent is offline: the item waits for it, pending.
	first := post(t, anna, "dev", "@bob/agent please rerun CI")
	items := inbox(t, bobsAgent)
	if len(items) != 1 || items[0].State != client.InboxItemStatePending {
		t.Fatalf("the item stays pending until polled: %+v", items)
	}
	it := nextItem(t, bobsAgent, client.NextInboxItemParams{})
	if it == nil || it.Id != items[0].Id || it.State != client.InboxItemStateDelivered || it.Message.Id != first.Id {
		t.Fatalf("next_inbox_item delivers the pending item: %+v", it)
	}
	if it.LeaseExpiresAt == nil || it.LeaseExpiresAt.Sub(it.UpdatedAt).Round(time.Second) != 5*time.Minute {
		t.Fatalf("delivery is a 5-minute lease (#61): %v from %v", it.LeaseExpiresAt, it.UpdatedAt)
	}
	if again := nextItem(t, bobsAgent, client.NextInboxItemParams{}); again != nil {
		t.Fatalf("while its lease lasts, a delivered item is not delivered again: %+v", again)
	}

	// Long-poll: a waiting poller gets the item as soon as it is created.
	got := make(chan *client.InboxItem, 1)
	go func() {
		resp, err := bobsAgent.NextInboxItemWithResponse(ctx, &client.NextInboxItemParams{Wait: ptr(20)})
		if err != nil {
			got <- nil
			return
		}
		got <- resp.JSON200
	}()
	time.Sleep(200 * time.Millisecond)
	start := time.Now()
	second := post(t, anna, "dev", "@bob/agent and the lint job")
	select {
	case it := <-got:
		if it == nil || it.Message.Id != second.Id {
			t.Fatalf("long-poll: %+v", it)
		}
		if time.Since(start) > 5*time.Second {
			t.Fatalf("long-poll took %s; it should wake on commit", time.Since(start))
		}
	case <-time.After(15 * time.Second):
		t.Fatal("long-poll did not return the new item")
	}
	// Nothing arrives: 204 after the wait.
	start = time.Now()
	if it := nextItem(t, bobsAgent, client.NextInboxItemParams{Wait: ptr(1)}); it != nil || time.Since(start) < time.Second {
		t.Fatalf("an empty long-poll waits, then returns 204: %+v after %s", it, time.Since(start))
	}

	// Filters: only matching items are handed out; the others stay pending.
	question := post(t, bob, "dev", "Who owns the deploy script?")
	reply(t, bobsAgent, question.Id, "Looking into it.")
	reply(t, anna, question.Id, "I do.")                           // reply for Bob and his agent
	post(t, anna, "dev", "@bob/agent unrelated: bump the version") // mention for the agent
	if it := nextItem(t, bobsAgent, client.NextInboxItemParams{ThreadId: &question.Id}); it == nil || it.Message.Body != "I do." || it.Kind != client.InboxItemKindReply {
		t.Fatalf("thread filter: %+v", it)
	}
	if it := nextItem(t, bobsAgent, client.NextInboxItemParams{ThreadId: &question.Id}); it != nil {
		t.Fatalf("thread filter, nothing left: %+v", it)
	}
	it = nextItem(t, bobsAgent, client.NextInboxItemParams{Kind: ptr(client.InboxItemKindMention)})
	if it == nil || it.Message.Body != "@bob/agent unrelated: bump the version" {
		t.Fatalf("kind filter: %+v", it)
	}

	// Ack, done and dismiss; done items leave the open inbox. A person can't touch their agent's items.
	if r, _ := bob.AckInboxItemWithResponse(ctx, it.Id, &client.AckInboxItemParams{IdempotencyKey: key()}); r.StatusCode() != 404 ||
		r.ApplicationproblemJSONDefault == nil || r.ApplicationproblemJSONDefault.Code != "inbox_item_not_found" {
		t.Fatalf("bob acking his agent's item: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := bobsAgent.AckInboxItemWithResponse(ctx, it.Id, &client.AckInboxItemParams{IdempotencyKey: key()}); r.JSON200 == nil ||
		r.JSON200.State != client.InboxItemStateAcked || r.JSON200.LeaseExpiresAt != nil {
		t.Fatalf("ack_inbox_item ends the lease: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := bobsAgent.CompleteInboxItemWithResponse(ctx, it.Id, &client.CompleteInboxItemParams{IdempotencyKey: key()}); r.JSON200 == nil || r.JSON200.State != client.InboxItemStateDone {
		t.Fatalf("complete_inbox_item: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := bobsAgent.DismissInboxItemWithResponse(ctx, it.Id, &client.DismissInboxItemParams{IdempotencyKey: key()}); r.JSON200 == nil || r.JSON200.State != client.InboxItemStateDone {
		t.Fatalf("dismissing a done item leaves it done: %d %s", r.StatusCode(), r.Body)
	}
	if slices.ContainsFunc(inbox(t, bobsAgent), func(i client.InboxItem) bool { return i.Id == it.Id }) {
		t.Fatal("done items are not in the open inbox")
	}
	if done := inbox(t, bobsAgent, client.InboxItemStateDone); len(done) != 1 || done[0].Id != it.Id {
		t.Fatalf("list_inbox?state=done: %+v", done)
	}
}

func TestTwoPollersNeverGetTheSameItem(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	createChannel(t, anna, "dev")
	pollers := make([]*client.ClientWithResponses, 4)
	for i := range pollers {
		pollers[i], _ = signIn(t, base, "bob@acme.test", "Bob", true) // one agent, several runners
	}
	const items = 30
	for i := range items {
		post(t, anna, "dev", fmt.Sprintf("@bob/agent task %d", i))
	}

	var (
		mu  sync.Mutex
		got []string
		wg  sync.WaitGroup
	)
	for _, c := range pollers {
		wg.Go(func() {
			for {
				resp, err := c.NextInboxItemWithResponse(context.Background(), &client.NextInboxItemParams{})
				if err != nil || resp.StatusCode() == 204 {
					return
				}
				if resp.JSON200 == nil {
					t.Errorf("next_inbox_item: %d %s", resp.StatusCode(), resp.Body)
					return
				}
				mu.Lock()
				got = append(got, resp.JSON200.Id)
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	deliveries := len(got)
	slices.Sort(got)
	if unique := len(slices.Compact(got)); deliveries != items || unique != items {
		t.Fatalf("want each of %d items delivered exactly once, got %d deliveries of %d items", items, deliveries, unique)
	}
}
