-- Reverses 0005_oauth_indexes. No data is touched.
-- Not embedded: the server only migrates up. Run it by hand (psql -1 -f).

DROP INDEX oauth_codes_user_idx;
DROP INDEX oauth_codes_grant_idx;
DROP INDEX oauth_grants_ended_idx;
DELETE FROM schema_migrations WHERE version = '0005_oauth_indexes';
