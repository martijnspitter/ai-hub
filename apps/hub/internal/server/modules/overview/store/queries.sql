-- name: LockThreadOverview :exec
-- Serialises the changes to a thread's Overview on the thread itself: the first update has no row to lock.
SELECT pg_advisory_xact_lock(hashtext('overview:' || @thread_id::text));

-- name: LockOverview :one
-- A thread's Overview, locked for a change so two changes to it queue up.
SELECT * FROM thread_overviews WHERE thread_id = $1 FOR UPDATE;

-- name: GetOverview :one
SELECT * FROM thread_overviews WHERE thread_id = $1;

-- name: UpsertOverview :exec
INSERT INTO thread_overviews (thread_id, version, status, goal, decisions, open_points, steps, updated_at, updated_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (thread_id) DO UPDATE SET version = EXCLUDED.version, status = EXCLUDED.status, goal = EXCLUDED.goal,
    decisions = EXCLUDED.decisions, open_points = EXCLUDED.open_points, steps = EXCLUDED.steps,
    updated_at = EXCLUDED.updated_at, updated_by = EXCLUDED.updated_by;

-- name: InsertOverviewUpdate :exec
INSERT INTO thread_overview_updates (thread_id, version, at, actor_id, fields, status, goal)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (thread_id, version) DO NOTHING;

-- name: ListOverviewUpdates :many
-- A thread's updates, newest first.
SELECT * FROM thread_overview_updates WHERE thread_id = $1 ORDER BY version DESC LIMIT $2;

-- name: OverviewsOf :many
SELECT * FROM thread_overviews WHERE thread_id = ANY(sqlc.arg(thread_ids)::text[]);
