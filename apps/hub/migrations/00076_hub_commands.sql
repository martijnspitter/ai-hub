-- +goose Up
-- Hub commands (ADR-0038 amendment 1, #737): the commands every member has come from the hub's own extension, `hub`, which
-- hub-server embeds (no rows of its own: nothing to install or migrate). An invocation says where its command came from and,
-- for a hub command, the version of the hub extension it was recorded against: the daemon gets that prompt from the hub, and
-- an upgrade between run and start ends it instead of running other words. Projected from command.invoked (Reset empties it).
ALTER TABLE command_invocations ADD COLUMN source text NOT NULL DEFAULT 'linked'; -- hub | linked
ALTER TABLE command_invocations ADD COLUMN extension_version text NOT NULL DEFAULT ''; -- hub commands only

-- +goose Down
ALTER TABLE command_invocations DROP COLUMN extension_version;
ALTER TABLE command_invocations DROP COLUMN source;
