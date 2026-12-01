-- +goose Up
-- Read model for the inbox module (#10): each actor's durable queue of messages that need their attention.
CREATE TABLE inbox_items (
    id           text        PRIMARY KEY,                    -- inb_…
    recipient_id text        NOT NULL,                       -- usr_… or agt_…
    kind         text        NOT NULL CHECK (kind IN ('mention', 'dm', 'reply')),
    state        text        NOT NULL CHECK (state IN ('pending', 'delivered', 'acked', 'done', 'dismissed')),
    message_id   text        NOT NULL,
    thread_id    text        NOT NULL,
    space_id     text        NOT NULL,
    created_at   timestamptz NOT NULL,
    updated_at   timestamptz NOT NULL,
    seq          bigint      NOT NULL,                       -- seq of inbox.item_created: queue order + cursor
    UNIQUE (recipient_id, message_id)                        -- one item per recipient per message
);
CREATE INDEX inbox_items_recipient_seq ON inbox_items (recipient_id, seq DESC);
CREATE INDEX inbox_items_pending ON inbox_items (recipient_id, seq) WHERE state = 'pending';

-- +goose Down
DROP TABLE inbox_items;
