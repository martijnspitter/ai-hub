-- name: InsertUser :exec
INSERT INTO users (id, handle, email, display_name, avatar_url, role, provider, subject, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: InsertAgent :exec
INSERT INTO agents (id, kind, handle, display_name, owner_user_id, created_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: UserByProviderSubject :one
SELECT * FROM users WHERE provider = $1 AND subject = $2;

-- name: UserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: UserByID :one
SELECT * FROM users WHERE id = $1;

-- name: CountUsers :one
SELECT count(*) FROM users;

-- name: HandlesLike :many
-- Handles equal to base or base-N, to pick a free one.
SELECT handle FROM users WHERE handle = sqlc.arg(base)::text OR handle LIKE sqlc.arg(base)::text || '-%';

-- name: ListUsers :many
SELECT * FROM users WHERE id > sqlc.arg(after)::text ORDER BY id LIMIT sqlc.arg(max_rows);

-- name: AgentByID :one
SELECT * FROM agents WHERE id = $1;

-- name: PersonalAgentOf :one
SELECT * FROM agents WHERE owner_user_id = $1 AND kind = 'personal';

-- name: InsertToken :exec
INSERT INTO api_tokens (id, user_id, token_hash, name, expires_at) VALUES ($1, $2, $3, $4, $5);

-- name: ActiveTokenByHash :one
SELECT * FROM api_tokens WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now();

-- name: TouchToken :exec
UPDATE api_tokens SET last_used_at = now() WHERE id = $1;

-- name: RevokeToken :exec
UPDATE api_tokens SET revoked_at = now() WHERE id = $1 AND revoked_at IS NULL;

-- name: RevokeTokenByHash :exec
UPDATE api_tokens SET revoked_at = now() WHERE token_hash = $1 AND revoked_at IS NULL;
