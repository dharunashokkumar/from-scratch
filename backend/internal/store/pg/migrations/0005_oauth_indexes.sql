-- 0005_oauth_indexes: the hourly purge and deleting an account no longer read whole tables.
CREATE INDEX oauth_grants_ended_idx ON oauth_grants (LEAST(expires_at, revoked_at));
CREATE INDEX oauth_codes_grant_idx ON oauth_codes (grant_id);
CREATE INDEX oauth_codes_user_idx ON oauth_codes (user_id);
