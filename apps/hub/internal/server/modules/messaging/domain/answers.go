package domain

import "github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"

// AnswerRef (#341) is what an answer message says about the ask it answers, so nobody has to guess the pairing:
// the question, the ask's kind, and the answer with the option's label. The hub sets it (answer_ask, or a reply
// that answers a text ask, #271); an author can't. It copies what the question and the answer said, so deleting
// the answer message redacts it (ContentFields). Question copies the question message's text: deleting that message
// clears it and the answer stays (the event keeps it apart as MessagePosted.AnswersQuestion).
type AnswerRef struct {
	AskID             string `json:"ask_id"`
	QuestionMessageID string `json:"question_message_id"`
	Question          string `json:"question"`
	Kind              string `json:"kind"`
	Answer            string `json:"answer"`
	// AnswerLabel is what the answer is called to a reader: the option of a choice ask, "Approved" or "Denied"
	// for an approve ask, the text itself for a text ask.
	AnswerLabel string `json:"answer_label"`
	// Note (#406) is what a choice or approve answer came with, Markdown; empty when it came with none.
	Note string `json:"note,omitempty"`
}

// WithAnswers marks the message messageID that events post as the answer to ref.
func WithAnswers(events []kernel.Event, messageID string, ref AnswerRef) ([]kernel.Event, error) {
	out := append([]kernel.Event(nil), events...)
	for i, e := range out {
		posted, ok := e.(MessagePosted)
		if !ok || posted.MessageID != messageID {
			continue
		}
		// The question is a copy of another message's text: it lives apart, so deleting that message can redact it.
		posted.AnswersQuestion = ref.Question
		ref.Question = ""
		posted.Answers = &ref
		out[i] = posted
		return out, nil
	}
	return nil, ErrThreadNotFound
}
