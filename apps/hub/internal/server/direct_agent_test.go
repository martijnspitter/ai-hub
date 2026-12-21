package server_test

import (
	"context"
	"slices"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// sameHandles reports whether actors have exactly these handles, in any order.
func sameHandles(actors []client.Actor, want ...string) bool {
	got := handles(actors)
	slices.Sort(got)
	slices.Sort(want)
	return slices.Equal(got, want)
}

// itemsOf is the inbox items of c about the messages of conversation, by message id.
func itemsOf(t *testing.T, c *client.ClientWithResponses, conversation string) map[string]client.InboxItem {
	t.Helper()
	out := map[string]client.InboxItem{}
	for _, it := range inbox(t, c) {
		if it.ChannelId == conversation {
			out[it.MessageId] = it
		}
	}
	return out
}

func startDM(t *testing.T, c *client.ClientWithResponses, with ...string) client.DirectConversation {
	t.Helper()
	r, err := c.CreateDirectConversationWithResponse(context.Background(), &client.CreateDirectConversationParams{IdempotencyKey: key()},
		client.CreateDirectConversationRequest{Participants: with})
	if err != nil {
		t.Fatal(err)
	}
	if r.JSON201 != nil {
		return *r.JSON201
	}
	if r.JSON200 == nil {
		t.Fatalf("create_direct_conversation with %v: %d %s", with, r.StatusCode(), r.Body)
	}
	return *r.JSON200
}

func sayDM(t *testing.T, c *client.ClientWithResponses, conversation, body string, addressed ...string) client.Message {
	t.Helper()
	req := client.PostMessageRequest{Body: body}
	if len(addressed) > 0 {
		req.Addressed = &addressed
	}
	r, err := c.PostDirectMessageWithResponse(context.Background(), conversation, &client.PostDirectMessageParams{IdempotencyKey: key()}, req)
	if err != nil || r.JSON201 == nil {
		t.Fatalf("post_direct_message: %v %d %s", err, r.StatusCode(), r.Body)
	}
	return *r.JSON201
}

// An agent's direct message goes to its owner's conversation (ADR-0008, #833): one conversation per person, the agent is not
// a participant and so not woken by what is said to its owner, and its owner is told like any participant.
func TestAnAgentsDirectMessageLandsInItsOwnersConversation(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)

	annaBob := startDM(t, anna, "bob")
	viaAgent := startDM(t, annasAgent, "bob")
	if viaAgent.Id != annaBob.Id || !slices.Equal(handles(viaAgent.Participants), []string{"anna", "bob"}) {
		t.Fatalf("Anna's agent writing to Bob: conversation %s with %v, want Anna and Bob's %s", viaAgent.Id, handles(viaAgent.Participants), annaBob.Id)
	}
	if r, _ := bob.ListDirectConversationsWithResponse(context.Background(), &client.ListDirectConversationsParams{}); r.JSON200 == nil || len(r.JSON200.Data) != 1 {
		t.Fatalf("Bob has one conversation with Anna: %s", r.Body)
	}

	// The agent speaks on behalf of Anna, and is not added as a participant.
	said := sayDM(t, annasAgent, annaBob.Id, "The migration is safe to run.")
	if said.Author.Handle != "anna/agent" || said.Author.OnBehalfOf == nil || said.Author.OnBehalfOf.Handle != "anna" {
		t.Fatalf("the author: %+v", said.Author)
	}
	if r, _ := bob.GetDirectConversationWithResponse(context.Background(), annaBob.Id); r.JSON200 == nil || !slices.Equal(handles(r.JSON200.Participants), []string{"anna", "bob"}) {
		t.Fatalf("participants after the agent wrote: %s", r.Body)
	}

	// Bob and Anna are told (a direct message for every participant but the author); the agent is not.
	for name, c := range map[string]*client.ClientWithResponses{"bob": bob, "anna": anna} {
		it, ok := itemsOf(t, c, annaBob.Id)[said.Id]
		if !ok || it.Kind != client.InboxItemKindDM {
			t.Errorf("%s's item for the agent's message: %+v (found %v), want a direct message", name, it, ok)
		}
	}
	if items := itemsOf(t, annasAgent, annaBob.Id); len(items) != 0 {
		t.Fatalf("the agent is not told of its own message: %+v", items)
	}

	// Bob's next messages to Anna, a new thread and a reply, don't wake her agent.
	next := sayDM(t, bob, annaBob.Id, "Thanks! Can you also check the rollback?")
	reply(t, bob, next.ThreadId, "And the seeds.")
	if items := itemsOf(t, annasAgent, annaBob.Id); len(items) != 0 {
		t.Fatalf("a message to Anna wakes her agent: %+v", items)
	}
	if got := itemsOf(t, anna, annaBob.Id); got[next.Id].Kind != client.InboxItemKindDM {
		t.Fatalf("Anna is told of Bob's message: %+v", got)
	}

	// But a thread the agent wrote in has it: Bob's reply to the agent's message reaches it, as in any thread.
	reply(t, bob, said.ThreadId, "Great, run it.")
	if items := itemsOf(t, annasAgent, annaBob.Id); len(items) != 1 {
		t.Fatalf("a reply in a thread the agent wrote in reaches it: %+v", items)
	}
}

