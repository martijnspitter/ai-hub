-- +goose Up
-- Connections (ADR-0037, #423): connectors set up with credentials. `connections` is projected from connection.created and
-- connection.revoked (Reset empties it); there is one active connection per kind (the partial unique index).
-- No foreign keys: other modules' read models (created_by is a person).
CREATE TABLE connections (
    id              text        PRIMARY KEY,
    kind            text        NOT NULL,
    status          text        NOT NULL,
    app_id          bigint      NOT NULL,
    installation_id bigint      NOT NULL,
    created_by      text        NOT NULL,
    created_at      timestamptz NOT NULL,
    revoked_by      text,
    revoked_at      timestamptz
);
CREATE UNIQUE INDEX connections_one_active_per_kind ON connections (kind) WHERE status = 'active';

-- A connection's secrets, encrypted (AES-GCM envelope, ADR-0037 decision 8): the master key's id, the sealed data key and
-- the sealed secret. Not projected and never in an event: the app writes them, and revoking the connection deletes them
-- (its projector), so a rebuild keeps them and never needs them. Nothing here is readable without the master key.
CREATE TABLE connection_secrets (
    connection_id text        NOT NULL,
    name          text        NOT NULL,
    key_id        text        NOT NULL,
    wrapped_key   bytea       NOT NULL,
    ciphertext    bytea       NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (connection_id, name)
);

-- The deliveries received, by the provider's delivery id: each is processed once (a repeat is a replay). Projected
-- from connection.event_received (Reset empties it).
CREATE TABLE connection_deliveries (
    delivery_id   text        PRIMARY KEY,
    connection_id text        NOT NULL,
    event         text        NOT NULL,
    received_at   timestamptz NOT NULL
);

-- +goose Down
DROP TABLE connection_deliveries;
DROP TABLE connection_secrets;
DROP TABLE connections;
