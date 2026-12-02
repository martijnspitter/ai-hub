-- +goose Up
-- Lease-based delivery (#61): next_inbox_item hands an item out until lease_expires_at; an item that isn't acked by
-- then is handed out again. NULL while the item isn't delivered, and for deliveries from before leases (they count as
-- expired, so items they left stuck in delivered come back).
ALTER TABLE inbox_items ADD COLUMN lease_expires_at timestamptz;
CREATE INDEX inbox_items_deliverable ON inbox_items (recipient_id, seq) WHERE state IN ('pending', 'delivered');

-- +goose Down
DROP INDEX inbox_items_deliverable;
ALTER TABLE inbox_items DROP COLUMN lease_expires_at;
