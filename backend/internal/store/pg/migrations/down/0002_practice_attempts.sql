-- Reverses 0002_practice_attempts. Loses attempt history and any running
-- attempt; finished results stay in lab_results.
-- Not embedded: the server only migrates up. Run it by hand (psql -1 -f).

DROP TABLE practice_attempts;
DELETE FROM schema_migrations WHERE version = '0002_practice_attempts';
