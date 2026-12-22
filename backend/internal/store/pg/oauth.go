package pg

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

var _ store.OAuthStore = (*Store)(nil)

func (s *Store) CreateOAuthClient(ctx context.Context, c *store.OAuthClient) error {
	created := norm(c.CreatedAt)
	_, err := s.pool.Exec(ctx,
		"INSERT INTO oauth_clients (id, name, redirect_uris, created_at) VALUES ($1, $2, $3, $4)",
		c.ID, c.Name, c.RedirectURIs, created)
	if err != nil {
		return mapErr(err)
	}
	c.CreatedAt = created
	return nil
}

func (s *Store) OAuthClient(ctx context.Context, id string) (*store.OAuthClient, error) {
	var c store.OAuthClient
	err := s.pool.QueryRow(ctx, "SELECT id, name, redirect_uris, created_at FROM oauth_clients WHERE id = $1", id).
		Scan(&c.ID, &c.Name, &c.RedirectURIs, &c.CreatedAt)
	if err != nil {
		return nil, mapErr(err)
	}
	return &c, nil
}

func (s *Store) CreateOAuthCode(ctx context.Context, c *store.OAuthCode) error {
	c.CreatedAt, c.ExpiresAt = norm(c.CreatedAt), norm(c.ExpiresAt)
	_, err := s.pool.Exec(ctx,
		`INSERT INTO oauth_codes (code_hash, client_id, user_id, redirect_uri, code_challenge, scope, resource, created_at, expires_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		c.CodeHash, c.ClientID, c.UserID, c.RedirectURI, c.CodeChallenge, c.Scope, c.Resource, c.CreatedAt, c.ExpiresAt)
	return mapErr(err)
}

func insertPair(ctx context.Context, tx pgx.Tx, grantID int64, now time.Time, p store.OAuthPair) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO oauth_tokens (token_hash, grant_id, kind, created_at, expires_at)
		 VALUES ($1, $3, 'access', $4, $2), ($5, $3, 'refresh', $4, $6)`,
		p.AccessHash, p.AccessExpires, grantID, now, p.RefreshHash, p.RefreshExpires)
	return err
}

func revokeGrant(ctx context.Context, tx pgx.Tx, grantID int64, now time.Time) error {
	_, err := tx.Exec(ctx, "UPDATE oauth_grants SET revoked_at = COALESCE(revoked_at, $2) WHERE id = $1", grantID, now)
	return err
}

func (s *Store) RedeemOAuthCode(ctx context.Context, codeHash string, now time.Time, check func(*store.OAuthCode) error, p store.OAuthPair) (*store.OAuthGrant, error) {
	now = norm(now)
	var g *store.OAuthGrant
	var refused error // returned after the transaction commits
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		c := store.OAuthCode{CodeHash: codeHash}
		var usedAt *time.Time
		var grantID *int64
		err := tx.QueryRow(ctx,
			`SELECT client_id, user_id, redirect_uri, code_challenge, scope, resource, created_at, expires_at, used_at, grant_id
			   FROM oauth_codes WHERE code_hash = $1 FOR UPDATE`, codeHash).
			Scan(&c.ClientID, &c.UserID, &c.RedirectURI, &c.CodeChallenge, &c.Scope, &c.Resource, &c.CreatedAt, &c.ExpiresAt, &usedAt, &grantID)
		if err != nil {
			return err
		}
		if usedAt != nil {
			refused = store.ErrOAuthReused
			if grantID != nil {
				return revokeGrant(ctx, tx, *grantID, now)
			}
			return nil
		}
		if _, err := tx.Exec(ctx, "UPDATE oauth_codes SET used_at = $2 WHERE code_hash = $1", codeHash, now); err != nil {
			return err
		}
		if refused = check(&c); refused != nil {
			return nil
		}
		g = &store.OAuthGrant{UserID: c.UserID, ClientID: c.ClientID, RedirectURI: c.RedirectURI, Scope: c.Scope,
			Resource: c.Resource, CreatedAt: now, ExpiresAt: norm(p.RefreshExpires)}
		err = tx.QueryRow(ctx,
			`INSERT INTO oauth_grants (user_id, client_id, redirect_uri, scope, resource, created_at, expires_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)
			 RETURNING id, (SELECT name FROM oauth_clients WHERE id = $2)`,
			g.UserID, g.ClientID, g.RedirectURI, g.Scope, g.Resource, g.CreatedAt, g.ExpiresAt).Scan(&g.ID, &g.ClientName)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "UPDATE oauth_codes SET grant_id = $2 WHERE code_hash = $1", codeHash, g.ID); err != nil {
			return err
		}
		return insertPair(ctx, tx, g.ID, now, p)
	})
	if err != nil {
		return nil, mapErr(err)
	}
	if refused != nil {
		return nil, refused
	}
	return g, nil
}

const grantCols = `g.id, g.user_id, g.client_id, c.name, g.redirect_uri, g.scope, g.resource,
	g.created_at, g.expires_at, g.last_used_at, g.revoked_at`

func grantDest(g *store.OAuthGrant) []any {
	return []any{&g.ID, &g.UserID, &g.ClientID, &g.ClientName, &g.RedirectURI, &g.Scope, &g.Resource,
		&g.CreatedAt, &g.ExpiresAt, &g.LastUsedAt, &g.RevokedAt}
}

