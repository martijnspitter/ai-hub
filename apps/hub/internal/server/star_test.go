package server_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func setChannelStar(t *testing.T, c *client.ClientWithResponses, channel string, starred bool) *client.SetChannelStarResponse {
	t.Helper()
	r, err := c.SetChannelStarWithResponse(context.Background(), channel, &client.SetChannelStarParams{IdempotencyKey: key()}, client.SetStarRequest{Starred: starred})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func setDirectStar(t *testing.T, c *client.ClientWithResponses, id string, starred bool) *client.SetDirectConversationStarResponse {
	t.Helper()
	r, err := c.SetDirectConversationStarWithResponse(context.Background(), id, &client.SetDirectConversationStarParams{IdempotencyKey: key()}, client.SetStarRequest{Starred: starred})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func isStarred(s *bool) bool { return s != nil && *s }

// A person's stars are their own (#654): set, read back in every view, unset, and nobody else's views change.
func TestStarringAChannelIsThePersonsOwn(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)

	if r, _ := w.bob.JoinChannelWithResponse(ctx, "dev", &client.JoinChannelParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("join: %s", r.Body)
	}
	if r := setChannelStar(t, w.bob, "dev", true); r.JSON200 == nil || !isStarred(r.JSON200.Starred) {
		t.Fatalf("star #dev: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := w.bob.GetChannelWithResponse(ctx, "dev"); r.JSON200 == nil || !isStarred(r.JSON200.Starred) {
		t.Fatalf("get_channel says starred: %s", r.Body)
	}
	if r, _ := w.bob.ListChannelsWithResponse(ctx, &client.ListChannelsParams{}); r.JSON200 == nil {
		t.Fatalf("list_channels: %s", r.Body)
	} else {
		for _, c := range r.JSON200.Data {
			if want := c.Name == "dev"; isStarred(c.Starred) != want {
				t.Fatalf("list_channels: #%s starred=%v", c.Name, c.Starred)
			}
		}
	}
	if r, _ := w.bob.GetBootstrapWithResponse(ctx, &client.GetBootstrapParams{}); r.JSON200 == nil {
		t.Fatalf("get_bootstrap: %s", r.Body)
	} else {
		var saw bool
		for _, c := range r.JSON200.Channels {
			if c.Name == "dev" {
				saw = true
				if !isStarred(c.Starred) {
					t.Fatalf("bootstrap: #dev not starred: %+v", c)
				}
			}
		}
		if !saw {
			t.Fatal("bootstrap: Bob is not in #dev")
		}
	}
	// By id too, and nobody else sees the star: not Carol, not Bob's own agent's view of a different actor.
	id := w.woke.ChannelId
	if r := setChannelStar(t, w.bob, id, true); r.JSON200 == nil || !isStarred(r.JSON200.Starred) {
		t.Fatalf("star by id: %s", r.Body)
	}
	if r, _ := w.carol.GetChannelWithResponse(ctx, "dev"); r.JSON200 == nil || isStarred(r.JSON200.Starred) {
		t.Fatalf("carol's view of #dev: %s", r.Body)
	}

	if r := setChannelStar(t, w.bob, "dev", false); r.JSON200 == nil || isStarred(r.JSON200.Starred) {
		t.Fatalf("unstar: %s", r.Body)
	}
	if r, _ := w.bob.GetChannelWithResponse(ctx, "dev"); r.JSON200 == nil || isStarred(r.JSON200.Starred) {
		t.Fatalf("get_channel says unstarred: %s", r.Body)
	}
	if r := setChannelStar(t, w.bob, "nowhere", true); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("an unknown channel: %d %s", r.StatusCode(), r.Body)
	}
}

func TestStarringADirectConversationIsThePersonsOwn(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	dm := w.annaBobDM

	if r := setDirectStar(t, w.bob, dm, true); r.JSON200 == nil || !isStarred(r.JSON200.Starred) {
		t.Fatalf("star: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := w.bob.GetDirectConversationWithResponse(ctx, dm); r.JSON200 == nil || !isStarred(r.JSON200.Starred) {
		t.Fatalf("get_direct_conversation: %s", r.Body)
	}
	if r, _ := w.bob.ListDirectConversationsWithResponse(ctx, &client.ListDirectConversationsParams{}); r.JSON200 == nil {
		t.Fatalf("list_direct_conversations: %s", r.Body)
	} else {
		var saw bool
		for _, c := range r.JSON200.Data {
			if c.Id == dm {
				saw = true
				if !isStarred(c.Starred) {
					t.Fatalf("listed conversation not starred: %+v", c)
				}
			} else if isStarred(c.Starred) {
				t.Fatalf("another conversation is starred: %+v", c)
			}
		}
		if !saw {
			t.Fatal("the conversation is not listed")
		}
	}
	// Anna is in the same conversation and has her own star.
	if r, _ := w.anna.GetDirectConversationWithResponse(ctx, dm); r.JSON200 == nil || isStarred(r.JSON200.Starred) {
		t.Fatalf("anna's view is her own: %s", r.Body)
	}
	if r := setDirectStar(t, w.bob, dm, false); r.JSON200 == nil || isStarred(r.JSON200.Starred) {
		t.Fatalf("unstar: %s", r.Body)
	}
}

// Setting what is already set records nothing, and the same key replays.
func TestStarringTwiceRecordsOnce(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	pool := openPool(t, w.databaseURL)
	count := func() (n int) {
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM events WHERE type = 'space.star_set'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	before := count()
	setChannelStar(t, w.bob, "dev", true)
	setChannelStar(t, w.bob, "dev", true)
	setDirectStar(t, w.bob, w.annaBobDM, true)
	setDirectStar(t, w.bob, w.annaBobDM, true)
	if got := count() - before; got != 2 {
		t.Fatalf("two stars set twice record 2 events, got %d", got)
	}
	setChannelStar(t, w.bob, "dev", false)
	setChannelStar(t, w.bob, "dev", false)
	if got := count() - before; got != 3 {
		t.Fatalf("one unstar recorded, got %d", got-2)
	}
	// An unstar of what was never starred records nothing either.
	setChannelStar(t, w.carol, "dev", false)
	if got := count() - before; got != 3 {
		t.Fatalf("an unstar of nothing recorded: %d", got)
	}
}

// What you can't see doesn't exist for you; an agent token never stars for its owner (ADR-0027).
func TestStarsNeedVisibilityAndAPerson(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	// Carol is not in Anna and Bob's conversation: 404 like an unknown id, and nothing was recorded.
	if r := setDirectStar(t, w.carol, w.annaBobDM, true); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("carol stars Anna and Bob's conversation: %d %s", r.StatusCode(), r.Body)
	}
	if r := setDirectStar(t, w.carol, "spc_01jd7k6n9fexbr5q2w8y3zt4zz", true); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("an unknown conversation: %d %s", r.StatusCode(), r.Body)
	}
	// A channel is not a conversation, and a conversation not a channel.
	if r := setDirectStar(t, w.bob, w.woke.ChannelId, true); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("a channel as a conversation: %d %s", r.StatusCode(), r.Body)
	}
	if r := setChannelStar(t, w.bob, w.annaBobDM, true); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("a conversation as a channel: %d %s", r.StatusCode(), r.Body)
	}

	for name, c := range map[string]*client.ClientWithResponses{
		"a plain agent token": w.annasAgent, "a thread token": w.woken(t), "an owner-turn token": w.sessionToken(t, "agent", "", ""),
	} {
		r := setChannelStar(t, c, "dev", true)
		if r.StatusCode() != http.StatusForbidden || r.ApplicationproblemJSONDefault == nil || r.ApplicationproblemJSONDefault.Code != "person_only" {
			t.Fatalf("%s stars a channel: %d %s", name, r.StatusCode(), r.Body)
		}
		d := setDirectStar(t, c, w.carolAgentDM, true)
		if d.StatusCode() != http.StatusForbidden || d.ApplicationproblemJSONDefault == nil || d.ApplicationproblemJSONDefault.Code != "person_only" {
			t.Fatalf("%s stars a conversation: %d %s", name, d.StatusCode(), d.Body)
		}
	}
}

