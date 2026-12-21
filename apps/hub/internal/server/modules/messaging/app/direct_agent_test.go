package app_test

import (
	"context"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

func handlesOf(ps []auth.Profile) []string {
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p.Handle
	}
	slices.Sort(out)
	return out
}

func startWith(t *testing.T, svc *app.Service, as string, key string, with ...string) (app.DirectView, bool) {
	t.Helper()
	v, created, err := svc.StartDirect(context.Background(), actor(as), key, with)
	if err != nil {
		t.Fatalf("%s starts a conversation with %v: %v", as, with, err)
	}
	return v, created
}

// An agent counts as its owner when the participants are resolved (ADR-0008, #833).
func TestAnAgentsDirectMessagesGoToItsOwnersConversation(t *testing.T) {
	ctx := context.Background()
	svc, _ := setup(t)

	annaBob, created := startWith(t, svc, "anna", "k1", "bob")
	if !created || !slices.Equal(handlesOf(annaBob.Participants), []string{"anna", "bob"}) {
		t.Fatalf("Anna with Bob: %v created %v", handlesOf(annaBob.Participants), created)
	}
	for _, tc := range []struct {
		name, as string
		with     []string
	}{
		{"Anna's agent writing to Bob", "anna/agent", []string{"bob"}},
		{"Bob writing to Anna's agent", "bob", []string{"anna/agent"}},
		{"Bob's agent writing to Anna's agent", "bob/agent", []string{"anna/agent"}},
		{"Anna's agent writing to Bob's agent", "anna/agent", []string{"bob/agent"}},
	} {
		got, created := startWith(t, svc, tc.as, "k:"+tc.name, tc.with...)
		if created || got.Space.ID != annaBob.Space.ID {
			t.Errorf("%s: conversation %s (created %v), want Anna and Bob's %s", tc.name, got.Space.ID, created, annaBob.Space.ID)
		}
	}

	// Two people: the agent counts as Anna, the conversation is Anna, Bob and Carol's, and it is not the one with Bob.
	three, created := startWith(t, svc, "anna/agent", "k2", "bob", "carol")
	if !created || !slices.Equal(handlesOf(three.Participants), []string{"anna", "bob", "carol"}) {
		t.Fatalf("Anna's agent to Bob and Carol: %v created %v", handlesOf(three.Participants), created)
	}

	// Talking to your own agent stays its own conversation, whoever starts it.
	own, created := startWith(t, svc, "anna", "k3", "anna/agent")
	if !created || !slices.Equal(handlesOf(own.Participants), []string{"anna", "anna/agent"}) || own.Space.ID == annaBob.Space.ID {
		t.Fatalf("Anna with her agent: %v created %v", handlesOf(own.Participants), created)
	}
	if again, created := startWith(t, svc, "anna/agent", "k4", "anna"); created || again.Space.ID != own.Space.ID {
		t.Fatalf("Anna's agent with Anna: %s (created %v), want %s", again.Space.ID, created, own.Space.ID)
	}

	// The agent writes in Anna's conversation as part of her unit, and is not added to it.
	posted, err := svc.PostDirect(ctx, actor("anna/agent"), "k5", annaBob.Space.ID, "Can you review the migration?", nil, "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if posted.Author.Handle != "anna/agent" || posted.Author.OnBehalfOf == nil || posted.Author.OnBehalfOf.Handle != "anna" {
		t.Fatalf("the author is shown with the person it acts for: %+v", posted.Author)
	}
	after, err := svc.Direct(ctx, actor("bob"), annaBob.Space.ID)
	if err != nil || !slices.Equal(handlesOf(after.Participants), []string{"anna", "bob"}) {
		t.Fatalf("the participants after the agent wrote: %v %v", handlesOf(after.Participants), err)
	}
	if got, err := svc.Direct(ctx, actor("anna"), annaBob.Space.ID); err != nil || got.Space.ID != annaBob.Space.ID {
		t.Fatalf("Anna reads the conversation her agent wrote in: %v", err)
	}
	if _, err := svc.Direct(ctx, actor("carol"), annaBob.Space.ID); err == nil {
		t.Fatal("Carol is outside the conversation")
	}
}

