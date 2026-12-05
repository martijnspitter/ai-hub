-- +goose Up
-- Session tokens, slice 2 (ADR-0034, #274): what the hub records when it mints one. `scope`, `thread_id` and
-- `trigger_actor_id` came with slice 1 (00035). Tokens stay hashed at rest like every token (ADR-0012).
--   session_id:       the thread session the token is bound to (a `ses_…`); the token dies with it (release, stop, hold
--                     expiry, end; for a sub-agent's `brief` token also when the sub-agent stops running). Not a foreign key: thread_sessions is another module's read model, rebuilt from events.
--   mode:             the session's mode, copied at mint (talk or work); `via.mode` comes from it (slice 4).
-- Liveness (is the session still held?) is checked on every request by the sessions and swarms modules, through the
-- identity module's SessionLiveness option, not here.
ALTER TABLE api_tokens
    ADD COLUMN session_id       text,
    ADD COLUMN mode             text CHECK (mode IN ('talk', 'work')),
    DROP CONSTRAINT api_tokens_unscoped,
    ADD CONSTRAINT api_tokens_unscoped CHECK (scope IS NOT NULL OR (thread_id IS NULL AND trigger_actor_id IS NULL
        AND session_id IS NULL AND mode IS NULL));
-- A re-mint ends the session's previous tokens, and the revocation paths look them up by session.
CREATE INDEX api_tokens_session ON api_tokens (session_id) WHERE session_id IS NOT NULL;

-- +goose Down
DROP INDEX api_tokens_session;
ALTER TABLE api_tokens
    DROP CONSTRAINT api_tokens_unscoped,
    ADD CONSTRAINT api_tokens_unscoped CHECK (scope IS NOT NULL OR (thread_id IS NULL AND trigger_actor_id IS NULL)),
    DROP COLUMN mode, DROP COLUMN session_id;
