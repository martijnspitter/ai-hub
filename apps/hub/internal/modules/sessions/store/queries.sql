-- name: InsertSession :exec
INSERT INTO thread_sessions (id, agent_id, thread_id, harness, resume_id, mode, state, holder, held_until, created_at, updated_at, seq, repo, runner_id)
VALUES ($1, $2, $3, $4, $5, $6, 'starting', $7, $8, $9, $9, $10, $11, $12);

-- name: SetHeld :exec
UPDATE thread_sessions SET holder = $2, held_until = $3, state = $4, updated_at = $5 WHERE id = $1;

-- name: SetReleased :exec
UPDATE thread_sessions SET holder = NULL, held_until = NULL, state = $2, updated_at = $3 WHERE id = $1;

-- name: SessionByID :one
SELECT * FROM thread_sessions WHERE id = $1;

-- name: LockSession :one
-- Locks the session for a change, before the append lock, so two changes to one session queue up.
SELECT * FROM thread_sessions WHERE id = $1 FOR UPDATE;

-- name: LockOpenSessionOfThread :one
-- The agent's open session of the thread, locked.
SELECT * FROM thread_sessions WHERE agent_id = $1 AND thread_id = $2 AND state <> 'ended' FOR UPDATE;

-- name: ListSessions :many
-- The agent's sessions in any of these states, optionally of one thread, newest first.
SELECT * FROM thread_sessions
WHERE agent_id = sqlc.arg(agent_id)::text AND state = ANY(sqlc.arg(states)::text[])
  AND (sqlc.narg(thread_id)::text IS NULL OR thread_id = sqlc.narg(thread_id)::text)
  AND seq < sqlc.arg(before_seq)::bigint
ORDER BY seq DESC
LIMIT sqlc.arg(max_rows);

-- name: ThreadsHeldBy :many
-- The threads whose open session of the agent this holder holds at now (a hold that expired doesn't count).
SELECT thread_id FROM thread_sessions
WHERE agent_id = sqlc.arg(agent_id)::text AND holder = sqlc.arg(holder)::text AND state <> 'ended'
  AND held_until > sqlc.arg(now)::timestamptz
ORDER BY thread_id;

-- name: OpenSessionRunners :many
-- The agent's open sessions that another runner than this one started: the thread and that runner.
SELECT thread_id, runner_id::text AS runner_id FROM thread_sessions
WHERE agent_id = sqlc.arg(agent_id)::text AND state <> 'ended' AND runner_id IS NOT NULL
  AND runner_id <> sqlc.arg(runner_id)::text
ORDER BY thread_id;