// Existing conversations with an agent as a participant stay as they are, readable, and new messages go to the merged one.
func TestAnOldConversationWithAnAgentStaysReadable(t *testing.T) {
	ctx := context.Background()
	svc, pool := setup(t)
	events := eventstore.New(pool, eventstore.Options{Projectors: store.Projectors()})

	const legacy = "spc_legacy"
	created := domain.DirectConversationCreated{SpaceID: legacy, Participants: []string{"agt_anna", "usr_bob"}, CreatedBy: "agt_anna"}
	cmd := eventstore.Command{ActorID: "agt_anna", Operation: "create_direct_conversation", IdempotencyKey: "legacy", RequestHash: "legacy"}
	if _, err := eventstore.Execute(ctx, events, cmd, func(context.Context, pgx.Tx) (eventstore.Decision[struct{}], error) {
		return eventstore.Decision[struct{}]{Events: []eventstore.NewEvent{{Subject: "space:" + legacy, Scope: "space:" + legacy, Data: created}}}, nil
	}); err != nil {
		t.Fatal(err)
	}
	old, err := svc.PostDirect(ctx, actor("anna/agent"), "k1", legacy, "From before.", nil, "", "", nil)
	if err != nil {
		t.Fatalf("the agent still writes in its old conversation: %v", err)
	}

	merged, createdNew := startWith(t, svc, "anna/agent", "k2", "bob")
	if !createdNew || merged.Space.ID == legacy || !slices.Equal(handlesOf(merged.Participants), []string{"anna", "bob"}) {
		t.Fatalf("a new message goes to Anna and Bob's conversation: %s %v (created %v)", merged.Space.ID, handlesOf(merged.Participants), createdNew)
	}
	for _, who := range []string{"anna", "bob"} {
		views, _, err := svc.ListDirect(ctx, actor(who), "", 20)
		if err != nil || len(views) != 2 {
			t.Fatalf("%s lists %d conversations (%v), want the old one and the merged one", who, len(views), err)
		}
		if got, err := svc.Direct(ctx, actor(who), legacy); err != nil || got.Space.ID != legacy {
			t.Fatalf("%s reads the old conversation: %v", who, err)
		}
	}
	if _, err := svc.Message(ctx, old.Message.ID); err != nil {
		t.Fatalf("the old message: %v", err)
	}
}

// A message for someone's agent mentions it, so it is woken as a direct message wakes it; the agent is still not added.
func TestAMessageForAnAgentMentionsItWithoutAddingIt(t *testing.T) {
	ctx := context.Background()
	svc, _ := setup(t)
	annaBob, _ := startWith(t, svc, "bob", "k1", "anna/agent")

	mentioned := func(m app.MessageView) []string { return handlesOf(m.Mentions) }
	for _, tc := range []struct {
		name      string
		as        string
		body      string
		addressed []string
		want      []string
	}{
		{"for Anna's agent", "bob", "Can you review?", []string{"anna/agent"}, []string{"anna/agent"}},
		{"for Anna's agent, as the handle is written", "bob", "Can you review?", []string{"@Anna/Agent"}, []string{"anna/agent"}},
		{"for Anna's agent, from Bob's agent", "bob/agent", "Can you review?", []string{"anna/agent"}, []string{"anna/agent"}},
		{"already in the text", "bob", "@anna/agent can you review?", []string{"anna/agent"}, []string{"anna/agent"}},
		{"in the text only", "bob", "@anna/agent can you review?", nil, []string{"anna/agent"}},
		{"for no one", "bob", "Can you review?", nil, []string{}},
		{"for Anna: she is told as a participant", "bob", "Can you review?", []string{"anna"}, []string{}},
		{"for the agent that writes", "anna/agent", "Note to self.", []string{"anna/agent"}, []string{}},
		{"for someone who isn't there", "bob", "Can you review?", []string{"carol", "carol/agent", "nobody"}, []string{}},
	} {
		m, err := svc.PostDirect(ctx, actor(tc.as), "k:"+tc.name, annaBob.Space.ID, tc.body, nil, "", "", tc.addressed)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got := mentioned(m); !slices.Equal(got, tc.want) {
			t.Errorf("%s: mentions %v, want %v", tc.name, got, tc.want)
		}
	}
	got, err := svc.Direct(ctx, actor("bob"), annaBob.Space.ID)
	if err != nil || !slices.Equal(handlesOf(got.Participants), []string{"anna", "bob"}) {
		t.Fatalf("nobody was added: %v %v", handlesOf(got.Participants), err)
	}

	// The agent of someone who isn't in the conversation is added when mentioned, as before.
	if _, err := svc.PostDirect(ctx, actor("bob"), "k:carol", annaBob.Space.ID, "@carol/agent can you help?", nil, "", "", nil); err != nil {
		t.Fatal(err)
	}
	if got, _ := svc.Direct(ctx, actor("bob"), annaBob.Space.ID); !slices.Equal(handlesOf(got.Participants), []string{"anna", "bob", "carol/agent"}) {
		t.Fatalf("participants after mentioning Carol's agent: %v", handlesOf(got.Participants))
	}
}
