package server_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	messagingdomain "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// signIn creates a dev user and returns a client acting as them, or with an agent token they issued, as their agent.
func signIn(t *testing.T, base, email, name string, asAgent bool) (*client.ClientWithResponses, client.Me) {
	t.Helper()
	resp, err := api(t, base, client.Credentials{}).CreateDevTokenWithResponse(context.Background(),
		client.DevTokenRequest{Email: openapi_types.Email(email), DisplayName: ptr(name)})
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("sign in %s: %v %s", email, err, resp.Body)
	}
	creds := client.Credentials{Token: resp.JSON201.Token}
	if asAgent {
		creds = client.Credentials{Token: agentToken(t, base, resp.JSON201.Token), Harness: "claude-code", Label: "#13 agent CLI"}
	}
	return api(t, base, creds), resp.JSON201.Me
}

// agentToken issues an agent token with the person token (create_agent_token).
func agentToken(t *testing.T, base, personToken string) string {
	t.Helper()
	resp, err := api(t, base, client.Credentials{Token: personToken}).CreateAgentTokenWithResponse(context.Background(),
		client.CreateAgentTokenRequest{Name: ptr("test agent")})
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("create_agent_token: %v %s", err, resp.Body)
	}
	return resp.JSON201.Token
}

var keys atomic.Int64

func key() string { return fmt.Sprintf("key-%d", keys.Add(1)) }

func TestTwoPeopleCoordinateInAChannel(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, annaMe := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)

	created, _ := anna.CreateChannelWithResponse(ctx, &client.CreateChannelParams{IdempotencyKey: key()},
		client.CreateChannelRequest{Name: " #Dev ", Topic: ptr("Building the hub with the hub")})
	if created.JSON201 == nil || created.JSON201.Name != "dev" || !created.JSON201.IsMember || created.JSON201.CreatedBy.Handle != "anna" {
		t.Fatalf("create_channel: %d %s", created.StatusCode(), created.Body)
	}

	// Anna's agent starts a thread (by channel name); Bob replies and so joins.
	root, _ := annasAgent.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()},
		client.PostMessageRequest{Body: "Starting on #13 (agent CLI)."})
	if root.JSON201 == nil || root.JSON201.ThreadId != root.JSON201.Id || root.JSON201.Author.Type != client.ActorTypeAgent ||
		root.JSON201.Author.Handle != "anna/agent" || root.JSON201.Via == nil || *root.JSON201.Via.Harness != "claude-code" {
		t.Fatalf("post_message as agent: %d %s", root.StatusCode(), root.Body)
	}
	reply, _ := bob.ReplyToThreadWithResponse(ctx, root.JSON201.Id, &client.ReplyToThreadParams{IdempotencyKey: key()},
		client.ReplyToThreadRequest{Body: "Nice, I'll review."})
	if reply.JSON201 == nil || reply.JSON201.ThreadId != root.JSON201.Id || reply.JSON201.Author.Handle != "bob" {
		t.Fatalf("reply: %d %s", reply.StatusCode(), reply.Body)
	}
	// Replying to a reply lands in the same thread.
	nested, _ := annasAgent.ReplyToThreadWithResponse(ctx, reply.JSON201.Id, &client.ReplyToThreadParams{IdempotencyKey: key()},
		client.ReplyToThreadRequest{Body: "PR is up."})
	if nested.JSON201 == nil || nested.JSON201.ThreadId != root.JSON201.Id {
		t.Fatalf("reply to a reply: %s", nested.Body)
	}

	// Bob reads the channel: one thread, two replies; then the whole thread in order.
	threads, _ := bob.ListThreadsWithResponse(ctx, "dev", &client.ListThreadsParams{})
	if threads.JSON200 == nil || len(threads.JSON200.Data) != 1 || threads.JSON200.Data[0].ReplyCount != 2 || threads.JSON200.Data[0].ChannelName != "dev" {
		t.Fatalf("list_threads: %s", threads.Body)
	}
	thread, _ := bob.GetThreadWithResponse(ctx, root.JSON201.Id, &client.GetThreadParams{})
	if thread.JSON200 != nil && thread.JSON200.Messages[0].CreatedAt.Location() != time.UTC {
		t.Fatalf("timestamps must be UTC, got %v", thread.JSON200.Messages[0].CreatedAt)
	}
	if thread.JSON200 == nil || len(thread.JSON200.Messages) != 3 || thread.JSON200.Messages[0].Id != root.JSON201.Id ||
		thread.JSON200.Messages[1].Body != "Nice, I'll review." || thread.JSON200.Thread.Root.Body != "Starting on #13 (agent CLI)." {
		t.Fatalf("get_thread: %s", thread.Body)
	}

	ch, _ := bob.GetChannelWithResponse(ctx, created.JSON201.Id)
	if ch.JSON200 == nil || ch.JSON200.MemberCount != 3 || !ch.JSON200.IsMember || ch.JSON200.LastActivityAt == nil {
		t.Fatalf("get_channel: members anna, anna/agent, bob expected: %s", ch.Body)
	}
	_ = annaMe
}

