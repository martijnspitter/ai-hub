-- +goose Up
-- Approval cards (#90): what an approve or choice ask says happens when it is answered, and whether that can't be
-- undone (its approval card then asks to confirm).
ALTER TABLE asks ADD COLUMN consequence text NOT NULL DEFAULT '';
ALTER TABLE asks ADD COLUMN irreversible boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE asks DROP COLUMN irreversible;
ALTER TABLE asks DROP COLUMN consequence;
