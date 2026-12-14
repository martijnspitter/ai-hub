-- name: InsertAsk :exec
INSERT INTO asks (id, kind, state, question, options, asked_by, asked_for, message_id, thread_id, space_id, scope, expires_at,
                  wake_agent_id, wake_mode, wake_item_id, wake_thread_id, wake_trigger_author_id, created_at, seq,
                  consequence, irreversible, context, analyses, recommendation, no_code_reason)
VALUES (sqlc.arg(id), sqlc.arg(kind), 'open', sqlc.arg(question), sqlc.arg(options)::text[], sqlc.arg(asked_by), sqlc.arg(asked_for)::text[],
        sqlc.arg(message_id), sqlc.arg(thread_id), sqlc.arg(space_id), sqlc.arg(scope), sqlc.narg(expires_at),
        sqlc.narg(wake_agent_id), sqlc.narg(wake_mode), sqlc.narg(wake_item_id), sqlc.narg(wake_thread_id), sqlc.narg(wake_trigger_author_id),
        sqlc.arg(created_at), sqlc.arg(seq), sqlc.arg(consequence), sqlc.arg(irreversible),
        sqlc.arg(context), sqlc.arg(analyses)::jsonb, sqlc.arg(recommendation), sqlc.arg(no_code_reason));

-- name: SetAskAnswered :exec
UPDATE asks SET state = 'answered', answer = $2, answered_by = $3, answered_at = $4,
                answer_note = sqlc.narg(answer_note), answer_message_id = sqlc.narg(answer_message_id)
WHERE id = $1;

-- name: LockAskOfAnswer :one
-- Locks the ask whose answer is this message, before the append lock, so deleting the answer and answering queue up.
SELECT * FROM asks WHERE answer_message_id = $1 FOR UPDATE;

