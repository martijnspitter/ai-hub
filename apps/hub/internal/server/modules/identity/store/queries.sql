-- name: InsertUser :exec
INSERT INTO users (id, handle, email, display_name, avatar_url, role, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: InsertLoginIdentity :exec
INSERT INTO login_identities (provider, subject, user_id, email, created_at) VALUES ($1, $2, $3, $4, $5);

-- name: InsertAgent :exec
INSERT INTO agents (id, kind, handle, display_name, owner_user_id, created_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: UserByLogin :one
-- The person behind a login identity.
SELECT users.* FROM users JOIN login_identities l ON l.user_id = users.id WHERE l.provider = $1 AND l.subject = $2;

-- name: UserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: UserByID :one
SELECT * FROM users WHERE id = $1;

-- name: CountUsers :one
SELECT count(*) FROM users;

-- name: HandlesLike :many
-- Handles equal to base or starting with base- (base-s, base-sp, base-2, …), to pick a free one.
SELECT handle FROM users WHERE handle = sqlc.arg(base)::text OR handle LIKE sqlc.arg(base)::text || '-%';

-- name: ListUsers :many
SELECT * FROM users WHERE id > sqlc.arg(after)::text ORDER BY id LIMIT sqlc.arg(max_rows);

-- name: AgentByID :one
SELECT * FROM agents WHERE id = $1;

-- name: PersonalAgentOf :one
SELECT * FROM agents WHERE owner_user_id = $1 AND kind = 'personal';

-- name: InsertToken :exec
INSERT INTO api_tokens (id, user_id, kind, agent_id, token_hash, name, expires_at) VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: HasCLIToken :one
-- Whether the person ever signed in with `hub login`: a person token named "hub CLI…" (the CLI's default names), even
-- if it expired or was revoked since. The onboarding checklist's "hub login" item ticks from it.
SELECT EXISTS (SELECT 1 FROM api_tokens WHERE user_id = $1 AND kind = 'person' AND name LIKE 'hub CLI%');

-- name: ActiveTokenByHash :one
-- A token that works: not revoked, not expired, its person isn't deactivated, and the runner it was issued to (if
-- any) isn't revoked.
SELECT api_tokens.* FROM api_tokens JOIN users u ON u.id = api_tokens.user_id
LEFT JOIN runners r ON r.id = api_tokens.runner_id
WHERE api_tokens.token_hash = $1 AND api_tokens.revoked_at IS NULL AND api_tokens.expires_at > now() AND u.deactivated_at IS NULL
  AND r.revoked_at IS NULL;

-- name: TokenWorks :one
-- Whether a token still works (see ActiveTokenByHash), for long-lived requests such as the event stream.
SELECT EXISTS (
    SELECT 1 FROM api_tokens JOIN users u ON u.id = api_tokens.user_id
    LEFT JOIN runners r ON r.id = api_tokens.runner_id
    WHERE api_tokens.id = $1 AND api_tokens.revoked_at IS NULL AND api_tokens.expires_at > now() AND u.deactivated_at IS NULL
      AND r.revoked_at IS NULL
);

-- name: TouchToken :exec
UPDATE api_tokens SET last_used_at = now() WHERE id = $1;

-- name: RevokeToken :one
-- Returns the token it ended; no row when it was revoked already.
UPDATE api_tokens SET revoked_at = now() WHERE id = $1 AND revoked_at IS NULL RETURNING *;

-- name: ActiveTokensOfUser :many
-- A person's active tokens (person and agent), oldest first.
SELECT * FROM api_tokens
WHERE user_id = sqlc.arg(user_id) AND revoked_at IS NULL AND expires_at > now() AND id > sqlc.arg(after)::text
ORDER BY id LIMIT sqlc.arg(max_rows);

-- name: TokenOfUser :one
SELECT * FROM api_tokens WHERE id = $1 AND user_id = $2;

-- name: UnrevokedTokenIDsOfUser :many
-- Every token of a person that isn't revoked yet (person and agent), to revoke them all.
SELECT id FROM api_tokens WHERE user_id = $1 AND revoked_at IS NULL ORDER BY id;

-- name: RevokeTokensByID :exec
-- Projected from user.tokens_revoked: the event names the tokens, so a replay leaves later tokens alone.
UPDATE api_tokens SET revoked_at = sqlc.arg(revoked_at)::timestamptz
WHERE id = ANY(sqlc.arg(ids)::text[]) AND revoked_at IS NULL;

-- name: UserByHandle :one
SELECT * FROM users WHERE handle = $1;

-- name: LockActiveAdmins :many
-- The active admins, locked until the transaction ends: two admins demoting or deactivating each other at once
-- can't leave the hub without one (the second sees the first's change).
SELECT id FROM users WHERE role = 'admin' AND deactivated_at IS NULL ORDER BY id FOR UPDATE;

-- name: SetUserDeactivatedAt :exec
UPDATE users SET deactivated_at = $2 WHERE id = $1;

-- name: SetPersonalAgentDeactivatedAt :exec
UPDATE agents SET deactivated_at = $2 WHERE owner_user_id = $1 AND kind = 'personal';

-- name: SetUserRole :exec
UPDATE users SET role = $2 WHERE id = $1;

-- name: DeactivatedActors :many
-- Which of these people and agents are deactivated.
SELECT id FROM users WHERE users.id = ANY(sqlc.arg(ids)::text[]) AND users.deactivated_at IS NOT NULL
UNION ALL
SELECT id FROM agents WHERE agents.id = ANY(sqlc.arg(ids)::text[]) AND agents.deactivated_at IS NOT NULL;

-- name: RevokeTokenByHash :one
UPDATE api_tokens SET revoked_at = now() WHERE token_hash = $1 AND revoked_at IS NULL RETURNING *;

-- name: InsertWebLogin :exec
INSERT INTO web_logins (state, provider, nonce, code_verifier, redirect_uri, expires_at) VALUES ($1, $2, $3, $4, $5, $6);

-- name: TakeWebLogin :one
-- Consumes a web sign-in: each state works once, and only until it expires.
DELETE FROM web_logins WHERE state = $1 RETURNING *;

-- name: DeleteExpiredWebLogins :exec
DELETE FROM web_logins WHERE expires_at < sqlc.arg(now)::timestamptz;

-- name: InsertDeviceLogin :exec
INSERT INTO device_logins (code_hash, provider, provider_device_code, token_name, poll_interval, next_poll_at, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: DeviceLoginByHash :one
SELECT * FROM device_logins WHERE code_hash = $1;

-- name: UpdateDeviceLoginPoll :exec
UPDATE device_logins SET poll_interval = $2, next_poll_at = $3 WHERE code_hash = $1;

-- name: TakeDeviceLogin :one
-- Consumes a device sign-in, so its approval issues one token even if polls race.
DELETE FROM device_logins WHERE code_hash = $1 RETURNING *;

-- name: DeleteExpiredDeviceLogins :exec
DELETE FROM device_logins WHERE expires_at < sqlc.arg(now)::timestamptz;

-- name: InsertSessionToken :exec
-- A session token (ADR-0034): an agent token bound to a session, with the scope the hub derived.
INSERT INTO api_tokens (id, user_id, kind, agent_id, runner_id, token_hash, name, expires_at, scope, thread_id, trigger_actor_id,
                        session_id, mode, trigger_actor_ids, swarm_id, harness, repo, label, created_at)
VALUES ($1, $2, 'agent', $3, $4, $5, $6, $7, $8, $9, sqlc.narg(trigger_actor_id), $10, $11, sqlc.narg(trigger_actor_ids)::text[],
        sqlc.narg(swarm_id), sqlc.narg(harness), sqlc.narg(repo), sqlc.narg(label), sqlc.arg(created_at)::timestamptz);

-- name: RevokeSessionTokens :many
-- Ends every live token of a session (a re-mint), and returns them.
UPDATE api_tokens SET revoked_at = now() WHERE revoked_at IS NULL AND session_id = $1 RETURNING *;

-- name: LatestSessionToken :one
-- The latest token minted for a session, live or not.
SELECT * FROM api_tokens WHERE session_id = $1 ORDER BY id DESC LIMIT 1;

-- name: LastLeadWakeMint :one
-- When a lead wake's token was last minted for a swarm (ADR-0034): a new one needs a sub-agent that ended since.
SELECT created_at FROM api_tokens WHERE swarm_id = $1 ORDER BY created_at DESC LIMIT 1;

-- name: RevokeRunnersSessionToken :one
-- Ends a live session token of a session of this runner (the runner revokes it when its turn ends), and returns it;
-- no row when there is none such or it ended already.
UPDATE api_tokens SET revoked_at = now()
WHERE id = $1 AND runner_id = $2 AND session_id IS NOT NULL AND revoked_at IS NULL RETURNING *;

-- name: HasRunnersSessionToken :one
-- Whether this runner has a session token with this id, live or not.
SELECT EXISTS (SELECT 1 FROM api_tokens WHERE id = $1 AND runner_id = $2 AND session_id IS NOT NULL);

-- name: TokenByHashAny :one
-- A token by its hash, live or not (to know whose it is when it signs out).
SELECT * FROM api_tokens WHERE token_hash = $1;

-- name: OrgSettings :one
SELECT name, domains, emails, version FROM org_settings;

-- name: LockOrgSettings :one
-- The Org's settings, locked until the transaction ends: two admins changing them at once see each other's change.
SELECT name, domains, emails, version FROM org_settings FOR UPDATE;

-- name: SetOrgName :exec
UPDATE org_settings SET name = $1, version = version + 1;

-- name: SetOrgAllowList :exec
UPDATE org_settings SET domains = $1, emails = $2, version = version + 1;

-- name: ResetOrgSettings :exec
UPDATE org_settings SET name = '', domains = '{}', emails = '{}', version = 0;

-- name: ActiveUserEmails :many
-- The email of every active (not deactivated) person: how many of them an allow-list no longer admits.
SELECT email FROM users WHERE deactivated_at IS NULL;
