-- +goose Up
-- A runner's setup checks (#798, runner.inventory_reported): the daemon's version and one {id, status, fix} per check of
-- this machine's setup for the hub (the hub skill, the harness, the daemon's service). Ids, statuses and commands only:
-- no path of the machine and nothing secret (ADR-0013, ADR-0030).
ALTER TABLE runners ADD COLUMN setup jsonb NOT NULL DEFAULT '{"version": "", "checks": []}';

-- +goose Down
ALTER TABLE runners DROP COLUMN setup;
