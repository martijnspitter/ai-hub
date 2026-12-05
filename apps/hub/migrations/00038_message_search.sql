-- +goose Up
-- Search over messages (#288). The index lives on the read model: a generated column, so edits, deletes (which blank
-- the body and cards) and `hub admin rebuild` keep it right without any projector code.
--   unaccent: "café" finds "cafe" (Dutch and English alike; no stemming, so no surprises: config `simple`).
--   pg_trgm:  codes and ids (ENG-1234, #238, msg_…, file names) are matched as substrings of the body, through a trigram index.
CREATE EXTENSION IF NOT EXISTS unaccent;
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TEXT SEARCH CONFIGURATION hub_search (COPY = simple);
ALTER TEXT SEARCH CONFIGURATION hub_search ALTER MAPPING FOR hword, hword_part, word WITH unaccent, simple;

-- +goose StatementBegin
-- The prose of a message body: everything but fenced code blocks. The . _ / : @ - inside words split them (the text
-- search would otherwise keep "parser.go" and "a/b" whole, so "parser" would not find them); codes and ids are
-- matched as written through the trigram index instead.
CREATE FUNCTION message_prose(body text) RETURNS text LANGUAGE sql IMMUTABLE PARALLEL SAFE
AS $$ SELECT regexp_replace(regexp_replace(body, '```.*?```', ' ', 'g'), '[._/:@-]+', ' ', 'g') $$;
-- +goose StatementEnd

-- +goose StatementBegin
-- The text inside the fenced code blocks of a message body.
CREATE FUNCTION message_code(body text) RETURNS text LANGUAGE sql IMMUTABLE PARALLEL SAFE
AS $$ SELECT regexp_replace(coalesce((SELECT string_agg(m[1], ' ') FROM regexp_matches(body, '```(.*?)```', 'g') AS m), ''), '[._/:@-]+', ' ', 'g') $$;
-- +goose StatementEnd

-- Prose weighs most (A), card text (status, facts) next (B), code blocks least (D).
ALTER TABLE messages ADD COLUMN search tsvector GENERATED ALWAYS AS (
    setweight(to_tsvector('hub_search', message_prose(body)), 'A')
    || setweight(jsonb_to_tsvector('hub_search', cards, '["string"]'), 'B')
    || setweight(to_tsvector('hub_search', message_code(body)), 'D')
) STORED;
CREATE INDEX messages_search ON messages USING gin (search);
CREATE INDEX messages_body_trgm ON messages USING gin (body gin_trgm_ops);
-- A search ranks the latest matches: for a word that is everywhere, the newest messages are found by walking this index.
CREATE INDEX messages_seq ON messages (seq DESC);

-- +goose Down
DROP INDEX messages_seq;
DROP INDEX messages_body_trgm;
DROP INDEX messages_search;
ALTER TABLE messages DROP COLUMN search;
DROP FUNCTION message_code(text);
DROP FUNCTION message_prose(text);
DROP TEXT SEARCH CONFIGURATION hub_search;
-- the extensions stay: other things may use them
