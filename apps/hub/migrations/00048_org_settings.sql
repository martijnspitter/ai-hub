-- +goose Up
-- The Org's settings (ADR-0035): its name and who may join. One row, projected from org.named and
-- org.allow_list_changed; the row always exists (the projector's Reset puts it back to its defaults), so a command can
-- lock it. version counts the org events applied: it is the If-Match of set_org.
CREATE TABLE org_settings (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    name      text    NOT NULL DEFAULT '',
    domains   text[]  NOT NULL DEFAULT '{}',
    emails    text[]  NOT NULL DEFAULT '{}',
    version   integer NOT NULL DEFAULT 0
);
INSERT INTO org_settings (singleton) VALUES (true);

-- +goose Down
DROP TABLE org_settings;
