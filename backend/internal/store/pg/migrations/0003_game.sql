-- 0003_game: preferences, XP, finished parts, spaced review and tutor messages
-- (docs/requests/platform-v2.md, sections 5 and 6). Only adds tables.

CREATE TABLE learner_prefs (
    user_id    bigint PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    path_id    text        NOT NULL,
    experience text        NOT NULL DEFAULT '',
    daily_xp   integer     NOT NULL CHECK (daily_xp > 0),
    timezone   text        NOT NULL,
    remind_at  text        NOT NULL DEFAULT '',
    onboarded  boolean     NOT NULL DEFAULT false,
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- day is the learner's own calendar date when the XP was earned, so a later
-- timezone change never rewrites a streak.
CREATE TABLE xp_events (
    id         bigserial PRIMARY KEY,
    user_id    bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind       text        NOT NULL CHECK (kind IN ('part', 'quiz', 'lab', 'interview', 'review')),
    ref        text        NOT NULL,
    xp         integer     NOT NULL CHECK (xp > 0),
    day        date        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, kind, ref)
);
CREATE INDEX xp_events_day_idx ON xp_events (user_id, day);
CREATE INDEX xp_events_created_idx ON xp_events (user_id, created_at);

-- part_id '*' means the whole unit is finished.
CREATE TABLE part_progress (
    user_id   bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    lesson_id text        NOT NULL,
    part_id   text        NOT NULL,
    done_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, lesson_id, part_id)
);

CREATE TABLE review_items (
    user_id     bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    exercise_id text        NOT NULL,
    stage       smallint    NOT NULL DEFAULT 0 CHECK (stage >= 0),
    due_at      timestamptz NOT NULL,
    updated_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, exercise_id)
);
CREATE INDEX review_items_due_idx ON review_items (user_id, due_at);

CREATE TABLE learner_messages (
    id           bigserial PRIMARY KEY,
    user_id      bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    body         text        NOT NULL CHECK (char_length(body) BETWEEN 1 AND 280),
    lesson_id    text        NOT NULL DEFAULT '',
    created_at   timestamptz NOT NULL DEFAULT now(),
    dismissed_at timestamptz
);
CREATE INDEX learner_messages_user_idx ON learner_messages (user_id, created_at DESC);

-- What learners finished before this version still counts: completed lessons
-- are finished units, passed labs are crowns. No XP is made up for them.
INSERT INTO part_progress (user_id, lesson_id, part_id, done_at)
SELECT user_id, lesson_id, '*', updated_at FROM progress WHERE status = 'completed';

INSERT INTO part_progress (user_id, lesson_id, part_id, done_at)
SELECT user_id, lesson_id, 'do', min(created_at) FROM lab_results WHERE passed GROUP BY user_id, lesson_id;
