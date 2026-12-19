-- +goose Up
-- The place in a diff a message is about (#444, docs/design/diff-view.md §6): {kind, diff_id, path, side, line, end_line | hunk}, and the
-- quote the hub derived from the stored diff when the message was posted: {path, old_path, lines, truncated}. NULL for every other message.
-- The quote holds diff text, so deleting the message clears both (messaging's ContentFields). Projected: a rebuild replays them from message.posted.
ALTER TABLE messages ADD COLUMN anchor jsonb;
ALTER TABLE messages ADD COLUMN quote jsonb;

-- +goose Down
ALTER TABLE messages DROP COLUMN quote;
ALTER TABLE messages DROP COLUMN anchor;
