-- +goose Up
-- Web Push subscriptions (#104): a person's browsers that may be pushed to. Projected from push.subscription_added and
-- push.subscription_removed (Reset empties it). The endpoint is unique: a browser belongs to one person at a time.
-- No foreign keys: other modules' read models. The endpoint and keys are secrets of the person (never logged).
CREATE TABLE push_subscriptions (
    id         text        PRIMARY KEY,
    user_id    text        NOT NULL,
    endpoint   text        NOT NULL UNIQUE,
    p256dh     text        NOT NULL,
    auth       text        NOT NULL,
    created_at timestamptz NOT NULL
);
CREATE INDEX push_subscriptions_user ON push_subscriptions (user_id);

-- +goose Down
DROP TABLE push_subscriptions;
