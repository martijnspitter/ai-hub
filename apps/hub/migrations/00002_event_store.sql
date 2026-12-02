-- +goose Up
-- The append-only event log: the source of truth for the whole hub (ADR-0015).
CREATE TABLE events (
    seq            bigserial   PRIMARY KEY,           -- global order; the cursor for readers
    id             text        NOT NULL UNIQUE,       -- evt_… TypeID
    type           text        NOT NULL,              -- e.g. message.posted
    version        smallint    NOT NULL,              -- payload schema version
    occurred_at    timestamptz NOT NULL,
    actor_id       text        NOT NULL,              -- usr_… / agt_… / system
    via            jsonb       NOT NULL DEFAULT '{}', -- provenance: session, runner, integration, harness, model
    subject        text        NOT NULL,              -- aggregate, e.g. thread:msg_…
    scope          text        NOT NULL,              -- visibility scope for stream filtering
    causation_id   text,                              -- event that caused this one (policies)
    correlation_id text        NOT NULL,              -- groups everything one command produced
    payload        jsonb       NOT NULL
);
CREATE INDEX events_subject_seq ON events (subject, seq);

-- +goose StatementBegin
CREATE FUNCTION events_are_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'events are append-only (ADR-0015)';
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER events_append_only BEFORE UPDATE OR DELETE ON events
    FOR EACH ROW EXECUTE FUNCTION events_are_append_only();

-- Idempotency-Key replay (ADR-0016): one row per (actor, key), stored in the command's transaction.
CREATE TABLE idempotency_keys (
    actor_id     text        NOT NULL,
    key          text        NOT NULL,
    operation    text        NOT NULL,
    request_hash text        NOT NULL,
    response     jsonb,
    created_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (actor_id, key)
);

-- Async reactors remember how far they got.
CREATE TABLE reactor_checkpoints (
    name       text        PRIMARY KEY,
    seq        bigint      NOT NULL DEFAULT 0,
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE reactor_checkpoints;
DROP TABLE idempotency_keys;
DROP TRIGGER events_append_only ON events;
DROP FUNCTION events_are_append_only();
DROP TABLE events;
