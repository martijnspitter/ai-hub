-- +goose Up
-- One row identifying this hub installation.
CREATE TABLE instance (
    id         uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at timestamptz NOT NULL DEFAULT now(),
    singleton  boolean     NOT NULL DEFAULT true UNIQUE CHECK (singleton)
);

-- +goose Down
DROP TABLE instance;
