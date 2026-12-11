-- +goose Up
-- Extensions and their prompt commands (ADR-0038, #430): the catalog a person declared by linking an extension from their machine,
-- and the invocations of its commands. Projected from extension.registered, extension.unlinked and command.invoked (Reset empties
-- them). The hub keeps only the declared catalog (ids, titles, argument forms, effects): never a prompt's text, never code.
-- user_id and the other actor ids are not foreign keys: rebuilding the identity read models empties users first.
CREATE TABLE extensions (
    user_id         text        NOT NULL, -- the installer: the catalog is personal (decision 7)
    id              text        NOT NULL, -- the manifest's id
    name            text        NOT NULL,
    version         text        NOT NULL,
    min_hub_version text        NOT NULL DEFAULT '',
    registered_at   timestamptz NOT NULL,
    PRIMARY KEY (user_id, id)
);

CREATE TABLE extension_commands (
    user_id      text    NOT NULL,
    extension_id text    NOT NULL,
    id           text    NOT NULL,
    position     integer NOT NULL, -- the manifest's order
    kind         text    NOT NULL, -- prompt
    title        text    NOT NULL,
    description  text    NOT NULL,
    effects      text    NOT NULL, -- read | write
    args         jsonb   NOT NULL DEFAULT '[]', -- the argument schema, as declared
    PRIMARY KEY (user_id, extension_id, id),
    FOREIGN KEY (user_id, extension_id) REFERENCES extensions (user_id, id) ON DELETE CASCADE
);

-- A command run for an agent in a thread. It stays queued until a runner picks it up (slice 2 of #430).
CREATE TABLE command_invocations (
    id           text        PRIMARY KEY, -- cmi_…
    user_id      text        NOT NULL,    -- the installer, whose catalog the command is in
    extension_id text        NOT NULL,
    command_id   text        NOT NULL,
    kind         text        NOT NULL,
    effects      text        NOT NULL,
    agent_id     text        NOT NULL,    -- the agent that runs it: the invoker's own
    invoker_id   text        NOT NULL,    -- who asked: the person, or the agent itself
    thread_id    text,                    -- the thread it runs in, when there is one
    args         jsonb       NOT NULL DEFAULT '{}',
    state        text        NOT NULL DEFAULT 'queued',
    event_id     text        NOT NULL,    -- the command.invoked event
    created_at   timestamptz NOT NULL
);
CREATE INDEX command_invocations_agent ON command_invocations (agent_id, state, created_at);

-- +goose Down
DROP TABLE command_invocations;
DROP TABLE extension_commands;
DROP TABLE extensions;
