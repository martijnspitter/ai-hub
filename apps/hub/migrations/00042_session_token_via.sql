-- +goose Up
-- Session tokens, slice 4 (ADR-0034 decision 9, #276): `via` comes from the token. The harness and the repo of the
-- session are copied from the hub's record of it at mint, like `mode`, so a request never declares them itself.
ALTER TABLE api_tokens
    ADD COLUMN harness text,
    ADD COLUMN repo    text;

-- +goose Down
ALTER TABLE api_tokens DROP COLUMN repo, DROP COLUMN harness;
