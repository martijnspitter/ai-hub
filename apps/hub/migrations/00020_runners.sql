-- +goose Up
-- Runners (#11, ADR-0006): the machines that run an agent's sessions, registered by its owner with an Ed25519 public
-- key. Projected from runner.registered / runner.presence_changed / runner.inventory_reported / runner.revoked.
CREATE TABLE runners (
    id                  text        PRIMARY KEY,                   -- run_…
    agent_id            text        NOT NULL REFERENCES agents (id),
    user_id             text        NOT NULL REFERENCES users (id), -- the owner who registered it
    name                text        NOT NULL,                      -- e.g. "hub daemon on anna-mbp"
    public_key          text        NOT NULL,                      -- Ed25519, base64url without padding
    presence            text        NOT NULL CHECK (presence IN ('working', 'idle', 'offline')),
    presence_changed_at timestamptz NOT NULL,
    harnesses           text[]      NOT NULL DEFAULT '{}',         -- e.g. {claude-code,pi}
    repos               text[]      NOT NULL DEFAULT '{}',         -- normalised remotes only, never local paths (ADR-0013)
    registered_at       timestamptz NOT NULL,
    revoked_at          timestamptz
);
CREATE INDEX runners_agent ON runners (agent_id);

-- Tokens a runner got for its signed assertions: they stop working the moment the runner is revoked. The key is
-- deferred so a rebuild can replace the runners read model (migrations/README.md).
ALTER TABLE api_tokens
    ADD COLUMN runner_id text REFERENCES runners (id) DEFERRABLE INITIALLY IMMEDIATE;
CREATE INDEX api_tokens_runner ON api_tokens (runner_id) WHERE runner_id IS NOT NULL;

-- Assertion ids (jti) a runner already used, until the assertion expires: each assertion is accepted once.
-- Operational state, not projected.
CREATE TABLE runner_assertions (
    runner_id  text        NOT NULL REFERENCES runners (id) DEFERRABLE INITIALLY IMMEDIATE,
    jti        text        NOT NULL,
    expires_at timestamptz NOT NULL,
    PRIMARY KEY (runner_id, jti)
);

-- +goose Down
DROP TABLE runner_assertions;
DROP INDEX api_tokens_runner;
-- Without runner_id, a runner's token would outlive its runner's revocation: drop them first.
DELETE FROM api_tokens WHERE runner_id IS NOT NULL;
ALTER TABLE api_tokens DROP COLUMN runner_id;
DROP TABLE runners;
