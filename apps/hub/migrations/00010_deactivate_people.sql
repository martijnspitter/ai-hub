-- +goose Up
-- Admins deactivate and reactivate people (#97), projected from user.deactivated / user.reactivated. A deactivated
-- person can't sign in, their tokens are revoked, and their personal agent is inactive too: it gets no inbox items.
ALTER TABLE users ADD COLUMN deactivated_at timestamptz;
ALTER TABLE agents ADD COLUMN deactivated_at timestamptz;

-- +goose Down
ALTER TABLE agents DROP COLUMN deactivated_at;
ALTER TABLE users DROP COLUMN deactivated_at;
