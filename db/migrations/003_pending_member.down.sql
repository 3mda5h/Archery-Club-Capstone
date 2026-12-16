BEGIN;
DROP TABLE pending_member;
ALTER TABLE member RENAME CONSTRAINT member_display_name_key TO member_user_name_key;
ALTER TABLE member RENAME COLUMN display_name TO user_name;
COMMIT;