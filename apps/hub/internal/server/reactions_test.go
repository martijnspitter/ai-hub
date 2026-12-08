package server_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func react(c *client.ClientWithResponses, message string, emoji client.ReactionEmoji) *client.AddReactionResponse {
	r, _ := c.AddReactionWithResponse(context.Background(), message, &client.AddReactionParams{IdempotencyKey: key()}, client.AddReactionJSONRequestBody{Emoji: emoji})
	return r
}

func unreact(c *client.ClientWithResponses, message, emoji string) *client.RemoveReactionResponse {
	r, _ := c.RemoveReactionWithResponse(context.Background(), message, emoji, &client.RemoveReactionParams{IdempotencyKey: key()})
	return r
}

// reactionsOf is "emoji:handle,handle" per reaction, in the order the message shows them.
func reactionsOf(m client.Message) []string {
	var out []string
	if m.Reactions == nil {
		return nil
	}
	for _, r := range *m.Reactions {
		s := string(r.Emoji)
		for i, a := range r.Actors {
			if i == 0 {
				s += ":"
			} else {
				s += ","
			}
			s += a.Handle
		}
		if r.Count != len(r.Actors) {
			s += "!count"
		}
		out = append(out, s)
	}
	return out
}

func wantReactions(t *testing.T, what string, m *client.Message, want ...string) {
	t.Helper()
	if m == nil {
		t.Fatalf("%s: no message", what)
	}
	got := reactionsOf(*m)
	if len(got) != len(want) {
		t.Fatalf("%s: reactions %v, want %v", what, got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("%s: reactions %v, want %v", what, got, want)
		}
	}
}

// TestReactionsAreAddedShownAndTakenBack covers #300's basics: a small fixed set, idempotent add and remove, counts
// and who on every message view, and the events on the stream.
func TestReactionsAreAddedShownAndTakenBack(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	live := follow(t, w.bob, bootstrapSeq(t, w.bob))
	msg := w.woke

	r := react(w.bob, msg.Id, client.ReactionEmojiEyes)
	wantReactions(t, "bob reacts 👀", r.JSON200, "👀:bob")
	// Again: nothing changes.
	wantReactions(t, "bob reacts 👀 again", react(w.bob, msg.Id, client.ReactionEmojiEyes).JSON200, "👀:bob")
	wantReactions(t, "anna reacts 👀", react(w.anna, msg.Id, client.ReactionEmojiEyes).JSON200, "👀:bob,anna")
	wantReactions(t, "anna reacts 👍", react(w.anna, msg.Id, client.ReactionEmojiThumbsUp).JSON200, "👀:bob,anna", "👍:anna")
	// ❤ without its variation selector is the same heart.
	wantReactions(t, "❤ without selector", react(w.carol, msg.Id, client.ReactionEmoji("❤")).JSON200, "👀:bob,anna", "👍:anna", "❤️:carol")

	// The stream carried each change once, to a reader of the channel.
	added := 0
	for added < 4 {
		e := next(t, live)
		if e.Type == "reaction.added" {
			if e.Payload["message_id"] != msg.Id {
				t.Fatalf("reaction.added: %+v", e)
			}
			added++
		}
	}

	// Every view of the message has them: get_message, get_thread.
	got, _ := w.carol.GetMessageWithResponse(ctx, msg.Id)
	wantReactions(t, "get_message", got.JSON200, "👀:bob,anna", "👍:anna", "❤️:carol")
	if got.JSON200.Reactions != nil && (*got.JSON200.Reactions)[0].Count != 2 {
		t.Fatalf("count: %+v", (*got.JSON200.Reactions)[0])
	}
	thread, _ := w.carol.GetThreadWithResponse(ctx, msg.ThreadId, &client.GetThreadParams{})
	wantReactions(t, "get_thread", &thread.JSON200.Thread.Root, "👀:bob,anna", "👍:anna", "❤️:carol")

	// Taking back: only your own, idempotent.
	wantReactions(t, "bob removes 👀", unreact(w.bob, msg.Id, "👀").JSON200, "👀:anna", "👍:anna", "❤️:carol")
	wantReactions(t, "bob removes 👀 again", unreact(w.bob, msg.Id, "👀").JSON200, "👀:anna", "👍:anna", "❤️:carol")
	wantReactions(t, "bob removes a 🎉 he never gave", unreact(w.bob, msg.Id, "🎉").JSON200, "👀:anna", "👍:anna", "❤️:carol")
	for _, emoji := range []string{"👍", "👀"} {
		unreact(w.anna, msg.Id, emoji)
	}
	got, _ = w.carol.GetMessageWithResponse(ctx, msg.Id)
	wantReactions(t, "after removing", got.JSON200, "❤️:carol")
	unreact(w.carol, msg.Id, "❤️")
	got, _ = w.carol.GetMessageWithResponse(ctx, msg.Id)
	if got.JSON200.Reactions != nil {
		t.Fatalf("no reactions left must omit the field: %s", got.Body)
	}
}

