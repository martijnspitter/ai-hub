package domain

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

const (
	bob      = "usr_bob"
	bobAgent = "agt_bob"
	carol    = "usr_carol"
	dm       = "spc_dm"
)

// Units: a person and their personal agent (ADR-0005).
var (
	annaUnit  = []string{anna, agent}
	bobUnit   = []string{bob, bobAgent}
	carolUnit = []string{carol, "agt_carol"}
)

// applyDirect folds events into a direct conversation's state.
func applyDirect(d Direct, e kernel.Event) Direct {
	switch ev := e.(type) {
	case DirectConversationCreated:
		d.Exists, d.ID, d.Participants = true, ev.SpaceID, append([]string(nil), ev.Participants...)
	case ParticipantAdded:
		d.Participants = append(d.Participants, ev.ActorID)
	}
	return d
}

// Anna's agent talks to Bob.
var dmCreated = DirectConversationCreated{SpaceID: dm, Participants: []string{agent, bob}, CreatedBy: agent}

func TestDirectConversationsAreVisibleToTheParticipantsUnits(t *testing.T) {
	d := applyDirect(Direct{}, dmCreated)
	for _, tc := range []struct {
		who  string
		unit []string
		want bool
	}{
		{"Anna, whose agent is a participant", annaUnit, true},
		{"Bob, a participant", bobUnit, true},
		{"Bob's agent, through Bob", []string{bobAgent, bob}, true},
		{"Carol, not in the conversation", carolUnit, false},
	} {
		if got := d.VisibleTo(tc.unit); got != tc.want {
			t.Errorf("%s: visible = %v, want %v", tc.who, got, tc.want)
		}
	}
	if (Direct{}).VisibleTo(annaUnit) {
		t.Error("a conversation that doesn't exist is visible to nobody")
	}
}

func TestParticipantsAreTheCreatorPlusEveryoneNamed(t *testing.T) {
	resolved := map[string]string{"bob": bob, "bob/agent": bobAgent, "anna/agent": agent}
	got, err := Participants(agent, []string{"@Bob", "bob", "bob/agent", "anna/agent"}, resolved)
	if want := []string{agent, bobAgent, bob}; err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("participants = %v, %v; want %v (deduplicated, sorted)", got, err, want)
	}
	if _, err := Participants(agent, []string{"bob", "nobody"}, resolved); !hasCode(err, "actor_not_found") {
		t.Fatalf("unknown handle: %v", err)
	}
	if _, err := Participants(agent, nil, resolved); !hasCode(err, "no_participants") {
		t.Fatalf("no handles: %v", err)
	}
}

func TestStartDirectReusesTheConversationWithTheSameParticipants(t *testing.T) {
	start := func(d Direct) ([]kernel.Event, error) { return StartDirect(d, dm, agent, []string{agent, bob}) }
	kerneltest.Given(t, Direct{}, applyDirect).When(start).Then(dmCreated)
	kerneltest.Given(t, Direct{}, applyDirect, dmCreated).When(start).ThenNothing()
}

func TestPostDirectStartsAThread(t *testing.T) {
	kerneltest.Given(t, Direct{}, applyDirect, dmCreated).
		When(func(d Direct) ([]kernel.Event, error) {
			return PostDirect(d, bobUnit, bob, "msg_1", " Can you review? ", nil, nil, 0)
		}).
		Then(MessagePosted{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dm, AuthorID: bob, Body: "Can you review?"})
}

func TestTheAgentOfAParticipantCanReplyWithoutJoining(t *testing.T) {
	kerneltest.Given(t, Direct{}, applyDirect, dmCreated).
		When(func(d Direct) ([]kernel.Event, error) {
			return ReplyDirect(d, bobUnit, "msg_1", bobAgent, "msg_2", "On it", nil, nil, 0)
		}).
		Then(MessagePosted{MessageID: "msg_2", ThreadID: "msg_1", SpaceID: dm, AuthorID: bobAgent, Body: "On it"})
}

