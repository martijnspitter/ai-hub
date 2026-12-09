-- +goose Up
-- Linked items (ADR-0037, #423): the state of the pull requests and issues the hub learned of from deliveries and fetches
-- (connection.event_received), and which threads mention which item. Both are projected (Reset empties them); an item is shown
-- only where a thread references it (the Overview joins them), never on its own.
-- No foreign keys: other modules' read models.
CREATE TABLE github_items (
    repo_key            text        NOT NULL, -- lower case owner/name
    number              bigint      NOT NULL,
    repo                text        NOT NULL, -- as GitHub writes it
    kind                text        NOT NULL, -- pull_request | issue
    title               text        NOT NULL,
    state               text        NOT NULL, -- open | draft | merged | closed
    author              text        NOT NULL,
    reviewers           text[]      NOT NULL,
    url                 text        NOT NULL,
    head_branch         text        NOT NULL,
    withheld            text[]      NOT NULL,
    fetched             boolean     NOT NULL, -- the last news was a fetch, not a delivery
    provider_updated_at timestamptz,          -- when GitHub says the item last changed: an older delivery never overwrites a newer one
    updated_at          timestamptz NOT NULL, -- when the hub last learned something
    -- what the policy that announces changes reads, written with the event that changed the row:
    last_event_id       text        NOT NULL,
    previous_state      text        NOT NULL,
    changed             boolean     NOT NULL,
    PRIMARY KEY (repo_key, number)
);
CREATE INDEX github_items_head_branch ON github_items (head_branch) WHERE head_branch <> '';

-- A message that mentions a pull request or an issue (#267): a GitHub URL, owner/repo#12 or a link card has the repo_key; a
-- bare #12 has repo_key '' and takes the repo of its thread when it is read. System messages (event lines) are not indexed.
CREATE TABLE thread_references (
    thread_id  text   NOT NULL,
    message_id text   NOT NULL,
    repo_key   text   NOT NULL,
    number     bigint NOT NULL,
    PRIMARY KEY (message_id, repo_key, number)
);
CREATE INDEX thread_references_item ON thread_references (repo_key, number);
CREATE INDEX thread_references_thread ON thread_references (thread_id);

ALTER TABLE connection_deliveries ADD COLUMN fetched boolean NOT NULL DEFAULT false;

-- A hub that upgrades has messages and deliveries these tables never saw: the first start replays the log into the connections'
-- read models once, then sets done (not projected; the server's backfillLinkedItems).
CREATE TABLE linked_items_backfill (
    done boolean NOT NULL
);
INSERT INTO linked_items_backfill (done) VALUES (false);

-- +goose Down
DROP TABLE linked_items_backfill;
ALTER TABLE connection_deliveries DROP COLUMN fetched;
DROP TABLE thread_references;
DROP TABLE github_items;
