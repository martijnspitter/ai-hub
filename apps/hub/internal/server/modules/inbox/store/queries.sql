-- name: InsertItem :exec
INSERT INTO inbox_items (id, recipient_id, kind, state, message_id, thread_id, space_id, created_at, updated_at, seq, scheduled_id)
VALUES ($1, $2, $3, 'pending', $4, $5, $6, $7, $7, $8, $9);

-- name: SetItemState :exec
-- Moves an item to a state; lease_expires_at is set while it is delivered, NULL otherwise.
UPDATE inbox_items SET state = $2, updated_at = $3, lease_expires_at = sqlc.narg(lease_expires_at) WHERE id = $1;

-- name: ItemByID :one
SELECT * FROM inbox_items WHERE id = $1;

-- name: LockItem :one
-- Locks the item for a state change, before the append lock, so two changes to one item queue up instead of deadlocking.
SELECT * FROM inbox_items WHERE id = $1 FOR UPDATE;

-- name: LockNextDeliverable :one
-- The recipient's oldest deliverable item matching the filters, locked: pending, or delivered with a lease that
-- expired at now (domain.Item.Deliverable). Items another poller has locked are skipped, so two pollers never get
-- the same one.
SELECT * FROM inbox_items
WHERE recipient_id = sqlc.arg(recipient_id)::text
  AND (state = 'pending' OR (state = 'delivered' AND (lease_expires_at IS NULL OR lease_expires_at <= sqlc.arg(now)::timestamptz)))
  AND (sqlc.narg(kind)::text IS NULL OR kind = sqlc.narg(kind)::text)
  AND (sqlc.narg(except_kind)::text IS NULL OR kind <> sqlc.narg(except_kind)::text)
  AND (sqlc.narg(thread_id)::text IS NULL OR thread_id = sqlc.narg(thread_id)::text)
  AND NOT (thread_id = ANY(COALESCE(sqlc.arg(skip_thread_ids)::text[], '{}')))
  AND (sqlc.narg(only_thread_ids)::text[] IS NULL OR thread_id = ANY(sqlc.narg(only_thread_ids)::text[]))
ORDER BY seq
LIMIT 1
FOR UPDATE SKIP LOCKED;

-- name: DeliverableThreads :many
-- The threads of the recipient's deliverable items (the same ones LockNextDeliverable picks from), for routing a new
-- thread to the runner that has its repo (#291).
SELECT DISTINCT thread_id FROM inbox_items
WHERE recipient_id = sqlc.arg(recipient_id)::text
  AND (state = 'pending' OR (state = 'delivered' AND (lease_expires_at IS NULL OR lease_expires_at <= sqlc.arg(now)::timestamptz)))
  AND thread_id <> '';

-- name: ListItems :many
-- The recipient's items in any of these states, newest first.
SELECT * FROM inbox_items
WHERE recipient_id = sqlc.arg(recipient_id)::text AND state = ANY(sqlc.arg(states)::text[])
  AND seq < sqlc.arg(before_seq)::bigint
  AND (sqlc.narg(only_thread_ids)::text[] IS NULL OR thread_id = ANY(sqlc.narg(only_thread_ids)::text[]))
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

-- name: OpenItemsOfScheduled :many
-- The open items for a scheduled message (#309), to resolve them when its author cancels it.
SELECT * FROM inbox_items
WHERE scheduled_id = sqlc.arg(scheduled_id)::text AND state IN ('pending', 'delivered', 'acked')
ORDER BY seq;

-- name: ItemsOfScheduled :many
-- Every item for a scheduled message, open or not: one failure gives one item, however often its event is seen.
SELECT * FROM inbox_items WHERE scheduled_id = sqlc.arg(scheduled_id)::text ORDER BY seq;

-- name: LockOpenItemsInThread :many
-- The recipient's open items for messages in a thread, locked (before the append lock, like LockItem), oldest first.
SELECT * FROM inbox_items
WHERE recipient_id = sqlc.arg(recipient_id)::text AND thread_id = sqlc.arg(thread_id)::text
  AND state IN ('pending', 'delivered', 'acked')
ORDER BY seq
FOR UPDATE;

-- name: OpenItemsInThreadOfKinds :many
-- The open items of these recipients for messages in a thread, of these kinds: what closing the thread settles (#545).
SELECT * FROM inbox_items
WHERE thread_id = sqlc.arg(thread_id)::text AND recipient_id = ANY(sqlc.arg(recipient_ids)::text[])
  AND kind = ANY(sqlc.arg(kinds)::text[]) AND state IN ('pending', 'delivered', 'acked')
ORDER BY seq;

-- name: SeenSeqInThread :one
-- The seq of the last message in a thread the recipient took in: an item of theirs for a message there that they
-- acknowledged or completed. 0 when none (#285). An item's seq is the seq of the message that created it.
SELECT coalesce(max(seq), 0)::bigint FROM inbox_items
WHERE recipient_id = sqlc.arg(recipient_id)::text AND thread_id = sqlc.arg(thread_id)::text
  AND state IN ('acked', 'done') AND kind IN ('mention', 'dm', 'reply', 'follow');

-- name: UpsertNotify :exec
-- Sets one actor's mode for a channel or thread (muted or following).
INSERT INTO notify_settings (actor_id, target_id, kind, mode, updated_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (actor_id, target_id) DO UPDATE SET mode = EXCLUDED.mode, updated_at = EXCLUDED.updated_at;

-- name: DeleteNotify :exec
-- Back to normal: no row.
DELETE FROM notify_settings WHERE actor_id = $1 AND target_id = $2;

-- name: NotifyForTargets :many
-- Everybody's settings for these targets (a message's thread and channel), for the inbox policy.
SELECT actor_id, target_id, kind, mode FROM notify_settings WHERE target_id = ANY(sqlc.arg(target_ids)::text[]);

-- name: NotifyModesOf :many
-- One actor's settings among these targets, for the views.
SELECT target_id, mode FROM notify_settings WHERE actor_id = sqlc.arg(actor_id)::text AND target_id = ANY(sqlc.arg(target_ids)::text[]);

-- name: NotifyModeOf :one
SELECT coalesce((SELECT mode FROM notify_settings WHERE actor_id = $1 AND target_id = $2), 'normal')::text;
