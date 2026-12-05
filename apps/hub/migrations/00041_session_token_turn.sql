-- +goose Up
-- Session tokens, slice 3 (ADR-0034, #275): a token is bound to the items of the turn it was minted for.
--   trigger_actor_ids: every distinct actor that triggered the turn's items (a batch can hold several authors); a
--                      `thread` token reads what the agent and each of them can see. `trigger_actor_id` stays, readable
--                      for the rows minted before: it is the first of them.
--   swarm_id:          set on a lead wake's token (the swarm whose sub-agent ended): the hub allows one lead-wake mint per
--                      sub-agent that ended after the previous one, so a runner can't replay a wake.
ALTER TABLE api_tokens
    ADD COLUMN trigger_actor_ids text[],
    ADD COLUMN swarm_id          text,
    DROP CONSTRAINT api_tokens_unscoped,
    ADD CONSTRAINT api_tokens_unscoped CHECK (scope IS NOT NULL OR (thread_id IS NULL AND trigger_actor_id IS NULL
        AND session_id IS NULL AND mode IS NULL AND trigger_actor_ids IS NULL AND swarm_id IS NULL));
CREATE INDEX api_tokens_swarm ON api_tokens (swarm_id) WHERE swarm_id IS NOT NULL;

-- +goose Down
DROP INDEX api_tokens_swarm;
ALTER TABLE api_tokens
    DROP CONSTRAINT api_tokens_unscoped,
    ADD CONSTRAINT api_tokens_unscoped CHECK (scope IS NOT NULL OR (thread_id IS NULL AND trigger_actor_id IS NULL
        AND session_id IS NULL AND mode IS NULL)),
    DROP COLUMN swarm_id, DROP COLUMN trigger_actor_ids;
