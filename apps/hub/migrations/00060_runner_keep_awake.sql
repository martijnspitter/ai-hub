-- +goose Up
-- Keeping a runner's computer awake while its daemon runs a turn (#572): the owner's setting (runner.keep_awake_set),
-- and whether the daemon holds its idle-sleep assertion now (runner.keeping_awake_changed). Off by default.
ALTER TABLE runners
    ADD COLUMN keep_awake    boolean NOT NULL DEFAULT false,
    ADD COLUMN keeping_awake boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE runners DROP COLUMN keeping_awake, DROP COLUMN keep_awake;
