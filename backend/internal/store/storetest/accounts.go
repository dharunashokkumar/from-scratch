package storetest

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// AccountStore is a store.Store that also implements store.AccountStore.
type AccountStore interface {
	store.Store
	store.AccountStore
}

// RunAccounts is the conformance suite for store.AccountStore. newStore
// returns a fresh, empty store for each call.
func RunAccounts(t *testing.T, newStore func(t *testing.T) AccountStore) {
	t.Run("Owner", func(t *testing.T) { testOwner(t, newStore(t)) })
	t.Run("OwnerConcurrent", func(t *testing.T) { testOwnerConcurrent(t, newStore(t)) })
	t.Run("ChangePassword", func(t *testing.T) { testChangePassword(t, newStore(t)) })
	t.Run("PurgeLogins", func(t *testing.T) { testPurgeLogins(t, newStore(t)) })
}

func testOwner(t *testing.T, s AccountStore) {
	l := mkUser(t, s, "first@x.dev")
	if ok, err := s.HasOwner(ctx); err != nil || ok {
		t.Fatalf("HasOwner with only a learner = %v, %v", ok, err)
	}
	wantErr(t, s.CreateOwner(ctx, &store.User{Email: " FIRST@x.dev"}), store.ErrConflict)
	o := &store.User{Email: " Owner@X.dev ", Name: "O", PasswordHash: "h"}
	must(t, s.CreateOwner(ctx, o))
	got, err := s.UserByID(ctx, o.ID)
	must(t, err)
	if got.Role != store.RoleOwner || got.Email != "owner@x.dev" || got.PasswordHash != "h" || o.ID == l.ID {
		t.Fatalf("owner = %+v", got)
	}
	if ok, err := s.HasOwner(ctx); err != nil || !ok {
		t.Fatalf("HasOwner = %v, %v", ok, err)
	}
	wantErr(t, s.CreateOwner(ctx, &store.User{Email: "two@x.dev"}), store.ErrOwnerExists)
	_, err = s.UserByEmail(ctx, "two@x.dev")
	wantErr(t, err, store.ErrNotFound)
}

func testOwnerConcurrent(t *testing.T, s AccountStore) {
	var wg sync.WaitGroup
	errs := make([]error, 8)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = s.CreateOwner(ctx, &store.User{Email: fmt.Sprintf("o%d@x.dev", i)})
		}()
	}
	wg.Wait()
	won := 0
	for _, err := range errs {
		if err == nil {
			won++
		} else if !errors.Is(err, store.ErrOwnerExists) {
			t.Errorf("CreateOwner: %v", err)
		}
	}
	if won != 1 {
		t.Fatalf("%d callers became owner, want 1", won)
	}
}

func testChangePassword(t *testing.T, s AccountStore) {
	a, b := mkUser(t, s, "a@x.dev"), mkUser(t, s, "b@x.dev")
	exp := time.Now().Add(time.Hour)
	for h, id := range map[string]int64{"a1": a.ID, "a2": a.ID, "b1": b.ID} {
		must(t, s.CreateSession(ctx, &store.Session{TokenHash: h, UserID: id, ExpiresAt: exp}))
	}
	must(t, s.ChangePassword(ctx, a.ID, "new-hash", "a1"))
	got, err := s.UserByID(ctx, a.ID)
	must(t, err)
	if got.PasswordHash != "new-hash" {
		t.Fatalf("hash = %q", got.PasswordHash)
	}
	for h, alive := range map[string]bool{"a1": true, "a2": false, "b1": true} {
		if _, err := s.SessionUser(ctx, h, time.Now()); (err == nil) != alive {
			t.Errorf("session %s after change: %v, want alive=%v", h, err, alive)
		}
	}
	if got, _ := s.UserByID(ctx, b.ID); got.PasswordHash == "new-hash" {
		t.Error("another user's password changed")
	}
	wantErr(t, s.ChangePassword(ctx, b.ID+999, "x", ""), store.ErrNotFound)
}

func testPurgeLogins(t *testing.T, s AccountStore) {
	u := mkUser(t, s, "a@x.dev")
	now := time.Now()
	for h, exp := range map[string]time.Time{"old": now.Add(-time.Hour), "live": now.Add(time.Hour)} {
		must(t, s.CreateSession(ctx, &store.Session{TokenHash: h, UserID: u.ID, ExpiresAt: exp}))
		must(t, s.CreateDeviceCode(ctx, &store.DeviceCode{DeviceCodeHash: h, UserCode: h, Status: store.DevicePending, ExpiresAt: exp}))
	}
	must(t, s.PurgeLogins(ctx, now))
	// Looking far back in time shows whether the row itself is gone.
	_, err := s.SessionUser(ctx, "old", now.Add(-24*time.Hour))
	wantErr(t, err, store.ErrNotFound)
	_, err = s.DeviceByHash(ctx, "old")
	wantErr(t, err, store.ErrNotFound)
	_, err = s.SessionUser(ctx, "live", now)
	must(t, err)
	_, err = s.DeviceByHash(ctx, "live")
	must(t, err)
}
