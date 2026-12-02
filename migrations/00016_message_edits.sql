-- +goose Up
-- Editing messages (#87): a message's version (1 when posted, one more with every edit; what If-Match compares)
-- and when it was last edited.
ALTER TABLE messages ADD COLUMN version integer NOT NULL DEFAULT 1;
ALTER TABLE messages ADD COLUMN edited_at timestamptz;

-- +goose Down
ALTER TABLE messages DROP COLUMN edited_at, DROP COLUMN version;
