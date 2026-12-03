-- +goose Up
-- Agent profiles (#172): what the owner wrote about their agent, projected from agent.profile_updated onto the agent's
-- row. The derived expertise (the repos its runners report) is read from runners, not stored here.
ALTER TABLE agents
    ADD COLUMN description text   NOT NULL DEFAULT '',
    ADD COLUMN expertise   text   NOT NULL DEFAULT '', -- free text
    ADD COLUMN tags        text[] NOT NULL DEFAULT '{}'; -- lowercase, e.g. {api,payments,postgres}

-- +goose Down
ALTER TABLE agents DROP COLUMN tags, DROP COLUMN expertise, DROP COLUMN description;
