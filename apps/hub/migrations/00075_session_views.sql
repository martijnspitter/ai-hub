-- +goose Up
-- Watch live (#706): the viewers a runner's daemon can open a session's live view in (runner.inventory_reported,
-- `rex` when it found Rex; empty when none), and the owner's requests to open one (runner.view_requested, answered by
-- runner.view_answered). A request names ids and a viewer, never a path or a transcript (ADR-0006, ADR-0013). Projected
-- by the sessions module.
ALTER TABLE runners ADD COLUMN can_open_views text[] NOT NULL DEFAULT '{}';

CREATE TABLE session_view_requests (
    id           text        PRIMARY KEY,
    session_id   text        NOT NULL,
    thread_id    text        NOT NULL,
    agent_id     text        NOT NULL,
    runner_id    text        NOT NULL,
    owner_id     text        NOT NULL,
    viewer       text        NOT NULL,
    state        text        NOT NULL DEFAULT 'requested',
    notice       text        NOT NULL DEFAULT '',
    requested_at timestamptz NOT NULL,
    answered_at  timestamptz,
    seq          bigint      NOT NULL
);
-- The runner's waiting requests, oldest first; and the owner's recent one for a session.
CREATE INDEX session_view_requests_runner ON session_view_requests (runner_id, requested_at) WHERE state = 'requested';
CREATE INDEX session_view_requests_session ON session_view_requests (session_id, requested_at DESC);

-- +goose Down
DROP TABLE session_view_requests;
ALTER TABLE runners DROP COLUMN can_open_views;