func TestMessagingRulesAndRetries(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)

	k := key()
	for range 2 { // a retry with the same Idempotency-Key creates nothing new
		r, _ := anna.CreateChannelWithResponse(ctx, &client.CreateChannelParams{IdempotencyKey: k}, client.CreateChannelRequest{Name: "dev"})
		if r.JSON201 == nil {
			t.Fatalf("create (retry): %d %s", r.StatusCode(), r.Body)
		}
	}
	dup, _ := bob.CreateChannelWithResponse(ctx, &client.CreateChannelParams{IdempotencyKey: key()}, client.CreateChannelRequest{Name: "DEV"})
	if dup.StatusCode() != 409 || dup.ApplicationproblemJSONDefault.Code != "channel_name_taken" {
		t.Fatalf("duplicate name: %d %s", dup.StatusCode(), dup.Body)
	}

	pk := key()
	first, _ := anna.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: pk}, client.PostMessageRequest{Body: "once"})
	again, _ := anna.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: pk}, client.PostMessageRequest{Body: "once"})
	if first.JSON201 == nil || again.JSON201 == nil || first.JSON201.Id != again.JSON201.Id {
		t.Fatalf("retried post must return the same message: %s / %s", first.Body, again.Body)
	}

	cases := []struct {
		name   string
		resp   func() (int, *client.Problem)
		status int
		code   string
	}{
		{"unknown channel", func() (int, *client.Problem) {
			r, _ := anna.PostMessageWithResponse(ctx, "nope", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "x"})
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		}, 404, "channel_not_found"},
		{"empty body", func() (int, *client.Problem) {
			r, _ := anna.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "   "})
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		}, 422, "empty_message"},
		{"secret in body", func() (int, *client.Problem) {
			body := "use " + strings.Join([]string{"gh", "p_", strings.Repeat("Zq8Xv2Lm9T", 4)[:36]}, "")
			r, _ := anna.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: body})
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		}, 422, "secret_detected"},
		{"unknown thread", func() (int, *client.Problem) {
			r, _ := anna.ReplyToThreadWithResponse(ctx, "msg_01h455vb4pex5vsknk084sn02q", &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "x"})
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		}, 404, "thread_not_found"},
		{"bad cursor", func() (int, *client.Problem) {
			r, _ := anna.ListThreadsWithResponse(ctx, "dev", &client.ListThreadsParams{After: ptr("not-a-cursor")})
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		}, 422, "invalid_cursor"},
	}
	for _, tc := range cases {
		status, p := tc.resp()
		if status != tc.status || p == nil || p.Code != tc.code || p.Hint == nil {
			t.Errorf("%s: status %d, problem %+v; want %d %s with a hint", tc.name, status, p, tc.status, tc.code)
		}
	}

	// Leaving keeps the channel readable; leaving twice is a no-op.
	for range 2 {
		r, _ := anna.LeaveChannelWithResponse(ctx, "dev", &client.LeaveChannelParams{IdempotencyKey: key()})
		if r.JSON200 == nil || r.JSON200.IsMember {
			t.Fatalf("leave: %s", r.Body)
		}
	}
	if r, _ := anna.ListThreadsWithResponse(ctx, "dev", &client.ListThreadsParams{}); r.JSON200 == nil || len(r.JSON200.Data) != 1 {
		t.Fatalf("channel should stay readable after leaving: %s", r.Body)
	}
}