func TestOutsidersCannotSeeOrPostInADirectConversation(t *testing.T) {
	kerneltest.Given(t, Direct{}, applyDirect, dmCreated).
		When(func(d Direct) ([]kernel.Event, error) {
			return PostDirect(d, carolUnit, carol, "msg_1", "hi", nil, nil, 0)
		}).
		ThenError("conversation_not_found")
	// Replying doesn't reveal that the thread exists either.
	kerneltest.Given(t, Direct{}, applyDirect, dmCreated).
		When(func(d Direct) ([]kernel.Event, error) {
			return ReplyDirect(d, carolUnit, "msg_1", carol, "msg_2", "hi", nil, nil, 0)
		}).
		ThenError("thread_not_found")
	kerneltest.Given(t, Direct{}, applyDirect).
		When(func(d Direct) ([]kernel.Event, error) {
			return PostDirect(d, annaUnit, agent, "msg_1", "hi", nil, nil, 0)
		}).
		ThenError("conversation_not_found")
}

func TestMentioningSomeoneInADirectConversationPullsThemIn(t *testing.T) {
	mentions := []string{carol, bob}
	kerneltest.Given(t, Direct{}, applyDirect, dmCreated).
		When(func(d Direct) ([]kernel.Event, error) {
			return PostDirect(d, annaUnit, agent, "msg_1", "@carol knows the backfill, @bob", nil, mentions, 0)
		}).
		Then(
			ParticipantAdded{SpaceID: dm, ActorID: carol, AddedBy: agent},
			MessagePosted{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dm, AuthorID: agent, Body: "@carol knows the backfill, @bob", Mentions: mentions},
		)
	// Once added, Carol sees the whole conversation (ADR-0007).
	d := applyDirect(applyDirect(Direct{}, dmCreated), ParticipantAdded{SpaceID: dm, ActorID: carol, AddedBy: agent})
	if !d.VisibleTo(carolUnit) {
		t.Fatal("a mentioned person must see the conversation")
	}
}

func TestMentionsInAChannelAreRecorded(t *testing.T) {
	kerneltest.Given(t, Channel{}, apply, created, MemberJoined{SpaceID: dev, ActorID: agent}).
		When(func(c Channel) ([]kernel.Event, error) {
			return Post(c, agent, "msg_1", "@bob review?", nil, []string{bob}, 0)
		}).
		Then(MessagePosted{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: agent, Body: "@bob review?", Mentions: []string{bob}})
}

func TestMentionedHandles(t *testing.T) {
	for _, tc := range []struct {
		body string
		want []string
	}{
		{"@anna can you check?", []string{"anna"}},
		{"ask @Anna/Agent, then @bob.", []string{"anna/agent", "bob"}},
		{"(@bob) and @bob again", []string{"bob"}},
		{"mail anna@acme.test or a.b@c", nil},
		{"line one\n@carol-2- done", []string{"carol-2"}},
		{"no mentions, just @ and @-", nil},
	} {
		if got := MentionedHandles(tc.body); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("MentionedHandles(%q) = %v, want %v", tc.body, got, tc.want)
		}
	}
}

func TestResolveMentionsKeepsUnknownHandlesAsText(t *testing.T) {
	got := ResolveMentions([]string{"nobody", "bob", "anna/agent", "bob"}, map[string]string{"bob": bob, "anna/agent": agent})
	if want := []string{bob, agent}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ResolveMentions = %v, want %v", got, want)
	}
}

func hasCode(err error, code string) bool {
	var ke *kernel.Error
	return err != nil && errors.As(err, &ke) && ke.Code == code
}

func TestDirectMessagesCarryCards(t *testing.T) {
	attached := []cards.Card{{Type: "facts", Version: 1, Data: json.RawMessage(`{"rows":[{"label":"Lunch","value":"noon"}]}`)}}
	kerneltest.Given(t, Direct{}, applyDirect, dmCreated).
		When(func(d Direct) ([]kernel.Event, error) {
			return PostDirect(d, bobUnit, bob, "msg_1", "Plan", attached, nil, 0)
		}).
		Then(MessagePosted{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dm, AuthorID: bob, Body: "Plan", Cards: attached})
	kerneltest.Given(t, Direct{}, applyDirect, dmCreated).
		When(func(d Direct) ([]kernel.Event, error) {
			return ReplyDirect(d, bobUnit, "msg_1", bob, "msg_2", "Plan", []cards.Card{{Type: "facts", Version: 1, Data: json.RawMessage(`{}`)}}, nil, 0)
		}).ThenError("invalid_card")
}
