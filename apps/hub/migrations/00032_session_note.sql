-- +goose Up
-- Why a session waits (#184): the commands the harness was denied in work mode, redacted and truncated by the hub.
-- Set by the holder's hold, cleared by the next hold without one and by a release.
ALTER TABLE thread_sessions ADD COLUMN note text;

-- +goose Down
ALTER TABLE thread_sessions DROP COLUMN note;
