-- +goose Up
-- The note an answer came with (#406) and the message the hub posted as the answer. The note is what the answer message
-- says too, so deleting that message clears it (answer_message_id finds the ask). Null for an answer without a note.
ALTER TABLE asks ADD COLUMN answer_note text;
ALTER TABLE asks ADD COLUMN answer_message_id text;

-- +goose Down
ALTER TABLE asks DROP COLUMN answer_message_id;
ALTER TABLE asks DROP COLUMN answer_note;
