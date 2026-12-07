-- +goose Up
-- A person's own name and an agent's own name (#402). users.version is the If-Match of set_me and counts the person's
-- profile changes (user.profile_updated); agents.custom_name is the name the owner gave the agent ('' while its
-- display_name is derived from the owner's, "Anna's agent").
ALTER TABLE users  ADD COLUMN version integer NOT NULL DEFAULT 1;
ALTER TABLE agents ADD COLUMN custom_name text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE agents DROP COLUMN custom_name;
ALTER TABLE users  DROP COLUMN version;
