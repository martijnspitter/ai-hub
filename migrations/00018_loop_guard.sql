-- +goose Up
-- Loop guard (#95): a message's hop (0 for a person's; for an agent's, its distance from the last person's message),
-- and each agent's limits in its policy.
ALTER TABLE messages ADD COLUMN hop integer NOT NULL DEFAULT 0;
ALTER TABLE agent_policies ADD COLUMN max_agent_hops integer NOT NULL DEFAULT 4;
ALTER TABLE agent_policies ADD COLUMN agent_thread_budget integer NOT NULL DEFAULT 20;

-- +goose Down
ALTER TABLE agent_policies DROP COLUMN agent_thread_budget;
ALTER TABLE agent_policies DROP COLUMN max_agent_hops;
ALTER TABLE messages DROP COLUMN hop;
