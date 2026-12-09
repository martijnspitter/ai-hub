package server_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// #610: an agent is mentioned by the name its owner gave it, besides its handle.
func TestAnAgentIsMentionedByItsOwnName(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, annaMe := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	setName := func(c *client.ClientWithResponses, name string) *client.SetAgentProfileResponse {
		t.Helper()
		r, err := c.SetAgentProfileWithResponse(ctx, &client.SetAgentProfileParams{IdempotencyKey: key()}, client.SetAgentProfileRequest{Name: &name})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	createChannel(t, bob, "dev")

	// Without a name of its own an agent has no mention name; "@alfred" stays plain text.
	if m := post(t, bob, "dev", "@alfred hello"); m.Mentions != nil {
		t.Fatalf("mentions before the name: %+v", m.Mentions)
	}
	r := setName(anna, "Alfred Ünder")
	if r.JSON200 == nil || r.JSON200.Agent.MentionName == nil || *r.JSON200.Agent.MentionName != "alfred-under" {
		t.Fatalf("mention name on the profile: %d %s", r.StatusCode(), r.Body)
	}
	if me, _ := annasAgent.GetMeWithResponse(ctx, &client.GetMeParams{}); me.JSON200 == nil || me.JSON200.Agent.MentionName == nil || *me.JSON200.Agent.MentionName != "alfred-under" {
		t.Fatalf("whoami: %s", me.Body)
	}

	// Any case mentions it, and the mention is the agent (its handle, on behalf of its owner), inbox included.
	var mentioned []client.Message
	for _, body := range []string{"@alfred-under ping", "@ALFRED-UNDER ping", "@anna/agent ping"} {
		m := post(t, bob, "dev", body)
		if m.Mentions == nil || len(*m.Mentions) != 1 || (*m.Mentions)[0].Handle != "anna/agent" || (*m.Mentions)[0].OnBehalfOf == nil ||
			(*m.Mentions)[0].OnBehalfOf.Id != annaMe.User.Id {
			t.Fatalf("%q mentions: %+v", body, m.Mentions)
		}
		if itemOfKind(inbox(t, annasAgent), client.InboxItemKindMention, m.Id) == nil {
			t.Fatalf("%q: no mention in the agent's inbox", body)
		}
		mentioned = append(mentioned, m)
	}
	// Both together are one mention, and a prefix of the name is nobody.
	if m := post(t, bob, "dev", "@alfred-under and @anna/agent"); m.Mentions == nil || len(*m.Mentions) != 1 {
		t.Fatalf("one agent, two spellings: %+v", m.Mentions)
	}
	if m := post(t, bob, "dev", "@alfred nope"); m.Mentions != nil {
		t.Fatalf("a part of the name mentions nobody: %+v", m.Mentions)
	}
	// An edit resolves it like a post does.
	edited := editMessage(bob, mentioned[0].Id, `"1"`, client.EditMessageRequest{Body: ptr("@alfred-under are you there?")})
	if edited.JSON200 == nil || edited.JSON200.Mentions == nil || len(*edited.JSON200.Mentions) != 1 {
		t.Fatalf("edit: %s", edited.Body)
	}

	// Search by the author's name.
	annasPost := post(t, annasAgent, "dev", "Parser fixed.")
	wantThreads(t, "from:@alfred-under", search(t, bob, "from:@alfred-under parser"), annasPost.ThreadId)

	// A rename: the old name stops resolving in new messages, the old messages keep who they mentioned.
	if r := setName(anna, "Jeeves"); r.JSON200 == nil || *r.JSON200.Agent.MentionName != "jeeves" {
		t.Fatalf("rename: %d %s", r.StatusCode(), r.Body)
	}
	if m := post(t, bob, "dev", "@alfred-under still there?"); m.Mentions != nil {
		t.Fatalf("the old name resolves: %+v", m.Mentions)
	}
	if m := post(t, bob, "dev", "@jeeves you there?"); m.Mentions == nil || (*m.Mentions)[0].Handle != "anna/agent" {
		t.Fatalf("the new name: %+v", m.Mentions)
	}
	if got, _ := bob.GetMessageWithResponse(ctx, mentioned[1].Id); got.JSON200 == nil || got.JSON200.Mentions == nil || (*got.JSON200.Mentions)[0].Handle != "anna/agent" {
		t.Fatalf("an old message lost its mention: %s", got.Body)
	}

	// Going back to the derived name drops the mention name.
	r = setName(anna, "")
	if r.JSON200 == nil || r.JSON200.Agent.MentionName != nil {
		t.Fatalf("restore: %s", r.Body)
	}
}

func TestAMentionNameCantCollideWithAHandleOrAnotherAgent(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob.smith@acme.test", "Bob Smith", false)
	_, _ = signIn(t, base, "carol@acme.test", "Carol", false)
	setName := func(c *client.ClientWithResponses, name string) *client.SetAgentProfileResponse {
		t.Helper()
		r, err := c.SetAgentProfileWithResponse(ctx, &client.SetAgentProfileParams{IdempotencyKey: key()}, client.SetAgentProfileRequest{Name: &name})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	// Bob's handle is bob: "Bob 🤖" and "Bob!" would be @bob, a person's handle (the names differ, the mentions don't).
	for _, name := range []string{"Bob  Smith", "Bob 🤖", "BOB!", "Carol", "Carol."} {
		if r := setName(anna, name); r.StatusCode() != http.StatusConflict || r.ApplicationproblemJSONDefault.Code != "name_taken" || r.ApplicationproblemJSONDefault.Hint == nil {
			t.Fatalf("name %q: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	if r := setName(anna, "Zoe Bot"); r.JSON200 == nil {
		t.Fatalf("a free name: %d %s", r.StatusCode(), r.Body)
	}
	// Another agent's mention name is taken, however it is spelled.
	for _, name := range []string{"zoe-bot", "Zoë  BOT", "Zoe Bot 🤖"} {
		if r := setName(bob, name); r.StatusCode() != http.StatusConflict {
			t.Fatalf("name %q: %d %s", name, r.StatusCode(), r.Body)
		}
	}
}
