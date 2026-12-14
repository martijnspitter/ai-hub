-- +goose Up
-- A command's `reference` argument (#732): the pull request or issue it names, as the hub resolved it when the invocation was
-- recorded (title, state and CI from the thread's references, or a typed one with state `unknown`), by argument id. Projected
-- from command.invoked (Reset empties it).
ALTER TABLE command_invocations ADD COLUMN refs jsonb NOT NULL DEFAULT '{}'::jsonb;

-- +goose Down
ALTER TABLE command_invocations DROP COLUMN refs;
