package pg

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

var _ store.AccountStore = (*Store)(nil)

// ownerLockKey is the advisory lock that serialises CreateOwner.
const ownerLockKey int64 = 0x66735f6f776e6572 // "fs_owner"

func (s *Store) HasOwner(ctx context.Context) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM users WHERE role = 'owner')").Scan(&ok)
	return ok, mapErr(err)
}

func (s *Store) CreateOwner(ctx context.Context, u *store.User) error {
	email := strings.ToLower(strings.TrimSpace(u.Email))
	created := norm(u.CreatedAt)
	var id int64
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", ownerLockKey); err != nil {
			return err
		}
		var exists bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM users WHERE role = 'owner')").Scan(&exists); err != nil {
			return err
		}
		if exists {
			return store.ErrOwnerExists
		}
		return tx.QueryRow(ctx,
			`INSERT INTO users (email, name, password_hash, role, created_at)
			 VALUES ($1, $2, $3, 'owner', $4) RETURNING id`,
			email, u.Name, u.PasswordHash, created).Scan(&id)
	})
	if err != nil {
		return mapErr(err)
	}
	u.ID, u.Email, u.Role, u.CreatedAt = id, email, store.RoleOwner, created
	return nil
}

func (s *Store) ChangePassword(ctx context.Context, userID int64, passwordHash, keepSessionHash string) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, "UPDATE users SET password_hash = $2 WHERE id = $1", userID, passwordHash)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return store.ErrNotFound
		}
		_, err = tx.Exec(ctx, "DELETE FROM sessions WHERE user_id = $1 AND token_hash <> $2", userID, keepSessionHash)
		return err
	})
	return mapErr(err)
}

func (s *Store) PurgeLogins(ctx context.Context, cutoff time.Time) error {
	if _, err := s.pool.Exec(ctx, "DELETE FROM sessions WHERE expires_at < $1", cutoff); err != nil {
		return mapErr(err)
	}
	_, err := s.pool.Exec(ctx, "DELETE FROM device_codes WHERE expires_at < $1", cutoff)
	return mapErr(err)
}
