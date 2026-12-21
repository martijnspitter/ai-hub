-- name: InsertArtifact :exec
INSERT INTO artifacts (id, kind, thread_id, author_id, name, rationale, media_type, size, sha256, supersedes, created_at, source, revision, compare_from, compare_to)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, sqlc.narg(supersedes), $10, $11, $12, sqlc.narg(compare_from), sqlc.narg(compare_to));

-- name: WithdrawArtifact :exec
UPDATE artifacts SET withdrawn_at = $2 WHERE id = $1 AND withdrawn_at IS NULL;

-- name: ArtifactByID :one
SELECT * FROM artifacts WHERE id = $1;

-- name: LockArtifact :one
-- An artifact, locked for a change, so a withdrawal and a new version that supersedes it queue up.
SELECT * FROM artifacts WHERE id = $1 FOR UPDATE;

-- name: LockThreadArtifacts :exec
-- Serializes the writes that count a thread's artifacts (the limits), for the length of the transaction.
SELECT pg_advisory_xact_lock(hashtextextended('artifacts:' || sqlc.arg(thread_id)::text, 0));

-- name: ThreadUsage :one
-- What a thread keeps: every artifact counts toward the number; only live content counts toward the bytes.
SELECT count(*)::bigint AS total, COALESCE(sum(size) FILTER (WHERE withdrawn_at IS NULL), 0)::bigint AS live_bytes
FROM artifacts WHERE thread_id = $1;

-- name: ArtifactChain :many
-- The versions of an artifact: what it supersedes (and what that supersedes), what supersedes it (and so on), and itself, oldest first.
WITH RECURSIVE up AS (
    SELECT a.id, a.supersedes FROM artifacts a WHERE a.id = sqlc.arg(id)
    UNION
    SELECT p.id, p.supersedes FROM artifacts p JOIN up ON p.id = up.supersedes
), down AS (
    SELECT a.id FROM artifacts a WHERE a.id = sqlc.arg(id)
    UNION
    SELECT c.id FROM artifacts c JOIN down ON c.supersedes = down.id
)
SELECT a.* FROM artifacts a
WHERE a.id IN (SELECT up.id FROM up UNION SELECT down.id FROM down)
ORDER BY a.id;

-- name: ArtifactsByIDs :many
SELECT * FROM artifacts WHERE id = ANY(sqlc.arg(ids)::text[]);

-- name: LiveArtifactsWithBlob :one
SELECT count(*) FROM artifacts WHERE sha256 = $1 AND withdrawn_at IS NULL;

-- name: LiveBlobs :many
-- Which of these blobs a live artifact names.
SELECT DISTINCT sha256 FROM artifacts WHERE sha256 = ANY(sqlc.arg(hashes)::text[]) AND withdrawn_at IS NULL;

-- name: LatestOfSource :one
-- The newest diff of a source (a pull request) a thread holds that is not withdrawn: what a thread opens again, and what a push supersedes.
SELECT * FROM artifacts WHERE thread_id = $1 AND source = $2 AND withdrawn_at IS NULL ORDER BY id DESC LIMIT 1;

-- name: ThreadsOfSource :many
-- The threads that hold a diff of a source that is not withdrawn.
SELECT DISTINCT thread_id FROM artifacts WHERE source = $1 AND withdrawn_at IS NULL ORDER BY thread_id;

-- name: LatestOfSourcePrefix :one
-- The newest diff a thread holds whose source starts with prefix and is not withdrawn: a commit's, by the sha a link wrote, short or full (#850).
SELECT * FROM artifacts WHERE thread_id = $1 AND starts_with(source, sqlc.arg(prefix)::text) AND withdrawn_at IS NULL ORDER BY id DESC LIMIT 1;

-- name: CommitDiffsOfThread :many
-- The diffs of commits a thread holds that are not withdrawn (#850), oldest first: the Overview shows their title and links their diff.
SELECT id, name, source, revision FROM artifacts WHERE thread_id = $1 AND starts_with(source, 'commit:') AND withdrawn_at IS NULL ORDER BY id;

-- name: ComparisonOf :one
-- The comparison of two versions (#849), when one that was not withdrawn is kept: a pair is asked of the source once.
SELECT * FROM artifacts WHERE compare_from = $1 AND compare_to = $2 AND withdrawn_at IS NULL;
