-- +goose Up
-- The admin audit log (#294) reads the event log by type, newest first: an index so it never scans the whole log.
CREATE INDEX events_type_seq ON events (type, seq);

-- +goose Down
DROP INDEX events_type_seq;
