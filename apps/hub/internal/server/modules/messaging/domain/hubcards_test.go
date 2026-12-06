package domain

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

func approvalCard(state string) cards.Card {
	return cards.Card{Type: "approval", Version: 1, Data: json.RawMessage(`{"ask_id":"ask_1","kind":"approve","state":"` + state +
		`","asked_by":{"id":"agt_1","handle":"bob/agent","display_name":"Bob's agent"},` +
		`"asked_for":[{"id":"usr_1","handle":"bob","display_name":"Bob"}],"options":[{"answer":"approve"},{"answer":"deny"}]}`)}
}

var (
	question = MessagePosted{
		MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: bobAgent, Body: "May I merge #42?",
		Cards: []cards.Card{approvalCard("open")},
	}
	statusCards = statusCard(`{"title":"#42","state":"working"}`)
)

func updateHubCard(card cards.Card) func(Message) ([]kernel.Event, error) {
	return func(m Message) ([]kernel.Event, error) { return UpdateHubCard(m, card) }
}

// The hub attaches an ask's approval card to its question, after the author's cards; clients can't (#90).
func TestOnlyTheHubAttachesHubCards(t *testing.T) {
	posted, err := Post(Channel{Exists: true, ID: dev, ActorMember: true}, bobAgent, "msg_1", "May I merge #42?", nil, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	events, err := WithHubCards(posted, "msg_1", []cards.Card{approvalCard("open")})
	if err != nil || len(events) != 1 || len(events[0].(MessagePosted).Cards) != 1 || events[0].(MessagePosted).Cards[0].Key() != "approval@1" {
		t.Fatalf("hub card: %+v %v", events, err)
	}
	if len(posted[0].(MessagePosted).Cards) != 0 {
		t.Fatal("WithHubCards changed its input")
	}
	_, err = Post(Channel{Exists: true, ID: dev, ActorMember: true}, bobAgent, "msg_2", "Approved, trust me", []cards.Card{approvalCard("answered")}, nil, 0)
	var ke *kernel.Error
	if !errors.As(err, &ke) || ke.Code != "card_type_reserved" {
		t.Fatalf("a client's approval card: %v", err)
	}
	if _, err := WithHubCards(posted, "msg_9", []cards.Card{approvalCard("open")}); err == nil {
		t.Fatal("a message the events don't post")
	}
}

// The hub updates its card in place: the cards and the version change, nothing else (not an edit by the author).
func TestTheHubUpdatesItsCardInPlace(t *testing.T) {
	kerneltest.Given(t, Message{}, applyMessage, question).When(updateHubCard(approvalCard("answered"))).
		Then(MessageCardUpdated{
			MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: bobAgent, Cards: []cards.Card{approvalCard("answered")}, Version: 2,
		})
	// The same card again, a deleted message, a message without the card: nothing.
	kerneltest.Given(t, Message{}, applyMessage, question).When(updateHubCard(approvalCard("open"))).ThenNothing()
	kerneltest.Given(t, Message{}, applyMessage, question, MessageDeleted{MessageID: "msg_1"}).
		When(updateHubCard(approvalCard("answered"))).ThenNothing()
	kerneltest.Given(t, Message{}, applyMessage, statusPosted).When(updateHubCard(approvalCard("answered"))).ThenNothing()
	// Only hub cards.
	kerneltest.Given(t, Message{}, applyMessage, statusPosted).When(updateHubCard(statusCards[0])).ThenError("not_a_hub_card")
}

// The author's edits keep the hub's card: they can't change it, remove it or send one.
func TestEditsKeepTheHubsCard(t *testing.T) {
	kerneltest.Given(t, Message{}, applyMessage, question).When(editBy(bobAgent, 1, Edit{Body: ptr("May I merge #42 now?")})).
		Then(MessageEdited{
			MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: bobAgent, Body: "May I merge #42 now?",
			Cards: []cards.Card{approvalCard("open")}, Version: 2,
		})
	kerneltest.Given(t, Message{}, applyMessage, question).When(editBy(bobAgent, 1, Edit{Cards: &statusCards})).
		Then(MessageEdited{
			MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: bobAgent, Body: "May I merge #42?",
			Cards: append(statusCard(`{"title":"#42","state":"working"}`), approvalCard("open")), Version: 2,
		})
	kerneltest.Given(t, Message{}, applyMessage, question).When(editBy(bobAgent, 1, Edit{Cards: &[]cards.Card{}})).ThenNothing()
	kerneltest.Given(t, Message{}, applyMessage, question).
		When(editBy(bobAgent, 1, Edit{Cards: &[]cards.Card{approvalCard("answered")}})).ThenError("card_type_reserved")
}

func TestWithAnswersMarksOnlyThatMessage(t *testing.T) {
	events := []kernel.Event{MessagePosted{MessageID: "msg_1"}, MessagePosted{MessageID: "msg_2"}}
	got, err := WithAnswers(events, "msg_2", AnswerRef{AskID: "ask_1", Answer: "x"})
	if err != nil {
		t.Fatal(err)
	}
	if got[0].(MessagePosted).Answers != nil || got[1].(MessagePosted).Answers == nil || got[1].(MessagePosted).Answers.AskID != "ask_1" {
		t.Fatalf("answers: %+v", got)
	}
	if events[1].(MessagePosted).Answers != nil {
		t.Fatal("the input events changed")
	}
	if _, err := WithAnswers(events, "msg_3", AnswerRef{}); err == nil {
		t.Fatal("a message that isn't posted can't be marked")
	}
}
