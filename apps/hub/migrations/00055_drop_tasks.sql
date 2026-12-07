-- +goose Up
-- Hub tasks are removed (#515, #435, ADR-0010 amendment): the tasks read model and its view go. The task.* events stay in the
-- log (ADR-0015: events are immutable); no projector reads them any more, so a rebuild skips them. Nothing else referenced
-- the table.
DROP VIEW tasks_with_ready;
DROP TABLE tasks;

-- +goose Down
-- The shape migrations 00026 and 00050 left. The rows are not restored: nothing projects them any more.
CREATE TABLE tasks (
    id               text             PRIMARY KEY,
    thread_id        text             NOT NULL UNIQUE,
    space_id         text             NOT NULL,
    channel          text             NOT NULL,
    title            text             NOT NULL,
    state            text             NOT NULL CHECK (state IN ('open', 'claimed', 'held', 'done', 'failed', 'cancelled')),
    labels           jsonb            NOT NULL DEFAULT '{}',
    depends_on       text[]           NOT NULL DEFAULT '{}',
    assignee_hint    text,
    refs             text[]           NOT NULL DEFAULT '{}',
    created_by       text             NOT NULL,
    claimed_by       text,
    claimed_at       timestamptz,
    lease_expires_at timestamptz,
    result           text             NOT NULL DEFAULT '',
    evidence         jsonb            NOT NULL DEFAULT '[]',
    created_at       timestamptz      NOT NULL,
    updated_at       timestamptz      NOT NULL,
    sort_key         double precision NOT NULL DEFAULT 0
);
CREATE INDEX tasks_channel ON tasks (channel, id);
CREATE INDEX tasks_open ON tasks (id) WHERE state IN ('open', 'claimed');
CREATE INDEX tasks_queue ON tasks (sort_key, id);
CREATE VIEW tasks_with_ready AS
SELECT tasks.*,
       NOT EXISTS (SELECT 1 FROM tasks d WHERE d.id = ANY (tasks.depends_on) AND d.state <> 'done') AS dependencies_done,
       tasks.state = 'open' AND NOT EXISTS (SELECT 1 FROM tasks d WHERE d.id = ANY (tasks.depends_on) AND d.state <> 'done') AS ready,
       (CASE WHEN tasks.state IN ('open', 'claimed', 'held') THEN
           (SELECT count(*) + 1 FROM tasks o WHERE o.state IN ('open', 'claimed', 'held') AND (o.sort_key, o.id) < (tasks.sort_key, tasks.id))
        ELSE 0 END)::integer AS queue_position
FROM tasks;
