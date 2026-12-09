-- name: InsertRunner :exec
INSERT INTO runners (id, agent_id, user_id, name, public_key, presence, presence_changed_at, registered_at)
VALUES ($1, $2, $3, $4, $5, 'offline', $6, $6);

-- name: SetRunnerPresence :exec
-- An offline runner holds no idle-sleep assertion.
UPDATE runners SET presence = $2, presence_changed_at = $3, keeping_awake = keeping_awake AND $2 <> 'offline' WHERE id = $1;

-- name: SetRunnerKeepAwake :exec
UPDATE runners SET keep_awake = $2 WHERE id = $1;

-- name: SetRunnerKeepingAwake :exec
UPDATE runners SET keeping_awake = $2 WHERE id = $1;

-- name: SetRunnerInventory :exec
UPDATE runners SET harnesses = $2, repos = $3, isolation = $4, isolation_version = $5 WHERE id = $1;

-- name: SetRunnerRevoked :exec
UPDATE runners SET revoked_at = $2, presence = 'offline', presence_changed_at = $2, keeping_awake = false WHERE id = $1;

-- name: RunnerByID :one
SELECT * FROM runners WHERE id = $1;

-- name: RunnerOfAgent :one
SELECT * FROM runners WHERE id = $1 AND agent_id = $2;

-- name: ActiveRunnersOfAgent :many
-- An agent's runners that aren't revoked, oldest first.
SELECT * FROM runners
WHERE agent_id = sqlc.arg(agent_id) AND revoked_at IS NULL AND id > sqlc.arg(after)::text
ORDER BY id LIMIT sqlc.arg(max_rows);

-- name: RunnersLastSeen :many
-- When each of these runners last used one of its tokens; runners that never did are left out.
SELECT runner_id::text AS runner_id, max(last_used_at)::timestamptz AS last_seen_at FROM api_tokens
WHERE runner_id = ANY(sqlc.arg(ids)::text[]) AND last_used_at IS NOT NULL
GROUP BY runner_id;

-- name: ActiveRunnersOfUser :many
-- A person's agent's runners that aren't revoked, to revoke them all.
SELECT * FROM runners WHERE user_id = $1 AND revoked_at IS NULL ORDER BY id;

-- name: PresenceOfAgent :many
-- The presence of an agent's runners that aren't revoked, latest change first.
SELECT presence, presence_changed_at FROM runners
WHERE agent_id = $1 AND revoked_at IS NULL
ORDER BY presence_changed_at DESC;

-- name: ConnectedRunnersOfAgent :many
-- The agent's runners that aren't revoked or offline.
SELECT id FROM runners WHERE agent_id = $1 AND revoked_at IS NULL AND presence <> 'offline' ORDER BY id;

-- name: HasIsolatedRunner :one
-- Whether the agent has a runner that isn't revoked or offline and reports a sandbox (nono or srt, #152).
SELECT EXISTS (
  SELECT 1 FROM runners
  WHERE agent_id = $1 AND revoked_at IS NULL AND presence <> 'offline' AND isolation IN ('nono', 'srt')
);

-- name: StaleRunners :many
-- Connected runners none of whose tokens was used since the cutoff: they stopped without saying so.
SELECT * FROM runners r
WHERE r.revoked_at IS NULL AND r.presence <> 'offline' AND r.presence_changed_at < sqlc.arg(cutoff)::timestamptz
  AND NOT EXISTS (SELECT 1 FROM api_tokens t WHERE t.runner_id = r.id AND t.last_used_at >= sqlc.arg(cutoff)::timestamptz)
ORDER BY r.id;

-- name: InsertRunnerAssertion :execrows
-- Remembers an assertion's jti until it expires; 0 rows means it was used before (a replay).
INSERT INTO runner_assertions (runner_id, jti, expires_at) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING;

-- name: DeleteExpiredRunnerAssertions :exec
DELETE FROM runner_assertions WHERE expires_at < now();

-- name: DeleteExpiredRunnerTokens :execrows
-- Runner tokens that expired before the cutoff, except each runner's most recently used one (its last_seen_at).
DELETE FROM api_tokens t
WHERE t.runner_id IS NOT NULL AND t.expires_at < sqlc.arg(cutoff)::timestamptz
  AND t.id <> (SELECT k.id FROM api_tokens k WHERE k.runner_id = t.runner_id
               ORDER BY k.last_used_at DESC NULLS LAST, k.expires_at DESC LIMIT 1);