// Bob writing to Anna's agent goes to the same conversation, and the hub mentions the agent: it is woken as a direct message
// wakes it today. Without it said who the message is for, it is a message to Anna.
func TestAMessageToAnAgentInItsOwnersConversationWakesIt(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)

	annaBob := startDM(t, anna, "bob")
	toAgent := startDM(t, bob, "anna/agent")
	if toAgent.Id != annaBob.Id {
		t.Fatalf("Bob writing to Anna's agent: conversation %s, want Anna and Bob's %s", toAgent.Id, annaBob.Id)
	}
	asked := sayDM(t, bob, toAgent.Id, "Can you look at the flaky test?", "anna/agent")
	it, ok := itemsOf(t, annasAgent, annaBob.Id)[asked.Id]
	if !ok || it.Kind != client.InboxItemKindMention {
		t.Fatalf("Anna's agent's item: %+v (found %v), want a mention", it, ok)
	}
	if got := itemsOf(t, anna, annaBob.Id)[asked.Id]; got.Kind != client.InboxItemKindDM {
		t.Fatalf("Anna sees what was asked of her agent: %+v", got)
	}
	if asked.Mentions == nil || len(*asked.Mentions) != 1 || (*asked.Mentions)[0].Handle != "anna/agent" {
		t.Fatalf("the message mentions the agent: %+v", asked.Mentions)
	}
	if r, _ := bob.GetDirectConversationWithResponse(context.Background(), annaBob.Id); r.JSON200 == nil || len(r.JSON200.Participants) != 2 {
		t.Fatalf("mentioning the agent doesn't add it: %s", r.Body)
	}

	// Without who it is for, or for Anna, the agent is not woken.
	plain := sayDM(t, bob, annaBob.Id, "Plain message to Anna.")
	forAnna := sayDM(t, bob, annaBob.Id, "For Anna.", "anna")
	items := itemsOf(t, annasAgent, annaBob.Id)
	if _, ok := items[plain.Id]; ok {
		t.Fatalf("a message with nobody addressed wakes Anna's agent: %+v", items[plain.Id])
	}
	if _, ok := items[forAnna.Id]; ok {
		t.Fatalf("a message for Anna wakes her agent: %+v", items[forAnna.Id])
	}

	// An agent to an agent: Bob's agent writing to Anna's agent is Anna and Bob's conversation too, with the mention.
	if between := startDM(t, bobsAgent, "anna/agent"); between.Id != annaBob.Id {
		t.Fatalf("Bob's agent writing to Anna's agent: conversation %s, want %s", between.Id, annaBob.Id)
	}
	hello := sayDM(t, bobsAgent, annaBob.Id, "Hello, colleague.", "anna/agent")
	if it, ok := itemsOf(t, annasAgent, annaBob.Id)[hello.Id]; !ok || it.Kind != client.InboxItemKindMention {
		t.Fatalf("Anna's agent's item for Bob's agent's message: %+v (found %v)", it, ok)
	}
	if got := itemsOf(t, bob, annaBob.Id)[hello.Id]; got.Kind != client.InboxItemKindDM {
		t.Fatalf("Bob is told what his agent wrote: %+v", got)
	}
}

// Talking to your own agent stays its own conversation: the agent takes part in it and is told of everything.
func TestAPersonTalkingToTheirOwnAgentKeepsTheirOwnConversation(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	signIn(t, base, "bob@acme.test", "Bob", false)

	annaBob := startDM(t, anna, "bob")
	own := startDM(t, anna, "anna/agent")
	if own.Id == annaBob.Id || !sameHandles(own.Participants, "anna", "anna/agent") {
		t.Fatalf("Anna with her agent: %s with %v", own.Id, handles(own.Participants))
	}
	if again := startDM(t, annasAgent, "anna"); again.Id != own.Id {
		t.Fatalf("her agent with Anna: %s, want %s", again.Id, own.Id)
	}
	hi := sayDM(t, anna, own.Id, "Good morning.", "anna/agent")
	if it, ok := itemsOf(t, annasAgent, own.Id)[hi.Id]; !ok || it.Kind != client.InboxItemKindDM {
		t.Fatalf("Anna's agent's item: %+v (found %v), want a direct message", it, ok)
	}
	back := sayDM(t, annasAgent, own.Id, "Good morning! Here is the plan.")
	if it, ok := itemsOf(t, anna, own.Id)[back.Id]; !ok || it.Kind != client.InboxItemKindDM {
		t.Fatalf("Anna's item for her agent's message: %+v (found %v)", it, ok)
	}
}