-- name: BlankAskAnswerNote :exec
-- The answer message was deleted (#406): the note it showed goes too.
UPDATE asks SET answer_note = NULL WHERE answer_message_id = $1;

-- name: SetAskExpired :exec
UPDATE asks SET state = 'expired' WHERE id = $1;

-- name: SetAskCancelled :exec
UPDATE asks SET state = 'cancelled', cancel_reason = $2 WHERE id = $1;

-- name: OpenAsksForInThread :many
-- The open text, choice and approve asks for this actor in the thread (wake asks never), oldest first: what closing the
-- thread asks about (#545). Locked, before the append lock like an answer's: an answer and the close queue up instead of
-- deadlocking, and a close that cancels the ask doesn't race one that answers it.
SELECT * FROM asks
WHERE thread_id = sqlc.arg(thread_id)::text AND state = 'open' AND kind IN ('text', 'choice', 'approve')
  AND sqlc.arg(actor_id)::text = ANY(asked_for)
ORDER BY seq
FOR UPDATE;

-- name: BlankAskQuestion :exec
-- The ask's question was deleted (#117): what it said goes, the ask stays.
UPDATE asks SET question = '', options = '{}', consequence = '', context = '', analyses = '[]', recommendation = '',
                no_code_reason = '' WHERE message_id = $1;

-- name: AskByID :one
SELECT * FROM asks WHERE id = $1;

-- name: LockAsk :one
-- Locks the ask for an answer or its expiry, before the append lock, so two of them queue up instead of deadlocking.
SELECT * FROM asks WHERE id = $1 FOR UPDATE;

-- name: LockAskOfQuestion :one
-- Locks the ask whose question is this message, before the append lock, so deleting the question and answering
-- the ask queue up instead of deadlocking.
SELECT * FROM asks WHERE message_id = $1 FOR UPDATE;

-- name: AskOfQuestion :one
SELECT * FROM asks WHERE message_id = $1;

-- name: AskedForMessage :one
-- The people asked by the ask whose question is this message.
SELECT asked_for FROM asks WHERE message_id = $1;

-- name: NewestOpenChoiceAsk :one
-- The newest open choice or approve ask for this person in the thread (wake asks never): a reply there responds to it (#271).
SELECT * FROM asks
WHERE thread_id = sqlc.arg(thread_id)::text AND state = 'open' AND kind IN ('choice', 'approve')
  AND sqlc.arg(actor_id)::text = ANY(asked_for)
ORDER BY seq DESC
LIMIT 1;

-- name: AsksByMessageIDs :many
SELECT * FROM asks WHERE message_id = ANY(sqlc.arg(message_ids)::text[]);

-- name: ListAsks :many
-- Asks for the actor or by the actor in any of these states, newest first.
SELECT * FROM asks
WHERE (sqlc.arg(actor_id)::text = ANY(asked_for) OR asked_by = sqlc.arg(actor_id)::text)
  AND state = ANY(sqlc.arg(states)::text[]) AND seq < sqlc.arg(before_seq)::bigint
ORDER BY seq DESC
LIMIT sqlc.arg(max_rows);

-- name: DueAsks :many
-- Open asks whose deadline has passed, oldest deadline first.
SELECT id FROM asks WHERE state = 'open' AND expires_at <= sqlc.arg(now)::timestamptz ORDER BY expires_at LIMIT sqlc.arg(max_rows);

-- name: InsertWakeRequest :exec
INSERT INTO wake_requests (id, agent_id, item_id, mode, decision, reason, ask_id, message_id, thread_id, space_id, trigger_author_id, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12);

-- name: WakeRequestFor :one
SELECT * FROM wake_requests WHERE agent_id = $1 AND item_id = $2 AND mode = $3;

-- name: OpenWakeAsk :one
-- The open wake ask of an agent for a mode about a thread and its trigger's author (#730), newest first: a decision that
-- would ask the owner again joins it.
SELECT id FROM asks
WHERE kind = 'wake' AND state = 'open' AND wake_agent_id = sqlc.arg(agent_id) AND wake_thread_id = sqlc.arg(thread_id)
  AND wake_mode = sqlc.arg(mode) AND wake_trigger_author_id = sqlc.arg(trigger_author_id)
  AND (expires_at IS NULL OR expires_at > sqlc.arg(now))
ORDER BY seq DESC
LIMIT 1;

-- name: WakeRequestByID :one
SELECT * FROM wake_requests WHERE id = $1;

-- name: UpsertPolicy :exec
INSERT INTO agent_policies (agent_id, anyone_may_wake, allowed_senders, wake_talk, wake_work, away_cover, updated_at,
                            max_agent_hops, agent_thread_budget)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (agent_id) DO UPDATE SET anyone_may_wake = $2, allowed_senders = $3, wake_talk = $4, wake_work = $5,
                                     away_cover = $6, updated_at = $7, max_agent_hops = $8, agent_thread_budget = $9;

-- name: PolicyOf :one
SELECT * FROM agent_policies WHERE agent_id = $1;

-- name: SetWakeAsked :exec
UPDATE wake_requests SET ask_id = $2 WHERE id = $1;

-- name: WakesOfItems :many
-- The wake decisions for these inbox items in a mode, with the wake ask's state and answer when the owner was asked.
SELECT w.item_id, w.decision, w.reason, w.ask_id, a.state AS ask_state, a.answer AS ask_answer
FROM wake_requests w LEFT JOIN asks a ON a.id = w.ask_id
WHERE w.item_id = ANY(sqlc.arg(item_ids)::text[]) AND w.mode = sqlc.arg(mode);

-- name: InsertGrant :exec
INSERT INTO wake_grants (id, agent_id, owner_id, thread_id, sender_id, ask_id, created_at, expires_at, seq)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: SetGrantRevoked :exec
UPDATE wake_grants SET revoked_at = $2 WHERE id = $1;

-- name: GrantsOfThread :many
-- An agent's thread grants in a thread, revoked and expired ones too: the domain decides which one counts.
SELECT * FROM wake_grants WHERE agent_id = $1 AND thread_id = $2;

-- name: LockGrant :one
-- Locks a grant for its revocation, before the append lock.
SELECT * FROM wake_grants WHERE id = $1 FOR UPDATE;

-- name: ActiveGrantsOf :many
-- The owner's grants that are neither revoked nor expired, newest first.
SELECT * FROM wake_grants
WHERE owner_id = sqlc.arg(owner_id) AND revoked_at IS NULL AND expires_at > sqlc.arg(now)::timestamptz
  AND seq < sqlc.arg(before_seq)::bigint
ORDER BY seq DESC
LIMIT sqlc.arg(max_rows);

-- name: ApprovedWakesOfThread :many
-- The agent's wake requests in a thread that came to "approved" (WakeStateOf: auto, or a wake ask the owner approved),
-- newest first, with the wake ask's answer: the hub's own record of what triggered the agent's turns there (ADR-0034).
SELECT w.id, w.item_id, w.mode, w.message_id, w.trigger_author_id, a.answer AS ask_answer
FROM wake_requests w LEFT JOIN asks a ON a.id = w.ask_id
WHERE w.agent_id = $1 AND w.thread_id = $2
  AND (w.decision = 'auto'
       OR (w.decision = 'ask_owner' AND a.state = 'answered' AND a.answer IN ('approve', 'approve_talk', 'approve_thread')))
ORDER BY w.created_at DESC, w.id DESC
LIMIT 20;

-- name: ApprovedWakesOfItems :many
-- The agent's approved wake requests for these inbox items of a thread: the hub's record of what a turn that runs
-- for them was triggered by (ADR-0034): approved as in ApprovedWakesOfThread, newest first, with the wake ask's answer.
SELECT w.id, w.item_id, w.mode, w.message_id, w.trigger_author_id, a.answer AS ask_answer
FROM wake_requests w LEFT JOIN asks a ON a.id = w.ask_id
WHERE w.agent_id = $1 AND w.thread_id = $2 AND w.item_id = ANY(sqlc.arg(item_ids)::text[])
  AND (w.decision = 'auto'
       OR (w.decision = 'ask_owner' AND a.state = 'answered' AND a.answer IN ('approve', 'approve_talk', 'approve_thread')))
ORDER BY w.created_at DESC, w.id DESC
LIMIT 400;

-- name: ThreadsWithOpenAsk :many
-- Which of these threads have an open ask (#287): an open ask keeps a thread from closing by itself.
SELECT DISTINCT thread_id FROM asks WHERE state = 'open' AND thread_id = ANY(sqlc.arg(thread_ids)::text[]);

-- name: AsksOfThread :many
-- The asks asked in a thread (#364), wake approvals left out, newest first: the thread overview shows what waits and what was answered.
SELECT * FROM asks WHERE thread_id = $1 AND kind <> 'wake' ORDER BY seq DESC LIMIT 100;
