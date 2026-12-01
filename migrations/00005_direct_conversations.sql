-- +goose Up
-- Direct conversations and mentions (#24). Participants of a direct space are its space_members.
ALTER TABLE spaces ADD COLUMN last_seq bigint NOT NULL DEFAULT 0; -- seq of the latest activity: order + cursor
CREATE INDEX space_members_actor ON space_members (actor_id);
ALTER TABLE messages ADD COLUMN mentions text[] NOT NULL DEFAULT '{}'; -- resolved actor ids

-- +goose Down
ALTER TABLE messages DROP COLUMN mentions;
DROP INDEX space_members_actor;
ALTER TABLE spaces DROP COLUMN last_seq;
