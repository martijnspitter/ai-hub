-- +goose Up
-- Why an ask was cancelled (#545): its question was deleted (#117), or its thread was closed anyway. Null while it isn't
-- cancelled; the API reads a cancelled ask without a reason as question_deleted.
ALTER TABLE asks ADD COLUMN cancel_reason text;

-- +goose Down
ALTER TABLE asks DROP COLUMN cancel_reason;
