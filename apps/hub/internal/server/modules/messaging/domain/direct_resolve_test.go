package domain

import (
	"reflect"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

// The people of the tests: Anna, Bob and Carol, each with a personal agent (an agent acts for its owner, ADR-0027),
// and an agent nobody owns.
var (
	pAnna      = Party{ID: anna}
	pAnnaAgent = Party{ID: agent, OwnerID: anna}
	pBob       = Party{ID: bob}
	pBobAgent  = Party{ID: bobAgent, OwnerID: bob}
	pCarol     = Party{ID: carol}
	pRunner    = Party{ID: "agt_runner"}
)

var handles = map[string]Party{
	"anna": pAnna, "anna/agent": pAnnaAgent, "bob": pBob, "bob/agent": pBobAgent, "carol": pCarol, "runner/agent": pRunner,
}

func TestAnAgentCountsAsItsOwnerWhenTheParticipantsAreResolved(t *testing.T) {
	for _, tc := range []struct {
		name    string
		creator Party
		named   []string
		want    []string
	}{
		{"a person to a person", pAnna, []string{"bob"}, []string{anna, bob}},
		{"an agent to a person is its owner's conversation", pAnnaAgent, []string{"bob"}, []string{anna, bob}},
		{"an agent to two people", pAnnaAgent, []string{"bob", "carol"}, []string{anna, bob, carol}},
		{"an agent to a person and their agent", pAnnaAgent, []string{"@Bob", "bob/agent"}, []string{anna, bob}},
		{"a person to someone's agent", pBob, []string{"anna/agent"}, []string{anna, bob}},
		{"an agent to an agent", pAnnaAgent, []string{"bob/agent"}, []string{anna, bob}},
		{"a person to their own agent stays its own conversation", pAnna, []string{"anna/agent"}, []string{agent, anna}},
		{"an agent to its owner stays its own conversation", pAnnaAgent, []string{"anna"}, []string{agent, anna}},
		{"an agent to its owner and their agent stays its own conversation", pAnnaAgent, []string{"anna", "anna/agent"}, []string{agent, anna}},
		{"a person to their agent and someone else", pAnna, []string{"anna/agent", "bob"}, []string{anna, bob}},
		{"an agent nobody owns is itself", pAnnaAgent, []string{"runner/agent"}, []string{"agt_runner", anna}},
		{"naming a person twice names them once", pAnna, []string{"bob", "BOB", "@bob"}, []string{anna, bob}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ResolveDirect(tc.creator, tc.named, handles)
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("participants = %v, %v; want %v", got, err, tc.want)
			}
		})
	}
}

func TestResolvingParticipantsRefusesWhatCannotBeStarted(t *testing.T) {
	if _, err := ResolveDirect(pAnna, []string{"bob", "nobody"}, handles); !hasCode(err, "actor_not_found") {
		t.Fatalf("unknown handle: %v", err)
	}
	if _, err := ResolveDirect(pAnna, nil, handles); !hasCode(err, "no_participants") {
		t.Fatalf("no handles: %v", err)
	}
	many := make([]string, MaxParticipants+1)
	for i := range many {
		many[i] = "bob"
	}
	if _, err := ResolveDirect(pAnna, many, handles); !hasCode(err, "too_many_participants") {
		t.Fatalf("too many handles: %v", err)
	}
}

func TestAnAgentIsMentionedWhenAMessageIsAddressedToItAndOnlyItsOwnerTakesPart(t *testing.T) {
	annaBob := []string{anna, bob}
	for _, tc := range []struct {
		name         string
		participants []string
		author       string
		addressed    []Party
		want         []Party
	}{
		{"a person writes to someone's agent", annaBob, bob, []Party{pAnnaAgent}, []Party{pAnnaAgent}},
		{"an agent writes to another's agent", annaBob, agent, []Party{pBobAgent}, []Party{pBobAgent}},
		{"nobody else of Anna's: the agent that writes isn't mentioned", annaBob, agent, []Party{pAnnaAgent}, nil},
		{"a person is told by the direct message already", annaBob, agent, []Party{pBob}, nil},
		{"an agent that takes part itself is told already", []string{agent, anna}, anna, []Party{pAnnaAgent}, nil},
		{"an agent whose owner is not in the conversation is left out", annaBob, bob, []Party{{ID: "agt_carol", OwnerID: carol}}, nil},
		{"an agent nobody owns is left out", annaBob, bob, []Party{pRunner}, nil},
		{"naming an agent twice mentions it once", annaBob, bob, []Party{pAnnaAgent, pAnnaAgent}, []Party{pAnnaAgent}},
		{"nobody addressed", annaBob, bob, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := AddressedMentions(tc.participants, tc.author, tc.addressed); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("mentioned = %v, want %v", got, tc.want)
			}
		})
	}
}

