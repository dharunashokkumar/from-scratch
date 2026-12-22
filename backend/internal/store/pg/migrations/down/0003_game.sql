-- Reverses 0003_game. Loses XP, streaks, finished parts, review lists,
-- preferences and tutor messages; lesson progress and results stay.
-- Not embedded: the server only migrates up. Run it by hand (psql -1 -f).

DROP TABLE learner_messages;
DROP TABLE review_items;
DROP TABLE part_progress;
DROP TABLE xp_events;
DROP TABLE learner_prefs;
DELETE FROM schema_migrations WHERE version = '0003_game';
