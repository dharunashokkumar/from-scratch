-- 0004_oauth: OAuth 2.1 for the remote MCP server (/mcp), so claude.ai can be
-- connected by pasting one URL. Codes and tokens are SHA-256 hex hashes.

-- An app that registered itself (RFC 7591). Public clients only: no secret.
CREATE TABLE oauth_clients (
    id            text PRIMARY KEY,
    name          text        NOT NULL,
    redirect_uris text[]      NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX oauth_clients_created_idx ON oauth_clients (created_at);

-- One connection of one learner to one app. Every token belongs to a grant;
-- revoking the grant ends all of them at once.
CREATE TABLE oauth_grants (
    id           bigserial PRIMARY KEY,
    user_id      bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    client_id    text        NOT NULL REFERENCES oauth_clients (id) ON DELETE CASCADE,
    redirect_uri text        NOT NULL,
    scope        text        NOT NULL,
    resource     text        NOT NULL,
    created_at   timestamptz NOT NULL,
    expires_at   timestamptz NOT NULL, -- moves forward on every refresh
    last_used_at timestamptz,
    revoked_at   timestamptz
);
CREATE INDEX oauth_grants_user_idx ON oauth_grants (user_id, created_at DESC);
CREATE INDEX oauth_grants_client_idx ON oauth_grants (client_id);

CREATE TABLE oauth_codes (
    code_hash      text PRIMARY KEY,
    client_id      text        NOT NULL REFERENCES oauth_clients (id) ON DELETE CASCADE,
    user_id        bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    redirect_uri   text        NOT NULL,
    code_challenge text        NOT NULL,
    scope          text        NOT NULL,
    resource       text        NOT NULL,
    created_at     timestamptz NOT NULL,
    expires_at     timestamptz NOT NULL,
    used_at        timestamptz, -- kept after use: a second use revokes the grant
    grant_id       bigint REFERENCES oauth_grants (id) ON DELETE CASCADE
);
CREATE INDEX oauth_codes_expires_idx ON oauth_codes (expires_at);
CREATE INDEX oauth_codes_client_idx ON oauth_codes (client_id);

CREATE TABLE oauth_tokens (
    token_hash text PRIMARY KEY,
    grant_id   bigint      NOT NULL REFERENCES oauth_grants (id) ON DELETE CASCADE,
    kind       text        NOT NULL CHECK (kind IN ('access', 'refresh')),
    created_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    used_at    timestamptz -- refresh only: rotated; a second use revokes the grant
);
CREATE INDEX oauth_tokens_grant_idx ON oauth_tokens (grant_id);
CREATE INDEX oauth_tokens_expires_idx ON oauth_tokens (expires_at);
