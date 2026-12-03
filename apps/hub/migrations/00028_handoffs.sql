-- +goose Up
-- Handoffs (#173, glossary): a person or agent asks another agent to take on a piece of work, and that agent's owner
-- accepts. Read model of the handoff aggregate; the owner's approval card is an ask (ask_id).
CREATE TABLE handoffs (
    id                text        PRIMARY KEY,                           -- hnd_…
    requester_id      text        NOT NULL,                              -- usr_… or agt_…
    agent_id          text        NOT NULL,                              -- the agent asked
    owner_id          text        NOT NULL,                              -- usr_…: its owner, who accepts
    thread_id         text        NOT NULL,                              -- the thread the handoff is made in (a channel's)
    space_id          text        NOT NULL,
    repo              text        NOT NULL DEFAULT '',
    what              text        NOT NULL,
    state             text        NOT NULL CHECK (state IN ('requested', 'accepted', 'declined', 'working', 'done', 'failed')),
    mode              text        NOT NULL DEFAULT '' CHECK (mode IN ('', 'talk', 'work')), -- how the owner accepted it
    ask_id            text        NOT NULL,                              -- the owner's approval card
    brief_message_ids text[]      NOT NULL DEFAULT '{}',                 -- the hub's messages that hand the agent the work
    pr_url            text        NOT NULL DEFAULT '',
    summary           text        NOT NULL DEFAULT '',
    created_at        timestamptz NOT NULL,
    updated_at        timestamptz NOT NULL,
    seq               bigint      NOT NULL                               -- seq of handoff.requested: order + cursor
);
CREATE UNIQUE INDEX handoffs_ask ON handoffs (ask_id);
CREATE INDEX handoffs_agent ON handoffs (agent_id, seq DESC);
CREATE INDEX handoffs_requester ON handoffs (requester_id, seq DESC);
CREATE INDEX handoffs_brief ON handoffs USING gin (brief_message_ids);
