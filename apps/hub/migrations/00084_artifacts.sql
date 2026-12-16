-- +goose Up
-- Artifacts (ADR-0039, #786): immutable content a thread keeps beside its messages, typed by a kind from the hub's catalog.
-- The read model of `artifact.posted` and `artifact.withdrawn`: metadata only. The content is a file in the data directory
-- (HUB_DATA_DIR, blobs/sha256/<ab>/<sha256>), never a row, and not a projection: `hub admin rebuild` leaves it alone.
-- Not a foreign key to messages: a rebuild replays the log into both tables.
CREATE TABLE artifacts (
    id           text        PRIMARY KEY,
    kind         text        NOT NULL,
    thread_id    text        NOT NULL,
    author_id    text        NOT NULL,
    name         text        NOT NULL,
    rationale    text        NOT NULL DEFAULT '',
    media_type   text        NOT NULL,
    size         bigint      NOT NULL,
    sha256       text        NOT NULL,
    supersedes   text,
    withdrawn_at timestamptz,
    created_at   timestamptz NOT NULL
);

-- A thread's artifacts, in order (the limits count them).
CREATE INDEX artifacts_thread_idx ON artifacts (thread_id, id);
-- Which live artifacts name a blob: erasing a withdrawn one's file and sweeping orphans both ask.
CREATE INDEX artifacts_live_sha256_idx ON artifacts (sha256) WHERE withdrawn_at IS NULL;
-- The chain of versions walks down from an artifact to what supersedes it.
CREATE INDEX artifacts_supersedes_idx ON artifacts (supersedes) WHERE supersedes IS NOT NULL;

-- +goose Down
DROP TABLE artifacts;
