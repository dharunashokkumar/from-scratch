package mem

import (
	"context"
	"strings"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

var _ store.AccountStore = (*Store)(nil)

func (s *Store) hasOwnerLocked() bool {
	for _, u := range s.users {
		if u.Role == store.RoleOwner {
			return true
		}
	}
	return false
}

func (s *Store) HasOwner(ctx context.Context) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hasOwnerLocked(), nil
}

func (s *Store) CreateOwner(ctx context.Context, u *store.User) error {
	email := strings.ToLower(strings.TrimSpace(u.Email))
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.hasOwnerLocked() {
		return store.ErrOwnerExists
	}
	for _, x := range s.users {
		if x.Email == email {
			return store.ErrConflict
		}
	}
	u.ID, u.Email, u.Role, u.CreatedAt = s.id(), email, store.RoleOwner, norm(u.CreatedAt)
	c := *u
	s.users[u.ID] = &c
	return nil
}

func (s *Store) ChangePassword(ctx context.Context, userID int64, passwordHash, keepSessionHash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[userID]
	if !ok {
		return store.ErrNotFound
	}
	u.PasswordHash = passwordHash
	for h, sess := range s.sessions {
		if sess.UserID == userID && h != keepSessionHash {
			delete(s.sessions, h)
		}
	}
	return nil
}

func (s *Store) PurgeLogins(ctx context.Context, cutoff time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for h, sess := range s.sessions {
		if sess.ExpiresAt.Before(cutoff) {
			delete(s.sessions, h)
		}
	}
	for h, d := range s.devices {
		if d.ExpiresAt.Before(cutoff) {
			delete(s.devices, h)
		}
	}
	return nil
}
