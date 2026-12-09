-- +goose Up
-- The context of an ask (#609): what an agent hands over so the person can decide without a follow-up question.
-- Markdown; analyses is [{"option": …, "analysis": …}] in the order of the ask's options.
ALTER TABLE asks ADD COLUMN context text NOT NULL DEFAULT '';
ALTER TABLE asks ADD COLUMN analyses jsonb NOT NULL DEFAULT '[]';
ALTER TABLE asks ADD COLUMN recommendation text NOT NULL DEFAULT '';
ALTER TABLE asks ADD COLUMN no_code_reason text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE asks DROP COLUMN no_code_reason;
ALTER TABLE asks DROP COLUMN recommendation;
ALTER TABLE asks DROP COLUMN analyses;
ALTER TABLE asks DROP COLUMN context;
