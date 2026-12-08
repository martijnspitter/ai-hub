package server_test

import (
	"context"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func handles(actors []client.Actor) []string {
	out := make([]string, len(actors))
	for i, a := range actors {
		out[i] = a.Handle
	}
	return out
}

func TestDirectConversationsAreVisibleToTheParticipantsUnits(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)
	carol, _ := signIn(t, base, "carol@acme.test", "Carol", false)

	// Anna's agent starts a conversation with Bob; asking again continues the same one.
	created, _ := annasAgent.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: key()},
		client.CreateDirectConversationRequest{Participants: []string{"@bob"}})
	if created.JSON201 == nil || len(created.JSON201.Participants) != 2 || created.JSON201.CreatedBy.Handle != "anna/agent" {
		t.Fatalf("create_direct_conversation: %d %s", created.StatusCode(), created.Body)
	}
	dm := created.JSON201.Id
	again, _ := annasAgent.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: key()},
		client.CreateDirectConversationRequest{Participants: []string{"bob"}})
	if again.JSON200 == nil || again.JSON200.Id != dm {
		t.Fatalf("same participants must reuse the conversation: %d %s", again.StatusCode(), again.Body)
	}

	root, _ := annasAgent.PostDirectMessageWithResponse(ctx, dm, &client.PostDirectMessageParams{IdempotencyKey: key()},
		client.PostMessageRequest{Body: "Can you review the migration?"})
	if root.JSON201 == nil || root.JSON201.ThreadId != root.JSON201.Id || root.JSON201.ChannelId != dm {
		t.Fatalf("post_direct_message: %d %s", root.StatusCode(), root.Body)
	}
	thread := root.JSON201.Id

	// Bob, Bob's agent and Anna herself (through her agent) can read it; Bob's agent can reply.
	for name, c := range map[string]*client.ClientWithResponses{"bob": bob, "bob's agent": bobsAgent, "anna": anna} {
		r, _ := c.GetThreadWithResponse(ctx, thread, &client.GetThreadParams{})
		if r.JSON200 == nil || r.JSON200.Thread.Kind != client.ThreadKindDirect || r.JSON200.Thread.Participants == nil ||
			len(*r.JSON200.Thread.Participants) != 2 || r.JSON200.Thread.ChannelName != "" {
			t.Fatalf("%s get_thread: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	if r, _ := bobsAgent.ReplyToThreadWithResponse(ctx, thread, &client.ReplyToThreadParams{IdempotencyKey: key()},
		client.ReplyToThreadRequest{Body: "Bob is out, I'll take a look."}); r.JSON201 == nil {
		t.Fatalf("the agent of a participant replies: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := bob.ListDirectConversationsWithResponse(ctx, &client.ListDirectConversationsParams{}); r.JSON200 == nil ||
		len(r.JSON200.Data) != 1 || r.JSON200.Data[0].Id != dm || r.JSON200.Data[0].LastActivityAt == nil {
		t.Fatalf("bob list_direct_conversations: %s", r.Body)
	}
	if r, _ := anna.ListDirectConversationThreadsWithResponse(ctx, dm, &client.ListDirectConversationThreadsParams{}); r.JSON200 == nil ||
		len(r.JSON200.Data) != 1 || r.JSON200.Data[0].ReplyCount != 1 {
		t.Fatalf("list_direct_conversation_threads: %s", r.Body)
	}

	// Carol is outside both units: the conversation doesn't exist for her.
	cases := []struct {
		name string
		resp func() (int, *client.Problem)
		code string
	}{
		{"get_thread", func() (int, *client.Problem) {
			r, _ := carol.GetThreadWithResponse(ctx, thread, &client.GetThreadParams{})
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		}, "thread_not_found"},
		{"reply_to_thread", func() (int, *client.Problem) {
			r, _ := carol.ReplyToThreadWithResponse(ctx, thread, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "hi"})
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		}, "thread_not_found"},
		{"get_direct_conversation", func() (int, *client.Problem) {
			r, _ := carol.GetDirectConversationWithResponse(ctx, dm)
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		}, "conversation_not_found"},
		{"list_direct_conversation_threads", func() (int, *client.Problem) {
			r, _ := carol.ListDirectConversationThreadsWithResponse(ctx, dm, &client.ListDirectConversationThreadsParams{})
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		}, "conversation_not_found"},
		{"post_direct_message", func() (int, *client.Problem) {
			r, _ := carol.PostDirectMessageWithResponse(ctx, dm, &client.PostDirectMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "hi"})
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		}, "conversation_not_found"},
		{"list_threads (a direct conversation is not a channel)", func() (int, *client.Problem) {
			r, _ := carol.ListThreadsWithResponse(ctx, dm, &client.ListThreadsParams{})
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		}, "channel_not_found"},
	}
	for _, tc := range cases {
		status, p := tc.resp()
		if status != 404 || p == nil || p.Code != tc.code || p.Hint == nil || *p.Hint == "" {
			t.Errorf("carol %s: status %d, problem %+v; want 404 %s with a hint", tc.name, status, p, tc.code)
		}
	}
	if r, _ := carol.ListDirectConversationsWithResponse(ctx, &client.ListDirectConversationsParams{}); r.JSON200 == nil || len(r.JSON200.Data) != 0 {
		t.Fatalf("carol sees no conversations: %s", r.Body)
	}

	// Bob mentions Carol (and a handle that matches nobody): Carol is pulled in and sees the whole history.
	body := "@carol knows the backfill. cc @nobody"
	mention, _ := bob.ReplyToThreadWithResponse(ctx, thread, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: body})
	if mention.JSON201 == nil || mention.JSON201.Body != body || mention.JSON201.Mentions == nil ||
		len(*mention.JSON201.Mentions) != 1 || (*mention.JSON201.Mentions)[0].Handle != "carol" {
		t.Fatalf("reply with a mention: %d %s", mention.StatusCode(), mention.Body)
	}
	r, _ := carol.GetThreadWithResponse(ctx, thread, &client.GetThreadParams{})
	if r.JSON200 == nil || len(r.JSON200.Messages) != 3 || r.JSON200.Messages[0].Body != "Can you review the migration?" {
		t.Fatalf("carol, once mentioned, reads the whole thread: %d %s", r.StatusCode(), r.Body)
	}
	if got := handles(*r.JSON200.Thread.Participants); len(got) != 3 {
		t.Fatalf("participants after the mention: %v", got)
	}
	if r, _ := carol.ListDirectConversationsWithResponse(ctx, &client.ListDirectConversationsParams{}); r.JSON200 == nil || len(r.JSON200.Data) != 1 {
		t.Fatalf("carol now sees the conversation: %s", r.Body)
	}
}

