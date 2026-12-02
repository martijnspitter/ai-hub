-- +goose Up
-- Typed cards on messages (#86, ADR-0026): [{type, version, data}], checked against the card catalog when posted.
ALTER TABLE messages ADD COLUMN cards jsonb NOT NULL DEFAULT '[]';

-- +goose Down
ALTER TABLE messages DROP COLUMN cards;
