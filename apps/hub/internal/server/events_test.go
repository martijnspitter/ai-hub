package server_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// follow streams events after seq into a channel until the test ends.
func follow(t *testing.T, c *client.ClientWithResponses, after int64) <-chan client.Event {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	events := make(chan client.Event, 100)
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = client.FollowEvents(ctx, c.ClientInterface, after, func(e client.Event) error {
			events <- e
			return nil
		})
	}()
	t.Cleanup(func() { cancel(); <-done })
	return events
}

func next[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for the next event")
		var zero T
		return zero
	}
}

func bootstrapSeq(t *testing.T, c *client.ClientWithResponses) int64 {
	t.Helper()
	boot, err := c.GetBootstrapWithResponse(context.Background(), &client.GetBootstrapParams{})
	if err != nil || boot.JSON200 == nil {
		t.Fatalf("get_bootstrap: %v %s", err, boot.Body)
	}
	return boot.JSON200.Seq
}

func post(t *testing.T, c *client.ClientWithResponses, channel, body string) client.Message {
	t.Helper()
	resp, err := c.PostMessageWithResponse(context.Background(), channel, &client.PostMessageParams{IdempotencyKey: key()},
		client.PostMessageRequest{Body: body})
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("post_message: %v %s", err, resp.Body)
	}
	return *resp.JSON201
}

func createChannel(t *testing.T, c *client.ClientWithResponses, name string) client.Channel {
	t.Helper()
	resp, err := c.CreateChannelWithResponse(context.Background(), &client.CreateChannelParams{IdempotencyKey: key()},
		client.CreateChannelRequest{Name: name})
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("create_channel: %v %s", err, resp.Body)
	}
	return *resp.JSON201
}

func TestBootstrapThenTwoClientsSeeEachOthersMessagesLive(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	dev := createChannel(t, anna, "dev")
	createChannel(t, bob, "random")

	// Bootstrap: who I am (as I act now), the channels I'm in, and the seq to stream from.
	boot, _ := annasAgent.GetBootstrapWithResponse(ctx, &client.GetBootstrapParams{})
	if boot.JSON200 == nil || boot.JSON200.Me.ActingAs.Handle != "anna/agent" || boot.JSON200.Me.User.Handle != "anna" ||
		len(boot.JSON200.Channels) != 0 || boot.JSON200.Seq == 0 {
		t.Fatalf("bootstrap as agent: %d %s", boot.StatusCode(), boot.Body)
	}
	if joined, _ := annasAgent.JoinChannelWithResponse(ctx, "dev", &client.JoinChannelParams{IdempotencyKey: key()}); joined.JSON200 == nil {
		t.Fatalf("join: %s", joined.Body)
	}
	annaBoot, _ := anna.GetBootstrapWithResponse(ctx, &client.GetBootstrapParams{})
	if annaBoot.JSON200 == nil || len(annaBoot.JSON200.Channels) != 1 || annaBoot.JSON200.Channels[0].Id != dev.Id ||
		!annaBoot.JSON200.Channels[0].IsMember || annaBoot.JSON200.Channels[0].MemberCount != 2 || annaBoot.JSON200.Seq <= boot.JSON200.Seq {
		t.Fatalf("bootstrap: %s", annaBoot.Body)
	}

	annasStream := follow(t, anna, annaBoot.JSON200.Seq)
	bobsStream := follow(t, bob, bootstrapSeq(t, bob))

	root := post(t, annasAgent, "dev", "Starting on #9.")
	e := next(t, bobsStream)
	if e.Type != "message.posted" || e.Seq <= annaBoot.JSON200.Seq || e.Actor.Handle != "anna/agent" || e.Via == nil ||
		*e.Via.Harness != "claude-code" || e.Subject != "thread:"+root.Id || e.Payload["body"] != "Starting on #9." ||
		e.Payload["space_id"] != dev.Id || e.OccurredAt.Location() != time.UTC || !strings.HasPrefix(e.Id, "evt_") {
		t.Fatalf("bob's stream got %+v", e)
	}

	// Bob replies (and so joins): Anna sees her agent's post, then Bob joining and replying, in seq order.
	reply, _ := bob.ReplyToThreadWithResponse(ctx, root.Id, &client.ReplyToThreadParams{IdempotencyKey: key()},
		client.ReplyToThreadRequest{Body: "I'll review."})
	if reply.JSON201 == nil {
		t.Fatalf("reply: %s", reply.Body)
	}
	var types []string
	last := annaBoot.JSON200.Seq
	for range 3 {
		e := next(t, annasStream)
		if e.Seq <= last {
			t.Fatalf("seq went from %d to %d", last, e.Seq)
		}
		last = e.Seq
		types = append(types, e.Type+" by "+e.Actor.Handle)
	}
	want := "message.posted by anna/agent, space.member_joined by bob, message.posted by bob"
	if got := strings.Join(types, ", "); got != want {
		t.Fatalf("anna's stream: %s, want %s", got, want)
	}
}

