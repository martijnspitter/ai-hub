-- +goose Up
-- Tasks (#174, ADR-0010): granular claimable work, a thread with state. Projected from the task.* events. A task is
-- ready when it is open and every task in depends_on is done (computed in queries, not stored). Not referenced by any
-- table; thread_id and space_id are not foreign keys because rebuilding the messaging read models empties them first.
CREATE TABLE tasks (
    id               text        PRIMARY KEY, -- tsk_…
    thread_id        text        NOT NULL UNIQUE, -- the thread's root message id: one task per thread
    space_id         text        NOT NULL,
    channel          text        NOT NULL,    -- the channel's name
    title            text        NOT NULL,
    state            text        NOT NULL CHECK (state IN ('open', 'claimed', 'done', 'failed', 'cancelled')),
    labels           jsonb       NOT NULL DEFAULT '{}',
    depends_on       text[]      NOT NULL DEFAULT '{}',
    assignee_hint    text,                    -- an actor id
    refs             text[]      NOT NULL DEFAULT '{}',
    created_by       text        NOT NULL,
    claimed_by       text,                    -- the agent, while claimed
    claimed_at       timestamptz,
    lease_expires_at timestamptz,
    result           text        NOT NULL DEFAULT '', -- the completion note, or the reason it failed
    evidence         jsonb       NOT NULL DEFAULT '[]',
    created_at       timestamptz NOT NULL,
    updated_at       timestamptz NOT NULL
);
CREATE INDEX tasks_channel ON tasks (channel, id);
CREATE INDEX tasks_open ON tasks (id) WHERE state IN ('open', 'claimed');

-- A task with what it needs to be claimed: every task it depends on is done (a dependency that doesn't exist counts as
-- done: they are checked when a task is created), and ready when it is open on top of that.
CREATE VIEW tasks_with_ready AS
SELECT tasks.*,
       NOT EXISTS (SELECT 1 FROM tasks d WHERE d.id = ANY (tasks.depends_on) AND d.state <> 'done') AS dependencies_done,
       tasks.state = 'open' AND NOT EXISTS (SELECT 1 FROM tasks d WHERE d.id = ANY (tasks.depends_on) AND d.state <> 'done') AS ready
FROM tasks;

-- +goose Down
DROP VIEW tasks_with_ready;
DROP TABLE tasks;