-- name: InsertRunnerToken :exec
INSERT INTO api_tokens (id, user_id, kind, agent_id, runner_id, token_hash, name, expires_at)
VALUES ($1, $2, 'agent', $3, $4, $5, $6, $7);

-- name: AgentHasRunner :one
-- Whether the agent has a runner that isn't revoked.
SELECT EXISTS (SELECT 1 FROM runners WHERE agent_id = $1 AND revoked_at IS NULL);

-- name: AgentHasOnlineRunner :one
-- Whether the agent has a runner that isn't revoked and isn't offline.
SELECT EXISTS (SELECT 1 FROM runners WHERE agent_id = $1 AND revoked_at IS NULL AND presence <> 'offline');

-- name: InsertRepo :exec
-- Idempotent: a repo is discovered once, so a replay or a race changes nothing.
INSERT INTO repos (id, remote, discovered_at, discovered_by_agent_id) VALUES ($1, $2, $3, $4) ON CONFLICT (remote) DO NOTHING;

-- name: KnownRepos :many
-- Which of these remotes the hub already has a repo for.
SELECT remote FROM repos WHERE remote = ANY(sqlc.arg(remotes)::text[]) ORDER BY remote;

-- name: ActiveOrgRepos :many
-- Which of these remotes are on the org's list now (added, not removed).
SELECT remote FROM repos WHERE remote = ANY(sqlc.arg(remotes)::text[]) AND added_at IS NOT NULL AND removed_at IS NULL ORDER BY remote;

-- name: RemovedOrgRepos :many
-- Which of these remotes were on the org's list and are not now (added, then removed). A repo never added is not one.
SELECT remote FROM repos WHERE remote = ANY(sqlc.arg(remotes)::text[]) AND added_at IS NOT NULL AND removed_at IS NOT NULL ORDER BY remote;

-- name: OrgRepoByRemote :one
-- The repo with this remote, whatever its state (a suggestion, on the list, removed), for the decision to add or remove.
SELECT id, (added_at IS NOT NULL AND removed_at IS NULL)::boolean AS active FROM repos WHERE remote = $1;

-- name: AddOrgRepo :exec
-- On the org's list: a new row, or the row of a suggestion or of a removed repo (same id, same remote).
INSERT INTO repos (id, remote, name, default_branch, added_at, added_by_user_id)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (remote) DO UPDATE
SET name = EXCLUDED.name, default_branch = EXCLUDED.default_branch, added_at = EXCLUDED.added_at,
    added_by_user_id = EXCLUDED.added_by_user_id, removed_at = NULL;

-- name: RemoveOrgRepo :exec
UPDATE repos SET removed_at = $2 WHERE remote = $1 AND added_at IS NOT NULL;

-- name: ListOrgRepos :many
-- The org's repos, oldest first; removed ones only when asked for.
SELECT id, remote, name, default_branch, added_at, added_by_user_id, removed_at
FROM repos
WHERE added_at IS NOT NULL AND (sqlc.arg(include_removed)::boolean OR removed_at IS NULL) AND id > sqlc.arg(after)::text
ORDER BY id
LIMIT sqlc.arg(max_rows);

-- name: ListRepoSuggestions :many
-- Repos that runners report and that aren't on the org's list, with the agents whose runners report them. Only runners
-- that aren't revoked, of agents that aren't deactivated: the same agents list_agents shows, with the repos it shows.
SELECT rr.repo::text AS remote, array_agg(DISTINCT r.agent_id ORDER BY r.agent_id)::text[] AS agent_ids
FROM runners r
JOIN agents a ON a.id = r.agent_id AND a.deactivated_at IS NULL
CROSS JOIN LATERAL unnest(r.repos) AS rr(repo)
WHERE r.revoked_at IS NULL
  AND rr.repo > sqlc.arg(after)::text
  AND NOT EXISTS (SELECT 1 FROM repos o WHERE o.remote = rr.repo AND o.added_at IS NOT NULL AND o.removed_at IS NULL)
GROUP BY rr.repo
ORDER BY rr.repo
LIMIT sqlc.arg(max_rows);

-- name: OrgRepoByRef :one
-- A repo on the org's list now or removed, by id or by remote.
SELECT id, remote, name, default_branch, added_at, added_by_user_id, removed_at
FROM repos
WHERE added_at IS NOT NULL AND (id = sqlc.arg(ref)::text OR remote = sqlc.arg(ref)::text);
