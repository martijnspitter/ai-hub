-- name: InsertExtension :exec
INSERT INTO extensions (user_id, id, name, version, min_hub_version, registered_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: DeleteExtension :exec
-- Removes the extension and, by cascade, its commands. Past invocations stay: they are history.
DELETE FROM extensions WHERE user_id = $1 AND id = $2;

-- name: InsertCommand :exec
INSERT INTO extension_commands (user_id, extension_id, id, position, kind, title, description, effects, args, output)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: InsertInvocation :exec
INSERT INTO command_invocations (id, user_id, extension_id, command_id, kind, effects, agent_id, invoker_id, thread_id, args, event_id, created_at, scope, source, extension_version, refs, output)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, sqlc.narg(thread_id), $9, $10, $11, $12, $13, $14, $15, $16);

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

-- name: LockInvocation :one
-- The agent's own invocation, locked for the decision to start or finish it.
SELECT * FROM command_invocations WHERE id = $1 AND agent_id = $2 FOR UPDATE;

-- name: ListInvocations :many
-- An agent's invocations in one state, oldest first: what the daemon on its runner picks up.
SELECT * FROM command_invocations WHERE agent_id = $1 AND state = $2 ORDER BY created_at, id LIMIT $3;

-- name: RunningInvocationsOfRunner :many
-- What a removed runner leaves running (#877): the hub ends these.
SELECT id FROM command_invocations WHERE agent_id = $1 AND state = 'running' AND runner_id = sqlc.arg(runner_id)::text ORDER BY created_at, id;

-- name: MarkInvocationStarted :exec
UPDATE command_invocations SET state = 'running', runner_id = sqlc.narg(runner_id), started_at = $2 WHERE id = $1;

-- name: MarkInvocationFinished :exec
UPDATE command_invocations SET state = $2, reason = $3, finished_at = $4 WHERE id = $1;

-- name: SetInvocationResult :exec
-- The message with the invocation's result card (command.result_posted); replacing it keeps the same message.
UPDATE command_invocations SET result_message_id = $2 WHERE id = $1;

-- name: LockHubExtensions :exec
-- Serialises an admin's changes to the hub's extensions (offer, withdraw, a switch): each decides on what the one before wrote.
SELECT pg_advisory_xact_lock(hashtext('hub_extensions'));

-- name: UpsertHubExtension :exec
INSERT INTO hub_extensions (id, name, version, min_hub_version, offered_by, offered_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, version = EXCLUDED.version, min_hub_version = EXCLUDED.min_hub_version,
    offered_by = EXCLUDED.offered_by, offered_at = EXCLUDED.offered_at;

-- name: DeleteHubExtensionCommands :exec
DELETE FROM hub_extension_commands WHERE extension_id = $1;

-- name: InsertHubExtensionCommand :exec
INSERT INTO hub_extension_commands (extension_id, id, position, kind, title, description, effects, args, prompt, output)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: DeleteHubExtension :exec
-- Removes the offered extension and, by cascade, its commands. Past invocations stay: they are history.
DELETE FROM hub_extensions WHERE id = $1;

-- name: UpsertHubExtensionVersion :exec
-- Offers only go up, so the last offered version is the highest.
INSERT INTO hub_extension_versions (id, version) VALUES ($1, $2)
ON CONFLICT (id) DO UPDATE SET version = EXCLUDED.version;

-- name: HubExtensionVersion :one
SELECT version FROM hub_extension_versions WHERE id = $1;

-- name: HubExtensionByID :one
SELECT * FROM hub_extensions WHERE id = $1;

-- name: CountHubExtensions :one
SELECT count(*) FROM hub_extensions;

-- name: ListHubExtensions :many
SELECT * FROM hub_extensions ORDER BY id;

-- name: ListHubExtensionCommands :many
-- Every offered command, by extension and the manifest's order.
SELECT * FROM hub_extension_commands ORDER BY extension_id, position;

-- name: GetHubExtensionCommand :one
SELECT c.*, e.version FROM hub_extension_commands c JOIN hub_extensions e ON e.id = c.extension_id
WHERE c.extension_id = $1 AND c.id = $2;

-- name: TurnCommandOff :exec
INSERT INTO hub_commands_off (extension_id, command_id, turned_off_by, turned_off_at) VALUES ($1, $2, $3, $4)
ON CONFLICT (extension_id, command_id) DO NOTHING;

-- name: TurnCommandOn :exec
DELETE FROM hub_commands_off WHERE extension_id = $1 AND command_id = $2;

-- name: ForgetCommandsOff :exec
DELETE FROM hub_commands_off WHERE extension_id = $1;

-- name: IsCommandOff :one
SELECT EXISTS (SELECT 1 FROM hub_commands_off WHERE extension_id = $1 AND command_id = $2);

-- name: ListCommandsOff :many
SELECT extension_id, command_id FROM hub_commands_off ORDER BY extension_id, command_id;
