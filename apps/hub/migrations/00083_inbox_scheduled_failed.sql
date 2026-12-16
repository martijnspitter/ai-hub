-- +goose Up
-- Send later (#309): a scheduled message that could not be posted puts an item of kind scheduled_message_failed in its
-- author's inbox. It points at the scheduled message (scheduled_id) instead of a posted one; its message_id, thread_id and
-- space_id are the ids the message would have had.
ALTER TABLE inbox_items ADD COLUMN scheduled_id text NOT NULL DEFAULT '';
CREATE INDEX inbox_items_scheduled ON inbox_items (scheduled_id) WHERE scheduled_id <> '';
ALTER TABLE inbox_items DROP CONSTRAINT inbox_items_kind_check;
ALTER TABLE inbox_items ADD CONSTRAINT inbox_items_kind_check
    CHECK (kind IN ('mention', 'dm', 'reply', 'ask', 'follow', 'confused', 'scheduled_message_failed'));

-- +goose Down
DELETE FROM inbox_items WHERE kind = 'scheduled_message_failed';
ALTER TABLE inbox_items DROP CONSTRAINT inbox_items_kind_check;
ALTER TABLE inbox_items ADD CONSTRAINT inbox_items_kind_check CHECK (kind IN ('mention', 'dm', 'reply', 'ask', 'follow', 'confused'));
DROP INDEX inbox_items_scheduled;
ALTER TABLE inbox_items DROP COLUMN scheduled_id;
