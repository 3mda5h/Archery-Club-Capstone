BEGIN;
ALTER TABLE event
  DROP CONSTRAINT event_code_format,
  ADD CONSTRAINT event_code_format CHECK (code ~ '^[A-Z0-9]{4}$');
COMMIT;