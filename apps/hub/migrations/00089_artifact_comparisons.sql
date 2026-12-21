-- +goose Up
-- A comparison of two versions of a diff (#849) is a diff artifact in no version chain: it says which two versions it compares. A pair
-- is stored once (the hub asks the source, GitHub, for what changed between their heads, and keeps the answer), so the key is unique
-- among the comparisons that were not withdrawn. Ordinary artifacts have neither column.
ALTER TABLE artifacts ADD COLUMN compare_from text;
ALTER TABLE artifacts ADD COLUMN compare_to   text;

CREATE UNIQUE INDEX artifacts_compare_idx ON artifacts (compare_from, compare_to)
    WHERE compare_from IS NOT NULL AND withdrawn_at IS NULL;

-- +goose Down
DROP INDEX artifacts_compare_idx;
ALTER TABLE artifacts DROP COLUMN compare_to;
ALTER TABLE artifacts DROP COLUMN compare_from;
