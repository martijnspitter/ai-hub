-- +goose Up
-- Send later (#309): a message written now and posted by the hub at a chosen time, as its author. Read model of
-- message.scheduled / message.schedule_edited / message.schedule_cancelled / message.schedule_failed, and of the
-- message.posted that carries its scheduled_id.
CREATE TABLE scheduled_messages (
    id              text        PRIMARY KEY,                -- sch_…
    message_id      text        NOT NULL UNIQUE,            -- msg_…: the id the message has once posted (the thread's id for a new thread)
    author_id       text        NOT NULL,                   -- usr_… / agt_…: who it is posted as
    thread_id       text        NOT NULL,
    space_id        text        NOT NULL,
    body            text        NOT NULL,                   -- blanked when cancelled
    cards           jsonb       NOT NULL DEFAULT '[]',
    repo            text        NOT NULL DEFAULT '',
    via             jsonb       NOT NULL DEFAULT '{}',      -- provenance at scheduling time, copied onto the posted message
    send_at         timestamptz NOT NULL,
    state           text        NOT NULL CHECK (state IN ('pending', 'sent', 'cancelled', 'failed')),
    version         integer     NOT NULL DEFAULT 1,
    failure_code    text        NOT NULL DEFAULT '',
    failure_message text        NOT NULL DEFAULT '',
    created_at      timestamptz NOT NULL,
    updated_at      timestamptz NOT NULL,
    seq             bigint      NOT NULL                    -- seq of message.scheduled
);
-- The timer takes the pending ones that are due; an author lists theirs.
CREATE INDEX scheduled_messages_due ON scheduled_messages (send_at) WHERE state = 'pending';
CREATE INDEX scheduled_messages_author ON scheduled_messages (author_id, send_at, id) WHERE state IN ('pending', 'failed');

-- A message the hub posted at its author's chosen time says which scheduled message it was, and, when it was posted late, for when.
ALTER TABLE messages ADD COLUMN scheduled_id text, ADD COLUMN scheduled_for timestamptz;

-- +goose Down
ALTER TABLE messages DROP COLUMN scheduled_for, DROP COLUMN scheduled_id;
DROP TABLE scheduled_messages;
