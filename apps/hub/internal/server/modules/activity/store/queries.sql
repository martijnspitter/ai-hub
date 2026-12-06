-- name: SetActivity :exec
-- Puts the agent's activity in the thread into state. since and changed_by move only when the state, the flag or the
-- ask changes, so a hold's renewal changes nothing and announces nothing.
INSERT INTO thread_agent_activity (thread_id, agent_id, state, runner_offline, ask_id, request_id, since, changed_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (thread_id, agent_id) DO UPDATE SET
    since = CASE WHEN thread_agent_activity.state = EXCLUDED.state AND thread_agent_activity.runner_offline = EXCLUDED.runner_offline
                      AND thread_agent_activity.ask_id IS NOT DISTINCT FROM EXCLUDED.ask_id
                 THEN thread_agent_activity.since ELSE EXCLUDED.since END,
    changed_by = CASE WHEN thread_agent_activity.state = EXCLUDED.state AND thread_agent_activity.runner_offline = EXCLUDED.runner_offline
                           AND thread_agent_activity.ask_id IS NOT DISTINCT FROM EXCLUDED.ask_id
                      THEN thread_agent_activity.changed_by ELSE EXCLUDED.changed_by END,
    -- What waits for the next turn goes with the turn: a renewal of the same state keeps it, any other state clears it.
    queued_message_ids = CASE WHEN thread_agent_activity.state = EXCLUDED.state THEN thread_agent_activity.queued_message_ids ELSE '{}' END,
    state = EXCLUDED.state, runner_offline = EXCLUDED.runner_offline, ask_id = EXCLUDED.ask_id,
    request_id = EXCLUDED.request_id;

-- name: QueueMessage :execrows
-- A message arrived while the agent's turn runs (working, waiting): it waits for the next turn. since stays, changed_by
-- moves so the readers of the thread are told.
UPDATE thread_agent_activity SET queued_message_ids = array_append(queued_message_ids, @message_id::text), changed_by = @changed_by
WHERE thread_id = @thread_id AND agent_id = @agent_id AND state IN ('working', 'waiting') AND NOT (@message_id::text = ANY (queued_message_ids));

-- name: ClearQueued :exec
UPDATE thread_agent_activity SET queued_message_ids = '{}', changed_by = @changed_by
WHERE thread_id = @thread_id AND agent_id = @agent_id AND cardinality(queued_message_ids) > 0;

-- name: ActivityOfRequest :many
SELECT * FROM thread_agent_activity WHERE request_id = $1;

-- name: ActivityOfAsk :many
SELECT * FROM thread_agent_activity WHERE ask_id = $1;

-- name: ActivityOf :one
SELECT * FROM thread_agent_activity WHERE thread_id = $1 AND agent_id = $2;

-- name: ActivityOfThread :many
-- What the agents are doing in the thread now: everything but idle, oldest first.
SELECT * FROM thread_agent_activity WHERE thread_id = $1 AND state <> 'idle' ORDER BY since, agent_id;

-- name: ActivityChangedBy :many
SELECT * FROM thread_agent_activity WHERE changed_by = $1 ORDER BY agent_id;

-- name: BindSession :exec
INSERT INTO thread_activity_sessions (session_id, thread_id, agent_id) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING;

-- name: SessionBinding :one
SELECT * FROM thread_activity_sessions WHERE session_id = $1;
