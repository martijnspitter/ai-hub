-- name: UsersByIDs :many
SELECT * FROM users WHERE id = ANY(sqlc.arg(ids)::text[]);

-- name: AgentsByIDs :many
SELECT * FROM agents WHERE id = ANY(sqlc.arg(ids)::text[]);
