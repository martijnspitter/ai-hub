-- name: InsertTask :exec
INSERT INTO tasks (id, thread_id, space_id, channel, title, state, labels, depends_on, assignee_hint, refs, created_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, 'open', $6, $7, $8, $9, $10, $11, $11);

-- name: SetTaskClaimed :exec
UPDATE tasks SET state = 'claimed', claimed_by = $2, claimed_at = $4, lease_expires_at = $3, updated_at = $4 WHERE id = $1;

-- name: SetTaskLease :exec
UPDATE tasks SET lease_expires_at = $2, updated_at = $3 WHERE id = $1;

-- name: SetTaskOpen :exec
UPDATE tasks SET state = 'open', claimed_by = NULL, claimed_at = NULL, lease_expires_at = NULL, updated_at = $2 WHERE id = $1;

-- name: SetTaskDone :exec
UPDATE tasks SET state = 'done', result = $2, evidence = $3, claimed_by = NULL, claimed_at = NULL, lease_expires_at = NULL, updated_at = $4 WHERE id = $1;

-- name: SetTaskFailed :exec
UPDATE tasks SET state = 'failed', result = $2, claimed_by = NULL, claimed_at = NULL, lease_expires_at = NULL, updated_at = $3 WHERE id = $1;

-- name: SetTaskCancelled :exec
UPDATE tasks SET state = 'cancelled', claimed_by = NULL, claimed_at = NULL, lease_expires_at = NULL, updated_at = $2 WHERE id = $1;

-- name: LockTask :one
-- Locks the task for a change, before the append lock, so two changes to one task queue up.
SELECT id FROM tasks WHERE id = $1 FOR UPDATE;

-- name: LockReadyTask :one
-- The oldest task the agent may claim next, locked: open (or its lease ended) with its dependencies done, not hinted at
-- someone else, in the channel and with the label if given. Tasks another transaction holds are skipped.
SELECT t.id FROM tasks t
WHERE (t.state = 'open' OR t.state = 'claimed' AND t.lease_expires_at <= sqlc.arg(now)::timestamptz)
  AND NOT EXISTS (SELECT 1 FROM tasks d WHERE d.id = ANY (t.depends_on) AND d.state <> 'done')
  AND (t.assignee_hint IS NULL OR t.assignee_hint = sqlc.arg(agent_id)::text)
  AND (sqlc.arg(channel)::text = '' OR t.channel = sqlc.arg(channel)::text)
  AND (sqlc.arg(label_key)::text = '' OR t.labels @> jsonb_build_object(sqlc.arg(label_key)::text, sqlc.arg(label_value)::text))
ORDER BY t.id
LIMIT 1
FOR UPDATE OF t SKIP LOCKED;

-- name: TaskByID :one
SELECT * FROM tasks_with_ready WHERE id = $1;

-- name: TaskIDOfThread :one
SELECT id FROM tasks WHERE thread_id = $1;

-- name: ExistingTaskIDs :many
SELECT id FROM tasks WHERE id = ANY (sqlc.arg(ids)::text[]);

-- name: ListTasks :many
-- Tasks, oldest first. Empty filters match everything.
SELECT * FROM tasks_with_ready
WHERE id > sqlc.arg(after)::text
  AND (sqlc.arg(channel)::text = '' OR channel = sqlc.arg(channel)::text)
  AND (cardinality(sqlc.arg(states)::text[]) = 0 OR state = ANY (sqlc.arg(states)::text[]))
  AND (NOT sqlc.arg(ready_only)::boolean OR ready)
  AND (sqlc.arg(label_key)::text = '' OR labels @> jsonb_build_object(sqlc.arg(label_key)::text, sqlc.arg(label_value)::text))
  AND (sqlc.arg(thread_id)::text = '' OR thread_id = sqlc.arg(thread_id)::text)
ORDER BY id
LIMIT sqlc.arg(max_rows);

-- name: ExpiredTaskLeases :many
-- Claimed tasks whose lease ended.
SELECT id FROM tasks WHERE state = 'claimed' AND lease_expires_at <= $1 ORDER BY id;

-- name: ThreadsWithOpenTask :many
-- Which of these threads are an open or claimed task (#287): open work keeps a thread from closing by itself.
SELECT thread_id FROM tasks WHERE state IN ('open', 'claimed') AND thread_id = ANY(sqlc.arg(thread_ids)::text[]);
