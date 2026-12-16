package server_test

import (
	"context"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// A scheduled message that can't be posted tells its author through their inbox (#309): an item of kind
// scheduled_message_failed that points at the scheduled message and says why. These tests make the hub late by more than a day,
// the one reason that needs no second person, and a deactivated author.

func failedItems(items []client.InboxItem) []client.InboxItem {
	var out []client.InboxItem
	for _, it := range items {
		if it.Kind == client.InboxItemKindScheduledMessageFailed {
			out = append(out, it)
		}
	}
	return out
}

func TestAScheduledMessageThatIsNotPostedTellsOnlyItsAuthor(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base, clock, _ := startServerWithClock(t)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	createChannel(t, anna, "dev")
	root := post(t, bob, "dev", "Starting on #309")
	at := clock.Now().Add(2 * time.Hour)

	newThread := schedule(t, anna, "dev", "Usage limit is reset: restart the swarm on #309.", at).JSON202
	replyAt, _ := anna.ReplyToThreadWithResponse(ctx, root.Id, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "Is CI green yet?", SendAt: &at})
	reply := replyAt.JSON202
	if newThread == nil || reply == nil {
		t.Fatalf("scheduling: %s %s", replyAt.Body, "")
	}
	if got := failedItems(inbox(t, anna)); len(got) != 0 {
		t.Fatalf("an item before anything failed: %+v", got)
	}

	// The hub was down for more than a day: neither is posted, and Anna is told, once each.
	clock.advance(27 * time.Hour)
	if n := postDue(t, base); n != 0 {
		t.Fatalf("posted %d messages that were a day late", n)
	}
	if n := postDue(t, base); n != 0 {
		t.Fatalf("posted %d on the second run", n)
	}
	items := failedItems(inbox(t, anna))
	if len(items) != 2 {
		t.Fatalf("anna's items: %+v", inbox(t, anna))
	}
	byScheduled := map[string]client.InboxItem{}
	for _, it := range items {
		if it.ScheduledMessage == nil {
			t.Fatalf("an item without its scheduled message: %+v", it)
		}
		byScheduled[it.ScheduledMessage.Id] = it
	}
	it, ok := byScheduled[newThread.Id]
	sm := it.ScheduledMessage
	if !ok || it.State != client.InboxItemStatePending || it.Recipient.Handle != "anna" ||
		sm.State != client.ScheduledMessageStateFailed || sm.Failure == nil || sm.Failure.Code != "schedule_overdue" ||
		sm.Body != "Usage limit is reset: restart the swarm on #309." || sm.Kind != client.ScheduledMessageKindNewThread ||
		it.ChannelId != sm.ChannelId || it.ThreadId != sm.ThreadId || it.MessageId != sm.MessageId {
		t.Fatalf("the item of the new thread: %+v", it)
	}
	// Clients that don't know the kind still get a message to draw: by Anna, with the text, and never posted.
	if it.Message.Author.Handle != "anna" || it.Message.Body != sm.Body || it.Message.Id != sm.MessageId {
		t.Fatalf("the stand-in message: %+v", it.Message)
	}
	if r := byScheduled[reply.Id]; r.ThreadId != root.Id || r.ScheduledMessage.Kind != client.ScheduledMessageKindReply {
		t.Fatalf("the item of the reply: %+v", r)
	}
	if m, _ := bob.GetMessageWithResponse(ctx, newThread.MessageId); m.JSON200 != nil {
		t.Fatalf("the failed message was posted: %s", m.Body)
	}

	// Only the author: not their agent, not another person.
	if got := inbox(t, annasAgent); len(failedItems(got)) != 0 {
		t.Fatalf("anna's agent was told: %+v", got)
	}
	if got := inbox(t, bob); len(failedItems(got)) != 0 {
		t.Fatalf("bob was told: %+v", got)
	}
	if got, _ := bob.ListScheduledMessagesWithResponse(ctx, &client.ListScheduledMessagesParams{}); got.JSON200 == nil || len(got.JSON200.Data) != 0 {
		t.Fatalf("bob lists anna's: %s", got.Body)
	}

	// Cancelling the scheduled message resolves its item; the other stays.
	if r, _ := anna.CancelScheduledMessageWithResponse(ctx, newThread.Id); r.JSON200 == nil {
		t.Fatalf("cancel_scheduled_message: %d %s", r.StatusCode(), r.Body)
	}
	if open := failedItems(inbox(t, anna)); len(open) != 1 || open[0].ScheduledMessage.Id != reply.Id {
		t.Fatalf("open items after the cancel: %+v", open)
	}
	done := failedItems(inbox(t, anna, client.InboxItemStateDone))
	if len(done) != 1 || done[0].Id != it.Id || done[0].ScheduledMessage.State != client.ScheduledMessageStateCancelled || done[0].ScheduledMessage.Body != "" {
		t.Fatalf("done items after the cancel: %+v", done)
	}
	// Marking one done by hand works like for any item.
	if r, _ := anna.CompleteInboxItemWithResponse(ctx, byScheduled[reply.Id].Id, &client.CompleteInboxItemParams{IdempotencyKey: key()}); r.JSON200 == nil || r.JSON200.State != client.InboxItemStateDone {
		t.Fatalf("complete_inbox_item: %d %s", r.StatusCode(), r.Body)
	}
}

