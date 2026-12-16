-- name: SaveProgress :exec
-- Inserts or replaces a person's progress (the projector applies a fact in Go, domain.Progress.Apply, and saves).
INSERT INTO onboarding_progress (user_id, admin, joined_at, agent_id, agent_space_id, runner_at, first_message_at,
                                 first_answer_at, profile_at, channel_at, dismissed_at, test)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
ON CONFLICT (user_id) DO UPDATE SET admin = EXCLUDED.admin, agent_id = EXCLUDED.agent_id,
    agent_space_id = EXCLUDED.agent_space_id, runner_at = EXCLUDED.runner_at, first_message_at = EXCLUDED.first_message_at,
    first_answer_at = EXCLUDED.first_answer_at, profile_at = EXCLUDED.profile_at, channel_at = EXCLUDED.channel_at,
    dismissed_at = EXCLUDED.dismissed_at, test = EXCLUDED.test;

-- name: ProgressOfUser :one
SELECT * FROM onboarding_progress WHERE user_id = $1;

-- name: ProgressOfAgent :many
SELECT * FROM onboarding_progress WHERE agent_id = $1 AND agent_id <> '';

-- name: ProgressOfSpace :many
SELECT * FROM onboarding_progress WHERE agent_space_id = $1 AND agent_space_id <> '';

-- name: ProgressOfUsers :many
SELECT * FROM onboarding_progress WHERE user_id = ANY(sqlc.arg(ids)::text[]);

-- name: CountPeople :one
SELECT count(*) FROM onboarding_progress;
