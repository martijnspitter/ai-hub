-- +goose Up
-- Swarms (#175): swarm channels are a third kind of space, archived when the work is done; a swarm and its sub-agents
-- are the swarms module's read model.
ALTER TABLE spaces DROP CONSTRAINT spaces_kind_check;
ALTER TABLE spaces ADD CONSTRAINT spaces_kind_check CHECK (kind IN ('channel', 'direct', 'swarm'));
ALTER TABLE spaces ADD COLUMN archived_at timestamptz;

CREATE TABLE swarms (
    id             text        PRIMARY KEY,                 -- swm_…
    agent_id       text        NOT NULL,                    -- the personal agent that leads it
    title          text        NOT NULL,
    channel_id     text        NOT NULL,                    -- its swarm channel (spc_…): not a foreign key, another module's read model
    state          text        NOT NULL CHECK (state IN ('working', 'stopped')),
    max_sub_agents integer     NOT NULL,
    key_hash       text        NOT NULL,                    -- SHA-256 (hex) of the swarm key of the owner's work-mode turn that started it
    created_at     timestamptz NOT NULL,
    updated_at     timestamptz NOT NULL,
    seq            bigint      NOT NULL                     -- seq of swarm.started: order + cursor
);
CREATE INDEX swarms_agent_seq ON swarms (agent_id, seq DESC);

CREATE TABLE swarm_sub_agents (
    swarm_id      text        NOT NULL REFERENCES swarms (id),
    number        integer     NOT NULL,                     -- "sub-agent 2"
    thread_id     text        NOT NULL,                     -- its brief's thread in the swarm channel
    brief         text        NOT NULL,
    reason        text,                                     -- why it failed, when the runner says
    state         text        NOT NULL CHECK (state IN ('requested', 'running', 'stopping', 'done', 'failed', 'stopped')),
    runner_id     text,                                     -- the runner that runs it
    cost_usd      double precision,                                 -- reported by the harness, when it says
    input_tokens  bigint,
    output_tokens bigint,
    created_at    timestamptz NOT NULL,
    updated_at    timestamptz NOT NULL,
    PRIMARY KEY (swarm_id, number)
);

-- +goose Down
DROP TABLE swarm_sub_agents;
DROP TABLE swarms;
ALTER TABLE spaces DROP COLUMN archived_at;
ALTER TABLE spaces DROP CONSTRAINT spaces_kind_check;
ALTER TABLE spaces ADD CONSTRAINT spaces_kind_check CHECK (kind IN ('channel', 'direct'));
