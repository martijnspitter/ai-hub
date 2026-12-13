-- name: InsertSession :exec
INSERT INTO thread_sessions (id, agent_id, thread_id, harness, resume_id, mode, state, holder, held_until, created_at, updated_at, seq, repo, runner_id, hold_seq)
VALUES ($1, $2, $3, $4, $5, $6, 'starting', $7, $8, $9, $9, $10, $11, $12, $10);

-- name: SetHeld :exec
-- A new holder (the old one's hold expired) doesn't inherit a stop request made of the old one.
-- A hold by someone new, or after the previous one lapsed or was released, starts a new hold (hold_seq, which ends the
-- "this turn" scope grants of the one before, ADR-0034); a renewal keeps it.
UPDATE thread_sessions SET holder = $2, held_until = $3, state = $4, updated_at = $5, note = $6,
    stop_requested_at = CASE WHEN holder = $2 THEN stop_requested_at ELSE NULL END,
    hold_seq = CASE WHEN holder IS NOT NULL AND holder = $2 AND held_until > $5 THEN hold_seq ELSE $7 END
WHERE id = $1;

-- name: SetReleased :exec
UPDATE thread_sessions SET holder = NULL, held_until = NULL, state = $2, stop_requested_at = NULL, note = NULL, updated_at = $3, end_reason = $4 WHERE id = $1;

-- name: SetStopRequested :exec
UPDATE thread_sessions SET stop_requested_at = $2 WHERE id = $1;

-- name: NoteActedBeforeSaying :exec
-- A person-triggered turn acted before saying what it would do (#608): one more, and the tool of the last.
UPDATE thread_sessions SET acted_before_saying = acted_before_saying + 1, acted_before_saying_tool = $2 WHERE id = $1;

-- name: IdleSessionsBefore :many
-- Idle sessions last updated before the cutoff, oldest first: candidates for the hub's idle sweep (#286). Only
-- candidates: the sweep decides again on the locked session.
SELECT id FROM thread_sessions WHERE state = 'idle' AND updated_at < $1 ORDER BY updated_at LIMIT $2;

-- name: HeldSessionOfThread :one
-- The agent's open session of the thread, for who wrote a message there (no lock: a read).
SELECT * FROM thread_sessions WHERE agent_id = $1 AND thread_id = $2 AND state <> 'ended';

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

-- name: OpenSessionRunners :many
-- The agent's open sessions that another runner than this one started: the thread and that runner.
SELECT thread_id, runner_id::text AS runner_id FROM thread_sessions
WHERE agent_id = sqlc.arg(agent_id)::text AND state <> 'ended' AND runner_id IS NOT NULL
  AND runner_id <> sqlc.arg(runner_id)::text
ORDER BY thread_id;

-- name: ThreadsWithOpenSession :many
-- Which of these threads have an open session of the agent, by any runner (or none): routing by repo (#291) only
-- decides where a thread with none starts.
SELECT DISTINCT thread_id FROM thread_sessions
WHERE agent_id = sqlc.arg(agent_id)::text AND state <> 'ended' AND thread_id = ANY(sqlc.arg(thread_ids)::text[]);

-- name: InsertUsage :exec
INSERT INTO session_usage (seq, session_id, agent_id, thread_id, harness, swarm_id, model, input_tokens, output_tokens, cache_read_tokens, cache_write_tokens, cost_usd, at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13);

-- name: UsageTotal :one
-- What the agent's turns used in the window (optionally of one swarm). A sum over no turn is zero turns; cost_usd
-- sums only the turns that reported one.
SELECT count(*)::bigint AS turns,
       coalesce(sum(input_tokens), 0)::bigint AS input_tokens, coalesce(sum(output_tokens), 0)::bigint AS output_tokens,
       coalesce(sum(cache_read_tokens), 0)::bigint AS cache_read_tokens, coalesce(sum(cache_write_tokens), 0)::bigint AS cache_write_tokens,
       coalesce(sum(cost_usd), 0)::float8 AS cost_usd, (count(*) - count(cost_usd))::bigint AS turns_without_cost
FROM session_usage
WHERE agent_id = sqlc.arg(agent_id)::text AND at >= sqlc.arg(since)::timestamptz AND at < sqlc.arg(until)::timestamptz
  AND (sqlc.narg(swarm_id)::text IS NULL OR swarm_id = sqlc.narg(swarm_id)::text);

-- name: UsageByDay :many
SELECT (at AT TIME ZONE 'UTC')::date AS day, count(*)::bigint AS turns,
       coalesce(sum(input_tokens), 0)::bigint AS input_tokens, coalesce(sum(output_tokens), 0)::bigint AS output_tokens,
       coalesce(sum(cache_read_tokens), 0)::bigint AS cache_read_tokens, coalesce(sum(cache_write_tokens), 0)::bigint AS cache_write_tokens,
       coalesce(sum(cost_usd), 0)::float8 AS cost_usd, (count(*) - count(cost_usd))::bigint AS turns_without_cost
FROM session_usage
WHERE agent_id = sqlc.arg(agent_id)::text AND at >= sqlc.arg(since)::timestamptz AND at < sqlc.arg(until)::timestamptz
  AND (sqlc.narg(swarm_id)::text IS NULL OR swarm_id = sqlc.narg(swarm_id)::text)
GROUP BY 1 ORDER BY 1 DESC;

-- name: UsageBySession :many
SELECT session_id, min(thread_id)::text AS thread_id, min(harness)::text AS harness, max(seq)::bigint AS last_seq, count(*)::bigint AS turns,
       coalesce(sum(input_tokens), 0)::bigint AS input_tokens, coalesce(sum(output_tokens), 0)::bigint AS output_tokens,
       coalesce(sum(cache_read_tokens), 0)::bigint AS cache_read_tokens, coalesce(sum(cache_write_tokens), 0)::bigint AS cache_write_tokens,
       coalesce(sum(cost_usd), 0)::float8 AS cost_usd, (count(*) - count(cost_usd))::bigint AS turns_without_cost
FROM session_usage
WHERE agent_id = sqlc.arg(agent_id)::text AND at >= sqlc.arg(since)::timestamptz AND at < sqlc.arg(until)::timestamptz
  AND (sqlc.narg(swarm_id)::text IS NULL OR swarm_id = sqlc.narg(swarm_id)::text)
GROUP BY session_id ORDER BY last_seq DESC LIMIT 200;

-- name: UsageBySwarm :many
SELECT swarm_id::text AS swarm_id, max(seq)::bigint AS last_seq, count(*)::bigint AS turns,
       coalesce(sum(input_tokens), 0)::bigint AS input_tokens, coalesce(sum(output_tokens), 0)::bigint AS output_tokens,
       coalesce(sum(cache_read_tokens), 0)::bigint AS cache_read_tokens, coalesce(sum(cache_write_tokens), 0)::bigint AS cache_write_tokens,
       coalesce(sum(cost_usd), 0)::float8 AS cost_usd, (count(*) - count(cost_usd))::bigint AS turns_without_cost
FROM session_usage
WHERE agent_id = sqlc.arg(agent_id)::text AND swarm_id IS NOT NULL AND at >= sqlc.arg(since)::timestamptz AND at < sqlc.arg(until)::timestamptz
  AND (sqlc.narg(swarm_id)::text IS NULL OR swarm_id = sqlc.narg(swarm_id)::text)
GROUP BY swarm_id ORDER BY last_seq DESC LIMIT 200;

-- name: ThreadsWithLiveSession :many
-- Which of these threads have a session that isn't ended, of any agent (#287): a live session keeps a thread from
-- closing by itself.
SELECT DISTINCT thread_id FROM thread_sessions WHERE state <> 'ended' AND thread_id = ANY(sqlc.arg(thread_ids)::text[]);

-- name: InsertViewRequest :exec
-- A request to open a live view of a session on its runner (#706, runner.view_requested).
INSERT INTO session_view_requests (id, session_id, thread_id, agent_id, runner_id, owner_id, viewer, requested_at, seq)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: SetViewAnswered :exec
UPDATE session_view_requests SET state = $2, notice = $3, answered_at = $4 WHERE id = $1;

-- name: ViewRequestByID :one
SELECT * FROM session_view_requests WHERE id = $1;

-- name: LockViewRequest :one
SELECT * FROM session_view_requests WHERE id = $1 FOR UPDATE;

-- name: WaitingViewOfSession :one
-- The request for this session that is still waiting and was made since the cutoff: asking again joins it.
SELECT * FROM session_view_requests
WHERE session_id = $1 AND state = 'requested' AND requested_at > $2
ORDER BY requested_at DESC LIMIT 1;

-- name: WaitingViewRequests :many
-- The runner's requests nobody answered, made since the cutoff, oldest first.
SELECT * FROM session_view_requests
WHERE runner_id = sqlc.arg(runner_id)::text AND state = 'requested' AND requested_at > sqlc.arg(since)::timestamptz
ORDER BY requested_at, id
LIMIT sqlc.arg(max_rows);
