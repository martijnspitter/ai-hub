-- name: InsertConnection :exec
INSERT INTO connections (id, kind, status, app_id, installation_id, created_by, created_at)
VALUES ($1, $2, 'active', $3, $4, $5, $6);

-- name: RevokeConnection :exec
UPDATE connections SET status = 'revoked', revoked_by = $2, revoked_at = $3 WHERE id = $1;

-- name: InsertDelivery :exec
INSERT INTO connection_deliveries (delivery_id, connection_id, event, received_at, fetched) VALUES ($1, $2, $3, $4, $5);

-- name: DeliverySeen :one
SELECT EXISTS (SELECT 1 FROM connection_deliveries WHERE delivery_id = $1);

-- name: ConnectionByID :one
SELECT * FROM connections WHERE id = $1;

-- name: ActiveConnectionOfKind :one
SELECT * FROM connections WHERE kind = $1 AND status = 'active';

-- name: ListConnections :many
-- Newest first; revoked ones stay in the list as a record of what was set up.
SELECT * FROM connections WHERE id < sqlc.arg(before)::text OR sqlc.arg(before)::text = '' ORDER BY id DESC LIMIT sqlc.arg(max_rows);

-- name: PutSecret :exec
INSERT INTO connection_secrets (connection_id, name, key_id, wrapped_key, ciphertext)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (connection_id, name) DO UPDATE SET key_id = EXCLUDED.key_id, wrapped_key = EXCLUDED.wrapped_key, ciphertext = EXCLUDED.ciphertext;

-- name: GetSecret :one
SELECT key_id, wrapped_key, ciphertext FROM connection_secrets WHERE connection_id = $1 AND name = $2;

-- name: EraseSecrets :exec
DELETE FROM connection_secrets WHERE connection_id = $1;

-- name: CountSecrets :one
SELECT count(*) FROM connection_secrets WHERE connection_id = $1;

-- name: UpsertItem :exec
-- The state of an item as a delivery or a fetch says it. An older delivery (by GitHub's own clock) never overwrites a newer
-- one: then nothing changes, and the policy that announces changes sees no change. changed says whether anything shown
-- differs, previous_state what the state was (empty for an item the hub hears of for the first time).
INSERT INTO github_items (repo_key, number, repo, kind, title, state, author, reviewers, url, head_branch, withheld, fetched,
                          provider_updated_at, updated_at, last_event_id, previous_state, changed)
VALUES (sqlc.arg(repo_key), sqlc.arg(number), sqlc.arg(repo), sqlc.arg(kind), sqlc.arg(title), sqlc.arg(state), sqlc.arg(author),
        sqlc.arg(reviewers)::text[], sqlc.arg(url), sqlc.arg(head_branch), sqlc.arg(withheld)::text[], sqlc.arg(fetched),
        sqlc.narg(provider_updated_at), sqlc.arg(updated_at), sqlc.arg(last_event_id), '', true)
ON CONFLICT (repo_key, number) DO UPDATE SET
    repo = EXCLUDED.repo,
    kind = EXCLUDED.kind,
    title = EXCLUDED.title,
    state = EXCLUDED.state,
    author = EXCLUDED.author,
    reviewers = EXCLUDED.reviewers,
    url = EXCLUDED.url,
    head_branch = CASE WHEN EXCLUDED.head_branch = '' THEN github_items.head_branch ELSE EXCLUDED.head_branch END,
    withheld = EXCLUDED.withheld,
    fetched = EXCLUDED.fetched,
    provider_updated_at = COALESCE(EXCLUDED.provider_updated_at, github_items.provider_updated_at),
    updated_at = EXCLUDED.updated_at,
    last_event_id = EXCLUDED.last_event_id,
    previous_state = github_items.state,
    changed = (github_items.state, github_items.title, github_items.author, github_items.url, github_items.reviewers, github_items.withheld)
              IS DISTINCT FROM (EXCLUDED.state, EXCLUDED.title, EXCLUDED.author, EXCLUDED.url, EXCLUDED.reviewers, EXCLUDED.withheld)
WHERE github_items.provider_updated_at IS NULL OR EXCLUDED.provider_updated_at IS NULL
   OR EXCLUDED.provider_updated_at >= github_items.provider_updated_at;

-- name: ItemChangedBy :one
-- The item the event changed, when it changed something shown.
SELECT * FROM github_items WHERE last_event_id = $1 AND changed;

-- name: ItemByKey :one
SELECT * FROM github_items WHERE repo_key = $1 AND number = $2;

-- name: ItemsOfKeysOrBranch :many
-- Items by "repo_key#number" and the pull request on a thread's agent branch (empty branch: none).
SELECT * FROM github_items
WHERE repo_key || '#' || number::text = ANY(sqlc.arg(keys)::text[])
   OR (sqlc.arg(branch)::text <> '' AND head_branch = sqlc.arg(branch)::text)
ORDER BY repo_key, number;

-- name: ThreadsReferencing :many
-- The threads that mention an item by name.
SELECT DISTINCT thread_id FROM thread_references WHERE repo_key = $1 AND number = $2 AND repo_key <> '';

-- name: BareReferenceThreads :many
-- The threads that mention #number without a repo: the caller keeps those whose repo is the item's.
SELECT DISTINCT thread_id FROM thread_references WHERE repo_key = '' AND number = $1;

-- name: BareReferencesOfMessage :many
-- The #12 mentions of a message without a repo, and the thread they are in.
SELECT thread_id, number FROM thread_references WHERE message_id = $1 AND repo_key = '';

-- name: InsertThreadReference :exec
INSERT INTO thread_references (thread_id, message_id, repo_key, number) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING;

-- name: DeleteMessageReferences :exec
DELETE FROM thread_references WHERE message_id = $1;

-- name: ReferencedItemsToFetch :many
-- Every item some thread mentions by name, with the state the hub knows (empty when it doesn't know the item yet) and when it
-- learned it, for reconciliation. Items that ended (merged or closed) are only checked when the hub knows nothing of them:
-- a webhook says when they change again, and a missed reopening is rare.
SELECT r.repo_key, r.number, COALESCE(i.state, '') AS state, COALESCE(i.kind, '') AS kind, COALESCE(i.repo, '') AS repo
FROM (SELECT DISTINCT repo_key, number FROM thread_references WHERE repo_key <> '') r
LEFT JOIN github_items i ON i.repo_key = r.repo_key AND i.number = r.number
WHERE i.repo_key IS NULL OR i.state IN ('open', 'draft')
ORDER BY r.repo_key, r.number
LIMIT sqlc.arg(max_rows);

-- name: UnknownItemsOfMessage :many
-- The items a message mentions by name that the hub knows nothing of yet.
SELECT r.repo_key, r.number FROM thread_references r
LEFT JOIN github_items i ON i.repo_key = r.repo_key AND i.number = r.number
WHERE r.message_id = $1 AND r.repo_key <> '' AND i.repo_key IS NULL;

-- name: LastDelivery :one
-- When the newest delivery arrived (a webhook, not a fetch); no row without one.
SELECT received_at FROM connection_deliveries WHERE NOT fetched ORDER BY received_at DESC LIMIT 1;