// sseFrame is one event as it appears on the wire.
type sseFrame struct {
	id, event string
	data      client.Event
}

// openStream calls GET /v1/events directly, to check the wire format and Last-Event-ID resume.
func openStream(t *testing.T, ctx context.Context, base, token, query, lastEventID string) (*http.Response, <-chan sseFrame) {
	t.Helper()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/events"+query, http.NoBody)
	req.Header.Set("Authorization", "Bearer "+token)
	if lastEventID != "" {
		req.Header.Set("Last-Event-ID", lastEventID)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("GET /v1/events: %d %s", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	frames := make(chan sseFrame, 100)
	go func() {
		defer close(frames)
		var f sseFrame
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			field, value, _ := strings.Cut(scanner.Text(), ": ")
			switch field {
			case "id":
				f.id = value
			case "event":
				f.event = value
			case "data":
				if err := json.Unmarshal([]byte(value), &f.data); err != nil {
					t.Errorf("data is not an Event: %v", err)
					return
				}
			case "":
				if f.id != "" {
					frames <- f
				}
				f = sseFrame{}
			}
		}
	}()
	return resp, frames
}

func devToken(t *testing.T, base, email, name string) string {
	t.Helper()
	resp, err := api(t, base, client.Credentials{}).CreateDevTokenWithResponse(context.Background(),
		client.DevTokenRequest{Email: openapi_types.Email(email), DisplayName: ptr(name)})
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("sign in %s: %v", email, err)
	}
	return resp.JSON201.Token
}

func TestStreamResumesWithoutGapsOrDuplicates(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	token := devToken(t, base, "anna@acme.test", "Anna")
	anna := api(t, base, client.Credentials{Token: token})
	createChannel(t, anna, "dev")
	start := bootstrapSeq(t, anna)

	var posted []string
	for _, body := range []string{"one", "two", "three"} {
		posted = append(posted, post(t, anna, "dev", body).Id)
	}

	// Read two events, then drop the connection.
	streamCtx, disconnect := context.WithCancel(ctx)
	resp, frames := openStream(t, streamCtx, base, token, "?after="+strconv.FormatInt(start, 10), "")
	var got []string
	var lastSeen string
	for range 2 {
		f := next(t, frames)
		if f.event != "message.posted" || f.event != f.data.Type || f.id != strconv.FormatInt(f.data.Seq, 10) {
			t.Fatalf("frame: id %q event %q data %+v", f.id, f.event, f.data)
		}
		got = append(got, f.data.Payload["message_id"].(string))
		lastSeen = f.id
	}
	disconnect()
	_ = resp.Body.Close()

	// More happens while we're away.
	for _, body := range []string{"four", "five"} {
		posted = append(posted, post(t, anna, "dev", body).Id)
	}

	// Reconnect like EventSource does: the original URL plus Last-Event-ID, which wins over after.
	resp, frames = openStream(t, ctx, base, token, "?after=0", lastSeen)
	defer func() { _ = resp.Body.Close() }()
	for range 3 {
		got = append(got, next(t, frames).data.Payload["message_id"].(string))
	}
	posted = append(posted, post(t, anna, "dev", "six").Id)
	got = append(got, next(t, frames).data.Payload["message_id"].(string))

	if strings.Join(got, ",") != strings.Join(posted, ",") {
		t.Fatalf("received %v, want exactly %v", got, posted)
	}
}

// privateNoted is an event outside the org scope, like a direct conversation's (ADR-0007).
type privateNoted struct {
	Note string `json:"note"`
}

func (privateNoted) EventType() string { return "test.private_noted" }

