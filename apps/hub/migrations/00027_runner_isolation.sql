-- +goose Up
-- The sandbox a runner wraps sessions in (#152, ADR-0029), reported with its inventory (runner.inventory_reported).
ALTER TABLE runners
    ADD COLUMN isolation         text NOT NULL DEFAULT 'none' CHECK (isolation IN ('none', 'nono', 'srt')),
    ADD COLUMN isolation_version text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE runners DROP COLUMN isolation_version, DROP COLUMN isolation;
