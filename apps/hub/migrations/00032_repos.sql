-- +goose Up
-- Repos (ADR-0013, #149): the hub records a repo the first time a runner's inventory reports it. A repo is its
-- normalised remote, never a local path (ADR-0002). Projected from repo.discovered.
CREATE TABLE repos (
    id                     text        PRIMARY KEY,                     -- repo_…
    remote                 text        NOT NULL UNIQUE,                 -- github.com/acme/web-app
    discovered_at          timestamptz NOT NULL,
    discovered_by_agent_id text        NOT NULL REFERENCES agents (id)  -- the agent whose runner reported it first
);

-- ForgetIdempotencyKeys deletes by age (DELETE … WHERE created_at < $1); without this it scans the whole table.
CREATE INDEX idempotency_keys_created_at ON idempotency_keys (created_at);

-- +goose Down
DROP INDEX idempotency_keys_created_at;
DROP TABLE repos;
