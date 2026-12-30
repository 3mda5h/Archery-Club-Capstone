-- Give each event a 4-character code that members type to submit scores.
-- NULL means the event has no code, so nothing can be submitted with one.
BEGIN;

ALTER TABLE event
  ADD COLUMN code varchar(4),
  ADD CONSTRAINT event_code_key UNIQUE (code),
  -- Uppercase letters and digits only (36 characters).
  ADD CONSTRAINT event_code_format CHECK (code ~ '^[A-Z0-9]{4}$');

COMMIT;