package domain

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

const (
	anna  = "usr_anna"
	agent = "agt_anna"
	dev   = "spc_dev"
)

// apply folds events into the channel state as seen by the acting actor (agent).
func apply(c Channel, e kernel.Event) Channel {
	switch ev := e.(type) {
	case ChannelCreated:
		c.Exists, c.ID, c.Repo = true, ev.SpaceID, ev.Repo
	case ChannelRepoSet:
		c.Repo = ev.Repo
	case MemberJoined:
		if ev.ActorID == agent {
			c.ActorMember = true
		}
	case MemberLeft:
		if ev.ActorID == agent {
			c.ActorMember = false
		}
	}
	return c
}

var created = ChannelCreated{SpaceID: dev, Name: "dev", CreatedBy: anna}

func TestCreateChannelJoinsTheCreator(t *testing.T) {
	kerneltest.Given(t, Channel{}, apply).
		When(func(Channel) ([]kernel.Event, error) {
			return CreateChannel(false, dev, " #Eng 1234 ", " topic ", "", anna)
		}).
		Then(ChannelCreated{SpaceID: dev, Name: "eng-1234", Topic: "topic", CreatedBy: anna}, MemberJoined{SpaceID: dev, ActorID: anna})
}

func TestCreateChannelRules(t *testing.T) {
	create := func(taken bool, name, topic string) func(Channel) ([]kernel.Event, error) {
		return func(Channel) ([]kernel.Event, error) { return CreateChannel(taken, dev, name, topic, "", anna) }
	}
	kerneltest.Given(t, Channel{}, apply).When(create(true, "dev", "")).ThenError("channel_name_taken")
	kerneltest.Given(t, Channel{}, apply).When(create(false, "!!!", "")).ThenError("invalid_channel_name")
	kerneltest.Given(t, Channel{}, apply).When(create(false, strings.Repeat("a", 65), "")).ThenError("invalid_channel_name")
	kerneltest.Given(t, Channel{}, apply).When(create(false, "dev", strings.Repeat("t", 251))).ThenError("topic_too_long")
}

func TestJoinAndLeaveAreIdempotent(t *testing.T) {
	join := func(c Channel) ([]kernel.Event, error) { return Join(c, agent) }
	leave := func(c Channel) ([]kernel.Event, error) { return Leave(c, agent) }
	kerneltest.Given(t, Channel{}, apply, created).When(join).Then(MemberJoined{SpaceID: dev, ActorID: agent})
	kerneltest.Given(t, Channel{}, apply, created, MemberJoined{SpaceID: dev, ActorID: agent}).When(join).ThenNothing()
	kerneltest.Given(t, Channel{}, apply, created, MemberJoined{SpaceID: dev, ActorID: agent}).When(leave).Then(MemberLeft{SpaceID: dev, ActorID: agent})
	kerneltest.Given(t, Channel{}, apply, created).When(leave).ThenNothing()
	kerneltest.Given(t, Channel{}, apply).When(join).ThenError("channel_not_found")
}

func TestPostStartsAThreadAndJoinsTheAuthor(t *testing.T) {
	kerneltest.Given(t, Channel{}, apply, created).
		When(func(c Channel) ([]kernel.Event, error) {
			return Post(c, agent, "msg_1", "  Starting on #13  ", nil, nil, 0)
		}).
		Then(MemberJoined{SpaceID: dev, ActorID: agent}, MessagePosted{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: agent, Body: "Starting on #13"})
}

func TestReplyGoesIntoTheThread(t *testing.T) {
	kerneltest.Given(t, Channel{}, apply, created, MemberJoined{SpaceID: dev, ActorID: agent}).
		When(func(c Channel) ([]kernel.Event, error) {
			return Reply(c, "msg_1", agent, "msg_2", "PR is up", nil, nil, 0)
		}).
		Then(MessagePosted{MessageID: "msg_2", ThreadID: "msg_1", SpaceID: dev, AuthorID: agent, Body: "PR is up"})
}

func TestMessageRules(t *testing.T) {
	post := func(body string) func(Channel) ([]kernel.Event, error) {
		return func(c Channel) ([]kernel.Event, error) { return Post(c, agent, "msg_1", body, nil, nil, 0) }
	}
	kerneltest.Given(t, Channel{}, apply, created).When(post("   ")).ThenError("empty_message")
	longest := strings.Repeat("ä", MaxBody) // characters, not bytes
	kerneltest.Given(t, Channel{}, apply, created, MemberJoined{SpaceID: dev, ActorID: agent}).When(post(longest)).
		Then(MessagePosted{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: agent, Body: longest})
	kerneltest.Given(t, Channel{}, apply, created).When(post(longest + "ä")).ThenError("message_too_long")
	kerneltest.Given(t, Channel{}, apply).When(post("hi")).ThenError("channel_not_found")
}

// Cards (ADR-0026): checked against the catalog, stored compacted on the event; the body stays required.
func TestMessagesCarryCardsFromTheCatalog(t *testing.T) {
	card := func(typ string, version int, data string) []cards.Card {
		return []cards.Card{{Type: typ, Version: version, Data: json.RawMessage(data)}}
	}
	reply := func(body string, attached []cards.Card) func(Channel) ([]kernel.Event, error) {
		return func(c Channel) ([]kernel.Event, error) {
			return Reply(c, "msg_1", agent, "msg_2", body, attached, nil, 0)
		}
	}
	joined := MemberJoined{SpaceID: dev, ActorID: agent}

	kerneltest.Given(t, Channel{}, apply, created, joined).
		When(reply("PR is up", card("facts", 1, `{ "rows": [ {"label": "PR", "value": "#42"} ] }`))).
		Then(MessagePosted{
			MessageID: "msg_2", ThreadID: "msg_1", SpaceID: dev, AuthorID: agent, Body: "PR is up",
			Cards: card("facts", 1, `{"rows":[{"label":"PR","value":"#42"}]}`),
		})
	kerneltest.Given(t, Channel{}, apply, created, joined).
		When(reply("PR is up", card("facts", 1, `{"rows": [{"label": "PR"}]}`))).ThenError("invalid_card")
	kerneltest.Given(t, Channel{}, apply, created, joined).
		When(reply("PR is up", card("facts", 1, `{"rows": [{"label": "\u001b]8;;https://acme.test\u0007PR", "value": "#42"}]}`))).ThenError("invalid_card")
	kerneltest.Given(t, Channel{}, apply, created, joined).
		When(reply("PR is up", card("progress", 1, `{}`))).ThenError("unknown_card_type")
	kerneltest.Given(t, Channel{}, apply, created, joined).
		When(reply("  ", card("facts", 1, `{"rows": [{"label": "PR", "value": "#42"}]}`))).ThenError("empty_message")
	kerneltest.Given(t, Channel{}, apply, created).
		When(func(c Channel) ([]kernel.Event, error) {
			return Post(c, agent, "msg_1", "hi", card("facts", 9, `{}`), nil, 0)
		}).ThenError("unknown_card_type")
}
