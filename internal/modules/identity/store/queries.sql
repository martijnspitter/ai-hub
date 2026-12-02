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

-- name: ActiveTokenByHash :one
SELECT * FROM api_tokens WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now();

-- name: TouchToken :exec
UPDATE api_tokens SET last_used_at = now() WHERE id = $1;

-- name: RevokeToken :exec
UPDATE api_tokens SET revoked_at = now() WHERE id = $1 AND revoked_at IS NULL;

-- name: ActiveTokensOfUser :many
-- A person's active tokens (person and agent), oldest first.
SELECT * FROM api_tokens
WHERE user_id = sqlc.arg(user_id) AND revoked_at IS NULL AND expires_at > now() AND id > sqlc.arg(after)::text
ORDER BY id LIMIT sqlc.arg(max_rows);

-- name: TokenOfUser :one
SELECT * FROM api_tokens WHERE id = $1 AND user_id = $2;

-- name: RevokeTokenByHash :exec
UPDATE api_tokens SET revoked_at = now() WHERE token_hash = $1 AND revoked_at IS NULL;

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
