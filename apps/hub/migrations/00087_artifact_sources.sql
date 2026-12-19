-- +goose Up
-- What a diff artifact is a diff of (#445): `pr:acme/web-app#812` and the commit its head is, from `artifact.posted`. A thread opens the
-- diff of a pull request once and a push adds a version, so the hub looks a pull request's diff up by this key: in a thread (the
-- stored one is returned) and across threads (a push adds a version to every thread that holds one). Diffs posted before this have none.
ALTER TABLE artifacts ADD COLUMN source   text NOT NULL DEFAULT '';
ALTER TABLE artifacts ADD COLUMN revision text NOT NULL DEFAULT '';

CREATE INDEX artifacts_source_idx ON artifacts (source, thread_id, id) WHERE source <> '';

-- +goose Down
DROP INDEX artifacts_source_idx;
ALTER TABLE artifacts DROP COLUMN revision;
ALTER TABLE artifacts DROP COLUMN source;
