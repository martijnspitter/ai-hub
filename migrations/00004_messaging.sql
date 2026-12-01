-- +goose Up
-- Read models for the messaging module (channels now; direct conversations in #24).
CREATE TABLE spaces (
    id               text        PRIMARY KEY,                -- spc_…
    kind             text        NOT NULL CHECK (kind IN ('channel', 'direct')),
    name             text,                                   -- channels only
    topic            text        NOT NULL DEFAULT '',
    created_by       text        NOT NULL,
    created_at       timestamptz NOT NULL,
    last_activity_at timestamptz
);
CREATE UNIQUE INDEX spaces_channel_name ON spaces (name) WHERE kind = 'channel';

CREATE TABLE space_members (
    space_id  text        NOT NULL REFERENCES spaces (id),
    actor_id  text        NOT NULL,                          -- usr_… or agt_…
    joined_at timestamptz NOT NULL,
    PRIMARY KEY (space_id, actor_id)
);

CREATE TABLE messages (
    id         text        PRIMARY KEY,                      -- msg_…
    thread_id  text        NOT NULL,                         -- the root message's id
    space_id   text        NOT NULL REFERENCES spaces (id),
    author_id  text        NOT NULL,
    body       text        NOT NULL,
    via        jsonb       NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL,
    seq        bigint      NOT NULL                          -- event seq: total order
);
CREATE INDEX messages_thread_seq ON messages (thread_id, seq);

CREATE TABLE threads (
    id               text        PRIMARY KEY,                -- = root message id
    space_id         text        NOT NULL REFERENCES spaces (id),
    reply_count      integer     NOT NULL DEFAULT 0,
    last_activity_at timestamptz NOT NULL,
    last_seq         bigint      NOT NULL                    -- seq of the latest message: activity order + cursor
);
CREATE INDEX threads_space_activity ON threads (space_id, last_seq DESC);

-- +goose Down
DROP TABLE threads;
DROP TABLE messages;
DROP TABLE space_members;
DROP TABLE spaces;
