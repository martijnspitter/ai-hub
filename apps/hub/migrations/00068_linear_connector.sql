-- +goose Up
-- The Linear connector (ADR-0037, #425). A Linear connection has no App and no installation: its workspace and the teams its
-- API key reads are what the hub knows of it (projected from connection.created, like the rest of `connections`).
ALTER TABLE connections ADD COLUMN workspace text   NOT NULL DEFAULT '';
ALTER TABLE connections ADD COLUMN teams     text[] NOT NULL DEFAULT '{}';

-- The state of the Linear issues the hub learned of from deliveries and fetches (connection.event_received, source linear):
-- projected, shown only where a thread is linked to the issue. issue_key is lower case: eng-1234. No foreign keys.
CREATE TABLE linear_items (
    issue_key           text        PRIMARY KEY,
    team_key            text        NOT NULL, -- ENG
    number              bigint      NOT NULL,
    issue_id            text        NOT NULL, -- Linear's own id, which a comment names its issue by
    title               text        NOT NULL,
    state               text        NOT NULL, -- open | closed (completed or canceled)
    status              text        NOT NULL, -- the workflow state's name: In progress
    state_type          text        NOT NULL,
    assignee            text        NOT NULL,
    priority            text        NOT NULL,
    url                 text        NOT NULL,
    withheld            text[]      NOT NULL,
    fetched             boolean     NOT NULL,
    provider_updated_at timestamptz,
    updated_at          timestamptz NOT NULL,
    -- what the policy that announces changes reads, written with the event that changed the row:
    last_event_id       text        NOT NULL,
    previous_status     text        NOT NULL,
    changed             boolean     NOT NULL
);
CREATE INDEX linear_items_issue_id ON linear_items (issue_id);

-- The hub's entry in a thread for a Linear comment (an external_event@1 notice), so that an edit updates it and a deletion
-- removes it. Projected from the notice's own message.posted.
CREATE TABLE linear_comments (
    comment_id text NOT NULL,
    thread_id  text NOT NULL,
    message_id text NOT NULL,
    PRIMARY KEY (comment_id, thread_id)
);
CREATE INDEX linear_comments_message ON linear_comments (message_id);

-- A member's hand on a thread's link to a Linear issue: linked = true links it, false suppresses the link a message made.
-- Projected from thread.issue_linked and thread.issue_unlinked.
CREATE TABLE thread_issue_links (
    thread_id text    NOT NULL,
    issue_key text    NOT NULL, -- lower case: eng-1234
    linked    boolean NOT NULL,
    PRIMARY KEY (thread_id, issue_key)
);
CREATE INDEX thread_issue_links_issue ON thread_issue_links (issue_key) WHERE linked;

-- The Linear keys a pull request's branch or title holds (ADR-0037 decision 10): it shows in the threads linked to them.
ALTER TABLE github_items ADD COLUMN issue_keys text[] NOT NULL DEFAULT '{}';
CREATE INDEX github_items_issue_keys ON github_items USING gin (issue_keys);

-- Messages that came before this migration hold Linear keys the references' index never saw: the first start replays the log
-- into the connections' read models once more.
UPDATE linked_items_backfill SET done = false;

-- +goose Down
UPDATE linked_items_backfill SET done = true;
DROP INDEX github_items_issue_keys;
ALTER TABLE github_items DROP COLUMN issue_keys;
DROP TABLE thread_issue_links;
DROP TABLE linear_comments;
DROP TABLE linear_items;
ALTER TABLE connections DROP COLUMN teams;
ALTER TABLE connections DROP COLUMN workspace;
