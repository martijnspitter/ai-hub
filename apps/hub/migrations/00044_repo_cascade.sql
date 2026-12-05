-- +goose Up
-- Repo preference for new threads (#291, ADR-0013): a thread's repo is set on its first message (message.posted), a
-- channel's at creation and by its members (channel.created, channel.repo_set), and an agent's owner prefers one
-- (agent.profile_updated). All are normalised remotes, never local paths (ADR-0002); '' is none.
ALTER TABLE threads ADD COLUMN repo text NOT NULL DEFAULT '';
ALTER TABLE spaces  ADD COLUMN repo text NOT NULL DEFAULT '';
ALTER TABLE agents  ADD COLUMN preferred_repo text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE agents  DROP COLUMN preferred_repo;
ALTER TABLE spaces  DROP COLUMN repo;
ALTER TABLE threads DROP COLUMN repo;