func TestOnlyTheFixedSetCanBeReactedWith(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	for _, emoji := range []string{"😀", "thumbsup", ""} {
		r := react(w.bob, w.woke.Id, client.ReactionEmoji(emoji))
		if r.StatusCode() != http.StatusUnprocessableEntity || r.ApplicationproblemJSONDefault.Code != "reaction_not_allowed" || r.ApplicationproblemJSONDefault.Hint == nil {
			t.Fatalf("react with %q: %d %s", emoji, r.StatusCode(), r.Body)
		}
	}
	if r := unreact(w.bob, w.woke.Id, "😀"); r.StatusCode() != http.StatusUnprocessableEntity {
		t.Fatalf("remove 😀: %d %s", r.StatusCode(), r.Body)
	}
	if r := react(w.bob, "msg_nonexistent", client.ReactionEmojiEyes); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("react to nothing: %d %s", r.StatusCode(), r.Body)
	}
}

// TestReactionsNeverWakeAnyoneOrReachAnInbox: a reaction is no message: nobody's inbox gets an item for it (so no
// wake), whoever reacted and whoever wrote the message, and it isn't a reply for the loop guard.
func TestReactionsNeverWakeAnyoneOrReachAnInbox(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	annasOwn := post(t, w.anna, "dev", "Status: I'm on the migration.")
	agentsOwn := reply(t, w.annasAgent, w.woke.ThreadId, "We decided to go with the shadow table.")
	before := map[string]int{
		"anna": len(inbox(t, w.anna)), "agent": len(inbox(t, w.annasAgent)), "bob": len(inbox(t, w.bob)), "carol": len(inbox(t, w.carol)),
	}
	threads, _ := w.anna.GetThreadWithResponse(ctx, w.woke.ThreadId, &client.GetThreadParams{})
	messages := len(threads.JSON200.Messages)

	for _, emoji := range []client.ReactionEmoji{client.ReactionEmojiThumbsUp, client.ReactionEmojiCheck, client.ReactionEmojiEyes, client.ReactionEmojiHeart, client.ReactionEmojiTada} {
		for _, target := range []string{annasOwn.Id, agentsOwn.Id, w.woke.Id} {
			for _, who := range []*client.ClientWithResponses{w.bob, w.carol, w.anna, w.annasAgent} {
				if r := react(who, target, emoji); r.JSON200 == nil {
					t.Fatalf("react %s: %d %s", emoji, r.StatusCode(), r.Body)
				}
			}
		}
	}
	after := map[string]int{
		"anna": len(inbox(t, w.anna)), "agent": len(inbox(t, w.annasAgent)), "bob": len(inbox(t, w.bob)), "carol": len(inbox(t, w.carol)),
	}
	for who, n := range before {
		if after[who] != n {
			t.Fatalf("%s's inbox changed by reactions: %d → %d", who, n, after[who])
		}
	}
	threads, _ = w.anna.GetThreadWithResponse(ctx, w.woke.ThreadId, &client.GetThreadParams{})
	if len(threads.JSON200.Messages) != messages || threads.JSON200.Thread.ReplyCount != len(threads.JSON200.Messages)-1 {
		t.Fatalf("reactions changed the thread: %s", threads.Body)
	}
	// The agent's reaction is no reply: the hop of the thread's next agent answer is what it was without it.
	next := reply(t, w.annasAgent, w.woke.ThreadId, "One more thing.")
	if next.Hop == nil || *next.Hop > 2 {
		t.Fatalf("a reaction counted for the loop guard: hop %v", next.Hop)
	}
}

