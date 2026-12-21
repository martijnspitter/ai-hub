-- name: InsertConnection :exec
INSERT INTO connections (id, kind, status, app_id, installation_id, created_by, created_at, workspace, teams)
VALUES ($1, $2, 'active', $3, $4, $5, $6, sqlc.arg(workspace), sqlc.arg(teams)::text[]);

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

-- name: ActiveConnectionKinds :many
SELECT kind FROM connections WHERE status = 'active' ORDER BY kind;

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
-- differs, previous_state what the state was (empty for an item the hub hears of for the first time). status and state_type are
-- an issue's status (#761): a move of it is a change shown, not a change of state.
INSERT INTO github_items (repo_key, number, repo, kind, title, state, author, reviewers, url, head_branch, head_sha, withheld, fetched,
                          provider_updated_at, updated_at, last_event_id, previous_state, changed, issue_keys, status, state_type)
VALUES (sqlc.arg(repo_key), sqlc.arg(number), sqlc.arg(repo), sqlc.arg(kind), sqlc.arg(title), sqlc.arg(state), sqlc.arg(author),
        sqlc.arg(reviewers)::text[], sqlc.arg(url), sqlc.arg(head_branch), sqlc.arg(head_sha), sqlc.arg(withheld)::text[], sqlc.arg(fetched),
        sqlc.narg(provider_updated_at), sqlc.arg(updated_at), sqlc.arg(last_event_id), '', true, sqlc.arg(issue_keys)::text[],
        sqlc.arg(status), sqlc.arg(state_type))
ON CONFLICT (repo_key, number) DO UPDATE SET
    repo = EXCLUDED.repo,
    kind = EXCLUDED.kind,
    title = EXCLUDED.title,
    state = EXCLUDED.state,
    author = EXCLUDED.author,
    reviewers = EXCLUDED.reviewers,
    url = EXCLUDED.url,
    head_branch = CASE WHEN EXCLUDED.head_branch = '' THEN github_items.head_branch ELSE EXCLUDED.head_branch END,
    head_sha = CASE WHEN EXCLUDED.head_sha = '' THEN github_items.head_sha ELSE EXCLUDED.head_sha END,
    issue_keys = EXCLUDED.issue_keys,
    withheld = EXCLUDED.withheld,
    status = EXCLUDED.status,
    state_type = EXCLUDED.state_type,
    fetched = EXCLUDED.fetched,
    provider_updated_at = COALESCE(EXCLUDED.provider_updated_at, github_items.provider_updated_at),
    updated_at = EXCLUDED.updated_at,
    last_event_id = EXCLUDED.last_event_id,
    previous_state = github_items.state,
    changed = (github_items.state, github_items.title, github_items.author, github_items.url, github_items.reviewers, github_items.withheld,
               github_items.status, github_items.state_type)
              IS DISTINCT FROM (EXCLUDED.state, EXCLUDED.title, EXCLUDED.author, EXCLUDED.url, EXCLUDED.reviewers, EXCLUDED.withheld,
               EXCLUDED.status, EXCLUDED.state_type)
WHERE github_items.provider_updated_at IS NULL OR EXCLUDED.provider_updated_at IS NULL
   OR EXCLUDED.provider_updated_at >= github_items.provider_updated_at;

-- name: ItemChangedBy :one
-- The item the event changed, when it changed something shown.
SELECT * FROM github_items WHERE last_event_id = $1 AND changed;

-- name: ItemByKey :one
SELECT * FROM github_items WHERE repo_key = $1 AND number = $2;

