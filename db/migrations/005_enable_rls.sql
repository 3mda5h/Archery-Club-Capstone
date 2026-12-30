-- Turn on row level security for the original tables, matching the live
-- database. With RLS on and no policies, Supabase's public Data API can't
-- read or write them; the Go server connects as the postgres role, which
-- bypasses RLS. Already enabled on live, so running it there changes nothing.
BEGIN;

ALTER TABLE member             ENABLE ROW LEVEL SECURITY;
ALTER TABLE event              ENABLE ROW LEVEL SECURITY;
ALTER TABLE preset             ENABLE ROW LEVEL SECURITY;
ALTER TABLE tournament         ENABLE ROW LEVEL SECURITY;
ALTER TABLE league_comp        ENABLE ROW LEVEL SECURITY;
ALTER TABLE pinshoot           ENABLE ROW LEVEL SECURITY;
ALTER TABLE scorecard          ENABLE ROW LEVEL SECURITY;
ALTER TABLE "end"              ENABLE ROW LEVEL SECURITY;
ALTER TABLE league_team        ENABLE ROW LEVEL SECURITY;
ALTER TABLE league_team_member ENABLE ROW LEVEL SECURITY;
ALTER TABLE member_league_avg  ENABLE ROW LEVEL SECURITY;
ALTER TABLE member_pin         ENABLE ROW LEVEL SECURITY;

COMMIT;