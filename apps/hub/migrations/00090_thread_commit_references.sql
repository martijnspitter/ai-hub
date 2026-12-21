-- +goose Up
-- The commits a message names by their GitHub URL (#850): which thread references which commit, so that the hub can open a commit's diff
-- only in a thread that references it (ADR-0037 decision 3). The sha is as written, lower case, 7 to 40 characters; a short and a full sha
-- of the same commit are two rows, and the reads compare by prefix. Projected from message.posted/edited/deleted (Reset empties it), in
-- its own table: a commit has no number, and thread_references' readers fetch an item for every row.
CREATE TABLE thread_commit_references (
    thread_id  text NOT NULL,
    message_id text NOT NULL,
    repo_key   text NOT NULL, -- lower case owner/name
    sha        text NOT NULL,
    PRIMARY KEY (message_id, repo_key, sha)
);
CREATE INDEX thread_commit_references_thread ON thread_commit_references (thread_id);

-- Messages that came before this migration name commits the index never saw: the first start replays the log into the connections'
-- read models once more.
UPDATE linked_items_backfill SET done = false;

-- +goose Down
UPDATE linked_items_backfill SET done = true;
DROP TABLE thread_commit_references;