// TestAQuestionMarkOnAnAgentsMessageTellsItsOwner: the one reaction that reaches an inbox, and only the agent's owner's.
func TestAQuestionMarkOnAnAgentsMessageTellsItsOwner(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	agentsMsg := reply(t, w.annasAgent, w.woke.ThreadId, "I merged it.")
	annaBefore, agentBefore := len(inbox(t, w.anna)), len(inbox(t, w.annasAgent))
	live := follow(t, w.anna, bootstrapSeq(t, w.anna))

	// Anna reacting ❓ to her own agent's message tells nobody; neither does the agent to itself.
	react(w.anna, agentsMsg.Id, client.ReactionEmojiQuestion)
	react(w.annasAgent, agentsMsg.Id, client.ReactionEmojiQuestion)
	if n := len(inbox(t, w.anna)); n != annaBefore {
		t.Fatalf("anna's own ❓ made %d items", n-annaBefore)
	}
	unreact(w.anna, agentsMsg.Id, "❓")
	unreact(w.annasAgent, agentsMsg.Id, "❓")

	// Bob's does, and Carol's after it joins the same item.
	wantReactions(t, "bob ❓", react(w.bob, agentsMsg.Id, client.ReactionEmojiQuestion).JSON200, "❓:bob")
	react(w.carol, agentsMsg.Id, client.ReactionEmojiQuestion)
	items := inbox(t, w.anna)
	if len(items) != annaBefore+1 {
		t.Fatalf("anna's inbox after ❓: %v", summary(items))
	}
	var item *client.InboxItem
	for i := range items {
		if items[i].Kind == client.InboxItemKindConfused {
			item = &items[i]
		}
	}
	if item == nil || item.MessageId != agentsMsg.Id || item.ThreadId != w.woke.ThreadId || item.Recipient.Id != w.annaMe.User.Id ||
		item.State != client.InboxItemStatePending || item.Wake != nil {
		t.Fatalf("the confused item: %+v", item)
	}
	wantReactions(t, "the item's message", &item.Message, "❓:bob,carol")
	if n := len(inbox(t, w.annasAgent)); n != agentBefore {
		t.Fatalf("the agent's inbox got an item for a reaction: %d → %d", agentBefore, n)
	}
	// Only the owner's own stream carries the item; it went through the stream as inbox.item_created.
	created := 0
	for created < 1 {
		if e := next(t, live); e.Type == "inbox.item_created" && e.Payload["kind"] == "confused" {
			created++
		}
	}
	// Removing the ❓ leaves the item (the owner decides); marking the thread read completes it.
	unreact(w.bob, agentsMsg.Id, "❓")
	if inboxKinds(inbox(t, w.anna))[client.InboxItemKindConfused] != 1 {
		t.Fatalf("removing a ❓ must leave the item")
	}
	if r := markThreadRead(t, w.anna, w.woke.ThreadId, bootstrapSeq(t, w.anna), key()); r.StatusCode() != http.StatusOK {
		t.Fatalf("mark_thread_read: %d %s", r.StatusCode(), r.Body)
	}
	if inboxKinds(inbox(t, w.anna))[client.InboxItemKindConfused] != 0 {
		t.Fatalf("reading the thread must complete the confused item")
	}
	// A ❓ on a person's message, or on a message of an agent that is nobody's personal agent, makes no item.
	annaBefore = len(inbox(t, w.anna))
	react(w.bob, w.woke.Id, client.ReactionEmojiQuestion)
	react(w.bob, w.elsewhere.Id, client.ReactionEmojiQuestion)
	if n := len(inbox(t, w.anna)); n != annaBefore {
		t.Fatalf("a ❓ on a person's message made an item for anna")
	}
	if n := len(inbox(t, w.carol)); n != 0 && inboxKinds(inbox(t, w.carol))[client.InboxItemKindConfused] > 0 {
		t.Fatalf("a ❓ on a person's message made an item for its author")
	}
}

func inboxKinds(items []client.InboxItem) map[client.InboxItemKind]int {
	out := map[client.InboxItemKind]int{}
	for _, it := range items {
		out[it.Kind]++
	}
	return out
}

