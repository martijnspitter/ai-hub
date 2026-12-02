-- +goose Up
-- An ask whose question is deleted is cancelled (#117).
ALTER TABLE asks DROP CONSTRAINT asks_state_check;
ALTER TABLE asks ADD CONSTRAINT asks_state_check CHECK (state IN ('open', 'answered', 'expired', 'cancelled'));

-- +goose Down
UPDATE asks SET state = 'expired' WHERE state = 'cancelled';
ALTER TABLE asks DROP CONSTRAINT asks_state_check;
ALTER TABLE asks ADD CONSTRAINT asks_state_check CHECK (state IN ('open', 'answered', 'expired'));
