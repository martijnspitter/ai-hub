-- +goose Up
-- Where a runner works in each of the org's repos (#603, ADR-0013 amendment 2): the owner's choice (runner.repo_placement_set:
-- automatic, or a folder) and what the runner's daemon found there (runner.repo_placement_checked). `folder` is a local
-- path, the one the hub keeps: only the runner's owner and that runner read it. A row is deleted with the runner's
-- revocation (the events' folders are redacted with it). A read model, so no foreign keys (Reset deletes it first).
CREATE TABLE runner_repo_placements (
    runner_id    text        NOT NULL,
    repo_id      text        NOT NULL,
    mode         text        NOT NULL DEFAULT 'automatic',
    folder       text,
    check_result text,
    checked_at   timestamptz,
    PRIMARY KEY (runner_id, repo_id)
);

-- +goose Down
DROP TABLE runner_repo_placements;
