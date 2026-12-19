-- name: InsertSpace :exec
INSERT INTO spaces (id, kind, name, topic, created_by, created_at, last_seq, repo) VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: SetSpaceRepo :exec
UPDATE spaces SET repo = $2 WHERE id = $1;

-- name: InsertMember :exec
INSERT INTO space_members (space_id, actor_id, joined_at) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING;

-- name: DeleteMember :exec
DELETE FROM space_members WHERE space_id = $1 AND actor_id = $2;

-- name: InsertMessage :exec
INSERT INTO messages (id, thread_id, space_id, author_id, body, mentions, cards, via, created_at, seq, hop, answers, scheduled_id, scheduled_for, anchor, quote) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16);

-- name: InsertThread :exec
INSERT INTO threads (id, space_id, last_activity_at, last_seq, repo) VALUES ($1, $2, $3, $4, $5);

-- name: ThreadRepos :many
-- The repo of each thread and of the channel it is in (#291): '' for none. Only what the thread's own space holds;
-- who may see it is the caller's to check.
SELECT t.id AS thread_id, t.repo AS thread_repo, s.repo AS channel_repo
FROM threads t JOIN spaces s ON s.id = t.space_id
WHERE t.id = ANY(sqlc.arg(thread_ids)::text[]);

-- name: ThreadsEndingWith :many
-- The threads whose id ends with suffix: an agent's branch is agent/<the last 8 characters of its thread's id> (ADR-0029).
SELECT id FROM threads WHERE right(id, length(sqlc.arg(suffix)::text)) = sqlc.arg(suffix)::text ORDER BY id;

-- name: BumpThread :exec
UPDATE threads SET reply_count = reply_count + 1, last_activity_at = $2, last_seq = $3 WHERE id = $1;

-- name: CloseThread :exec
-- Projected from thread.closed (#287).
UPDATE threads SET state = 'closed', close_reason = sqlc.arg(reason)::text, closed_at = sqlc.arg(closed_at)::timestamptz, archived_at = NULL
WHERE id = sqlc.arg(id)::text;

-- name: ReopenThread :exec
-- Projected from thread.reopened: open again; the quiet counts from reopened_at.
UPDATE threads SET state = 'open', close_reason = '', closed_at = NULL, archived_at = NULL, reopened_at = sqlc.arg(reopened_at)::timestamptz
WHERE id = sqlc.arg(id)::text;

-- name: ArchiveThread :exec
-- Projected from thread.archived.
UPDATE threads SET state = 'archived', archived_at = sqlc.arg(archived_at)::timestamptz WHERE id = sqlc.arg(id)::text;

-- name: UnarchiveThread :exec
-- Projected from thread.unarchived: closed again, and reopened by the event that follows.
UPDATE threads SET state = 'closed', archived_at = NULL WHERE id = sqlc.arg(id)::text;

-- name: ThreadState :one
SELECT * FROM threads WHERE id = $1;

-- name: QuietThreads :many
-- Open threads nobody wrote in or reopened since the cutoff, quietest first: candidates for the quiet rule (#287).
-- Only candidates: the rule decides again on the locked thread, and asks the other modules what is open in it.
SELECT id FROM threads
WHERE state = 'open' AND last_activity_at < sqlc.arg(cutoff)::timestamptz
  AND coalesce(reopened_at, '-infinity'::timestamptz) < sqlc.arg(cutoff)::timestamptz
ORDER BY last_activity_at
LIMIT sqlc.arg(max_rows);

-- name: ThreadsClosedBefore :many
-- Threads closed before the cutoff and not archived yet, longest closed first: candidates for the archive timer (#287).
SELECT id FROM threads
WHERE state = 'closed' AND closed_at < sqlc.arg(cutoff)::timestamptz
ORDER BY closed_at
LIMIT sqlc.arg(max_rows);

-- name: TouchSpace :exec
UPDATE spaces SET last_activity_at = $2, last_seq = $3 WHERE id = $1;

-- name: ArchiveSpace :exec
UPDATE spaces SET archived_at = $2 WHERE id = $1;

-- name: ChannelByName :one
SELECT * FROM spaces WHERE kind = 'channel' AND name = $1;

-- name: SpaceByID :one
SELECT * FROM spaces WHERE id = $1;

-- name: IsMember :one
SELECT EXISTS (SELECT 1 FROM space_members WHERE space_id = $1 AND actor_id = $2);

-- name: ChannelView :one
SELECT sqlc.embed(s),
       (SELECT count(*) FROM space_members m WHERE m.space_id = s.id)::int AS member_count,
       EXISTS (SELECT 1 FROM space_members m WHERE m.space_id = s.id AND m.actor_id = sqlc.arg(actor_id)::text) AS is_member
FROM spaces s WHERE s.id = sqlc.arg(id)::text;

-- name: ListChannels :many
SELECT sqlc.embed(s),
       (SELECT count(*) FROM space_members m WHERE m.space_id = s.id)::int AS member_count,
       EXISTS (SELECT 1 FROM space_members m WHERE m.space_id = s.id AND m.actor_id = sqlc.arg(actor_id)::text) AS is_member
FROM spaces s
WHERE s.kind = 'channel' AND s.name > sqlc.arg(after)::text
ORDER BY s.name
LIMIT sqlc.arg(max_rows);

-- name: MessageByID :one
SELECT * FROM messages WHERE id = $1;

-- name: ThreadView :one
SELECT sqlc.embed(t), sqlc.embed(m), s.name AS channel_name
FROM threads t JOIN messages m ON m.id = t.id JOIN spaces s ON s.id = t.space_id
WHERE t.id = $1;

-- name: ListThreads :many
SELECT sqlc.embed(t), sqlc.embed(m), s.name AS channel_name
FROM threads t JOIN messages m ON m.id = t.id JOIN spaces s ON s.id = t.space_id
WHERE t.space_id = sqlc.arg(space_id)::text AND t.last_seq < sqlc.arg(before_seq)::bigint
  -- archived threads are hidden unless asked for (#287); asked for, only they are listed
  AND (t.state = 'archived') = sqlc.arg(archived)::bool
ORDER BY t.last_seq DESC
LIMIT sqlc.arg(max_rows);

-- name: ListThreadsOfUnit :many
-- A channel's threads in which one of the unit's actors posted or was mentioned (#553), by the unit's latest such
-- message (unit_seq, the cursor), newest first. Archived threads are left out; a deleted message counts for nothing.
SELECT sqlc.embed(t), sqlc.embed(m), s.name AS channel_name, u.unit_seq
FROM (
  SELECT thread_id, max(seq)::bigint AS unit_seq FROM messages
  WHERE space_id = sqlc.arg(space_id)::text AND deleted_at IS NULL
    AND (author_id = ANY(sqlc.arg(unit)::text[]) OR mentions && sqlc.arg(unit)::text[])
  GROUP BY thread_id
) u
JOIN threads t ON t.id = u.thread_id JOIN messages m ON m.id = t.id JOIN spaces s ON s.id = t.space_id
WHERE u.unit_seq < sqlc.arg(before_seq)::bigint AND t.state <> 'archived'
ORDER BY u.unit_seq DESC
LIMIT sqlc.arg(max_rows);

-- name: MessagesInThread :many
SELECT * FROM messages
WHERE thread_id = sqlc.arg(thread_id)::text AND seq > sqlc.arg(after_seq)::bigint
ORDER BY seq
LIMIT sqlc.arg(max_rows);

-- name: RepliesInThreadTail :many
-- The thread's last replies (not its root) after a seq, newest first (#285).
SELECT * FROM messages
WHERE thread_id = sqlc.arg(thread_id)::text AND id <> sqlc.arg(thread_id)::text AND seq > sqlc.arg(after_seq)::bigint
ORDER BY seq DESC
LIMIT sqlc.arg(max_rows);

-- name: CountRepliesInThread :one
-- How many replies (not the root) the thread has after a seq.
SELECT count(*)::bigint FROM messages
WHERE thread_id = sqlc.arg(thread_id)::text AND id <> sqlc.arg(thread_id)::text AND seq > sqlc.arg(after_seq)::bigint;

-- name: LastReplySeqOf :one
-- The seq of an author's last reply in a thread (not its root), 0 when they never replied.
SELECT coalesce(max(seq), 0)::bigint FROM messages
WHERE thread_id = sqlc.arg(thread_id)::text AND id <> sqlc.arg(thread_id)::text AND author_id = sqlc.arg(author_id)::text;

-- name: Participants :many
-- The participants of direct conversations, in the order they joined.
SELECT space_id, actor_id FROM space_members
WHERE space_id = ANY(sqlc.arg(space_ids)::text[])
ORDER BY space_id, joined_at, actor_id;

-- name: DirectWithParticipants :one
-- The oldest direct conversation whose participants are exactly these actor ids (sorted bytewise).
SELECT s.id FROM spaces s
WHERE s.kind = 'direct'
  AND s.id IN (SELECT m.space_id FROM space_members m WHERE m.actor_id = sqlc.arg(member_id)::text)
  AND ARRAY(SELECT m.actor_id FROM space_members m WHERE m.space_id = s.id ORDER BY m.actor_id COLLATE "C") = sqlc.arg(participants)::text[]
ORDER BY s.created_at
LIMIT 1;

-- name: ListDirect :many
-- Direct conversations with any of the unit's actors among the participants, most recent activity first.
SELECT * FROM spaces s
WHERE s.kind = 'direct' AND s.last_seq < sqlc.arg(before_seq)::bigint
  AND EXISTS (SELECT 1 FROM space_members m WHERE m.space_id = s.id AND m.actor_id = ANY(sqlc.arg(unit)::text[]))
ORDER BY s.last_seq DESC
LIMIT sqlc.arg(max_rows);

-- name: ListMemberChannels :many
SELECT sqlc.embed(s),
       (SELECT count(*) FROM space_members m WHERE m.space_id = s.id)::int AS member_count
FROM spaces s JOIN space_members me ON me.space_id = s.id AND me.actor_id = sqlc.arg(actor_id)::text
WHERE s.kind = 'channel'
ORDER BY s.name;

-- name: MessagesByIDs :many
SELECT * FROM messages WHERE id = ANY(sqlc.arg(ids)::text[]);

-- name: MessageSeqsInThread :many
SELECT id, seq FROM messages WHERE thread_id = $1;

-- name: ThreadAuthors :many
-- Everyone who has posted in the thread, in order of their first message.
SELECT author_id FROM messages WHERE thread_id = $1 GROUP BY author_id ORDER BY min(seq);

-- name: DeleteMessage :exec
-- Projected from message.deleted: the tombstone keeps who deleted the message and when, never what it said.
UPDATE messages SET body = '', mentions = '{}', cards = '[]', answers = NULL, anchor = NULL, quote = NULL, deleted_at = sqlc.arg(deleted_at)::timestamptz, deleted_by = sqlc.arg(deleted_by)::text
WHERE id = sqlc.arg(id)::text;

-- name: EditMessage :exec
-- An edit (#87): what the message says now, its version after the edit, and when.
UPDATE messages SET body = sqlc.arg(body), mentions = sqlc.arg(mentions)::text[], cards = sqlc.arg(cards), version = sqlc.arg(version),
                    edited_at = sqlc.arg(edited_at)::timestamptz
WHERE id = sqlc.arg(id);

-- name: UpdateMessageCards :exec
-- The hub updated its own card on the message (#90): its cards and version change, not its edited time.
UPDATE messages SET cards = sqlc.arg(cards), version = sqlc.arg(version) WHERE id = sqlc.arg(id);

-- name: LockMessage :one
-- Locks a message for deleting, before the append lock, so two deletes of one message queue up.
SELECT * FROM messages WHERE id = $1 FOR UPDATE;

-- name: ClearAnswersQuestion :exec
-- Projected from message.deleted: the messages that answer the question message $1 (#341) stay, without the copy of the question.
UPDATE messages SET answers = jsonb_set(answers, '{question}', '""') WHERE answers->>'question_message_id' = $1::text;

-- name: LatestAuthorsInThread :many
-- Who wrote the thread's latest messages, newest first: the loop guard counts the agent messages that end it (#95).
SELECT author_id FROM messages WHERE thread_id = $1 ORDER BY seq DESC LIMIT sqlc.arg(max_rows);

-- name: RecentAgentMessagesInThread :one
-- How many agent messages the thread got since since, after its latest person's message: the agent budget (#95).
SELECT count(*)::int FROM messages m
WHERE m.thread_id = sqlc.arg(thread_id)::text AND m.author_id LIKE 'agt\_%' AND m.created_at > sqlc.arg(since)::timestamptz
  AND m.seq > coalesce((SELECT max(p.seq) FROM messages p WHERE p.thread_id = sqlc.arg(thread_id)::text AND p.author_id LIKE 'usr\_%'), 0);

-- name: ThreadSummaries :many
-- What a work overview shows of threads: the root message's body and where it is.
SELECT t.id AS thread_id, t.state, m.body, m.deleted_at, s.id AS space_id, s.kind, s.name
FROM threads t
JOIN messages m ON m.id = t.id
JOIN spaces s ON s.id = t.space_id
WHERE t.id = ANY(sqlc.arg(thread_ids)::text[]);

-- name: LatestStatusCards :many
-- The cards of the latest message of each thread that carries a status card.
SELECT DISTINCT ON (thread_id) thread_id, cards
FROM messages
WHERE thread_id = ANY(sqlc.arg(thread_ids)::text[]) AND deleted_at IS NULL AND cards @> '[{"type": "status"}]'::jsonb
ORDER BY thread_id, seq DESC;

-- name: SearchThreads :many
-- Threads with messages matching a search (#288), best first: relevance, then latest activity. The visibility rule is
-- part of the query, so limit, match counts and snippets never include a thread the searcher may not read:
--   a thread of the session's own (own_threads), or a space that every one of the two units may see
--   (vis(unit_a) AND vis(unit_b) AND vis(each of more_units); a person or an `agent` token passes their unit twice, a
--   `thread` token the agent's and the triggers'). `broad` false (a `brief` token) leaves only own_threads. The Go side of the same rule is
--   Service.visibleTo; a test holds the two together (TestSearchUsesTheSameIntersection).
-- The spaces the rule lets through are found first (few: channels and conversations), so the scan of messages is a plain
-- filter that Postgres can walk newest first. A deleted message has no body, cards or search text, and is left out anyway.
WITH visible AS MATERIALIZED (
    SELECT coalesce(array_agg(s.id), '{}')::text[] AS ids
    FROM spaces s
    WHERE sqlc.arg(broad)::bool
      AND (s.kind = 'channel'
           OR (s.kind = 'direct' AND EXISTS (SELECT 1 FROM space_members x WHERE x.space_id = s.id AND x.actor_id = ANY(sqlc.arg(unit_a)::text[])))
           OR (s.kind = 'swarm' AND s.created_by = ANY(sqlc.arg(unit_a)::text[])))
      AND (s.kind = 'channel'
           OR (s.kind = 'direct' AND EXISTS (SELECT 1 FROM space_members x WHERE x.space_id = s.id AND x.actor_id = ANY(sqlc.arg(unit_b)::text[])))
           OR (s.kind = 'swarm' AND s.created_by = ANY(sqlc.arg(unit_b)::text[])))
      -- a token bound to several triggers (a batch with several authors, ADR-0034) needs every one of them to see it:
      -- each further trigger's unit is a comma-joined list of actor ids
      AND NOT EXISTS (SELECT 1 FROM unnest(sqlc.arg(more_units)::text[]) AS u(ids)
                      WHERE s.kind <> 'channel'
                        AND NOT ((s.kind = 'direct' AND EXISTS (SELECT 1 FROM space_members x WHERE x.space_id = s.id AND x.actor_id = ANY(string_to_array(u.ids, ','))))
                                 OR (s.kind = 'swarm' AND s.created_by = ANY(string_to_array(u.ids, ',')))))
), narrowed AS MATERIALIZED (
    SELECT coalesce(array_agg(s.id), '{}')::text[] AS ids
    FROM spaces s
    WHERE sqlc.arg(in_space)::text <> '' AND (s.name = sqlc.arg(in_space)::text OR s.id = sqlc.arg(in_space)::text)
), candidates AS (
    -- Only the latest matches count: a word that is in half of all messages is ranked over its most recent ones, which
    -- keeps every search fast whatever it asks. The visibility rule is part of this scan, so the cap never counts a hidden message.
    SELECT m.id, m.thread_id, m.seq, m.search
    FROM messages m
    WHERE m.deleted_at IS NULL
      AND (m.thread_id = ANY(sqlc.arg(own_threads)::text[]) OR m.space_id = ANY((SELECT ids FROM visible)::text[]))
      AND (sqlc.arg(in_space)::text = '' OR m.space_id = ANY((SELECT ids FROM narrowed)::text[]))
      AND (sqlc.arg(tsq)::text = '' OR m.search @@ websearch_to_tsquery('hub_search', sqlc.arg(tsq)::text))
      -- codes and ids as written, through the trigram index; an unused slot is '%'
      AND (sqlc.arg(code1)::text = '%' OR m.body ILIKE sqlc.arg(code1)::text)
      AND (sqlc.arg(code2)::text = '%' OR m.body ILIKE sqlc.arg(code2)::text)
      AND (sqlc.arg(code3)::text = '%' OR m.body ILIKE sqlc.arg(code3)::text)
      AND (NOT sqlc.arg(has_authors)::bool OR m.author_id = ANY(sqlc.arg(author_ids)::text[]))
      AND (sqlc.narg(after_at)::timestamptz IS NULL OR m.created_at >= sqlc.narg(after_at)::timestamptz)
      AND (sqlc.narg(before_at)::timestamptz IS NULL OR m.created_at < sqlc.narg(before_at)::timestamptz)
      AND (NOT sqlc.arg(has_card)::bool OR jsonb_array_length(m.cards) > 0)
    ORDER BY m.seq DESC
    LIMIT sqlc.arg(candidates)
), hits AS (
    SELECT c.id, c.thread_id, c.seq,
           (CASE WHEN sqlc.arg(tsq)::text = '' THEN 0
                 ELSE ts_rank_cd(c.search, websearch_to_tsquery('hub_search', sqlc.arg(tsq)::text)) END)::float4 AS rank
    FROM candidates c
), found AS (
    SELECT thread_id, count(*)::int AS matches, max(rank)::float4 AS score,
           (array_agg(id ORDER BY rank DESC, seq DESC))[1]::text AS best_id
    FROM hits GROUP BY thread_id
)
SELECT f.thread_id::text AS thread_id, f.matches, f.score, f.best_id::text AS best_id,
       t.space_id::text AS space_id, t.last_activity_at, t.last_seq, t.reply_count,
       t.state::text AS state, s.kind::text AS space_kind, s.name AS space_name, left(root.body, 400)::text AS root_body
FROM found f
JOIN threads t ON t.id = f.thread_id
JOIN spaces s ON s.id = t.space_id
JOIN messages root ON root.id = t.id
WHERE (sqlc.arg(state)::text = '' OR t.state = sqlc.arg(state)::text)
  AND (NOT sqlc.arg(has_cursor)::bool OR (f.score, t.last_seq) < (sqlc.arg(cursor_score)::float4, sqlc.arg(cursor_seq)::bigint))
ORDER BY f.score DESC, t.last_seq DESC
LIMIT sqlc.arg(max_rows);

-- name: RepliesInThreadBefore :many
-- The replies (not the root) right before a seq, newest first: the start of a window around a message (#288).
SELECT * FROM messages
WHERE thread_id = sqlc.arg(thread_id)::text AND id <> sqlc.arg(thread_id)::text AND seq < sqlc.arg(before_seq)::bigint
ORDER BY seq DESC
LIMIT sqlc.arg(max_rows);

-- name: AddReaction :exec
INSERT INTO message_reactions (message_id, emoji, actor_id, seq, created_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT DO NOTHING;

-- name: RemoveReaction :exec
DELETE FROM message_reactions WHERE message_id = $1 AND emoji = $2 AND actor_id = $3;

-- name: DropReactions :exec
DELETE FROM message_reactions WHERE message_id = $1;

-- name: HasReacted :one
SELECT EXISTS (SELECT 1 FROM message_reactions WHERE message_id = $1 AND emoji = $2 AND actor_id = $3);

-- name: ReactionsOfMessages :many
-- Who reacted with what, in the order each emoji was first used, then in the order of reacting.
SELECT message_id, emoji, actor_id FROM message_reactions
WHERE message_id = ANY(sqlc.arg(message_ids)::text[])
ORDER BY message_id, (SELECT min(f.seq) FROM message_reactions f WHERE f.message_id = message_reactions.message_id AND f.emoji = message_reactions.emoji), seq;

-- name: WorkAgentsOfThread :many
-- The agents that posted in the thread from a work-mode session (#424): the ones whose branch agent/<thread> it is.
SELECT DISTINCT author_id::text FROM messages
WHERE thread_id = $1 AND author_id LIKE 'agt%' AND via->>'mode' = 'work' AND deleted_at IS NULL;

-- name: MessageHasCardChange :one
-- Whether the message carries a card of the type whose data's change is one of changes (#424: the hub's CI entries).
SELECT EXISTS (
    SELECT 1 FROM messages m, jsonb_array_elements(m.cards) c
    WHERE m.id = sqlc.arg(message_id) AND c->>'type' = sqlc.arg(card_type)::text AND c->'data'->>'change' = ANY(sqlc.arg(changes)::text[])
)::bool;

-- name: StarSpace :exec
INSERT INTO space_stars (actor_id, space_id, updated_at) VALUES ($1, $2, $3)
ON CONFLICT (actor_id, space_id) DO UPDATE SET updated_at = EXCLUDED.updated_at;

-- name: UnstarSpace :exec
DELETE FROM space_stars WHERE actor_id = $1 AND space_id = $2;

-- name: IsSpaceStarred :one
SELECT EXISTS (SELECT 1 FROM space_stars WHERE actor_id = $1 AND space_id = $2);

-- name: StarredSpaces :many
-- Which of the spaces the actor starred.
SELECT space_id FROM space_stars WHERE actor_id = sqlc.arg(actor_id)::text AND space_id = ANY(sqlc.arg(space_ids)::text[]);

-- name: InsertScheduled :exec
-- Projected from message.scheduled (#309).
INSERT INTO scheduled_messages (id, message_id, author_id, thread_id, space_id, body, cards, repo, via, send_at, state, version, created_at, updated_at, seq)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'pending', 1, $11, $11, $12);

-- name: EditScheduled :exec
-- Projected from message.schedule_edited.
UPDATE scheduled_messages SET body = sqlc.arg(body)::text, send_at = sqlc.arg(send_at)::timestamptz, version = sqlc.arg(version)::int, updated_at = sqlc.arg(updated_at)::timestamptz
WHERE id = sqlc.arg(id)::text;

-- name: CancelScheduled :exec
-- Projected from message.schedule_cancelled: what it said is gone.
UPDATE scheduled_messages SET state = 'cancelled', body = '', cards = '[]', updated_at = sqlc.arg(updated_at)::timestamptz WHERE id = sqlc.arg(id)::text;

-- name: FailScheduled :exec
-- Projected from message.schedule_failed.
UPDATE scheduled_messages SET state = 'failed', failure_code = sqlc.arg(code)::text, failure_message = sqlc.arg(message)::text, updated_at = sqlc.arg(updated_at)::timestamptz
WHERE id = sqlc.arg(id)::text;

-- name: MarkScheduledSent :exec
-- Projected from the message.posted that carries its scheduled_id.
UPDATE scheduled_messages SET state = 'sent', updated_at = sqlc.arg(updated_at)::timestamptz WHERE id = sqlc.arg(id)::text;

-- name: BlankSentScheduled :exec
-- Projected from message.deleted: a sent message that is deleted loses the copy of what it said.
UPDATE scheduled_messages SET body = '', cards = '[]' WHERE message_id = $1 AND state = 'sent';

-- name: ScheduledByID :one
SELECT * FROM scheduled_messages WHERE id = $1;

-- name: LockScheduled :one
-- Locks a scheduled message before the append lock: the timer, send now, an edit and a cancel queue up on it, so exactly one
-- posts it (also with two hubs running against the database).
SELECT * FROM scheduled_messages WHERE id = $1 FOR UPDATE;

-- name: LockScheduledAuthor :exec
-- Serialises an author's new scheduled messages, so the limit of pending ones holds under concurrent writes.
SELECT pg_advisory_xact_lock(hashtext('scheduled_messages:' || sqlc.arg(author_id)::text));

-- name: CountPendingScheduled :one
SELECT count(*)::int FROM scheduled_messages WHERE author_id = $1 AND state = 'pending';

-- name: DueScheduled :many
-- The pending scheduled messages whose time has come, earliest first: candidates for the timer, which decides again on each locked row.
SELECT id FROM scheduled_messages WHERE state = 'pending' AND send_at <= sqlc.arg(now)::timestamptz ORDER BY send_at, id LIMIT sqlc.arg(max_rows);

-- name: ListScheduled :many
-- An author's scheduled messages that wait or failed, soonest first, after the cursor (send_at, id).
SELECT * FROM scheduled_messages
WHERE author_id = sqlc.arg(author_id)::text AND state IN ('pending', 'failed')
  AND (send_at, id) > (sqlc.arg(after_at)::timestamptz, sqlc.arg(after_id)::text)
  AND (sqlc.narg(only_thread_ids)::text[] IS NULL OR thread_id = ANY(sqlc.narg(only_thread_ids)::text[]))
ORDER BY send_at, id
LIMIT sqlc.arg(max_rows);