func TestStreamOnlyDeliversOrgEventsWithoutAVisibilityHook(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	base, _ := startServerOn(t, true, databaseURL)
	anna, me := signIn(t, base, "anna@acme.test", "Anna", false)
	createChannel(t, anna, "dev")
	stream := follow(t, anna, bootstrapSeq(t, anna))

	pool, err := db.Open(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	_, err = eventstore.Execute(ctx, eventstore.New(pool, eventstore.Options{}), eventstore.Command{ActorID: me.User.Id, Operation: "test"},
		func(context.Context, pgx.Tx) (eventstore.Decision[string], error) {
			return eventstore.Decision[string]{Events: []eventstore.NewEvent{
				{Subject: "space:spc_private", Scope: "space:spc_private", Data: privateNoted{Note: "not for the stream"}},
			}}, nil
		})
	if err != nil {
		t.Fatal(err)
	}
	post(t, anna, "dev", "for everyone")

	if e := next(t, stream); e.Type != "message.posted" || e.Payload["body"] != "for everyone" {
		t.Fatalf("expected only the org event, got %s %v", e.Type, e.Payload)
	}
}

func TestStreamRejectsBadRequests(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)

	err := client.FollowEvents(ctx, api(t, base, client.Credentials{}).ClientInterface, 0, func(client.Event) error { return nil })
	var problem *client.ProblemError
	if !errors.As(err, &problem) || problem.Status != http.StatusUnauthorized || problem.Problem == nil || problem.Problem.Code != "unauthenticated" {
		t.Fatalf("unauthenticated stream: %v", err)
	}

	token := devToken(t, base, "anna@acme.test", "Anna")
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/events", http.NoBody)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Last-Event-ID", "yesterday")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var p client.Problem
	_ = json.NewDecoder(resp.Body).Decode(&p)
	if resp.StatusCode != http.StatusUnprocessableEntity || p.Code != "invalid_last_event_id" || p.Hint == nil {
		t.Fatalf("bad Last-Event-ID: %d %+v", resp.StatusCode, p)
	}
}

func TestOpenStreamsDoNotHoldUpShutdown(t *testing.T) {
	t.Parallel()
	base, stop := startServerOn(t, true, testpg.Database(t))
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	opened, ended := make(chan struct{}), make(chan error, 1)
	var once sync.Once
	go func() {
		ended <- client.FollowEvents(context.Background(), anna.ClientInterface, 0, func(client.Event) error {
			once.Do(func() { close(opened) }) // Anna signing up is the first event
			return nil
		})
	}()
	next(t, opened)

	begin := time.Now()
	stop()
	if took := time.Since(begin); took > 5*time.Second {
		t.Fatalf("shutdown took %s with a stream open", took)
	}
	if err := next(t, ended); !errors.Is(err, client.ErrStreamEnded) {
		t.Fatalf("stream ended with %v, want ErrStreamEnded", err)
	}
}

// Direct conversations stream only to their participants' units (ADR-0005, ADR-0007), through the visibility hook.
func TestDirectConversationEventsStreamOnlyToParticipantUnits(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)
	carol, _ := signIn(t, base, "carol@acme.test", "Carol", false)

	from := bootstrapSeq(t, anna)
	bobStream, agentStream, carolStream := follow(t, bob, from), follow(t, bobsAgent, from), follow(t, carol, from)

	created, _ := anna.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: key()},
		client.CreateDirectConversationRequest{Participants: []string{"bob"}})
	if created.JSON201 == nil {
		t.Fatalf("create_direct_conversation: %s", created.Body)
	}
	dm, _ := anna.PostDirectMessageWithResponse(ctx, created.JSON201.Id, &client.PostDirectMessageParams{IdempotencyKey: key()},
		client.PostMessageRequest{Body: "private: can you review?"})
	if dm.JSON201 == nil {
		t.Fatalf("post_direct_message: %s", dm.Body)
	}
	// A channel message afterwards: everyone sees it, so Carol's stream proves she got nothing before it.
	createChannel(t, anna, "dev")
	post(t, anna, "dev", "public: hello")

	firstMessage := func(ch <-chan client.Event) string {
		for {
			e := next(t, ch)
			if e.Type == "message.posted" {
				body, _ := e.Payload["body"].(string)
				return body
			}
		}
	}
	for name, ch := range map[string]<-chan client.Event{"bob": bobStream, "bob's agent": agentStream} {
		if got := firstMessage(ch); got != "private: can you review?" {
			t.Fatalf("%s should receive the direct message first, got %q", name, got)
		}
	}
	if got := firstMessage(carolStream); got != "public: hello" {
		t.Fatalf("carol is outside the conversation and must not receive it; first message was %q", got)
	}
}
