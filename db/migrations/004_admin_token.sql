-- Add admin_token so officer logins survive restarts and are shared
-- between Vercel server instances.
BEGIN;

CREATE TABLE admin_token (
  token_hash text PRIMARY KEY,
  expires_at timestamptz NOT NULL
);

-- Blocks Supabase's public Data API; the Go server's direct connection is unaffected.
ALTER TABLE admin_token ENABLE ROW LEVEL SECURITY;

COMMIT;