func (s *Store) RotateOAuthRefresh(ctx context.Context, refreshHash string, now time.Time, check func(*store.OAuthGrant) error, p store.OAuthPair) (*store.OAuthGrant, error) {
	now = norm(now)
	var g store.OAuthGrant
	reused := false
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var usedAt *time.Time
		var expires time.Time
		// The row locks make a second, parallel use wait and then see used_at.
		err := tx.QueryRow(ctx,
			`SELECT t.used_at, t.expires_at, `+grantCols+`
			   FROM oauth_tokens t JOIN oauth_grants g ON g.id = t.grant_id JOIN oauth_clients c ON c.id = g.client_id
			  WHERE t.token_hash = $1 AND t.kind = 'refresh' FOR UPDATE OF t, g`, refreshHash).
			Scan(append([]any{&usedAt, &expires}, grantDest(&g)...)...)
		if err != nil {
			return err
		}
		if g.RevokedAt != nil {
			return store.ErrNotFound
		}
		if usedAt != nil {
			reused = true
			return revokeGrant(ctx, tx, g.ID, now)
		}
		if !expires.After(now) {
			return store.ErrNotFound
		}
		if err := check(&g); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "UPDATE oauth_tokens SET used_at = $2 WHERE token_hash = $1", refreshHash, now); err != nil {
			return err
		}
		g.ExpiresAt, g.LastUsedAt = norm(p.RefreshExpires), &now
		if _, err := tx.Exec(ctx, "UPDATE oauth_grants SET expires_at = $2, last_used_at = $3 WHERE id = $1", g.ID, g.ExpiresAt, now); err != nil {
			return err
		}
		return insertPair(ctx, tx, g.ID, now, p)
	})
	if err != nil {
		return nil, mapErr(err)
	}
	if reused {
		return nil, store.ErrOAuthReused
	}
	return &g, nil
}

func (s *Store) OAuthAccessUser(ctx context.Context, accessHash string, now time.Time) (*store.User, *store.OAuthGrant, error) {
	now = norm(now)
	var u store.User
	var role string
	var g store.OAuthGrant
	err := s.pool.QueryRow(ctx,
		`SELECT u.id, u.email, u.name, u.password_hash, u.role, u.created_at, `+grantCols+`
		   FROM oauth_tokens t JOIN oauth_grants g ON g.id = t.grant_id
		   JOIN oauth_clients c ON c.id = g.client_id JOIN users u ON u.id = g.user_id
		  WHERE t.token_hash = $1 AND t.kind = 'access' AND t.expires_at > $2 AND g.revoked_at IS NULL`, accessHash, now).
		Scan(append([]any{&u.ID, &u.Email, &u.Name, &u.PasswordHash, &role, &u.CreatedAt}, grantDest(&g)...)...)
	if err != nil {
		return nil, nil, mapErr(err)
	}
	u.Role = store.Role(role)
	// One write a minute is enough for "last used".
	if g.LastUsedAt == nil || now.Sub(*g.LastUsedAt) >= time.Minute {
		if _, err := s.pool.Exec(ctx, "UPDATE oauth_grants SET last_used_at = $2 WHERE id = $1", g.ID, now); err != nil {
			return nil, nil, mapErr(err)
		}
		g.LastUsedAt = &now
	}
	return &u, &g, nil
}

func (s *Store) ListOAuthGrants(ctx context.Context, userID int64, now time.Time) ([]store.OAuthGrant, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+grantCols+` FROM oauth_grants g JOIN oauth_clients c ON c.id = g.client_id
		  WHERE g.user_id = $1 AND g.revoked_at IS NULL AND g.expires_at > $2
		  ORDER BY g.created_at DESC, g.id DESC LIMIT $3`, userID, now, MaxLimit)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []store.OAuthGrant{}
	for rows.Next() {
		var g store.OAuthGrant
		if err := rows.Scan(grantDest(&g)...); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, mapErr(rows.Err())
}

func (s *Store) RevokeOAuthGrant(ctx context.Context, userID, grantID int64, now time.Time) error {
	tag, err := s.pool.Exec(ctx,
		"UPDATE oauth_grants SET revoked_at = COALESCE(revoked_at, $3) WHERE id = $1 AND user_id = $2", grantID, userID, norm(now))
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return store.ErrNotFound
	}
	return nil
}

func (s *Store) RevokeOAuthToken(ctx context.Context, tokenHash, clientID string, now time.Time) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE oauth_grants g SET revoked_at = COALESCE(g.revoked_at, $3)
		   FROM oauth_tokens t WHERE t.token_hash = $1 AND t.grant_id = g.id AND g.client_id = $2`, tokenHash, clientID, norm(now))
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return store.ErrNotFound
	}
	return nil
}

func (s *Store) PurgeOAuth(ctx context.Context, now, grantCutoff, clientCutoff time.Time) error {
	var errs []error
	for _, q := range []struct {
		sql string
		arg time.Time
	}{
		{"DELETE FROM oauth_codes WHERE expires_at < $1", now.Add(-24 * time.Hour)},
		{"DELETE FROM oauth_tokens WHERE expires_at < $1", now},
		{"DELETE FROM oauth_grants WHERE LEAST(expires_at, revoked_at) < $1", grantCutoff},
		{`DELETE FROM oauth_clients c WHERE c.created_at < $1
			AND NOT EXISTS (SELECT 1 FROM oauth_grants g WHERE g.client_id = c.id)
			AND NOT EXISTS (SELECT 1 FROM oauth_codes o WHERE o.client_id = c.id)`, clientCutoff},
	} {
		_, err := s.pool.Exec(ctx, q.sql, q.arg)
		errs = append(errs, mapErr(err))
	}
	return errors.Join(errs...)
}