// Anna's conversation with Bob: Anna and Bob take part, Anna's agent writes in it as part of Anna's unit.
var annaBobCreated = DirectConversationCreated{SpaceID: dm, Participants: []string{anna, bob}, CreatedBy: anna}

func TestAnAgentPostsInItsOwnersConversationWithoutBeingAdded(t *testing.T) {
	kerneltest.Given(t, Direct{}, applyDirect, annaBobCreated).
		When(func(d Direct) ([]kernel.Event, error) {
			return PostDirect(d, annaUnit, agent, "msg_1", "Can you review?", nil, nil, 0)
		}).
		Then(MessagePosted{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dm, AuthorID: agent, Body: "Can you review?"})
}

func TestMentioningAnAgentOfAParticipantWakesItWithoutAddingIt(t *testing.T) {
	mentions := []string{agent}
	given := func(d Direct) Direct { d.Owners = map[string]string{agent: anna}; return d }
	kerneltest.Given(t, Direct{}, applyDirect, annaBobCreated).
		When(func(d Direct) ([]kernel.Event, error) {
			return PostDirect(given(d), bobUnit, bob, "msg_1", "@anna/agent can you review?", nil, mentions, 0)
		}).
		Then(MessagePosted{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dm, AuthorID: bob, Body: "@anna/agent can you review?", Mentions: mentions})
	kerneltest.Given(t, Direct{}, applyDirect, annaBobCreated).
		When(func(d Direct) ([]kernel.Event, error) {
			return ReplyDirect(given(d), bobUnit, "msg_1", bob, "msg_2", "@anna/agent can you review?", nil, mentions, 0)
		}).
		Then(MessagePosted{MessageID: "msg_2", ThreadID: "msg_1", SpaceID: dm, AuthorID: bob, Body: "@anna/agent can you review?", Mentions: mentions})
	// The agent of someone who isn't in the conversation is added, as before: Carol's unit is then in it.
	kerneltest.Given(t, Direct{}, applyDirect, annaBobCreated).
		When(func(d Direct) ([]kernel.Event, error) {
			d.Owners = map[string]string{"agt_carol": carol}
			return PostDirect(d, bobUnit, bob, "msg_1", "@carol/agent?", nil, []string{"agt_carol"}, 0)
		}).
		Then(
			ParticipantAdded{SpaceID: dm, ActorID: "agt_carol", AddedBy: bob},
			MessagePosted{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dm, AuthorID: bob, Body: "@carol/agent?", Mentions: []string{"agt_carol"}},
		)
}

func TestWithAddressedWritesTheMentionsTheTextLacks(t *testing.T) {
	for _, tc := range []struct {
		body      string
		addressed []string
		want      string
	}{
		{"Morning!", []string{"anna/agent"}, "Morning!\n\n@anna/agent"},
		{"Morning!", []string{"@Anna/Agent", "bob/agent", "anna/agent"}, "Morning!\n\n@anna/agent @bob/agent"},
		{"Morning @anna/agent!", []string{"anna/agent"}, "Morning @anna/agent!"},
		{"Morning!", nil, "Morning!"},
	} {
		if got := WithAddressed(tc.body, tc.addressed); got != tc.want {
			t.Errorf("WithAddressed(%q, %v) = %q, want %q", tc.body, tc.addressed, got, tc.want)
		}
	}
}

// The hub's own message for an ask (#833) knows its parties by id, and resolves them by the same rule.
func TestDirectParticipantsOfPartiesKnownById(t *testing.T) {
	for _, tc := range []struct {
		name    string
		parties []Party
		want    []string
	}{
		{"an agent asking a person is its owner's conversation", []Party{pAnnaAgent, pBob}, []string{anna, bob}},
		{"an agent asking its owner stays its own conversation", []Party{pAnnaAgent, pAnna}, []string{agent, anna}},
		{"an agent asking someone's agent", []Party{pAnnaAgent, pBobAgent}, []string{anna, bob}},
		{"a person asking a person", []Party{pAnna, pBob}, []string{anna, bob}},
		{"an agent asking two people", []Party{pAnnaAgent, pBob, pCarol, pBob}, []string{anna, bob, carol}},
		{"an agent nobody owns is itself", []Party{pRunner, pBob}, []string{"agt_runner", bob}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := DirectParticipants(tc.parties); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("participants = %v, want %v", got, tc.want)
			}
		})
	}
}
