-- +goose Up
-- Session tokens, slice 5 (ADR-0034 "Scope asks", #277): a narrow session asks its owner for a named, time-boxed
-- widening. Read models of the scope request and the grant it becomes; the owner's approval card is an ask (ask_id).

-- A hold's start: the seq of the event that took the hold of a session (a start, or a hold by someone new or after the
-- previous one lapsed). A "this turn" grant is bound to the hold it was asked in, so it ends with that hold even when
-- the same (idle, resumable) session is held again.
ALTER TABLE thread_sessions ADD COLUMN hold_seq bigint NOT NULL DEFAULT 0;
UPDATE thread_sessions SET hold_seq = seq;

CREATE TABLE scope_requests (
    id          text        PRIMARY KEY,                    -- scp_…
    agent_id    text        NOT NULL,                       -- the agent whose session asks
    owner_id    text        NOT NULL,                       -- usr_…: who answers
    session_id  text        NOT NULL,                       -- ses_…: the session that asked
    runner_id   text        NOT NULL DEFAULT '',
    thread_id   text        NOT NULL,                       -- the session's thread
    hold_seq    bigint      NOT NULL,                       -- the hold the ask was made in (the turn)
    kind        text        NOT NULL CHECK (kind IN ('read_thread', 'post_in_channel')),
    target      text        NOT NULL,                       -- the thread (root message id) or channel (space id)
    duration    text        NOT NULL CHECK (duration IN ('turn', 'thread_24h')), -- what the session asked for
    trigger_actor_ids text[] NOT NULL DEFAULT '{}',         -- who triggered the turn: shown on the card
    state       text        NOT NULL CHECK (state IN ('open', 'granted', 'denied', 'expired')),
    granted_duration text   NOT NULL DEFAULT '',            -- what the owner chose
    ask_id      text        NOT NULL,                       -- the owner's approval card
    created_at  timestamptz NOT NULL,
    updated_at  timestamptz NOT NULL,
    seq         bigint      NOT NULL                        -- seq of scope.requested: order + cursor
);
CREATE UNIQUE INDEX scope_requests_ask ON scope_requests (ask_id);
CREATE INDEX scope_requests_session ON scope_requests (session_id, seq DESC);
CREATE INDEX scope_requests_agent ON scope_requests (agent_id, seq DESC);
CREATE INDEX scope_requests_open ON scope_requests (seq) WHERE state IN ('open', 'granted');

CREATE TABLE scope_grants (
    id          text        PRIMARY KEY,                    -- sgr_…
    request_id  text        NOT NULL,
    agent_id    text        NOT NULL,
    owner_id    text        NOT NULL,                       -- who granted it
    session_id  text        NOT NULL,
    runner_id   text        NOT NULL DEFAULT '',
    thread_id   text        NOT NULL,
    hold_seq    bigint      NOT NULL,
    kind        text        NOT NULL,
    target      text        NOT NULL,
    duration    text        NOT NULL CHECK (duration IN ('turn', 'thread_24h')),
    created_at  timestamptz NOT NULL,
    expires_at  timestamptz NOT NULL,                       -- never later than 24 h after it was granted
    revoked_at  timestamptz,
    seq         bigint      NOT NULL
);
-- The per-request check looks a grant up by agent and target (only when a session token misses its scope).
CREATE INDEX scope_grants_check ON scope_grants (agent_id, kind, target) WHERE revoked_at IS NULL;
CREATE UNIQUE INDEX scope_grants_request ON scope_grants (request_id);

-- +goose Down
DROP TABLE scope_grants;
DROP TABLE scope_requests;
ALTER TABLE thread_sessions DROP COLUMN hold_seq;
