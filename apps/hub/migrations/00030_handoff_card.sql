-- +goose Up
-- The handoff@1 card (#187): the hub's message in the handoff's thread that shows where it stands and is updated in
-- place. Empty for handoffs from before the card.
ALTER TABLE handoffs ADD COLUMN card_message_id text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE handoffs DROP COLUMN card_message_id;