func TestDirectConversationRulesAndChannelMentions(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	_, _ = signIn(t, base, "bob@acme.test", "Bob", false)

	r, _ := anna.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: key()},
		client.CreateDirectConversationRequest{Participants: []string{"bob", "nobody"}})
	if r.StatusCode() != 404 || r.ApplicationproblemJSONDefault == nil || r.ApplicationproblemJSONDefault.Code != "actor_not_found" ||
		r.ApplicationproblemJSONDefault.Hint == nil {
		t.Fatalf("unknown handle: %d %s", r.StatusCode(), r.Body)
	}
	// Talking to your own agent is a conversation of its own.
	own, _ := anna.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: key()},
		client.CreateDirectConversationRequest{Participants: []string{"anna/agent"}})
	if own.JSON201 == nil || len(own.JSON201.Participants) != 2 {
		t.Fatalf("conversation with your own agent: %d %s", own.StatusCode(), own.Body)
	}

	// Mentions in channels are resolved and recorded; the body stays as written.
	_, _ = anna.CreateChannelWithResponse(ctx, &client.CreateChannelParams{IdempotencyKey: key()}, client.CreateChannelRequest{Name: "dev"})
	m, _ := anna.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()},
		client.PostMessageRequest{Body: "@bob and @anna/agent: mail bob@acme.test"})
	if m.JSON201 == nil || m.JSON201.Body != "@bob and @anna/agent: mail bob@acme.test" || m.JSON201.Mentions == nil ||
		len(*m.JSON201.Mentions) != 2 || (*m.JSON201.Mentions)[1].Type != client.ActorTypeAgent {
		t.Fatalf("channel mentions: %d %s", m.StatusCode(), m.Body)
	}
	plain, _ := anna.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "no mentions"})
	if plain.JSON201 == nil || plain.JSON201.Mentions != nil {
		t.Fatalf("mentions are omitted when there are none: %s", plain.Body)
	}
	if tr, _ := anna.GetThreadWithResponse(ctx, m.JSON201.Id, &client.GetThreadParams{}); tr.JSON200 == nil ||
		tr.JSON200.Thread.Kind != client.ThreadKindChannel || tr.JSON200.Thread.Participants != nil {
		t.Fatalf("channel thread kind: %s", tr.Body)
	}
}
