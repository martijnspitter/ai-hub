-- +goose Up
-- Offered extensions and switches (ADR-0038 amendment 1, point 3; #738). An admin offers a prompt extension to the org: the hub
-- holds its catalog and prompts (hub_extensions, hub_extension_commands; extension.offered replaces, extension.withdrawn
-- removes). The highest version ever offered under an id stays after a withdrawal (hub_extension_versions), since offering it again
-- needs a newer one. hub_commands_off holds the hub's commands an admin turned off, the default set's (`hub`) included: one row per
-- (extension, command), gone when it is turned on again or its offered extension is withdrawn. All projected (Reset empties them).
CREATE TABLE hub_extensions (
    id              text PRIMARY KEY,
    name            text NOT NULL,
    version         text NOT NULL,
    min_hub_version text NOT NULL DEFAULT '',
    offered_by      text NOT NULL,
    offered_at      timestamptz NOT NULL
);

CREATE TABLE hub_extension_commands (
    extension_id text NOT NULL REFERENCES hub_extensions (id) ON DELETE CASCADE,
    id           text NOT NULL,
    position     integer NOT NULL,
    kind         text NOT NULL,
    title        text NOT NULL,
    description  text NOT NULL,
    effects      text NOT NULL,
    args         jsonb NOT NULL DEFAULT '[]'::jsonb,
    prompt       text NOT NULL,
    PRIMARY KEY (extension_id, id)
);

CREATE TABLE hub_extension_versions (
    id      text PRIMARY KEY,
    version text NOT NULL
);

CREATE TABLE hub_commands_off (
    extension_id  text NOT NULL,
    command_id    text NOT NULL,
    turned_off_by text NOT NULL,
    turned_off_at timestamptz NOT NULL,
    PRIMARY KEY (extension_id, command_id)
);

-- +goose Down
DROP TABLE hub_commands_off;
DROP TABLE hub_extension_versions;
DROP TABLE hub_extension_commands;
DROP TABLE hub_extensions;
