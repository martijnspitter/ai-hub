-- +goose Up
-- Swarms in the web (#191): the owner asks the holder of a running session to stop its turn
-- (thread_session.stop_requested), and sets how their agent's swarms run (swarm.settings_updated).
ALTER TABLE thread_sessions ADD COLUMN stop_requested_at timestamptz; -- set while the holder is asked to stop; cleared when released

CREATE TABLE swarm_settings (
    agent_id        text        PRIMARY KEY,                -- the personal agent: not a foreign key, another module's read model
    model           text        NOT NULL DEFAULT '',        -- '' = the daemon's default
    sub_agent_model text        NOT NULL DEFAULT '',
    max_sub_agents  integer     NOT NULL DEFAULT 0,         -- 0 = the hub's limit
    updated_at      timestamptz NOT NULL
);

-- +goose Down
DROP TABLE swarm_settings;
ALTER TABLE thread_sessions DROP COLUMN stop_requested_at;
