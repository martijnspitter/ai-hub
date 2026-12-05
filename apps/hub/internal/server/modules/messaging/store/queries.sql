-- name: InsertSpace :exec
INSERT INTO spaces (id, kind, name, topic, created_by, created_at, last_seq) VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: InsertMember :exec
INSERT INTO space_members (space_id, actor_id, joined_at) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING;

-- name: DeleteMember :exec
DELETE FROM space_members WHERE space_id = $1 AND actor_id = $2;

-- name: InsertMessage :exec
INSERT INTO messages (id, thread_id, space_id, author_id, body, mentions, cards, via, created_at, seq, hop) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11);

-- name: InsertThread :exec
INSERT INTO threads (id, space_id, last_activity_at, last_seq) VALUES ($1, $2, $3, $4);

-- name: BumpThread :exec
UPDATE threads SET reply_count = reply_count + 1, last_activity_at = $2, last_seq = $3 WHERE id = $1;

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
ORDER BY t.last_seq DESC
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
UPDATE messages SET body = '', mentions = '{}', cards = '[]', deleted_at = sqlc.arg(deleted_at)::timestamptz, deleted_by = sqlc.arg(deleted_by)::text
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
SELECT t.id AS thread_id, m.body, m.deleted_at, s.id AS space_id, s.kind, s.name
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
