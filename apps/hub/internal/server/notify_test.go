package server_test

import (
	"context"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func setChannelNotify(t *testing.T, c *client.ClientWithResponses, channel string, mode client.SetNotifyRequestMode) *client.SetChannelNotifyResponse {
	t.Helper()
	r, err := c.SetChannelNotifyWithResponse(context.Background(), channel, &client.SetChannelNotifyParams{IdempotencyKey: key()}, client.SetNotifyRequest{Mode: mode})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func setThreadNotify(t *testing.T, c *client.ClientWithResponses, thread string, mode client.SetNotifyRequestMode) *client.SetThreadNotifyResponse {
	t.Helper()
	r, err := c.SetThreadNotifyWithResponse(context.Background(), thread, &client.SetThreadNotifyParams{IdempotencyKey: key()}, client.SetNotifyRequest{Mode: mode})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// kindsFor lists the kinds of the open items for the messages with these bodies.
func kindsFor(t *testing.T, c *client.ClientWithResponses, bodies ...string) map[string]client.InboxItemKind {
	t.Helper()
	out := map[string]client.InboxItemKind{}
	for _, it := range inbox(t, c) {
		for _, b := range bodies {
			if it.Message.Body == b {
				out[b] = it.Kind
			}
		}
	}
	return out
}

// Muting and following decide which inbox items are created (#295), per person, per channel and thread; an ask and a
// mention always get through.
func TestMuteAndFollowDecideWhatReachesTheInbox(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)

	// Bob has posted in Carol's thread in #dev, so replies there reach him.
	thread := w.woke.ThreadId
	reply(t, w.bob, thread, "I think we keep Postgres.")
	reply(t, w.carol, thread, "reply one")
	if got := kindsFor(t, w.bob, "reply one"); got["reply one"] != client.InboxItemKindReply {
		t.Fatalf("normal: a reply reaches Bob: %v", got)
	}

	// Muting #dev: no more replies, but a mention and an ask still arrive. Nobody else's inbox changes.
	if r := setChannelNotify(t, w.bob, "dev", client.SetNotifyRequestModeMuted); r.JSON200 == nil || r.JSON200.Mode != client.NotifyModeMuted || r.JSON200.Kind != client.NotifyKindChannel {
		t.Fatalf("mute #dev: %s", r.Body)
	}
	reply(t, w.carol, thread, "reply two")
	reply(t, w.carol, thread, "@bob are you there?")
	createAsk(t, w.carol, client.CreateAskRequest{Kind: client.CreateAskKindChoice, Question: "Postgres or SQLite?", For: []string{"bob"}, Options: &[]string{"Postgres", "SQLite"}})
	got := kindsFor(t, w.bob, "reply two", "@bob are you there?", "Postgres or SQLite?")
	if _, ok := got["reply two"]; ok || got["@bob are you there?"] != client.InboxItemKindMention || got["Postgres or SQLite?"] != client.InboxItemKindAsk {
		t.Fatalf("muted channel: no reply, but the mention and the ask: %v", got)
	}

	// The views carry the caller's own setting, and only theirs.
	if r, _ := w.bob.GetChannelWithResponse(ctx, "dev"); r.JSON200 == nil || r.JSON200.Notify == nil || *r.JSON200.Notify != client.ChannelNotifyMuted {
		t.Fatalf("bob's view of #dev says muted: %s", r.Body)
	}
	if r, _ := w.carol.GetChannelWithResponse(ctx, "dev"); r.JSON200 == nil || (r.JSON200.Notify != nil && *r.JSON200.Notify != client.ChannelNotifyNormal) {
		t.Fatalf("carol's view of #dev is her own: %s", r.Body)
	}

	// A thread's follow wins over its channel's mute.
	if r := setThreadNotify(t, w.bob, thread, client.SetNotifyRequestModeFollowing); r.JSON200 == nil || r.JSON200.Kind != client.NotifyKindThread {
		t.Fatalf("follow thread: %s", r.Body)
	}
	reply(t, w.carol, thread, "reply three")
	if got := kindsFor(t, w.bob, "reply three"); got["reply three"] != client.InboxItemKindReply {
		t.Fatalf("a followed thread in a muted channel: %v", got)
	}
	if r, _ := w.bob.GetThreadWithResponse(ctx, thread, &client.GetThreadParams{}); r.JSON200 == nil || r.JSON200.Thread.Notify == nil || *r.JSON200.Thread.Notify != client.ThreadNotifyFollowing {
		t.Fatalf("the thread view says following: %s", r.Body)
	}
	if r, _ := w.bob.ListThreadsWithResponse(ctx, "dev", &client.ListThreadsParams{}); r.JSON200 == nil || len(r.JSON200.Data) == 0 {
		t.Fatalf("list threads: %s", r.Body)
	} else {
		for _, th := range r.JSON200.Data {
			if th.Id == thread && (th.Notify == nil || *th.Notify != client.ThreadNotifyFollowing) {
				t.Fatalf("the listed thread says following: %+v", th)
			}
		}
	}

	// Following a channel: every message of threads you never posted in. Back to normal ends it.
	other := w.elsewhere.ThreadId // Bob's own thread in #ops; use Anna, who never posted there
	if r := setChannelNotify(t, w.anna, "ops", client.SetNotifyRequestModeFollowing); r.JSON200 == nil {
		t.Fatalf("follow #ops: %s", r.Body)
	}
	reply(t, w.carol, other, "ops reply")
	if got := kindsFor(t, w.anna, "ops reply"); got["ops reply"] != client.InboxItemKindFollow {
		t.Fatalf("following #ops: %v", got)
	}
	setChannelNotify(t, w.anna, "ops", client.SetNotifyRequestModeNormal)
	reply(t, w.carol, other, "ops reply two")
	if got := kindsFor(t, w.anna, "ops reply two"); len(got) != 0 {
		t.Fatalf("back to normal: %v", got)
	}

	// A bad mode is refused, and setting it again changes nothing.
	if r := setChannelNotify(t, w.anna, "ops", "loud"); r.StatusCode() != 422 && r.StatusCode() != 400 {
		t.Fatalf("an unknown mode: %d %s", r.StatusCode(), r.Body)
	}
	if r := setChannelNotify(t, w.anna, "nowhere", client.SetNotifyRequestModeMuted); r.StatusCode() != 404 {
		t.Fatalf("an unknown channel: %d %s", r.StatusCode(), r.Body)
	}
}

// Settings are private to what you can see: following a thread you can't read is refused like reading it.
func TestFollowingNeedsVisibility(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	if r := setThreadNotify(t, w.carol, w.annaBobRoot.ThreadId, client.SetNotifyRequestModeFollowing); r.StatusCode() != 404 {
		t.Fatalf("carol can't see Anna and Bob's conversation: %d %s", r.StatusCode(), r.Body)
	}
	if r := setThreadNotify(t, w.bob, w.annaBobRoot.ThreadId, client.SetNotifyRequestModeMuted); r.JSON200 == nil {
		t.Fatalf("bob mutes a thread of his own conversation: %s", r.Body)
	}
	reply(t, w.anna, w.annaBobRoot.ThreadId, "second private line")
	if got := kindsFor(t, w.bob, "second private line"); len(got) != 0 {
		t.Fatalf("a muted direct thread: %v", got)
	}
}

// A reply that reopens a closed thread notifies its followers (#287 interplay).
func TestAFollowedClosedThreadReopensForItsFollowers(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	thread := w.elsewhere.ThreadId
	if r := setThreadNotify(t, w.carol, thread, client.SetNotifyRequestModeFollowing); r.JSON200 == nil {
		t.Fatalf("follow: %s", r.Body)
	}
	if r, _ := w.bob.CloseThreadWithResponse(ctx, thread, &client.CloseThreadParams{IdempotencyKey: key()}, client.CloseThreadRequest{}); r.JSON200 == nil {
		t.Fatalf("close: %s", r.Body)
	}
	reply(t, w.anna, thread, "one more thing")
	if got := kindsFor(t, w.carol, "one more thing"); got["one more thing"] != client.InboxItemKindFollow {
		t.Fatalf("the follower hears of the reopening reply: %v", got)
	}
	if r, _ := w.carol.GetThreadWithResponse(ctx, thread, &client.GetThreadParams{}); r.JSON200 == nil || r.JSON200.Thread.State != client.ThreadStateOpen {
		t.Fatalf("it is open again: %s", r.Body)
	}
	// Reading what you follow clears its markers, like any other item.
	if n := markedRead(t, w.carol, thread, 1<<40); n != 1 {
		t.Fatalf("reading the thread completes the follow item: %d", n)
	}
}

// An agent has its own settings, changed only in a turn its owner started (ADR-0027, ADR-0034).
func TestAgentsHaveTheirOwnNotificationSettings(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	thread := w.woke.ThreadId

	talk := w.woken(t)
	if r := setChannelNotify(t, talk, "dev", client.SetNotifyRequestModeMuted); true {
		wantScopeProblem(t, "set_channel_notify with a thread token", r.StatusCode(), r.ApplicationproblemJSONDefault)
	}
	if r := setThreadNotify(t, talk, thread, client.SetNotifyRequestModeMuted); true {
		wantScopeProblem(t, "set_thread_notify with a thread token", r.StatusCode(), r.ApplicationproblemJSONDefault)
	}
	brief := w.sessionToken(t, "brief", thread, "")
	if r := setChannelNotify(t, brief, "dev", client.SetNotifyRequestModeMuted); true {
		wantScopeProblem(t, "set_channel_notify with a brief token", r.StatusCode(), r.ApplicationproblemJSONDefault)
	}
	if r := setThreadNotify(t, brief, thread, client.SetNotifyRequestModeMuted); true {
		wantScopeProblem(t, "set_thread_notify with a brief token", r.StatusCode(), r.ApplicationproblemJSONDefault)
	}

	owners := w.sessionToken(t, "agent", "", "")
	if r := setChannelNotify(t, owners, "dev", client.SetNotifyRequestModeMuted); r.JSON200 == nil {
		t.Fatalf("an owner-turn session mutes for its agent: %s", r.Body)
	}
	// The agent's setting is the agent's: Anna's own view of #dev is untouched, her agent's is muted.
	if r, _ := w.anna.GetChannelWithResponse(context.Background(), "dev"); r.JSON200 == nil || (r.JSON200.Notify != nil && *r.JSON200.Notify != client.ChannelNotifyNormal) {
		t.Fatalf("anna's own setting is untouched: %s", r.Body)
	}
	if r, _ := w.annasAgent.GetChannelWithResponse(context.Background(), "dev"); r.JSON200 == nil || r.JSON200.Notify == nil || *r.JSON200.Notify != client.ChannelNotifyMuted {
		t.Fatalf("the agent's is muted: %s", r.Body)
	}
	// A muted agent still hears a mention.
	reply(t, w.carol, thread, "@anna/agent still there?")
	if got := kindsFor(t, w.annasAgent, "@anna/agent still there?"); got["@anna/agent still there?"] != client.InboxItemKindMention {
		t.Fatalf("a mention reaches a muted agent: %v", got)
	}
	if r := setThreadNotify(t, w.annasAgent, thread, client.SetNotifyRequestModeFollowing); r.JSON200 == nil {
		t.Fatalf("a plain agent token follows: %s", r.Body)
	}
}
