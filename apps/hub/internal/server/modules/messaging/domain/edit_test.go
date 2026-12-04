package domain

import (
	"encoding/json"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

func statusCard(data string) []cards.Card {
	return []cards.Card{{Type: "status", Version: 1, Data: json.RawMessage(data)}}
}

var (
	working       = statusCard(`{"title":"#87","state":"working"}`)
	statusPosted  = MessagePosted{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: bobAgent, Body: "Working on #87", Cards: working}
	statusVersion = 1
)

func editBy(editorID string, ifMatch int, e Edit) func(Message) ([]kernel.Event, error) {
	return func(m Message) ([]kernel.Event, error) { return EditMessage(m, editorID, ifMatch, e) }
}

func ptr[T any](v T) *T { return &v }

// The author moves a status card from working to done in place: the event holds the new content and version (#87).
func TestTheAuthorEditsTheirMessage(t *testing.T) {
	done := statusCard(`{ "title": "#87", "state": "done" }`)
	kerneltest.Given(t, Message{}, applyMessage, statusPosted).
		When(editBy(bobAgent, statusVersion, Edit{Body: ptr("  Done with #87 @bob "), Mentions: []string{bob}, Cards: &done})).
		Then(MessageEdited{
			MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: bobAgent, Body: "Done with #87 @bob", Mentions: []string{bob},
			Cards: statusCard(`{"title":"#87","state":"done"}`), Version: 2,
		})
	// Only the cards: the body stays; only the body: the cards stay; no cards: they go.
	kerneltest.Given(t, Message{}, applyMessage, statusPosted).When(editBy(bobAgent, 1, Edit{Cards: &done})).
		Then(MessageEdited{
			MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: bobAgent, Body: "Working on #87",
			Cards: statusCard(`{"title":"#87","state":"done"}`), Version: 2,
		})
	kerneltest.Given(t, Message{}, applyMessage, statusPosted).When(editBy(bobAgent, 1, Edit{Body: ptr("Still on #87")})).
		Then(MessageEdited{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: bobAgent, Body: "Still on #87", Cards: working, Version: 2})
	kerneltest.Given(t, Message{}, applyMessage, statusPosted).When(editBy(bobAgent, 1, Edit{Cards: &[]cards.Card{}})).
		Then(MessageEdited{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: bobAgent, Body: "Working on #87", Version: 2})
	// Each edit takes the version after the previous one.
	edited := MessageEdited{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: bobAgent, Body: "Still on #87", Cards: working, Version: 2}
	kerneltest.Given(t, Message{}, applyMessage, statusPosted, edited).When(editBy(bobAgent, 2, Edit{Cards: &done})).
		Then(MessageEdited{
			MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: bobAgent, Body: "Still on #87",
			Cards: statusCard(`{"title":"#87","state":"done"}`), Version: 3,
		})
}

func TestAnEditThatChangesNothingRecordsNothing(t *testing.T) {
	same := statusCard(`{ "title": "#87",  "state": "working" }`)
	kerneltest.Given(t, Message{}, applyMessage, statusPosted).
		When(editBy(bobAgent, 1, Edit{Body: ptr("Working on #87 "), Cards: &same})).ThenNothing()
}

func TestWhoMayNotEditAMessage(t *testing.T) {
	// Someone else; not even the owner of the agent that wrote it (ADR-0027), who may delete it.
	kerneltest.Given(t, ownedByBob, applyMessage, statusPosted).When(editBy(carol, 1, Edit{Body: ptr("mine now")})).
		ThenError("message_edit_forbidden")
	kerneltest.Given(t, ownedByBob, applyMessage, statusPosted).When(editBy(bob, 1, Edit{Body: ptr("from Bob")})).
		ThenError("message_edit_forbidden")
	// A message that doesn't exist (or is in a direct conversation the actor can't see).
	kerneltest.Given(t, Message{}, applyMessage).When(editBy(bobAgent, 1, Edit{Body: ptr("x")})).ThenError("thread_not_found")
	// A deleted message.
	kerneltest.Given(t, Message{}, applyMessage, statusPosted, deletedByAgent).When(editBy(bobAgent, 1, Edit{Body: ptr("x")})).
		ThenError("message_deleted")
}

func TestAStaleEditFails(t *testing.T) {
	edited := MessageEdited{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: bobAgent, Body: "Still on #87", Cards: working, Version: 2}
	kerneltest.Given(t, Message{}, applyMessage, statusPosted, edited).When(editBy(bobAgent, 1, Edit{Body: ptr("x")})).
		ThenError("message_version_mismatch")
}

func TestEditsAreCheckedLikePosts(t *testing.T) {
	bad := statusCard(`{"title":"#87","state":"paused"}`)
	unknown := []cards.Card{{Type: "progress", Version: 1, Data: json.RawMessage(`{}`)}}
	for code, e := range map[string]Edit{
		"invalid_card":      {Cards: &bad},
		"unknown_card_type": {Cards: &unknown},
		"empty_message":     {Body: ptr("  ")},
		"nothing_to_edit":   {},
	} {
		kerneltest.Given(t, Message{}, applyMessage, statusPosted).When(editBy(bobAgent, 1, e)).ThenError(code)
	}
}
