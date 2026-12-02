-- +goose Up
-- Asks and the wake policy (#12, ADR-0008). An ask is a question posted as a message; the people it asks get an
-- inbox item of kind `ask` for that message.
ALTER TABLE inbox_items DROP CONSTRAINT inbox_items_kind_check;
ALTER TABLE inbox_items ADD CONSTRAINT inbox_items_kind_check CHECK (kind IN ('mention', 'dm', 'reply', 'ask'));

-- Read model of the ask aggregate.
CREATE TABLE asks (
    id                     text        PRIMARY KEY,                     -- ask_…
    kind                   text        NOT NULL CHECK (kind IN ('text', 'choice', 'approve', 'wake')),
    state                  text        NOT NULL CHECK (state IN ('open', 'answered', 'expired')),
    question               text        NOT NULL,
    options                text[]      NOT NULL,                        -- the answers it accepts; empty for text
    asked_by               text        NOT NULL,                        -- usr_… or agt_…
    asked_for              text[]      NOT NULL,                        -- usr_…: the people who may answer
    message_id             text        NOT NULL UNIQUE,                 -- the question, posted as a message
    thread_id              text        NOT NULL,
    space_id               text        NOT NULL,
    scope                  text        NOT NULL,                        -- the visibility scope of the question's space
    expires_at             timestamptz,
    answer                 text,
    answered_by            text,
    answered_at            timestamptz,
    wake_agent_id          text,                                        -- wake asks: the agent that would wake …
    wake_mode              text,                                        -- … in this mode …
    wake_item_id           text,                                        -- … for this inbox item …
    wake_thread_id         text,                                        -- … in this thread …
    wake_trigger_author_id text,                                        -- … written by this actor
    created_at             timestamptz NOT NULL,
    seq                    bigint      NOT NULL                         -- seq of ask.created: order + cursor
);
CREATE INDEX asks_asked_for ON asks USING gin (asked_for);
CREATE INDEX asks_asked_by ON asks (asked_by, seq DESC);
CREATE INDEX asks_open_expiry ON asks (expires_at) WHERE state = 'open' AND expires_at IS NOT NULL;

-- Every wake request an agent made, and what its policy decided: one per (agent, inbox item, mode).
CREATE TABLE wake_requests (
    id                text        PRIMARY KEY,                          -- wak_…
    agent_id          text        NOT NULL,
    item_id           text        NOT NULL,
    mode              text        NOT NULL CHECK (mode IN ('talk', 'work')),
    decision          text        NOT NULL CHECK (decision IN ('auto', 'ask_owner', 'deny')),
    reason            text        NOT NULL,
    ask_id            text,
    message_id        text        NOT NULL,
    thread_id         text        NOT NULL,
    space_id          text        NOT NULL,
    trigger_author_id text        NOT NULL,
    created_at        timestamptz NOT NULL,
    UNIQUE (agent_id, item_id, mode)
);

-- Each agent's wake policy (ADR-0008). No row: the defaults.
CREATE TABLE agent_policies (
    agent_id        text        PRIMARY KEY,
    anyone_may_wake boolean     NOT NULL,
    allowed_senders text[]      NOT NULL,                               -- actor ids, when not anyone
    wake_talk       text        NOT NULL CHECK (wake_talk IN ('auto', 'ask_owner', 'deny')),
    wake_work       text        NOT NULL CHECK (wake_work IN ('auto', 'ask_owner', 'deny')),
    away_cover      boolean     NOT NULL,
    updated_at      timestamptz NOT NULL
);

-- +goose Down
DROP TABLE agent_policies;
DROP TABLE wake_requests;
DROP TABLE asks;
DELETE FROM inbox_items WHERE kind = 'ask';
ALTER TABLE inbox_items DROP CONSTRAINT inbox_items_kind_check;
ALTER TABLE inbox_items ADD CONSTRAINT inbox_items_kind_check CHECK (kind IN ('mention', 'dm', 'reply'));
