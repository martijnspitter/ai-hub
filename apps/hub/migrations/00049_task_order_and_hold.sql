-- +goose Up
-- Tasks get a queue order and a hold state (#328). sort_key is the manual order claim-ready follows (smallest first, the
-- id breaks ties); a new task goes last and task.moved puts one before or after another. A held task is open work nobody
-- claims until it is resumed. queue_position is a task's 1-based place among the tasks still to do (open, claimed, held), 0 for the others.
ALTER TABLE tasks ADD COLUMN sort_key double precision;
UPDATE tasks SET sort_key = o.n * 1024 FROM (SELECT id, row_number() OVER (ORDER BY id) AS n FROM tasks) o WHERE tasks.id = o.id;
ALTER TABLE tasks ALTER COLUMN sort_key SET NOT NULL;
CREATE INDEX tasks_queue ON tasks (sort_key, id);

ALTER TABLE tasks DROP CONSTRAINT tasks_state_check;
ALTER TABLE tasks ADD CONSTRAINT tasks_state_check CHECK (state IN ('open', 'claimed', 'held', 'done', 'failed', 'cancelled'));

DROP VIEW tasks_with_ready;
CREATE VIEW tasks_with_ready AS
SELECT tasks.*,
       NOT EXISTS (SELECT 1 FROM tasks d WHERE d.id = ANY (tasks.depends_on) AND d.state <> 'done') AS dependencies_done,
       tasks.state = 'open' AND NOT EXISTS (SELECT 1 FROM tasks d WHERE d.id = ANY (tasks.depends_on) AND d.state <> 'done') AS ready,
       (CASE WHEN tasks.state IN ('open', 'claimed', 'held') THEN
           (SELECT count(*) + 1 FROM tasks o WHERE o.state IN ('open', 'claimed', 'held') AND (o.sort_key, o.id) < (tasks.sort_key, tasks.id))
       ELSE 0 END)::integer AS queue_position
FROM tasks;

-- +goose Down
DROP VIEW tasks_with_ready;
CREATE VIEW tasks_with_ready AS
SELECT tasks.*,
       NOT EXISTS (SELECT 1 FROM tasks d WHERE d.id = ANY (tasks.depends_on) AND d.state <> 'done') AS dependencies_done,
       tasks.state = 'open' AND NOT EXISTS (SELECT 1 FROM tasks d WHERE d.id = ANY (tasks.depends_on) AND d.state <> 'done') AS ready
FROM tasks;
ALTER TABLE tasks DROP CONSTRAINT tasks_state_check;
UPDATE tasks SET state = 'open' WHERE state = 'held';
ALTER TABLE tasks ADD CONSTRAINT tasks_state_check CHECK (state IN ('open', 'claimed', 'done', 'failed', 'cancelled'));
DROP INDEX tasks_queue;
ALTER TABLE tasks DROP COLUMN sort_key;
