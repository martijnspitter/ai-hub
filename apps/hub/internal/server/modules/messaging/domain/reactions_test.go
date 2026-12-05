package domain

import (
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

var (
	annaPosted = MessagePosted{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: "usr_anna", Body: "flaky test?"}
	eyesAdded  = ReactionAdded{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: "usr_anna", Emoji: ReactionEyes}
)

func addReaction(emoji string, reacted bool) func(Message) ([]kernel.Event, error) {
	return func(m Message) ([]kernel.Event, error) { return AddReaction(m, reacted, emoji) }
}

func removeReaction(emoji string, reacted bool) func(Message) ([]kernel.Event, error) {
	return func(m Message) ([]kernel.Event, error) { return RemoveReaction(m, reacted, emoji) }
}

func TestAReactionIsRecordedOnce(t *testing.T) {
	kerneltest.Given(t, Message{}, applyMessage, annaPosted).When(addReaction(ReactionEyes, false)).Then(eyesAdded)
	// Reacting again, with the same emoji, changes nothing.
	kerneltest.Given(t, Message{}, applyMessage, annaPosted).When(addReaction(ReactionEyes, true)).ThenNothing()
}

func TestAReactionKeepsNoContent(t *testing.T) {
	// The event names the message, never what it said (nothing to redact when the message is deleted).
	if _, ok := ContentFields[TypeReactionAdded]; ok {
		t.Fatal("reaction events hold no message content")
	}
}

func TestOnlyTheFixedSetCanBeUsed(t *testing.T) {
	for _, emoji := range []string{"😀", "", "thumbsup", "👍👍"} {
		kerneltest.Given(t, Message{}, applyMessage, annaPosted).When(addReaction(emoji, false)).ThenError("reaction_not_allowed")
		kerneltest.Given(t, Message{}, applyMessage, annaPosted).When(removeReaction(emoji, false)).ThenError("reaction_not_allowed")
	}
	// ❤ with or without the variation selector is the same heart.
	kerneltest.Given(t, Message{}, applyMessage, annaPosted).When(addReaction("❤", false)).
		Then(ReactionAdded{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: "usr_anna", Emoji: ReactionHeart})
}

func TestAMessageYouCantSeeHasNothingToReactTo(t *testing.T) {
	kerneltest.Given(t, Message{}, func(m Message, e kernel.Event) Message {
		m = applyMessage(m, e)
		m.Exists = false
		return m
	}, annaPosted).When(addReaction(ReactionEyes, false)).ThenError("thread_not_found")
}

func TestADeletedMessageTakesNoReactions(t *testing.T) {
	deleted := MessageDeleted{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: "usr_anna"}
	kerneltest.Given(t, Message{}, applyMessage, annaPosted, deleted).When(addReaction(ReactionEyes, false)).ThenError("message_deleted")
	// Its reactions are gone, so taking one back is nothing.
	kerneltest.Given(t, Message{}, applyMessage, annaPosted, deleted).When(removeReaction(ReactionEyes, true)).ThenNothing()
}

func TestRemovingAReaction(t *testing.T) {
	removed := ReactionRemoved{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: "usr_anna", Emoji: ReactionEyes}
	kerneltest.Given(t, Message{}, applyMessage, annaPosted).When(removeReaction(ReactionEyes, true)).Then(removed)
	kerneltest.Given(t, Message{}, applyMessage, annaPosted).When(removeReaction(ReactionEyes, false)).ThenNothing()
}

func TestTheAgentsOwnerIsInTheEvent(t *testing.T) {
	kerneltest.Given(t, ownedByBob, applyMessage, bobsAgentPosted).When(addReaction(ReactionQuestion, false)).
		Then(ReactionAdded{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: bobAgent, AuthorOwnerID: bob, Emoji: ReactionQuestion})
}
