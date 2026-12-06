-- +goose Up
-- The messages that arrived while an agent's turn in a thread runs and wait for its next one (#367): the activity read
-- model names them, so the sender sees "your message is next". Ids in arrival order; empty when nothing waits.
ALTER TABLE thread_agent_activity ADD COLUMN queued_message_ids text[] NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE thread_agent_activity DROP COLUMN queued_message_ids;
