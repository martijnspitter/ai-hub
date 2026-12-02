-- +goose Up
-- Thread sessions record the repo they work in (a normalised remote, ADR-0013) and the runner that started them, so
-- the hub routes a thread's items to the runner holding its harness session (#139). Projected from
-- thread_session.started; sessions from before have neither.
ALTER TABLE thread_sessions
    ADD COLUMN repo      text, -- github.com/acme/web-app; never a local path
    ADD COLUMN runner_id text; -- run_…, null when started with another agent token
CREATE INDEX thread_sessions_runner ON thread_sessions (agent_id, runner_id) WHERE state <> 'ended' AND runner_id IS NOT NULL;

-- +goose Down
DROP INDEX thread_sessions_runner;
ALTER TABLE thread_sessions DROP COLUMN runner_id, DROP COLUMN repo;
