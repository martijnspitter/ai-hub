-- +goose Up
-- What a session's turns used (#297): one row per turn the daemon reported. Numbers only (ADR-0012): no prompt,
-- output, file name or any text, and the model is an identifier. The sessions module's read model.
CREATE TABLE session_usage (
    seq                bigint           PRIMARY KEY,          -- seq of thread_session.usage_reported
    session_id         text             NOT NULL,
    agent_id           text             NOT NULL,
    thread_id          text             NOT NULL,
    harness            text             NOT NULL,
    swarm_id           text,                                  -- the swarm a sub-agent's turn worked for: not a foreign key, another module's read model
    model              text,
    input_tokens       bigint,
    output_tokens      bigint,
    cache_read_tokens  bigint,
    cache_write_tokens bigint,
    cost_usd           double precision,                      -- null when the harness didn't say
    at                 timestamptz      NOT NULL
);
CREATE INDEX session_usage_agent_at ON session_usage (agent_id, at DESC);
CREATE INDEX session_usage_swarm ON session_usage (swarm_id) WHERE swarm_id IS NOT NULL;

-- +goose Down
DROP TABLE session_usage;
