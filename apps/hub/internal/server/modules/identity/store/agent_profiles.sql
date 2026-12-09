-- name: SetAgentProfile :exec
UPDATE agents SET description = $2, expertise = $3, tags = $4, preferred_repo = $5 WHERE id = $1;

-- name: AgentRepos :one
-- The repos an agent's runners report (derived expertise): normalised remotes of runners that aren't revoked.
SELECT COALESCE(array_agg(DISTINCT repo ORDER BY repo), '{}')::text[] AS repos
FROM runners r, unnest(r.repos) AS repo
WHERE r.agent_id = $1 AND r.revoked_at IS NULL;

-- name: FindAgents :many
-- Active agents, filtered: expertise is a tag, or a word in the description or expertise text (any case); repo is a
-- reported remote, given in full or as its last path segments (acme/api, api).
SELECT agents.* FROM agents
WHERE agents.deactivated_at IS NULL AND agents.id > sqlc.arg(after)::text
  AND (sqlc.arg(expertise)::text = ''
       OR lower(sqlc.arg(expertise)::text) = ANY(agents.tags)
       OR strpos(lower(agents.expertise), lower(sqlc.arg(expertise)::text)) > 0
       OR strpos(lower(agents.description), lower(sqlc.arg(expertise)::text)) > 0)
  AND (sqlc.arg(repo)::text = ''
       OR EXISTS (
           SELECT 1 FROM runners r, unnest(r.repos) AS rr
           WHERE r.agent_id = agents.id AND r.revoked_at IS NULL
             AND (rr = lower(sqlc.arg(repo)::text) OR right(rr, length(sqlc.arg(repo)::text) + 1) = '/' || lower(sqlc.arg(repo)::text))))
ORDER BY agents.id LIMIT sqlc.arg(max_rows);

-- name: SetAgentName :exec
-- A named agent: display_name is what it is shown as, custom_name the owner's choice ('' = derived).
UPDATE agents SET display_name = $2, custom_name = $3 WHERE id = $1;

-- name: SetUserDisplayName :exec
-- A person's own name (user.profile_updated); the version is the If-Match of set_me.
UPDATE users SET display_name = $2, version = version + 1 WHERE id = $1;

-- name: SetDerivedAgentName :exec
-- The personal agent of a renamed person follows ("Anna's agent") unless its owner named it.
UPDATE agents SET display_name = $2 WHERE owner_user_id = $1 AND kind = 'personal' AND custom_name = '';

-- name: TakenNames :many
-- Every name an agent's name must not equal (ignoring case and accents, decided by the domain): people's display
-- names and handles, and the handles and (live agents only) names of the other agents.
SELECT display_name AS name FROM users
UNION ALL SELECT handle FROM users
UNION ALL SELECT display_name FROM agents WHERE id <> sqlc.arg(agent_id)::text AND deactivated_at IS NULL
UNION ALL SELECT handle FROM agents WHERE id <> sqlc.arg(agent_id)::text;

-- name: OtherCustomNames :many
-- The names the other agents' owners gave them: their mention names are taken too (#610).
SELECT custom_name FROM agents WHERE id <> $1 AND custom_name <> '' AND deactivated_at IS NULL;
