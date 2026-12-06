-- name: InsertHandoff :exec
INSERT INTO handoffs (id, requester_id, agent_id, owner_id, thread_id, space_id, repo, what, state, ask_id, card_message_id, created_at, updated_at, seq)
VALUES (sqlc.arg(id), sqlc.arg(requester_id), sqlc.arg(agent_id), sqlc.arg(owner_id), sqlc.arg(thread_id), sqlc.arg(space_id),
        sqlc.arg(repo), sqlc.arg(what), 'requested', sqlc.arg(ask_id), sqlc.arg(card_message_id), sqlc.arg(at), sqlc.arg(at), sqlc.arg(seq));

-- name: SetHandoffAccepted :exec
UPDATE handoffs SET state = 'accepted', mode = $2, brief_message_ids = brief_message_ids || $3::text, updated_at = $4 WHERE id = $1;

-- name: SetHandoffState :exec
UPDATE handoffs SET state = $2, updated_at = $3 WHERE id = $1;

-- name: SetHandoffFinished :exec
UPDATE handoffs SET state = $2, pr_url = $3, summary = $4, updated_at = $5 WHERE id = $1;

-- name: HandoffByID :one
SELECT * FROM handoffs WHERE id = $1;

-- name: HandoffOfAsk :one
SELECT * FROM handoffs WHERE ask_id = $1;

-- name: LockHandoffOfAsk :one
-- Locks the handoff whose approval card is this ask, after the ask's own lock.
SELECT * FROM handoffs WHERE ask_id = $1 FOR UPDATE;

-- name: LockHandoff :one
SELECT * FROM handoffs WHERE id = $1 FOR UPDATE;

-- name: HandoffOfBrief :one
-- The handoff the hub's message handed an agent the work of, if any.
SELECT * FROM handoffs WHERE agent_id = $1 AND $2::text = ANY(brief_message_ids);

-- name: ListHandoffs :many
-- Handoffs made by, asked of or owned by any of these actors (a unit), newest first.
SELECT * FROM handoffs
WHERE (requester_id = ANY(sqlc.arg(actor_ids)::text[]) OR agent_id = ANY(sqlc.arg(actor_ids)::text[]) OR owner_id = ANY(sqlc.arg(actor_ids)::text[]))
  AND seq < sqlc.arg(before_seq)
ORDER BY seq DESC LIMIT sqlc.arg(max_rows);

-- name: ThreadsWithOpenHandoff :many
-- Which of these threads have a handoff that isn't finished (#287): requested, accepted or working.
SELECT DISTINCT thread_id FROM handoffs WHERE state IN ('requested', 'accepted', 'working') AND thread_id = ANY(sqlc.arg(thread_ids)::text[]);

-- name: HandoffsOfThread :many
-- The handoffs made in a thread (#364), newest first.
SELECT * FROM handoffs WHERE thread_id = $1 ORDER BY seq DESC LIMIT 100;
