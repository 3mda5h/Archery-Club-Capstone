-- Undo 003: restore full_name and user_name.
BEGIN;

ALTER TABLE member RENAME CONSTRAINT member_display_name_key TO member_user_name_key;
ALTER TABLE member RENAME COLUMN display_name TO user_name;

ALTER TABLE member ADD COLUMN full_name text;
UPDATE member SET full_name = btrim(first_name || ' ' || coalesce(last_name, ''));
ALTER TABLE member ALTER COLUMN full_name SET NOT NULL;

ALTER TABLE member DROP COLUMN first_name, DROP COLUMN last_name;

COMMIT;