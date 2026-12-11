-- +goose Up
-- A command invocation's run (ADR-0038, #430 slice 2): the daemon on the agent's runner takes a queued one (command.started)
-- and reports how it ended (command.finished). scope is the invoking event's scope, so the later events reach exactly the
-- readers of the thread (or of the agent's unit when no thread was named). reason is the daemon's own short sentence for a
-- failed one: never a prompt's text, a path or the turn's output.
ALTER TABLE command_invocations
    ADD COLUMN scope       text        NOT NULL DEFAULT '',
    ADD COLUMN reason      text        NOT NULL DEFAULT '',
    ADD COLUMN runner_id   text,
    ADD COLUMN started_at  timestamptz,
    ADD COLUMN finished_at timestamptz;

-- +goose Down
ALTER TABLE command_invocations
    DROP COLUMN scope, DROP COLUMN reason, DROP COLUMN runner_id, DROP COLUMN started_at, DROP COLUMN finished_at;
