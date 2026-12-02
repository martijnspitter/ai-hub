-- name: InsertItem :exec
INSERT INTO inbox_items (id, recipient_id, kind, state, message_id, thread_id, space_id, created_at, updated_at, seq)
VALUES ($1, $2, $3, 'pending', $4, $5, $6, $7, $7, $8);

-- name: SetItemState :exec
UPDATE inbox_items SET state = $2, updated_at = $3 WHERE id = $1;

-- name: ItemByID :one
SELECT * FROM inbox_items WHERE id = $1;

-- name: LockItem :one
-- Locks the item for a state change, before the append lock, so two changes to one item queue up instead of deadlocking.
SELECT * FROM inbox_items WHERE id = $1 FOR UPDATE;

-- name: LockNextPending :one
-- The recipient's oldest pending item matching the filters, locked; items another poller has locked are skipped,
-- so two pollers never get the same one.
SELECT * FROM inbox_items
WHERE recipient_id = sqlc.arg(recipient_id)::text AND state = 'pending'
  AND (sqlc.narg(kind)::text IS NULL OR kind = sqlc.narg(kind)::text)
  AND (sqlc.narg(thread_id)::text IS NULL OR thread_id = sqlc.narg(thread_id)::text)
ORDER BY seq
LIMIT 1
FOR UPDATE SKIP LOCKED;

-- name: ListItems :many
-- The recipient's items in any of these states, newest first.
SELECT * FROM inbox_items
WHERE recipient_id = sqlc.arg(recipient_id)::text AND state = ANY(sqlc.arg(states)::text[])
  AND seq < sqlc.arg(before_seq)::bigint
ORDER BY seq DESC
LIMIT sqlc.arg(max_rows);

-- name: CountPending :one
SELECT count(*)::int FROM inbox_items WHERE recipient_id = $1 AND state = 'pending';

-- name: OpenItemsOfMessage :many
-- The items of a message that still need attention, to dismiss them when it is deleted.
SELECT * FROM inbox_items WHERE message_id = $1 AND state IN ('pending', 'delivered', 'acked') ORDER BY seq;

-- name: OpenItemsOfMessageOfKind :many
-- The open items of this kind for a message, e.g. the ask items of an ask that was just answered.
SELECT * FROM inbox_items
WHERE message_id = sqlc.arg(message_id)::text AND kind = sqlc.arg(kind)::text AND state IN ('pending', 'delivered', 'acked')
ORDER BY seq;
