-- name: UsersByIDs :many
SELECT * FROM users WHERE id = ANY(sqlc.arg(ids)::text[]);

-- name: AgentsByIDs :many
-- Agents with the person a personal agent acts for (ADR-0027).
SELECT agents.*, coalesce(u.handle, '')::text AS owner_handle, coalesce(u.display_name, '')::text AS owner_display_name
FROM agents LEFT JOIN users u ON u.id = agents.owner_user_id
WHERE agents.id = ANY(sqlc.arg(ids)::text[]);

-- name: UsersByHandles :many
SELECT * FROM users WHERE handle = ANY(sqlc.arg(handles)::text[]);

-- name: AgentsByHandles :many
SELECT agents.*, coalesce(u.handle, '')::text AS owner_handle, coalesce(u.display_name, '')::text AS owner_display_name
FROM agents LEFT JOIN users u ON u.id = agents.owner_user_id
WHERE agents.handle = ANY(sqlc.arg(handles)::text[]);
