-- +goose Up
-- Agent memory (#84): what an agent remembers across threads, one row per entry, projected from memory.entry_added,
-- memory.entry_edited and memory.entry_deleted. Only the agent's unit reads it. Not referenced by any table; agent_id
-- is not a foreign key because rebuilding the identity read models empties agents first.
CREATE TABLE agent_memory_entries (
    id         text        PRIMARY KEY, -- mem_…
    agent_id   text        NOT NULL,
    text       text        NOT NULL,
    version    integer     NOT NULL,    -- 1 when added, one more per edit
    author_id  text        NOT NULL,    -- who added it: the owner or the agent
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);
CREATE INDEX agent_memory_entries_agent ON agent_memory_entries (agent_id, id);

-- +goose Down
DROP TABLE agent_memory_entries;
