-- +goose Up
-- The proof steps of the Get started checklist (#800): the first message a person sent their own agent, and how far it got
-- (picked up by a runner, working, failed, waiting for a usage limit, answered), projected from the log like the rest of the
-- row (Reset empties the table; hub admin rebuild onboarding refills it). A document, not columns: it is read and written
-- whole, with the row, and only the domain looks inside. NULL: no message to the agent yet.
ALTER TABLE onboarding_progress ADD COLUMN test jsonb;

-- +goose Down
ALTER TABLE onboarding_progress DROP COLUMN test;
