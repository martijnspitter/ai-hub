-- +goose Up
-- The question an answer message answers (#341): {ask_id, question_message_id, question, kind, answer, answer_label}.
-- NULL for every other message. It holds what the question and the answer said, so deleting the message clears it.
ALTER TABLE messages ADD COLUMN answers jsonb;

-- +goose Down
ALTER TABLE messages DROP COLUMN answers;
