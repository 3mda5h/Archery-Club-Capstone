-- Add pending_member table for "add me" requests, rename member.user_name
-- to display_name, and make member display names unique
-- case-insensitively.
BEGIN;

ALTER TABLE member RENAME COLUMN user_name TO display_name;
ALTER TABLE member RENAME CONSTRAINT member_user_name_key TO member_display_name_key;
CREATE UNIQUE INDEX member_display_name_lower_idx
  ON member (lower(display_name)); -- case insensitive

CREATE TABLE pending_member (
  id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  full_name    text NOT NULL,
  display_name text NOT NULL,
  requested_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX pending_member_display_name_lower_idx
  ON pending_member (lower(display_name));

-- Blocks Supabase's public Data API; the Go server's direct connection is unaffected.
ALTER TABLE pending_member ENABLE ROW LEVEL SECURITY;

COMMIT;