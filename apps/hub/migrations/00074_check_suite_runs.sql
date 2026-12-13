-- +goose Up
-- How many runs GitHub says a check suite has (latest_check_runs_count; #713): a suite with none (a deploy app on a repo it
-- ignores) stays queued forever and must not hold a CI. NULL: unknown, and for runs. Projected (Reset empties it).
ALTER TABLE github_checks ADD COLUMN runs bigint;

-- +goose Down
ALTER TABLE github_checks DROP COLUMN runs;
