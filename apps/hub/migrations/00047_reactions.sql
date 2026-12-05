-- +goose Up
-- Reactions (#300): who reacted to a message with which emoji. Projected from reaction.added and reaction.removed; a
-- deleted message drops its reactions. No foreign key: the projector's Reset empties messages and reactions together.
CREATE TABLE message_reactions (
    message_id text        NOT NULL,
    emoji      text        NOT NULL,
    actor_id   text        NOT NULL,
    seq        bigint      NOT NULL,
    created_at timestamptz NOT NULL,
    PRIMARY KEY (message_id, emoji, actor_id)
);
CREATE INDEX message_reactions_order ON message_reactions (message_id, seq);

-- A ❓ on an agent's message puts an item of kind confused in its owner's inbox.
ALTER TABLE inbox_items DROP CONSTRAINT inbox_items_kind_check;
ALTER TABLE inbox_items ADD CONSTRAINT inbox_items_kind_check CHECK (kind IN ('mention', 'dm', 'reply', 'ask', 'follow', 'confused'));

-- +goose Down
DELETE FROM inbox_items WHERE kind = 'confused';
ALTER TABLE inbox_items DROP CONSTRAINT inbox_items_kind_check;
ALTER TABLE inbox_items ADD CONSTRAINT inbox_items_kind_check CHECK (kind IN ('mention', 'dm', 'reply', 'ask', 'follow'));
DROP TABLE message_reactions;
