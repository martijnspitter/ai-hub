-- name: InsertConnection :exec
INSERT INTO connections (id, kind, status, app_id, installation_id, created_by, created_at)
VALUES ($1, $2, 'active', $3, $4, $5, $6);

-- name: RevokeConnection :exec
UPDATE connections SET status = 'revoked', revoked_by = $2, revoked_at = $3 WHERE id = $1;

-- name: InsertDelivery :exec
INSERT INTO connection_deliveries (delivery_id, connection_id, event, received_at) VALUES ($1, $2, $3, $4);

-- name: DeliverySeen :one
SELECT EXISTS (SELECT 1 FROM connection_deliveries WHERE delivery_id = $1);

-- name: ConnectionByID :one
SELECT * FROM connections WHERE id = $1;

-- name: ActiveConnectionOfKind :one
SELECT * FROM connections WHERE kind = $1 AND status = 'active';

-- name: ListConnections :many
-- Newest first; revoked ones stay in the list as a record of what was set up.
SELECT * FROM connections WHERE id < sqlc.arg(before)::text OR sqlc.arg(before)::text = '' ORDER BY id DESC LIMIT sqlc.arg(max_rows);

-- name: PutSecret :exec
INSERT INTO connection_secrets (connection_id, name, key_id, wrapped_key, ciphertext)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (connection_id, name) DO UPDATE SET key_id = EXCLUDED.key_id, wrapped_key = EXCLUDED.wrapped_key, ciphertext = EXCLUDED.ciphertext;

-- name: GetSecret :one
SELECT key_id, wrapped_key, ciphertext FROM connection_secrets WHERE connection_id = $1 AND name = $2;

-- name: EraseSecrets :exec
DELETE FROM connection_secrets WHERE connection_id = $1;

-- name: CountSecrets :one
SELECT count(*) FROM connection_secrets WHERE connection_id = $1;