-- name: ItemsOfKeysOrBranch :many
-- Items by "repo_key#number", the pull request on a thread's agent branch (empty branch: none) and the pull requests whose
-- branch or title holds a Linear key the thread is linked to.
SELECT * FROM github_items
WHERE repo_key || '#' || number::text = ANY(sqlc.arg(keys)::text[])
   OR (sqlc.arg(branch)::text <> '' AND head_branch = sqlc.arg(branch)::text)
   OR issue_keys && sqlc.arg(issue_keys)::text[]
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
-- a webhook says when they change again, and a missed reopening is rare. With only_unknown (webhooks arrive) the known ones are left
-- out here, before the limit; otherwise the unknown ones sort first, so known open items never push them out of the limit.
SELECT r.repo_key, r.number, COALESCE(i.state, '') AS state, COALESCE(i.kind, '') AS kind, COALESCE(i.repo, '') AS repo
FROM (SELECT DISTINCT repo_key, number FROM thread_references WHERE repo_key <> '' AND repo_key NOT LIKE 'linear:%') r
LEFT JOIN github_items i ON i.repo_key = r.repo_key AND i.number = r.number
WHERE i.repo_key IS NULL OR (NOT sqlc.arg(only_unknown)::boolean AND i.state IN ('open', 'draft'))
ORDER BY (i.repo_key IS NULL) DESC, r.repo_key, r.number
LIMIT sqlc.arg(max_rows);

-- name: UnknownItemsOfMessage :many
-- The items a message mentions by name that the hub knows nothing of yet.
SELECT r.repo_key, r.number FROM thread_references r
LEFT JOIN github_items i ON i.repo_key = r.repo_key AND i.number = r.number
WHERE r.message_id = $1 AND r.repo_key <> '' AND r.repo_key NOT LIKE 'linear:%' AND i.repo_key IS NULL;

-- name: LastDelivery :one
-- When the newest delivery of a connector arrived (a webhook, not a fetch); no row without one.
SELECT d.received_at FROM connection_deliveries d JOIN connections c ON c.id = d.connection_id
WHERE NOT d.fetched AND c.kind = $1 ORDER BY d.received_at DESC LIMIT 1;

