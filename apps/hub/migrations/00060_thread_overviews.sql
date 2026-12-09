-- +goose Up
-- A thread's Overview (#548): the one summary of where it stands, kept current by its agents. A read model of
-- thread.overview_updated (and of the deprecated status@1 cards, which the projector reads as updates).
-- status is what the agent stated; the one shown is derived on read (idle, running, waiting, blocked, done).
CREATE TABLE thread_overviews (
    thread_id   text PRIMARY KEY,
    version     integer     NOT NULL,
    status      text        NOT NULL DEFAULT 'idle',
    goal        text        NOT NULL DEFAULT '',
    decisions   jsonb       NOT NULL DEFAULT '[]',
    open_points jsonb       NOT NULL DEFAULT '[]',
    steps       jsonb       NOT NULL DEFAULT '[]',
    updated_at  timestamptz NOT NULL,
    updated_by  text        NOT NULL
);

-- What each update changed, for the Overview's Activity: status and goal only when the update set them.
CREATE TABLE thread_overview_updates (
    thread_id text        NOT NULL,
    version   integer     NOT NULL,
    at        timestamptz NOT NULL,
    actor_id  text        NOT NULL,
    fields    text[]      NOT NULL,
    status    text,
    goal      text,
    PRIMARY KEY (thread_id, version)
);

-- +goose Down
DROP TABLE thread_overview_updates;
DROP TABLE thread_overviews;
