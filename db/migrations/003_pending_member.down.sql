BEGIN;
DROP TABLE pending_member;
DROP INDEX member_display_name_lower_idx;
ALTER TABLE member RENAME COLUMN display_name TO user_name;
ALTER TABLE member RENAME CONSTRAINT member_display_name_key TO member_user_name_key;
COMMIT;

