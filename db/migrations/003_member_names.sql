-- Split member.full_name into first_name and last_name,
-- and rename user_name to display_name.
BEGIN;

ALTER TABLE member ADD COLUMN first_name text;
ALTER TABLE member ADD COLUMN last_name text;

-- Existing rows: first word becomes first_name, the rest becomes last_name.
-- A name with no space gets an empty last_name, to fix by hand.
UPDATE member
SET first_name = split_part(full_name, ' ', 1),
    last_name  = btrim(substr(full_name, length(split_part(full_name, ' ', 1)) + 1));

ALTER TABLE member ALTER COLUMN first_name SET NOT NULL;
ALTER TABLE member ALTER COLUMN last_name SET NOT NULL;
ALTER TABLE member DROP COLUMN full_name;

ALTER TABLE member RENAME COLUMN user_name TO display_name;
ALTER TABLE member RENAME CONSTRAINT member_user_name_key TO member_display_name_key;

COMMIT;