// TestALongMessageGoesAllTheWay covers #885: a message of the most characters it may hold, all different words of multi-byte
// characters (the worst case for the search index), is posted, streamed, read, found and edited; one more character is refused.
func TestALongMessageGoesAllTheWay(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	createChannel(t, anna, "dev")
	live := follow(t, anna, bootstrapSeq(t, anna))

	var b strings.Builder
	for i := 0; b.Len() < 4*messagingdomain.MaxBody; i++ {
		fmt.Fprintf(&b, "é%d漢%d ", i, i*7919)
	}
	body := string([]rune(b.String())[:messagingdomain.MaxBody-7]) + " needle"

	root := post(t, anna, "dev", body)
	if root.Body != body {
		t.Fatalf("post_message returned %d bytes, want %d", len(root.Body), len(body))
	}
	if e := next(t, live); e.Type != "message.posted" || e.Payload["body"] != body {
		t.Fatal("the stream carries another body")
	}
	read, _ := anna.GetThreadWithResponse(ctx, root.Id, &client.GetThreadParams{})
	if read.JSON200 == nil || read.JSON200.Messages[0].Body != body {
		t.Fatalf("get_thread: %d", read.StatusCode())
	}
	found, _ := anna.SearchWithResponse(ctx, &client.SearchParams{Q: "needle"})
	if found.JSON200 == nil || len(found.JSON200.Data) != 1 {
		t.Fatalf("search: %s", found.Body)
	}

	over := body + "s"
	refused, _ := anna.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: over})
	wantProblem(t, "one character more", http.StatusUnprocessableEntity, "message_too_long", refused, refused.ApplicationproblemJSONDefault)
	edit := editMessage(anna, root.Id, `"1"`, client.EditMessageRequest{Body: &over})
	wantProblem(t, "an edit to one character more", http.StatusUnprocessableEntity, "message_too_long", edit, edit.ApplicationproblemJSONDefault)
	last := strings.TrimSuffix(body, "needle") + "thread"
	if edit = editMessage(anna, root.Id, `"1"`, client.EditMessageRequest{Body: &last}); edit.JSON200 == nil || edit.JSON200.Body != last {
		t.Fatalf("edit_message: %d", edit.StatusCode())
	}
}

func TestThreadsArePagedByLatestActivity(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	_, _ = anna.CreateChannelWithResponse(ctx, &client.CreateChannelParams{IdempotencyKey: key()}, client.CreateChannelRequest{Name: "dev"})
	var ids []string
	for i := range 3 {
		r, _ := anna.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: fmt.Sprintf("thread %d", i)})
		ids = append(ids, r.JSON201.Id)
	}
	// Activity in the oldest thread moves it to the top.
	_, _ = anna.ReplyToThreadWithResponse(ctx, ids[0], &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "bump"})

	var got []string
	var after *string
	for {
		r, _ := anna.ListThreadsWithResponse(ctx, "dev", &client.ListThreadsParams{After: after, Limit: ptr(2)})
		for _, th := range r.JSON200.Data {
			got = append(got, th.Id)
		}
		if r.JSON200.NextCursor == nil {
			break
		}
		after = r.JSON200.NextCursor
	}
	want := []string{ids[0], ids[2], ids[1]}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("thread order = %v, want %v", got, want)
	}
}

func TestThreadsOfMyUnitOverHTTP(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	_, _ = anna.CreateChannelWithResponse(ctx, &client.CreateChannelParams{IdempotencyKey: key()}, client.CreateChannelRequest{Name: "dev"})
	mine, _ := anna.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "Anna's"})
	theirs, _ := bob.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "Bob's"})
	_, _ = anna.ReplyToThreadWithResponse(ctx, theirs.JSON201.Id, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "me too"})
	_, _ = bob.ReplyToThreadWithResponse(ctx, mine.JSON201.Id, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "Bob's later reply"})

	me := client.ListThreadsParticipantMe
	r, _ := anna.ListThreadsWithResponse(ctx, "dev", &client.ListThreadsParams{Participant: &me, Limit: ptr(1)})
	if r.JSON200 == nil || len(r.JSON200.Data) != 1 || r.JSON200.Data[0].Id != theirs.JSON201.Id || r.JSON200.NextCursor == nil {
		t.Fatalf("anna's newest own activity is in Bob's thread, with a next page: %s", r.Body)
	}
	r, _ = anna.ListThreadsWithResponse(ctx, "dev", &client.ListThreadsParams{Participant: &me, After: r.JSON200.NextCursor, Limit: ptr(1)})
	if r.JSON200 == nil || len(r.JSON200.Data) != 1 || r.JSON200.Data[0].Id != mine.JSON201.Id || r.JSON200.NextCursor != nil {
		t.Fatalf("page two is her own thread: %s", r.Body)
	}
}
