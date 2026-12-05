-- +goose Up
-- What an agent is doing in a thread, for everyone who can read the thread (#279): "will pick this up", "starting",
-- "pondering", "waiting", a failed turn. A read model of other modules' events (wake.*, ask.*, thread_session.*,
-- message.posted), filled by the activity projector; one row per (thread, agent), 'idle' when nothing is going on.
CREATE TABLE thread_agent_activity (
    thread_id      text        NOT NULL,
    agent_id       text        NOT NULL,
    state          text        NOT NULL CHECK (state IN ('queued', 'needs_approval', 'starting', 'working', 'waiting', 'failed', 'idle')),
    runner_offline boolean     NOT NULL DEFAULT false,
    ask_id         text,                      -- the wake ask, while the owner is asked
    request_id     text,                      -- the wake request this row waits on
    since          timestamptz NOT NULL,      -- when the state last changed
    changed_by     text        NOT NULL,      -- the event that last changed it: the policy announces exactly those
    PRIMARY KEY (thread_id, agent_id)
);
CREATE INDEX thread_agent_activity_ask ON thread_agent_activity (ask_id) WHERE ask_id IS NOT NULL;
CREATE INDEX thread_agent_activity_request ON thread_agent_activity (request_id) WHERE request_id IS NOT NULL;
CREATE INDEX thread_agent_activity_changed ON thread_agent_activity (changed_by);

-- Which thread a session answers, so a session's hold can be told to the thread's readers.
CREATE TABLE thread_activity_sessions (
    session_id text PRIMARY KEY,
    thread_id  text NOT NULL,
    agent_id   text NOT NULL
);

-- +goose Down
DROP TABLE thread_activity_sessions;
DROP TABLE thread_agent_activity;
