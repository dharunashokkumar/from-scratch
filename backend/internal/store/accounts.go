package store

import (
	"context"
	"errors"
	"time"
)

// ErrOwnerExists is returned by CreateOwner when the platform has an owner.
var ErrOwnerExists = errors.New("an owner already exists")

// AccountStore is the part of the store that only the auth service uses.
// store/pg and store/mem both implement it.
type AccountStore interface {
	// HasOwner reports whether any user has the owner role.
	HasOwner(ctx context.Context) (bool, error)
	// CreateOwner is CreateUser with the owner role. The check and the insert
	// are one atomic step: two callers can never both become owner. Returns
	// ErrOwnerExists, or ErrConflict on a duplicate email.
	CreateOwner(ctx context.Context, u *User) error
	// ChangePassword stores a new password hash and deletes every session of
	// the user except keepSessionHash, in one transaction.
	ChangePassword(ctx context.Context, userID int64, passwordHash, keepSessionHash string) error
	// PurgeLogins deletes sessions and device codes that expired before cutoff.
	PurgeLogins(ctx context.Context, cutoff time.Time) error
}
