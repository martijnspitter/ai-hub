-- +goose Up
-- Deleting a message (#99) removes what it said from the event log too. Events stay append-only: the only change
-- the log allows is redact_events blanking content keys of an earlier event, recorded by a later event of the same
-- command (events.redacted_by: e.g. the message.deleted). Everything else about the event stays as it was.
ALTER TABLE events ADD COLUMN redacted_by text;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION events_are_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    -- The one exception: redact_events, which sets hub.redacting to the event it redacts (and back) around its
    -- UPDATE. The update may only blank payload keys (to "", [], {} or null) and say which later event recorded it.
    IF TG_OP = 'UPDATE'
        AND current_setting('hub.redacting', true) = OLD.id
        AND OLD.redacted_by IS NULL AND NEW.redacted_by IS NOT NULL
        AND EXISTS (SELECT 1 FROM events e WHERE e.id = NEW.redacted_by AND e.seq > OLD.seq)
        AND (NEW.seq, NEW.id, NEW.type, NEW.version, NEW.occurred_at, NEW.actor_id, NEW.via, NEW.subject, NEW.scope,
             NEW.causation_id, NEW.correlation_id)
            IS NOT DISTINCT FROM
            (OLD.seq, OLD.id, OLD.type, OLD.version, OLD.occurred_at, OLD.actor_id, OLD.via, OLD.subject, OLD.scope,
             OLD.causation_id, OLD.correlation_id)
        AND NOT EXISTS (
            SELECT 1 FROM jsonb_each(OLD.payload) o FULL JOIN jsonb_each(NEW.payload) n ON n.key = o.key
            WHERE o.key IS NULL OR n.key IS NULL
               OR (n.value <> o.value AND n.value NOT IN ('""'::jsonb, '[]'::jsonb, '{}'::jsonb, 'null'::jsonb)))
    THEN
        RETURN NEW;
    END IF;
    RAISE EXCEPTION 'events are append-only (ADR-0015)';
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
-- redact_events blanks the given top-level payload keys of every event of event_type about event_subject whose
-- payload contains match, and records redaction_id (a later event, e.g. message.deleted) as the reason. Events
-- already redacted are left alone. The Idempotency-Key record of the command that wrote such an event forgets the
-- fingerprint of its request (a hash of the content): a retry with that key replays the stored result instead.
-- Returns how many events it redacted.
CREATE FUNCTION redact_events(event_type text, event_subject text, match jsonb, fields text[], redaction_id text)
RETURNS integer LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
    target  record;
    blanked jsonb;
    field   text;
    redacted integer := 0;
BEGIN
    FOR target IN
        SELECT e.id, e.actor_id, e.correlation_id, e.payload FROM events e
        WHERE e.subject = event_subject AND e.type = event_type AND e.payload @> match AND e.redacted_by IS NULL
        ORDER BY e.seq
        FOR UPDATE
    LOOP
        blanked := target.payload;
        FOREACH field IN ARRAY fields LOOP
            IF blanked ? field THEN
                blanked := jsonb_set(blanked, ARRAY[field], CASE jsonb_typeof(blanked -> field)
                    WHEN 'string' THEN '""'::jsonb
                    WHEN 'array' THEN '[]'::jsonb
                    WHEN 'object' THEN '{}'::jsonb
                    ELSE 'null'::jsonb END);
            END IF;
        END LOOP;
        PERFORM set_config('hub.redacting', target.id, true);
        UPDATE events SET payload = blanked, redacted_by = redaction_id WHERE id = target.id;
        PERFORM set_config('hub.redacting', '', true);
        UPDATE idempotency_keys k SET request_hash = 'redacted'
        WHERE k.actor_id = target.actor_id AND k.response IS NOT NULL
          AND (k.response ->> 'last_seq')::bigint IN (SELECT e.seq FROM events e WHERE e.correlation_id = target.correlation_id);
        redacted := redacted + 1;
    END LOOP;
    RETURN redacted;
END;
$$;
-- +goose StatementEnd

-- Tombstones: a deleted message keeps its place in its thread, without what it said (body, mentions and cards
-- blanked).
ALTER TABLE messages
    ADD COLUMN deleted_at timestamptz,
    ADD COLUMN deleted_by text;                              -- usr_… or agt_…: who deleted it

-- +goose Down
ALTER TABLE messages DROP COLUMN deleted_by, DROP COLUMN deleted_at;
DROP FUNCTION redact_events(text, text, jsonb, text[], text);
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION events_are_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'events are append-only (ADR-0015)';
END;
$$;
-- +goose StatementEnd
ALTER TABLE events DROP COLUMN redacted_by;
