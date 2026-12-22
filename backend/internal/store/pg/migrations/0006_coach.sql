-- 0006_coach: a personal plan per learner and lessons written for one learner
-- by their own Claude Code. Only adds tables.

CREATE TABLE learner_plans (
    user_id    bigint PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    status     text        NOT NULL DEFAULT '' CHECK (status IN ('', 'asking', 'ready')),
    made_by    text        NOT NULL DEFAULT '' CHECK (made_by IN ('', 'claude', 'general')),
    talk       jsonb       NOT NULL DEFAULT '[]',
    summary    text        NOT NULL DEFAULT '',
    items      jsonb       NOT NULL DEFAULT '[]',
    job_id     bigint      NOT NULL DEFAULT 0, -- the job the plan waits for, 0 = none
    problem    text        NOT NULL DEFAULT '',
    auto       boolean     NOT NULL DEFAULT false,
    coached_at timestamptz,
    version    bigint      NOT NULL DEFAULT 1,
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- Only their owner ever sees these rows. The shared library is content/.
CREATE TABLE own_lessons (
    id         bigserial PRIMARY KEY,
    user_id    bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    topic      text        NOT NULL,
    why        text        NOT NULL DEFAULT '',
    title      text        NOT NULL DEFAULT '',
    body       text        NOT NULL DEFAULT '',
    practice   text        NOT NULL DEFAULT '',
    status     text        NOT NULL CHECK (status IN ('writing', 'ready', 'failed')),
    problem    text        NOT NULL DEFAULT '',
    job_id     bigint      NOT NULL DEFAULT 0,
    tries      integer     NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX own_lessons_user_idx ON own_lessons (user_id, id);