// TestReactionsFollowTheMessage: a message in a direct conversation can't be reacted to by people who can't see it,
// and deleting a message drops its reactions and takes the ability away.
func TestReactionsFollowTheMessage(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)

	// Anna ↔ Bob's conversation: Carol sees nothing there.
	if r := react(w.carol, w.annaBobRoot.Id, client.ReactionEmojiEyes); r.StatusCode() != http.StatusNotFound || r.ApplicationproblemJSONDefault.Code != "thread_not_found" {
		t.Fatalf("carol reacting in a conversation she isn't in: %d %s", r.StatusCode(), r.Body)
	}
	if r := unreact(w.carol, w.annaBobRoot.Id, "👀"); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("carol removing there: %d %s", r.StatusCode(), r.Body)
	}
	wantReactions(t, "bob in his conversation", react(w.bob, w.annaBobRoot.Id, client.ReactionEmojiThumbsUp).JSON200, "👍:bob")
	got, _ := w.carol.GetMessageWithResponse(ctx, w.annaBobRoot.Id)
	if got.StatusCode() != http.StatusNotFound {
		t.Fatalf("carol reads the conversation's message: %d", got.StatusCode())
	}

	// Deleting drops reactions; reacting afterwards is refused, removing is nothing.
	mine := post(t, w.bob, "dev", "oops, wrong channel")
	react(w.carol, mine.Id, client.ReactionEmojiEyes)
	react(w.anna, mine.Id, client.ReactionEmojiQuestion)
	if d, _ := w.bob.DeleteMessageWithResponse(ctx, mine.Id, &client.DeleteMessageParams{IdempotencyKey: key()}); d.JSON200 == nil || d.JSON200.Reactions != nil {
		t.Fatalf("delete_message: %s", d.Body)
	}
	if r := react(w.carol, mine.Id, client.ReactionEmojiEyes); r.StatusCode() != http.StatusConflict || r.ApplicationproblemJSONDefault.Code != "message_deleted" {
		t.Fatalf("react to a deleted message: %d %s", r.StatusCode(), r.Body)
	}
	if r := unreact(w.carol, mine.Id, "👀"); r.JSON200 == nil || r.JSON200.Reactions != nil {
		t.Fatalf("remove from a deleted message: %d %s", r.StatusCode(), r.Body)
	}
	pool := openPool(t, w.databaseURL)
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM message_reactions WHERE message_id = $1`, mine.Id).Scan(&n); err != nil || n != 0 {
		t.Fatalf("reactions left in the read model: %d %v", n, err)
	}
}

// TestSessionTokensReactOnlyInTheirOwnThreads (ADR-0034): a reaction is a write.
func TestSessionTokensReactOnlyInTheirOwnThreads(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	session := w.woken(t)

	wantReactions(t, "own thread", react(session, w.woke.Id, client.ReactionEmojiEyes).JSON200, "👀:anna/agent")
	if r := unreact(session, w.woke.Id, "👀"); r.JSON200 == nil {
		t.Fatalf("remove in own thread: %d %s", r.StatusCode(), r.Body)
	}
	for name, id := range map[string]string{"another channel": w.elsewhere.Id, "a direct conversation": w.carolDMRoot.Id, "the owner's other direct": w.annaBobRoot.Id} {
		r := react(session, id, client.ReactionEmojiEyes)
		wantScopeProblem(t, "add_reaction in "+name, r.StatusCode(), r.ApplicationproblemJSONDefault)
		u := unreact(session, id, "👀")
		wantScopeProblem(t, "remove_reaction in "+name, u.StatusCode(), u.ApplicationproblemJSONDefault)
	}
	// A brief token reaches only its own thread too.
	brief := w.sessionToken(t, "brief", w.elsewhere.ThreadId, "")
	if r := react(brief, w.woke.Id, client.ReactionEmojiEyes); r.StatusCode() != http.StatusForbidden {
		t.Fatalf("a brief token reacting outside its thread: %d %s", r.StatusCode(), r.Body)
	}
	if r := react(brief, w.elsewhere.Id, client.ReactionEmojiEyes); r.JSON200 == nil {
		t.Fatalf("a brief token reacting in its thread: %d %s", r.StatusCode(), r.Body)
	}
}
