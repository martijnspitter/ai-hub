package domain

import (
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel/kerneltest"
)

// applyMessage folds events into a message's state.
func applyMessage(m Message, e kernel.Event) Message {
	switch ev := e.(type) {
	case MessagePosted:
		m.Exists, m.ID, m.ThreadID, m.SpaceID, m.AuthorID = true, ev.MessageID, ev.ThreadID, ev.SpaceID, ev.AuthorID
		m.Body, m.Mentions, m.Cards, m.Version = ev.Body, ev.Mentions, ev.Cards, 1
	case MessageEdited:
		m.Body, m.Mentions, m.Cards, m.Version = ev.Body, ev.Mentions, ev.Cards, ev.Version
	case MessageCardUpdated:
		m.Cards, m.Version = ev.Cards, ev.Version
	case MessageDeleted:
		m.Deleted = true
	}
	return m
}

var (
	bobsAgentPosted = MessagePosted{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: bobAgent, Body: "oops"}
	deletedByAgent  = MessageDeleted{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: bobAgent}
	ownedByBob      = Message{AuthorOwnerID: bob}
)

func deleteBy(by Deleter) func(Message) ([]kernel.Event, error) {
	return func(m Message) ([]kernel.Event, error) { return DeleteMessage(m, by, nil) }
}

func TestWhoMayDeleteAMessage(t *testing.T) {
	// The author, with their own token: here Bob's agent.
	kerneltest.Given(t, ownedByBob, applyMessage, bobsAgentPosted).When(deleteBy(Deleter{ActorID: bobAgent})).Then(deletedByAgent)
	// The owner, for their agent's message, signed in as themselves.
	kerneltest.Given(t, ownedByBob, applyMessage, bobsAgentPosted).When(deleteBy(Deleter{ActorID: bob, Person: true})).Then(deletedByAgent)
	// An admin, as themselves.
	kerneltest.Given(t, ownedByBob, applyMessage, bobsAgentPosted).When(deleteBy(Deleter{ActorID: carol, Person: true, Admin: true})).
		Then(deletedByAgent)
}

func TestWhoMayNotDeleteAMessage(t *testing.T) {
	// Someone else.
	kerneltest.Given(t, ownedByBob, applyMessage, bobsAgentPosted).When(deleteBy(Deleter{ActorID: carol, Person: true})).
		ThenError("message_delete_forbidden")
	// An agent never deletes its owner's messages, nor administers (ADR-0027).
	bobPosted := MessagePosted{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: bob, Body: "mine"}
	kerneltest.Given(t, Message{}, applyMessage, bobPosted).When(deleteBy(Deleter{ActorID: bobAgent})).ThenError("message_delete_forbidden")
	kerneltest.Given(t, Message{}, applyMessage, bobPosted).When(deleteBy(Deleter{ActorID: "agt_carol", Admin: true})).
		ThenError("message_delete_forbidden")
	// A message that doesn't exist (or is in a direct conversation the actor can't see).
	kerneltest.Given(t, Message{}, applyMessage).When(deleteBy(Deleter{ActorID: bob, Person: true, Admin: true})).ThenError("thread_not_found")
}

func TestDeletingADeletedMessageChangesNothing(t *testing.T) {
	kerneltest.Given(t, ownedByBob, applyMessage, bobsAgentPosted, deletedByAgent).When(deleteBy(Deleter{ActorID: bobAgent})).ThenNothing()
}

// With If-Match, only the version the deleter read is deleted (#87).
func TestDeletingWithIfMatch(t *testing.T) {
	deleteAt := func(version int) func(Message) ([]kernel.Event, error) {
		return func(m Message) ([]kernel.Event, error) { return DeleteMessage(m, Deleter{ActorID: bobAgent}, &version) }
	}
	edited := MessageEdited{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: bobAgent, Body: "fixed", Version: 2}
	kerneltest.Given(t, ownedByBob, applyMessage, bobsAgentPosted).When(deleteAt(1)).Then(deletedByAgent)
	kerneltest.Given(t, ownedByBob, applyMessage, bobsAgentPosted, edited).When(deleteAt(1)).ThenError("message_version_mismatch")
	kerneltest.Given(t, ownedByBob, applyMessage, bobsAgentPosted, edited).When(deleteAt(2)).Then(deletedByAgent)
}
