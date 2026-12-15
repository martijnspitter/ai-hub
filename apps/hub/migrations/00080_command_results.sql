-- +goose Up
-- A command's answer is one result card (ADR-0038 amendment 2, #752).
--   output: what a command's answer must hold ([commands.output]), as declared in its catalog (extension_commands for a linked
--     extension, hub_extension_commands for an offered one) and as recorded with an invocation (command_invocations), so a
--     result is checked against the version that ran. NULL: the command answers with a message. Projected (Reset empties them).
--   result_message_id: the message carrying the invocation's command_result@1 card, once its agent posted one
--     (command.result_posted).
ALTER TABLE extension_commands ADD COLUMN output jsonb;
ALTER TABLE hub_extension_commands ADD COLUMN output jsonb;
ALTER TABLE command_invocations ADD COLUMN output jsonb;
ALTER TABLE command_invocations ADD COLUMN result_message_id text;

-- +goose StatementBegin
-- Search reads a command result's frame and headline, not its sections (ADR-0038 amendment 2, point 6): a review's diffs and
-- code would flood it. Other cards are read whole, as before.
CREATE FUNCTION message_search_cards(cards jsonb) RETURNS jsonb LANGUAGE sql IMMUTABLE PARALLEL SAFE
AS $$ SELECT coalesce(jsonb_agg(CASE WHEN c->>'type' = 'command_result' THEN c #- '{data,sections}' ELSE c END), '[]'::jsonb)
      FROM jsonb_array_elements(CASE WHEN jsonb_typeof(cards) = 'array' THEN cards ELSE '[]'::jsonb END) AS c $$;
-- +goose StatementEnd

DROP INDEX messages_search;
ALTER TABLE messages DROP COLUMN search;
ALTER TABLE messages ADD COLUMN search tsvector GENERATED ALWAYS AS (
    setweight(to_tsvector('hub_search', message_prose(body)), 'A')
    || setweight(jsonb_to_tsvector('hub_search', message_search_cards(cards), '["string"]'), 'B')
    || setweight(to_tsvector('hub_search', message_code(body)), 'D')
) STORED;
CREATE INDEX messages_search ON messages USING gin (search);

-- +goose Down
DROP INDEX messages_search;
ALTER TABLE messages DROP COLUMN search;
ALTER TABLE messages ADD COLUMN search tsvector GENERATED ALWAYS AS (
    setweight(to_tsvector('hub_search', message_prose(body)), 'A')
    || setweight(jsonb_to_tsvector('hub_search', cards, '["string"]'), 'B')
    || setweight(to_tsvector('hub_search', message_code(body)), 'D')
) STORED;
CREATE INDEX messages_search ON messages USING gin (search);
DROP FUNCTION message_search_cards(jsonb);
ALTER TABLE command_invocations DROP COLUMN result_message_id;
ALTER TABLE command_invocations DROP COLUMN output;
ALTER TABLE hub_extension_commands DROP COLUMN output;
ALTER TABLE extension_commands DROP COLUMN output;
