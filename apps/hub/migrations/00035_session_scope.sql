-- +goose Up
-- Session tokens, slice 1 (ADR-0034, #273): what a token is scoped to. Nothing mints them yet (slice 2): the scope check
-- reads these columns, and tests insert tokens that carry them. NULL scope = an ordinary token, unscoped as before.
--   brief:  a sub-agent's token, valid on its brief thread (thread_id) and for tasks
--   thread: a session woken by someone else: writes in thread_id, reads what the agent and trigger_actor_id can both see
--   agent:  the owner's own turn: everything the agent can do, minus token and runner administration
ALTER TABLE api_tokens
    ADD COLUMN scope            text CHECK (scope IN ('brief', 'thread', 'agent')),
    ADD COLUMN thread_id        text,   -- the session's thread (a message id); not a foreign key, another module's read model
    ADD COLUMN trigger_actor_id text,   -- who triggered the turn: the author of the waking message, or who handed off
    ADD CONSTRAINT api_tokens_scope_agent CHECK (scope IS NULL OR (kind = 'agent' AND agent_id IS NOT NULL)),
    ADD CONSTRAINT api_tokens_scope_thread CHECK (scope IS NULL OR scope = 'agent' OR thread_id IS NOT NULL),
    ADD CONSTRAINT api_tokens_scope_trigger CHECK (scope IS DISTINCT FROM 'thread' OR trigger_actor_id IS NOT NULL),
    ADD CONSTRAINT api_tokens_unscoped CHECK (scope IS NOT NULL OR (thread_id IS NULL AND trigger_actor_id IS NULL));

-- The thread a swarm was started from (the token's session thread, when it has one): a `thread` session reads and
-- replies in the brief threads of the swarms started from its thread (ADR-0034 decision 5).
ALTER TABLE swarms ADD COLUMN thread_id text;
CREATE INDEX swarms_thread ON swarms (thread_id) WHERE thread_id IS NOT NULL;

-- +goose Down
DROP INDEX swarms_thread;
ALTER TABLE swarms DROP COLUMN thread_id;
ALTER TABLE api_tokens
    DROP CONSTRAINT api_tokens_unscoped, DROP CONSTRAINT api_tokens_scope_trigger, DROP CONSTRAINT api_tokens_scope_thread,
    DROP CONSTRAINT api_tokens_scope_agent, DROP COLUMN trigger_actor_id, DROP COLUMN thread_id, DROP COLUMN scope;
