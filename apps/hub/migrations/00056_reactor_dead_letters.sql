-- +goose Up
-- A reactor event that keeps failing is recorded here and skipped (#495), so one bad event can't block the reactor
-- behind it forever. Operational bookkeeping, not part of the event log: nothing projects it.
CREATE TABLE reactor_dead_letters (
    reactor     text        NOT NULL,
    seq         bigint      NOT NULL,
    type        text        NOT NULL,
    attempts    integer     NOT NULL,
    error       text        NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (reactor, seq)
);

-- +goose Down
DROP TABLE reactor_dead_letters;
