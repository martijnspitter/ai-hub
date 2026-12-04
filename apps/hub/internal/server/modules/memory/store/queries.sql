-- name: InsertEntry :exec
INSERT INTO agent_memory_entries (id, agent_id, text, version, author_id, created_at, updated_at)
VALUES ($1, $2, $3, 1, $4, $5, $5);

-- name: UpdateEntry :exec
UPDATE agent_memory_entries SET text = $2, version = $3, updated_at = $4 WHERE id = $1;

-- name: RemoveEntry :exec
DELETE FROM agent_memory_entries WHERE id = $1;

-- name: LockEntry :one
-- An agent's entry, locked for a change so two changes to it queue up.
SELECT * FROM agent_memory_entries WHERE id = $1 AND agent_id = $2 FOR UPDATE;

-- name: EntryOfAgent :one
SELECT * FROM agent_memory_entries WHERE id = $1 AND agent_id = $2;

-- name: CountEntries :one
SELECT count(*) FROM agent_memory_entries WHERE agent_id = $1;

-- name: ListEntries :many
-- An agent's entries, oldest first.
SELECT * FROM agent_memory_entries
WHERE agent_id = sqlc.arg(agent_id) AND id > sqlc.arg(after)::text
ORDER BY id LIMIT sqlc.arg(max_rows);
