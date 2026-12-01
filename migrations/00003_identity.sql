-- +goose Up
-- Read models for the identity module, projected from user.joined / agent.registered (ADR-0005).
CREATE TABLE users (
    id           text        PRIMARY KEY,           -- usr_…
    handle       text        NOT NULL UNIQUE,       -- @martijn
    email        text        NOT NULL UNIQUE,
    display_name text        NOT NULL,
    avatar_url   text        NOT NULL DEFAULT '',
    role         text        NOT NULL CHECK (role IN ('admin', 'member')),
    provider     text        NOT NULL,              -- login provider id, e.g. dev, google
    subject      text        NOT NULL,              -- the provider's stable user id
    created_at   timestamptz NOT NULL,
    UNIQUE (provider, subject)
);

CREATE TABLE agents (
    id            text        PRIMARY KEY,          -- agt_…
    kind          text        NOT NULL CHECK (kind IN ('personal', 'service')),
    handle        text        NOT NULL UNIQUE,      -- @martijn/agent
    display_name  text        NOT NULL,             -- Martijn's agent
    owner_user_id text        REFERENCES users (id),
    created_at    timestamptz NOT NULL
);
-- Every person has exactly one personal agent.
CREATE UNIQUE INDEX agents_one_personal_per_user ON agents (owner_user_id) WHERE kind = 'personal';

-- Credentials are operational state, not domain facts: they live outside the event log, and only hashes are stored.
CREATE TABLE api_tokens (
    id           text        PRIMARY KEY,           -- tok_…
    user_id      text        NOT NULL REFERENCES users (id),
    token_hash   text        NOT NULL UNIQUE,       -- sha256 of the token
    name         text        NOT NULL,              -- e.g. "hub CLI on martijn-mbp"
    created_at   timestamptz NOT NULL DEFAULT now(),
    expires_at   timestamptz NOT NULL,
    last_used_at timestamptz,
    revoked_at   timestamptz
);
CREATE INDEX api_tokens_user ON api_tokens (user_id);

-- +goose Down
DROP TABLE api_tokens;
DROP TABLE agents;
DROP TABLE users;
