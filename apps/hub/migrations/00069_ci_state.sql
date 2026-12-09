-- +goose Up
-- CI state of the pull requests threads reference (ADR-0037 decision 4, #424): the checks of a commit, from check_suite and check_run
-- deliveries and from the reconciliation fetch, and which finished CIs were announced. Projected (Reset empties them).
ALTER TABLE github_items ADD COLUMN head_sha text NOT NULL DEFAULT '';
CREATE INDEX github_items_head_sha ON github_items (head_sha) WHERE head_sha <> '';

-- One row per check suite or run of a commit; check_key tells a re-run from another check (suite:<id>, run:<app>:<name>).
CREATE TABLE github_checks (
    repo_key   text        NOT NULL,
    head_sha   text        NOT NULL,
    check_key  text        NOT NULL,
    kind       text        NOT NULL, -- suite | run
    name       text        NOT NULL,
    status     text        NOT NULL,
    conclusion text        NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (repo_key, head_sha, check_key)
);

-- A finished CI is announced once per commit and verdict: the row says which event finished it, which the policy that tells
-- the thread and wakes the agent reads, and that a repeated delivery or fetch finds taken.
CREATE TABLE github_ci_finished (
    repo_key text   NOT NULL,
    head_sha text   NOT NULL,
    outcome  text   NOT NULL, -- passed | failed
    event_id text   NOT NULL,
    done     bigint NOT NULL,
    total    bigint NOT NULL,
    failed   bigint NOT NULL,
    PRIMARY KEY (repo_key, head_sha, outcome)
);
CREATE INDEX github_ci_finished_event ON github_ci_finished (event_id);

-- +goose Down
DROP TABLE github_ci_finished;
DROP TABLE github_checks;
DROP INDEX github_items_head_sha;
ALTER TABLE github_items DROP COLUMN head_sha;
