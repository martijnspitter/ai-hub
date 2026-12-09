-- +goose Up
-- A quiet note on a session (#608): how many person-triggered turns acted before saying in the thread what they would
-- do, and the tool of the last one. The fact and a tool name only (ADR-0012). The sessions module's read model.
ALTER TABLE thread_sessions
    ADD COLUMN acted_before_saying      integer NOT NULL DEFAULT 0,
    ADD COLUMN acted_before_saying_tool text;

-- +goose Down
ALTER TABLE thread_sessions DROP COLUMN acted_before_saying_tool, DROP COLUMN acted_before_saying;
