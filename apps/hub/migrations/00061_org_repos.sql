-- +goose Up
-- Org repos (#603, ADR-0013): the organisation curates its repo list. A row without added_at is only a suggestion
-- (a runner reported it, repo.discovered); an admin puts it on the list (repo.added) and takes it off (repo.removed,
-- the row stays: channels and threads keep their reference). Existing rows stay suggestions: an admin adds them.
ALTER TABLE repos
    ADD COLUMN name             text        NOT NULL DEFAULT '',
    ADD COLUMN default_branch   text        NOT NULL DEFAULT 'main',
    ADD COLUMN added_at         timestamptz,
    ADD COLUMN added_by_user_id text,
    ADD COLUMN removed_at       timestamptz,
    ALTER COLUMN discovered_at DROP NOT NULL,
    ALTER COLUMN discovered_by_agent_id DROP NOT NULL; -- a repo an admin adds may never have been reported

-- +goose Down
ALTER TABLE repos
    DROP COLUMN name,
    DROP COLUMN default_branch,
    DROP COLUMN added_at,
    DROP COLUMN added_by_user_id,
    DROP COLUMN removed_at;
