-- +goose Up
-- Threads close and are archived (#287): a thread is open, closed (by a person or agent, or by the hub after a long
-- quiet) or archived (closed for a while). Projected from thread.closed, thread.reopened, thread.archived and
-- thread.unarchived. A new message reopens a thread, so these never block anything.
ALTER TABLE threads
    ADD COLUMN state        text        NOT NULL DEFAULT 'open' CHECK (state IN ('open', 'closed', 'archived')),
    ADD COLUMN close_reason text        NOT NULL DEFAULT '' CHECK (close_reason IN ('', 'manual', 'inactive')),
    ADD COLUMN closed_at    timestamptz,
    ADD COLUMN archived_at  timestamptz,
    -- when someone last reopened it without a message: the inactivity rule counts quiet from there
    ADD COLUMN reopened_at  timestamptz;
CREATE INDEX threads_state_activity ON threads (last_activity_at) WHERE state = 'open';
CREATE INDEX threads_closed_at ON threads (closed_at) WHERE state = 'closed';

-- +goose Down
DROP INDEX threads_closed_at;
DROP INDEX threads_state_activity;
ALTER TABLE threads DROP COLUMN reopened_at, DROP COLUMN archived_at, DROP COLUMN closed_at, DROP COLUMN close_reason, DROP COLUMN state;
