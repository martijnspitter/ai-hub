-- +goose Up
-- Why a session ended on its own (#286): `idle_timeout` when nobody would resume it. Null for every other end.
ALTER TABLE thread_sessions ADD COLUMN end_reason text;
-- The hub's idle sweep looks for idle sessions by when they were last updated.
CREATE INDEX thread_sessions_idle ON thread_sessions (updated_at) WHERE state = 'idle';

-- +goose Down
DROP INDEX thread_sessions_idle;
ALTER TABLE thread_sessions DROP COLUMN end_reason;
