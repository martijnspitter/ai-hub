-- name: InsertSwarm :exec
INSERT INTO swarms (id, agent_id, title, channel_id, state, max_sub_agents, key_hash, created_at, updated_at, seq, thread_id)
VALUES ($1, $2, $3, $4, 'working', $5, $6, $7, $7, $8, sqlc.narg(thread_id));

-- name: SetSwarmStopped :exec
UPDATE swarms SET state = 'stopped', updated_at = $2 WHERE id = $1;

-- name: InsertSubAgent :exec
INSERT INTO swarm_sub_agents (swarm_id, number, thread_id, brief, state, created_at, updated_at)
VALUES ($1, $2, $3, $4, 'requested', $5, $5);

-- name: SetSubAgentRunning :exec
UPDATE swarm_sub_agents SET state = 'running', runner_id = $3, updated_at = $4 WHERE swarm_id = $1 AND number = $2;

-- name: SetSubAgentStopping :exec
UPDATE swarm_sub_agents SET state = 'stopping', updated_at = $3 WHERE swarm_id = $1 AND number = $2;

-- name: SetSubAgentFinished :exec
UPDATE swarm_sub_agents SET state = $3, reason = $8, cost_usd = $4, input_tokens = $5, output_tokens = $6, updated_at = $7
WHERE swarm_id = $1 AND number = $2;

-- name: SwarmByID :one
SELECT * FROM swarms WHERE id = $1;

-- name: LockSwarm :one
-- Locks the swarm for a change, before the append lock, so two changes to one swarm queue up.
SELECT * FROM swarms WHERE id = $1 FOR UPDATE;

-- name: ListSwarms :many
-- The agent's swarms in any of these states, newest first.
SELECT * FROM swarms
WHERE agent_id = sqlc.arg(agent_id)::text AND state = ANY(sqlc.arg(states)::text[]) AND seq < sqlc.arg(before_seq)::bigint
ORDER BY seq DESC
LIMIT sqlc.arg(max_rows);

-- name: SubAgentsOfSwarms :many
SELECT * FROM swarm_sub_agents WHERE swarm_id = ANY(sqlc.arg(swarm_ids)::text[]) ORDER BY swarm_id, number;

-- name: SetSettings :exec
INSERT INTO swarm_settings (agent_id, model, sub_agent_model, max_sub_agents, updated_at) VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (agent_id) DO UPDATE SET model = $2, sub_agent_model = $3, max_sub_agents = $4, updated_at = $5;

-- name: SettingsOfAgent :one
SELECT * FROM swarm_settings WHERE agent_id = $1;

-- name: LockSettingsOfAgent :one
SELECT * FROM swarm_settings WHERE agent_id = $1 FOR UPDATE;

-- name: BriefThreadsStartedFrom :many
-- The brief threads of the agent's swarms that were started from this thread (a session's thread, ADR-0034).
SELECT s.thread_id FROM swarm_sub_agents s JOIN swarms w ON w.id = s.swarm_id
WHERE w.agent_id = $1 AND w.thread_id = $2
ORDER BY s.created_at;

-- name: SubAgentOfThread :one
-- The sub-agent of an agent's swarm whose brief is this thread, if any (ADR-0034: a session on a brief thread is a sub-agent's).
SELECT s.swarm_id, s.number, s.state, s.runner_id, w.state AS swarm_state
FROM swarm_sub_agents s JOIN swarms w ON w.id = s.swarm_id
WHERE w.agent_id = $1 AND s.thread_id = $2;

-- name: LeadWakeAllowed :one
-- Whether a lead wake may be minted for a swarm (ADR-0034): it is the agent's, working, was started from this thread, and
-- a sub-agent of it ended (done or failed) after `since` (the previous lead-wake mint; NULL for none).
SELECT EXISTS (
    SELECT 1 FROM swarms w
    WHERE w.id = $1 AND w.agent_id = $2 AND w.state = 'working' AND w.thread_id = $3
      AND EXISTS (SELECT 1 FROM swarm_sub_agents s WHERE s.swarm_id = w.id AND s.state IN ('done', 'failed')
                  AND (sqlc.narg(since)::timestamptz IS NULL OR s.updated_at > sqlc.narg(since)::timestamptz))
) AS allowed;

-- name: SubAgentsLedFrom :many
-- The sub-agents of the swarms at work that were started from this thread (#612), oldest swarm first: what the thread's
-- Overview shows to everyone who reads the thread. Never the brief or its thread.
SELECT w.id AS swarm_id, w.agent_id, s.number, s.state, s.updated_at
FROM swarms w JOIN swarm_sub_agents s ON s.swarm_id = w.id
WHERE w.thread_id = sqlc.arg(thread_id)::text AND w.state = 'working'
ORDER BY w.seq, s.number;
