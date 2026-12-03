-- +goose Up
-- Thread grants (#156, ADR-0008): the owner approved a sender's follow-ups in one thread, so they wake the agent in
-- talk mode without a new ask until expires_at, unless revoked. Projected from wake.grant_created and
-- wake.grant_revoked; only the owner sees them.
CREATE TABLE wake_grants (
    id         text        PRIMARY KEY, -- wgr_…
    agent_id   text        NOT NULL,
    owner_id   text        NOT NULL,
    thread_id  text        NOT NULL,
    sender_id  text        NOT NULL,    -- the one sender it covers
    ask_id     text        NOT NULL,    -- the wake ask whose answer made it
    created_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    seq        bigint      NOT NULL     -- seq of wake.grant_created: order + cursor
);
CREATE INDEX wake_grants_thread ON wake_grants (agent_id, thread_id);
CREATE INDEX wake_grants_owner ON wake_grants (owner_id, seq DESC);

-- +goose Down
DROP TABLE wake_grants;
