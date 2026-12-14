-- +goose Up
-- The app a check belongs to (#742): a check suite GitHub says has no runs holds a CI only when its app runs checks on the commit
-- (GitHub Actions requests one suite per workflow before its first job starts; Vercel never runs). Runs get it from their key
-- (run:<app>:<name>). Empty: unknown (rows from before; such a suite is ignored as before). Projected (Reset empties it).
ALTER TABLE github_checks ADD COLUMN app text NOT NULL DEFAULT '';
UPDATE github_checks SET app = split_part(check_key, ':', 2) WHERE kind = 'run';

-- +goose Down
ALTER TABLE github_checks DROP COLUMN app;
