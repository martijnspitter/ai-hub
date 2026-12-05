-- name: InsertScopeRequest :exec
INSERT INTO scope_requests (id, agent_id, owner_id, session_id, runner_id, thread_id, hold_seq, kind, target, duration,
                            trigger_actor_ids, state, ask_id, created_at, updated_at, seq)
VALUES (sqlc.arg(id), sqlc.arg(agent_id), sqlc.arg(owner_id), sqlc.arg(session_id), sqlc.arg(runner_id), sqlc.arg(thread_id),
        sqlc.arg(hold_seq), sqlc.arg(kind), sqlc.arg(target), sqlc.arg(duration), sqlc.arg(trigger_actor_ids)::text[], 'open',
        sqlc.arg(ask_id), sqlc.arg(at), sqlc.arg(at), sqlc.arg(seq));

-- name: SetScopeRequestState :exec
UPDATE scope_requests SET state = $2, granted_duration = $3, updated_at = $4 WHERE id = $1;

-- name: SetScopeRequestStateKeepingGrant :exec
-- A request that ends keeps what the owner chose (granted_duration).
UPDATE scope_requests SET state = $2, updated_at = $3 WHERE id = $1;

-- name: InsertScopeGrant :exec
INSERT INTO scope_grants (id, request_id, agent_id, owner_id, session_id, runner_id, thread_id, hold_seq, kind, target, duration,
                          created_at, expires_at, seq)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14);

-- name: RevokeScopeGrantOfRequest :exec
UPDATE scope_grants SET revoked_at = $2 WHERE request_id = $1 AND revoked_at IS NULL;

-- name: ScopeRequestByID :one
SELECT * FROM scope_requests WHERE id = $1;

-- name: LockScopeRequestOfAsk :one
-- Locks the scope request whose approval card is this ask, after the ask's own lock.
SELECT * FROM scope_requests WHERE ask_id = $1 FOR UPDATE;

-- name: ScopeRequestOfAsk :one
SELECT * FROM scope_requests WHERE ask_id = $1;

-- name: LockScopeRequest :one
SELECT * FROM scope_requests WHERE id = $1 FOR UPDATE;

-- name: ReusableScopeRequest :one
-- The newest request of a session for this very scope in this hold that is still open or granted: a repeated ask reuses it.
SELECT * FROM scope_requests
WHERE session_id = $1 AND hold_seq = $2 AND kind = $3 AND target = $4 AND state IN ('open', 'granted')
ORDER BY seq DESC LIMIT 1;

-- name: ListScopeRequestsOfSession :many
SELECT * FROM scope_requests WHERE session_id = sqlc.arg(session_id) AND seq < sqlc.arg(before_seq)
ORDER BY seq DESC LIMIT sqlc.arg(max_rows);

-- name: ListScopeRequestsOfAgents :many
SELECT * FROM scope_requests WHERE agent_id = ANY(sqlc.arg(agent_ids)::text[]) AND seq < sqlc.arg(before_seq)
ORDER BY seq DESC LIMIT sqlc.arg(max_rows);

-- name: ScopeGrantOfRequest :one
SELECT * FROM scope_grants WHERE request_id = $1;

-- name: LiveScopeGrantsOfAgent :many
-- Every grant of an agent that has not ended (a runner revoke ends them all, whatever they were granted for).
SELECT * FROM scope_grants WHERE agent_id = $1 AND revoked_at IS NULL ORDER BY seq;

-- name: LiveScopeGrants :many
-- The grants that could allow a session's call: not revoked, not past their end, for this agent and kind (and target when
-- one is named, '' for all of them), for the session's own turn or for the thread. The caller checks a turn grant's hold.
SELECT * FROM scope_grants
WHERE agent_id = sqlc.arg(agent_id) AND kind = sqlc.arg(kind) AND (sqlc.arg(target)::text = '' OR target = sqlc.arg(target)::text)
  AND revoked_at IS NULL AND expires_at > sqlc.arg(now)::timestamptz
  AND ((duration = 'turn' AND session_id = sqlc.arg(session_id)) OR (duration = 'thread_24h' AND thread_id = sqlc.arg(thread_id)));

-- name: ScopeRequestsToSweep :many
-- Requests that may have ended (still open or granted): the sweep checks each one's hold.
SELECT * FROM scope_requests WHERE state IN ('open', 'granted') ORDER BY seq LIMIT sqlc.arg(max_rows);
