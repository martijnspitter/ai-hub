-- name: UsersByIDs :many
SELECT * FROM users WHERE id = ANY(sqlc.arg(ids)::text[]);

-- name: AgentsByIDs :many
SELECT * FROM agents WHERE id = ANY(sqlc.arg(ids)::text[]);

-- name: UsersByHandles :many
SELECT * FROM users WHERE handle = ANY(sqlc.arg(handles)::text[]);

-- name: AgentsByHandles :many
SELECT * FROM agents WHERE handle = ANY(sqlc.arg(handles)::text[]);
