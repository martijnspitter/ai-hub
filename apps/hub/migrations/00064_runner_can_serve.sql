-- +goose Up
-- What a runner can serve and what its own clones weigh (#603, runner.inventory_reported): `repos` stays what it has
-- checked out; `can_serve` adds the org repos it clones at the first wake (placement automatic). Remotes only (ADR-0030).
ALTER TABLE runners
    ADD COLUMN can_serve            text[] NOT NULL DEFAULT '{}',
    ADD COLUMN managed_clones_bytes bigint NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE runners DROP COLUMN can_serve, DROP COLUMN managed_clones_bytes;
