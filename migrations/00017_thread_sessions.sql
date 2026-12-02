-- +goose Up
-- Thread sessions (#14, ADR-0006): which harness session answers a thread for an agent, and which process holds it.
CREATE TABLE thread_sessions (
    id         text        PRIMARY KEY,                    -- ses_…
    agent_id   text        NOT NULL,
    thread_id  text        NOT NULL,                       -- the thread's root message id
    harness    text        NOT NULL,                       -- pi, claude-code, …
    resume_id  text        NOT NULL,                       -- the harness's own session id
    mode       text        NOT NULL CHECK (mode IN ('talk', 'work')),
    state      text        NOT NULL CHECK (state IN ('starting', 'working', 'waiting', 'idle', 'ended')),
    holder     text,                                       -- the process holding it, until held_until
    held_until timestamptz,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    seq        bigint      NOT NULL                        -- seq of thread_session.started: order + cursor
);
-- One open session per agent and thread.
CREATE UNIQUE INDEX thread_sessions_open ON thread_sessions (agent_id, thread_id) WHERE state <> 'ended';
CREATE INDEX thread_sessions_agent_seq ON thread_sessions (agent_id, seq DESC);

-- +goose Down
DROP TABLE thread_sessions;