-- name: UpsertLinearItem :exec
-- The state of an issue as a delivery or a fetch says it; an older delivery (Linear's own clock) never overwrites a newer one,
-- as for github_items.
INSERT INTO linear_items (issue_key, team_key, number, issue_id, title, state, status, state_type, assignee, priority, url, withheld,
                          fetched, provider_updated_at, updated_at, last_event_id, previous_status, changed)
VALUES (sqlc.arg(issue_key), sqlc.arg(team_key), sqlc.arg(number), sqlc.arg(issue_id), sqlc.arg(title), sqlc.arg(state), sqlc.arg(status),
        sqlc.arg(state_type), sqlc.arg(assignee), sqlc.arg(priority), sqlc.arg(url), sqlc.arg(withheld)::text[], sqlc.arg(fetched),
        sqlc.narg(provider_updated_at), sqlc.arg(updated_at), sqlc.arg(last_event_id), '', true)
ON CONFLICT (issue_key) DO UPDATE SET
    team_key = EXCLUDED.team_key,
    issue_id = EXCLUDED.issue_id,
    title = EXCLUDED.title,
    state = EXCLUDED.state,
    status = EXCLUDED.status,
    state_type = EXCLUDED.state_type,
    assignee = EXCLUDED.assignee,
    priority = EXCLUDED.priority,
    url = EXCLUDED.url,
    withheld = EXCLUDED.withheld,
    fetched = EXCLUDED.fetched,
    provider_updated_at = COALESCE(EXCLUDED.provider_updated_at, linear_items.provider_updated_at),
    updated_at = EXCLUDED.updated_at,
    last_event_id = EXCLUDED.last_event_id,
    previous_status = linear_items.status,
    changed = (linear_items.state, linear_items.status, linear_items.title, linear_items.assignee, linear_items.priority, linear_items.url, linear_items.withheld)
              IS DISTINCT FROM (EXCLUDED.state, EXCLUDED.status, EXCLUDED.title, EXCLUDED.assignee, EXCLUDED.priority, EXCLUDED.url, EXCLUDED.withheld)
WHERE linear_items.provider_updated_at IS NULL OR EXCLUDED.provider_updated_at IS NULL
   OR EXCLUDED.provider_updated_at >= linear_items.provider_updated_at;

-- name: LinearItemChangedBy :one
SELECT * FROM linear_items WHERE last_event_id = $1 AND changed;

-- name: LinearItemByKey :one
SELECT * FROM linear_items WHERE issue_key = $1;

-- name: LinearItemByIssueID :one
SELECT * FROM linear_items WHERE issue_id = $1;

-- name: LinearItemsByKeys :many
SELECT * FROM linear_items WHERE issue_key = ANY(sqlc.arg(keys)::text[]) ORDER BY issue_key;

-- name: LinearKeysOfThread :many
-- The Linear issues a thread is linked to, with how: "link" (a member linked it) or "message" (a message holds its key), for
-- the teams the active Linear connection covers; a link a member removed (linked = false) is not one.
SELECT c.issue_key::text AS issue_key, c.via::text AS via FROM (
    SELECT lower(split_part(r.repo_key, ':', 2)) || '-' || r.number::text AS issue_key, 'message' AS via
    FROM thread_references r WHERE r.thread_id = sqlc.arg(thread_id) AND r.repo_key LIKE 'linear:%'
    UNION ALL
    SELECT l.issue_key, 'link' AS via FROM thread_issue_links l WHERE l.thread_id = sqlc.arg(thread_id) AND l.linked
) c
WHERE NOT EXISTS (SELECT 1 FROM thread_issue_links u WHERE u.thread_id = sqlc.arg(thread_id) AND u.issue_key = c.issue_key AND NOT u.linked)
  AND EXISTS (SELECT 1 FROM connections k, unnest(k.teams) t
              WHERE k.kind = 'linear' AND k.status = 'active' AND lower(t) = regexp_replace(c.issue_key, '-[0-9]+$', ''))
ORDER BY 1, 2;

-- name: ThreadsOfLinearKey :many
-- The threads linked to an issue (a message holds its key, or a member linked it), minus those where a member removed the link,
-- when the active Linear connection covers the issue's team.
SELECT DISTINCT c.thread_id::text AS thread_id FROM (
    SELECT r.thread_id FROM thread_references r WHERE r.repo_key = 'linear:' || lower(sqlc.arg(team)::text) AND r.number = sqlc.arg(number)::bigint
    UNION ALL
    SELECT l.thread_id FROM thread_issue_links l WHERE l.issue_key = lower(sqlc.arg(team)::text) || '-' || sqlc.arg(number)::bigint::text AND l.linked
) c
WHERE NOT EXISTS (SELECT 1 FROM thread_issue_links u WHERE u.thread_id = c.thread_id
                  AND u.issue_key = lower(sqlc.arg(team)::text) || '-' || sqlc.arg(number)::bigint::text AND NOT u.linked)
  AND EXISTS (SELECT 1 FROM connections k, unnest(k.teams) t WHERE k.kind = 'linear' AND k.status = 'active' AND lower(t) = lower(sqlc.arg(team)::text));

-- name: ThreadIssueLinkOf :one
SELECT linked FROM thread_issue_links WHERE thread_id = $1 AND issue_key = $2;

-- name: ThreadMentionsLinear :one
SELECT EXISTS (SELECT 1 FROM thread_references WHERE thread_id = sqlc.arg(thread_id) AND repo_key = 'linear:' || lower(sqlc.arg(team)::text) AND number = sqlc.arg(number)::bigint);

-- name: PutThreadIssueLink :exec
INSERT INTO thread_issue_links (thread_id, issue_key, linked) VALUES ($1, $2, $3)
ON CONFLICT (thread_id, issue_key) DO UPDATE SET linked = EXCLUDED.linked;

-- name: ActiveLinearTeams :one
-- The teams of the active Linear connection (no row without one).
SELECT teams FROM connections WHERE kind = 'linear' AND status = 'active';

-- name: LinearCommentMessages :many
-- The hub's entries for a comment, one per thread.
SELECT thread_id, message_id FROM linear_comments WHERE comment_id = $1;

-- name: InsertLinearComment :exec
INSERT INTO linear_comments (comment_id, thread_id, message_id) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING;

-- name: DeleteLinearCommentsOfMessage :exec
DELETE FROM linear_comments WHERE message_id = $1;

-- name: LinearItemsToFetch :many
-- Every issue some thread is linked to (a message holds its key, or a member linked it) in a team the connection covers, that
-- the hub knows nothing of or that is open, for reconciliation. A closed one is told again by a delivery.
SELECT r.team_key::text AS team_key, r.number::bigint AS number FROM (
    SELECT DISTINCT upper(split_part(repo_key, ':', 2)) AS team_key, number FROM thread_references WHERE repo_key LIKE 'linear:%'
    UNION
    SELECT upper(regexp_replace(issue_key, '-[0-9]+$', '')), substring(issue_key from '[0-9]+$')::bigint FROM thread_issue_links WHERE linked
) r
LEFT JOIN linear_items i ON i.issue_key = lower(r.team_key) || '-' || r.number::text
WHERE (i.issue_key IS NULL OR i.state = 'open')
  AND EXISTS (SELECT 1 FROM connections k, unnest(k.teams) t WHERE k.kind = 'linear' AND k.status = 'active' AND lower(t) = lower(r.team_key))
ORDER BY 1, 2
LIMIT sqlc.arg(max_rows);

-- name: UnknownLinearOfMessage :many
-- The Linear keys a message holds that the hub knows nothing of yet.
SELECT upper(split_part(r.repo_key, ':', 2))::text AS team_key, r.number::bigint AS number FROM thread_references r
LEFT JOIN linear_items i ON i.issue_key = lower(split_part(r.repo_key, ':', 2)) || '-' || r.number::text
WHERE r.message_id = $1 AND r.repo_key LIKE 'linear:%' AND i.issue_key IS NULL;

-- name: UpsertCheck :exec
-- One check suite or run of a commit as a delivery or a fetch says it (#424).
-- An event that doesn't say the check's app (recorded before #742) keeps the one known.
INSERT INTO github_checks (repo_key, head_sha, check_key, kind, name, status, conclusion, updated_at, runs, app)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (repo_key, head_sha, check_key) DO UPDATE SET
    kind = EXCLUDED.kind, name = EXCLUDED.name, status = EXCLUDED.status, conclusion = EXCLUDED.conclusion, updated_at = EXCLUDED.updated_at, runs = EXCLUDED.runs,
    app = COALESCE(NULLIF(EXCLUDED.app, ''), github_checks.app);

-- name: DeleteChecksOfCommit :exec
-- A fetch lists all the checks of a commit: what it doesn't list is gone.
DELETE FROM github_checks WHERE repo_key = $1 AND head_sha = $2;

-- name: ChecksOfCommit :many
SELECT * FROM github_checks WHERE repo_key = $1 AND head_sha = $2 ORDER BY check_key;

-- name: ChecksOfItems :many
-- The checks of the head commits of the items "repo_key#number" (#424).
SELECT i.repo_key, i.number, c.kind, c.status, c.conclusion, c.check_key, c.name, c.runs, c.app
FROM github_items i JOIN github_checks c ON c.repo_key = i.repo_key AND c.head_sha = i.head_sha
WHERE i.head_sha <> '' AND i.repo_key || '#' || i.number::text = ANY(sqlc.arg(keys)::text[])
ORDER BY i.repo_key, i.number, c.check_key;

-- name: OpenPullRequestsOfCommit :many
-- The open pull requests whose head is the commit: what its checks are about.
SELECT * FROM github_items WHERE repo_key = $1 AND head_sha = $2 AND kind = 'pull_request' AND state IN ('open', 'draft') ORDER BY number;

-- name: InsertCIFinished :execrows
-- A finished CI of a commit, once per verdict and again when it finishes with more checks than announced (#742: a check suite
-- GitHub requested after the others ended): no row written means it was announced (or seen) already. event_id is empty for a
-- CI the hub learned of long after it ended, which is no news.
INSERT INTO github_ci_finished (repo_key, head_sha, outcome, event_id, done, total, failed)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (repo_key, head_sha, outcome) DO UPDATE SET
    event_id = EXCLUDED.event_id, done = EXCLUDED.done, total = EXCLUDED.total, failed = EXCLUDED.failed
WHERE EXCLUDED.total > github_ci_finished.total;

-- name: CIFinishedBy :one
SELECT * FROM github_ci_finished WHERE event_id = $1;

-- name: MessagesReferencing :many
-- The messages that mention an item by name, and where.
SELECT DISTINCT thread_id, message_id FROM thread_references WHERE repo_key = $1 AND number = $2 AND repo_key <> '';

-- name: BareMessagesReferencing :many
-- The messages that mention #number without a repo: the caller keeps those whose thread's repo is the item's.
SELECT DISTINCT thread_id, message_id FROM thread_references WHERE repo_key = '' AND number = $1;

-- name: NoteDelivery :exec
-- A verified delivery (#651), at most one write a minute per connection; at once when the last word was a refusal, so the
-- newer of the two is always what happened last.
INSERT INTO connection_health (connection_id, last_delivery_at) VALUES (sqlc.arg(connection_id), sqlc.arg(at))
ON CONFLICT (connection_id) DO UPDATE SET last_delivery_at = EXCLUDED.last_delivery_at
WHERE connection_health.last_delivery_at IS NULL
   OR connection_health.last_delivery_at <= EXCLUDED.last_delivery_at - interval '1 minute'
   OR connection_health.last_rejected_at >= connection_health.last_delivery_at;

-- name: NoteRejection :exec
-- A refused delivery (#651): only the reason code. Throttled as NoteDelivery; at once when the reason changes or the last word
-- was a verified delivery.
INSERT INTO connection_health (connection_id, last_rejected_at, last_rejected_reason) VALUES (sqlc.arg(connection_id), sqlc.arg(at), sqlc.arg(reason))
ON CONFLICT (connection_id) DO UPDATE SET last_rejected_at = EXCLUDED.last_rejected_at, last_rejected_reason = EXCLUDED.last_rejected_reason
WHERE connection_health.last_rejected_at IS NULL
   OR connection_health.last_rejected_at <= EXCLUDED.last_rejected_at - interval '1 minute'
   OR connection_health.last_delivery_at >= connection_health.last_rejected_at
   OR connection_health.last_rejected_reason <> EXCLUDED.last_rejected_reason;

-- name: HealthOfConnections :many
SELECT * FROM connection_health WHERE connection_id = ANY(sqlc.arg(ids)::text[]);

-- name: ThreadReferencesPullRequest :one
-- Whether a thread references a pull request: by name (a URL, owner/repo#12, a link card), by a bare #12 when the caller says the thread's
-- repo is the pull request's (bare_ok), or by the thread's agent branch (empty branch: not that way). Who may read the thread is the
-- caller's to check (#445).
SELECT (
    EXISTS (SELECT 1 FROM thread_references WHERE thread_id = sqlc.arg(thread)::text AND repo_key = sqlc.arg(key)::text AND number = sqlc.arg(num)::bigint)
    OR (sqlc.arg(bare_ok)::boolean AND EXISTS (SELECT 1 FROM thread_references WHERE thread_id = sqlc.arg(thread)::text AND repo_key = '' AND number = sqlc.arg(num)::bigint))
    OR (sqlc.arg(branch)::text <> '' AND EXISTS (SELECT 1 FROM github_items WHERE repo_key = sqlc.arg(key)::text AND number = sqlc.arg(num)::bigint AND kind = 'pull_request' AND head_branch = sqlc.arg(branch)::text))
)::boolean AS referenced;

-- name: InsertThreadCommitReference :exec
INSERT INTO thread_commit_references (thread_id, message_id, repo_key, sha) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING;

-- name: DeleteMessageCommitReferences :exec
DELETE FROM thread_commit_references WHERE message_id = $1;

-- name: ThreadReferencesCommit :one
-- Whether a message of a thread names a commit by its URL (#850): the same commit when one sha is the start of the other (7 characters
-- at least, which the caller checked), so a short link opens what a message wrote in full and the other way round. Who may read the
-- thread is the caller's to check.
SELECT EXISTS (
    SELECT 1 FROM thread_commit_references
    WHERE thread_id = sqlc.arg(thread)::text AND repo_key = sqlc.arg(key)::text
      AND (starts_with(sha, sqlc.arg(sha)::text) OR starts_with(sqlc.arg(sha)::text, sha))
)::boolean AS referenced;
