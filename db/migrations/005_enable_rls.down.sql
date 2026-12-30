
-- Intentionally empty. Before this migration the live tables already had RLS
-- enabled, so there is nothing to restore. Disabling it here would expose
-- the tables through Supabase's public API.
BEGIN;
COMMIT;