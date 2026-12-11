-- name: InsertExtension :exec
INSERT INTO extensions (user_id, id, name, version, min_hub_version, registered_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: DeleteExtension :exec
-- Removes the extension and, by cascade, its commands. Past invocations stay: they are history.
DELETE FROM extensions WHERE user_id = $1 AND id = $2;

-- name: InsertCommand :exec
INSERT INTO extension_commands (user_id, extension_id, id, position, kind, title, description, effects, args)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: InsertInvocation :exec
INSERT INTO command_invocations (id, user_id, extension_id, command_id, kind, effects, agent_id, invoker_id, thread_id, args, event_id, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, sqlc.narg(thread_id), $9, $10, $11);

-- name: CountExtensions :one
SELECT count(*) FROM extensions WHERE user_id = $1;

-- name: HasExtension :one
SELECT EXISTS (SELECT 1 FROM extensions WHERE user_id = $1 AND id = $2);

-- name: ListExtensions :many
SELECT * FROM extensions WHERE user_id = $1 ORDER BY id;

-- name: ListCommands :many
-- Everything an installer declared, by extension and the manifest's order.
SELECT * FROM extension_commands WHERE user_id = $1 ORDER BY extension_id, position;

-- name: GetCommand :one
SELECT * FROM extension_commands WHERE user_id = $1 AND extension_id = $2 AND id = $3;

-- name: InvocationByID :one
SELECT * FROM command_invocations WHERE id = $1;
