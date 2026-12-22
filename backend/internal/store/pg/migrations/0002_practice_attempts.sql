-- 0002_practice_attempts: timed browser practice sets survive a restart.
-- state holds the plan copied at start (answer fingerprints only, never plain
-- answers), the saved answers and the save times. version is bumped on every
-- update (optimistic locking).

CREATE TABLE practice_attempts (
    id           bigserial PRIMARY KEY,
    user_id      bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    lesson_id    text        NOT NULL,
    lab_id       text        NOT NULL,
    started_at   timestamptz NOT NULL,
    deadline     timestamptz NOT NULL,
    submitted_at timestamptz,
    version      integer     NOT NULL DEFAULT 1,
    state        jsonb       NOT NULL
);
CREATE INDEX practice_attempts_latest_idx ON practice_attempts (user_id, lab_id, id DESC);
-- at most one attempt per learner and lab is open at a time
CREATE UNIQUE INDEX practice_attempts_open_key ON practice_attempts (user_id, lab_id) WHERE submitted_at IS NULL;
