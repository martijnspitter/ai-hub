-- +goose Up
-- Mute or follow channels and threads (#295): one person's (or agent's) own setting per channel or thread. Projected
-- from space.notify_set and thread.notify_set; "normal" is no row. The inbox policy reads it in the posting transaction.
CREATE TABLE notify_settings (
    actor_id   text        NOT NULL,
    target_id  text        NOT NULL, -- a channel's space id (spc_…) or a thread's root message id (msg_…)
    kind       text        NOT NULL CHECK (kind IN ('space', 'thread')),
    mode       text        NOT NULL CHECK (mode IN ('muted', 'following')),
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (actor_id, target_id)
);
CREATE INDEX notify_settings_target ON notify_settings (target_id);

-- Following a channel or thread creates items of a new kind, follow.
ALTER TABLE inbox_items DROP CONSTRAINT inbox_items_kind_check;
ALTER TABLE inbox_items ADD CONSTRAINT inbox_items_kind_check CHECK (kind IN ('mention', 'dm', 'reply', 'ask', 'follow'));

-- +goose Down
DELETE FROM inbox_items WHERE kind = 'follow';
ALTER TABLE inbox_items DROP CONSTRAINT inbox_items_kind_check;
ALTER TABLE inbox_items ADD CONSTRAINT inbox_items_kind_check CHECK (kind IN ('mention', 'dm', 'reply', 'ask'));
DROP TABLE notify_settings;
