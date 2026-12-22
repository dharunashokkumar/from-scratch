-- Reverses 0004_oauth. Every connected app is disconnected and has to be
-- connected again; learner data is not touched.
-- Not embedded: the server only migrates up. Run it by hand (psql -1 -f).

DROP TABLE oauth_tokens;
DROP TABLE oauth_codes;
DROP TABLE oauth_grants;
DROP TABLE oauth_clients;
DELETE FROM schema_migrations WHERE version = '0004_oauth';
