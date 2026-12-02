-- +goose Up
-- Agent tokens (ADR-0027): the token alone decides the actor. A person token acts as its person; an agent token,
-- issued by the person for their agent, acts only as that agent. Existing tokens all came from signing in: person.
ALTER TABLE api_tokens
    ADD COLUMN kind     text NOT NULL DEFAULT 'person' CHECK (kind IN ('person', 'agent')),
    ADD COLUMN agent_id text REFERENCES agents (id),
    ADD CONSTRAINT api_tokens_agent_kind CHECK ((kind = 'agent') = (agent_id IS NOT NULL));
ALTER TABLE api_tokens ALTER COLUMN kind DROP DEFAULT;

-- +goose Down
-- Without kind, an agent token would act as its person: drop them first.
DELETE FROM api_tokens WHERE kind = 'agent';
ALTER TABLE api_tokens DROP CONSTRAINT api_tokens_agent_kind, DROP COLUMN agent_id, DROP COLUMN kind;
