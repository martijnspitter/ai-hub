-- +goose Up
-- Connection health (#651): when the hub last heard from a connection's webhook (a delivery whose signature it verified) and
-- when and why it last refused one (the reason code it answered, never anything of the request: ADR-0012). Not projected:
-- the webhook handlers write it, at most once a minute per connection, instead of an event per delivery (a refused delivery
-- is no event at all). The projector's Reset leaves it, so a rebuild keeps it; a row stays after its connection is revoked.
CREATE TABLE connection_health (
    connection_id        text        PRIMARY KEY,
    last_delivery_at     timestamptz,
    last_rejected_at     timestamptz,
    last_rejected_reason text        NOT NULL DEFAULT ''
);

-- +goose Down
DROP TABLE connection_health;