// An agent that scheduled a message is told in its own inbox, but the notice has no message to wake it for: the hub asks
// nobody and next_inbox_item (the daemon's) doesn't hand it out, unless asked for it by kind.
func TestAnAgentIsToldItsScheduledMessageFailedWithoutAWake(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base, clock, _ := startServerWithClock(t)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	createChannel(t, anna, "dev")
	registerRunner(t, anna, "anna's laptop")

	s := schedule(t, annasAgent, "dev", "Checking on the PR.", clock.Now().Add(time.Hour)).JSON202
	if s == nil {
		t.Fatal("the agent could not schedule")
	}
	clock.advance(25*time.Hour + time.Minute)
	postDue(t, base)

	items := failedItems(inbox(t, annasAgent))
	if len(items) != 1 || items[0].ScheduledMessage == nil || items[0].ScheduledMessage.Id != s.Id || items[0].Recipient.Handle != "anna/agent" {
		t.Fatalf("the agent's items: %+v", items)
	}
	if items[0].Wake != nil {
		t.Fatalf("the hub decided a wake for it: %+v", items[0].Wake)
	}
	if got := failedItems(inbox(t, anna)); len(got) != 0 {
		t.Fatalf("the owner was told about their agent's message: %+v", got)
	}
	for _, it := range inbox(t, anna) {
		if it.Ask != nil {
			t.Fatalf("anna was asked something: %+v", it)
		}
	}
	if it := nextItem(t, annasAgent, client.NextInboxItemParams{}); it != nil {
		t.Fatalf("next_inbox_item handed the agent %+v", it)
	}
	kind := client.InboxItemKindScheduledMessageFailed
	if it := nextItem(t, annasAgent, client.NextInboxItemParams{Kind: &kind}); it == nil || it.ScheduledMessage == nil || it.ScheduledMessage.Id != s.Id {
		t.Fatalf("next_inbox_item by kind: %+v", it)
	}
	_ = ctx
}

// A deactivated author gets no item: nobody is left to tell.
func TestADeactivatedAuthorGetsNoItemForAFailedScheduledMessage(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base, clock, databaseURL := startServerWithClock(t)
	pool := openPool(t, databaseURL)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	createChannel(t, anna, "dev")
	s := schedule(t, bob, "dev", "Morning!", clock.Now().Add(time.Hour)).JSON202
	if s == nil {
		t.Fatal("bob could not schedule")
	}
	if r, _ := anna.DeactivateUserWithResponse(ctx, "bob", &client.DeactivateUserParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("deactivate_user: %d %s", r.StatusCode(), r.Body)
	}
	clock.advance(2 * time.Hour)
	if n := postDue(t, base); n != 0 {
		t.Fatalf("posted %d as a deactivated person", n)
	}
	var failed, items int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM scheduled_messages WHERE id = $1 AND state = 'failed' AND failure_code = 'scheduled_author_inactive'`, s.Id).Scan(&failed); err != nil || failed != 1 {
		t.Fatalf("the scheduled message did not fail: %d %v", failed, err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM inbox_items WHERE kind = 'scheduled_message_failed'`).Scan(&items); err != nil || items != 0 {
		t.Fatalf("items for a deactivated author: %d %v", items, err)
	}
	if got := inbox(t, anna); len(failedItems(got)) != 0 {
		t.Fatalf("anna was told about bob's: %+v", got)
	}
}