// space.star_set is for the person's own unit: another person's stream never carries it.
func TestStarEventsReachOnlyTheirOwnersUnit(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	from := bootstrapSeq(t, w.anna)
	annaStream, agentStream, bobStream := follow(t, w.anna, from), follow(t, w.annasAgent, from), follow(t, w.bob, from)

	if r := setChannelStar(t, w.anna, "dev", true); r.JSON200 == nil {
		t.Fatalf("star: %s", r.Body)
	}
	// A message everyone sees marks the end: Bob's stream proves he got nothing before it.
	if r, _ := w.carol.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "marker"}); r.JSON201 == nil {
		t.Fatalf("post: %s", r.Body)
	}
	wantStar := func(name string, ch <-chan client.Event, want bool) {
		t.Helper()
		for {
			e := next(t, ch)
			if e.Type == "space.star_set" {
				if !want {
					t.Fatalf("%s's stream carries Anna's star", name)
				}
				if e.Payload["space_id"] != w.woke.ChannelId || e.Payload["starred"] != true {
					t.Fatalf("%s: payload %v", name, e.Payload)
				}
				return
			}
			if e.Type == "message.posted" && e.Payload["body"] == "marker" {
				if want {
					t.Fatalf("%s's stream lost the star", name)
				}
				return
			}
		}
	}
	wantStar("anna", annaStream, true)
	wantStar("anna's agent", agentStream, true)
	wantStar("bob", bobStream, false)
}
