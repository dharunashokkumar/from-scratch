-- 0001_init: learner data model. All secrets are SHA-256 hex hashes.

CREATE TABLE users (
    id            bigserial PRIMARY KEY,
    email         text        NOT NULL,
    name          text        NOT NULL DEFAULT '',
    password_hash text        NOT NULL DEFAULT '',
    role          text        NOT NULL DEFAULT 'learner' CHECK (role IN ('owner', 'learner')),
    created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_email_lower_key ON users (lower(email));

CREATE TABLE sessions (
    token_hash text PRIMARY KEY,
    user_id    bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sessions_user_idx ON sessions (user_id);
CREATE INDEX sessions_expires_idx ON sessions (expires_at);

CREATE TABLE api_tokens (
    id           bigserial PRIMARY KEY,
    user_id      bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name         text        NOT NULL DEFAULT '',
    token_hash   text        NOT NULL UNIQUE,
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz,
    revoked_at   timestamptz
);
CREATE INDEX api_tokens_user_idx ON api_tokens (user_id, created_at DESC);

CREATE TABLE device_codes (
    device_code_hash text PRIMARY KEY,
    user_code        text        NOT NULL UNIQUE,
    user_id          bigint REFERENCES users (id) ON DELETE CASCADE,
    status           text        NOT NULL DEFAULT 'pending'
                     CHECK (status IN ('pending', 'approved', 'denied', 'consumed')),
    client_name      text        NOT NULL DEFAULT '',
    expires_at       timestamptz NOT NULL,
    created_at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX device_codes_expires_idx ON device_codes (expires_at);

CREATE TABLE progress (
    user_id    bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    lesson_id  text        NOT NULL,
    status     text        NOT NULL CHECK (status IN ('started', 'completed')),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, lesson_id)
);

CREATE TABLE skills (
    user_id    bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    skill_id   text        NOT NULL,
    level      smallint    NOT NULL DEFAULT 0 CHECK (level BETWEEN 0 AND 4),
    evidence   jsonb       NOT NULL DEFAULT '[]'::jsonb,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, skill_id)
);

CREATE TABLE quiz_attempts (
    id         bigserial PRIMARY KEY,
    user_id    bigint           NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    lesson_id  text             NOT NULL,
    score      double precision NOT NULL DEFAULT 0,
    correct    integer          NOT NULL DEFAULT 0,
    total      integer          NOT NULL DEFAULT 0,
    answers    jsonb            NOT NULL DEFAULT '[]'::jsonb,
    created_at timestamptz      NOT NULL DEFAULT now()
);
CREATE INDEX quiz_attempts_user_idx ON quiz_attempts (user_id, lesson_id, created_at DESC);

CREATE TABLE lab_results (
    id           bigserial PRIMARY KEY,
    user_id      bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    lesson_id    text        NOT NULL,
    lab_id       text        NOT NULL DEFAULT '',
    passed       boolean     NOT NULL DEFAULT false,
    steps_passed integer     NOT NULL DEFAULT 0,
    steps_total  integer     NOT NULL DEFAULT 0,
    output       text        NOT NULL DEFAULT '',
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX lab_results_user_idx ON lab_results (user_id, lesson_id, created_at DESC);

CREATE TABLE learner_events (
    id         bigserial PRIMARY KEY,
    user_id    bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind       text        NOT NULL,
    lesson_id  text        NOT NULL DEFAULT '',
    body       text        NOT NULL DEFAULT '',
    score      double precision,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX learner_events_user_created_idx ON learner_events (user_id, created_at DESC);

CREATE TABLE proposals (
    id          bigserial PRIMARY KEY,
    user_id     bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind        text        NOT NULL,
    target      text        NOT NULL DEFAULT '',
    content     text        NOT NULL DEFAULT '',
    reason      text        NOT NULL DEFAULT '',
    status      text        NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'approved', 'rejected')),
    reviewer_id bigint REFERENCES users (id) ON DELETE SET NULL,
    review_note text        NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now(),
    decided_at  timestamptz
);
CREATE INDEX proposals_status_created_idx ON proposals (status, created_at DESC);
CREATE INDEX proposals_user_idx ON proposals (user_id);

CREATE TABLE jobs (
    id          bigserial PRIMARY KEY,
    user_id     bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind        text        NOT NULL,
    lesson_id   text        NOT NULL DEFAULT '',
    prompt      text        NOT NULL DEFAULT '',
    status      text        NOT NULL DEFAULT 'queued'
                CHECK (status IN ('queued', 'running', 'done', 'failed', 'cancelled')),
    output      text        NOT NULL DEFAULT '',
    error       text        NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now(),
    started_at  timestamptz,
    finished_at timestamptz
);
CREATE INDEX jobs_user_status_created_idx ON jobs (user_id, status, created_at);
CREATE INDEX jobs_running_started_idx ON jobs (started_at) WHERE status = 'running';

-- changelog is an audit trail: keep entries when a user is deleted.
CREATE TABLE changelog (
    id         bigserial PRIMARY KEY,
    user_id    bigint REFERENCES users (id) ON DELETE SET NULL,
    kind       text        NOT NULL,
    summary    text        NOT NULL DEFAULT '',
    ref        text        NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX changelog_created_idx ON changelog (created_at DESC);
