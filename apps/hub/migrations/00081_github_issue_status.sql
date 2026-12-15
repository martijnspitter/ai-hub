-- +goose Up
-- A GitHub issue's status (#761): its name (In progress) and its category (backlog, planned, started, completed, not_planned,
-- duplicate), from every issues delivery and the reconciliation fetch; empty for a pull request, and for an issue in a repo
-- without statuses. Projected (Reset empties github_items); deliveries before this kept no status, so rows fill on the next one.
ALTER TABLE github_items ADD COLUMN status text NOT NULL DEFAULT '';
ALTER TABLE github_items ADD COLUMN state_type text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE github_items DROP COLUMN state_type;
ALTER TABLE github_items DROP COLUMN status;
