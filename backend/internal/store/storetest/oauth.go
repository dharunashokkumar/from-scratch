package storetest

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// OAuthStore is a store.Store that also implements store.OAuthStore.
type OAuthStore interface {
	store.Store
	store.OAuthStore
}

// RunOAuth is the conformance suite for store.OAuthStore. newStore returns a
// fresh, empty store for each call.
func RunOAuth(t *testing.T, newStore func(t *testing.T) OAuthStore) {
	for name, fn := range map[string]func(*testing.T, OAuthStore){
		"Clients":          testOAuthClients,
		"Redeem":           testOAuthRedeem,
		"RedeemRefused":    testOAuthRedeemRefused,
		"RedeemConcurrent": testOAuthRedeemConcurrent,
		"Rotate":           testOAuthRotate,
		"RotateConcurrent": testOAuthRotateConcurrent,
		"Access":           testOAuthAccess,
		"ListRevoke":       testOAuthListRevoke,
		"Purge":            testOAuthPurge,
	} {
		t.Run(name, func(t *testing.T) { fn(t, newStore(t)) })
	}
}

var t0 = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func pair(n string, at time.Time) store.OAuthPair {
	return store.OAuthPair{AccessHash: "acc" + n, AccessExpires: at.Add(time.Hour), RefreshHash: "ref" + n, RefreshExpires: at.Add(60 * 24 * time.Hour)}
}

func mkCode(t *testing.T, s OAuthStore, userID int64, client, code string) {
	t.Helper()
	if _, err := s.OAuthClient(ctx, client); errors.Is(err, store.ErrNotFound) {
		must(t, s.CreateOAuthClient(ctx, &store.OAuthClient{ID: client, Name: "App " + client, RedirectURIs: []string{"https://a/cb"}, CreatedAt: t0}))
	}
	must(t, s.CreateOAuthCode(ctx, &store.OAuthCode{CodeHash: code, ClientID: client, UserID: userID, RedirectURI: "https://a/cb",
		CodeChallenge: "ch", Scope: "learn", Resource: "https://r/mcp", CreatedAt: t0, ExpiresAt: t0.Add(time.Minute)}))
}

func okCode(*store.OAuthCode) error   { return nil }
func okGrant(*store.OAuthGrant) error { return nil }

// connect redeems a fresh code into a grant with tokens acc<n> and ref<n>.
func connect(t *testing.T, s OAuthStore, userID int64, client, n string) *store.OAuthGrant {
	t.Helper()
	mkCode(t, s, userID, client, "code"+n)
	g, err := s.RedeemOAuthCode(ctx, "code"+n, t0, okCode, pair(n, t0))
	must(t, err)
	return g
}

func testOAuthClients(t *testing.T, s OAuthStore) {
	_, err := s.OAuthClient(ctx, "nope")
	wantErr(t, err, store.ErrNotFound)
	c := &store.OAuthClient{ID: "c1", Name: "Claude", RedirectURIs: []string{"https://a/cb", "http://localhost:1/cb"}}
	must(t, s.CreateOAuthClient(ctx, c))
	wantErr(t, s.CreateOAuthClient(ctx, &store.OAuthClient{ID: "c1", RedirectURIs: []string{"https://b"}}), store.ErrConflict)
	got, err := s.OAuthClient(ctx, "c1")
	must(t, err)
	if got.Name != "Claude" || len(got.RedirectURIs) != 2 || got.RedirectURIs[1] != "http://localhost:1/cb" || got.CreatedAt.IsZero() {
		t.Fatalf("client = %+v", got)
	}
	u := mkUser(t, s, "a@x.dev")
	wantErr(t, s.CreateOAuthCode(ctx, &store.OAuthCode{CodeHash: "x", ClientID: "nope", UserID: u.ID}), store.ErrNotFound)
}

func testOAuthRedeem(t *testing.T, s OAuthStore) {
	u := mkUser(t, s, "a@x.dev")
	_, err := s.RedeemOAuthCode(ctx, "nope", t0, okCode, pair("0", t0))
	wantErr(t, err, store.ErrNotFound)

	mkCode(t, s, u.ID, "c1", "code1")
	g, err := s.RedeemOAuthCode(ctx, "code1", t0, func(c *store.OAuthCode) error {
		if c.ClientID != "c1" || c.UserID != u.ID || c.RedirectURI != "https://a/cb" || c.CodeChallenge != "ch" ||
			c.Scope != "learn" || c.Resource != "https://r/mcp" || !c.ExpiresAt.Equal(t0.Add(time.Minute)) {
			t.Errorf("code = %+v", c)
		}
		return nil
	}, pair("1", t0))
	must(t, err)
	if g.ID == 0 || g.UserID != u.ID || g.ClientName != "App c1" || g.Resource != "https://r/mcp" || !g.ExpiresAt.Equal(t0.Add(60*24*time.Hour)) {
		t.Fatalf("grant = %+v", g)
	}
	if got, _, err := s.OAuthAccessUser(ctx, "acc1", t0); err != nil || got.ID != u.ID {
		t.Fatalf("access: %+v %v", got, err)
	}
	// The same code again: refused, and the first grant is dead.
	_, err = s.RedeemOAuthCode(ctx, "code1", t0, okCode, pair("2", t0))
	wantErr(t, err, store.ErrOAuthReused)
	for _, h := range []string{"acc1", "acc2"} {
		_, _, err = s.OAuthAccessUser(ctx, h, t0)
		wantErr(t, err, store.ErrNotFound)
	}
	_, err = s.RotateOAuthRefresh(ctx, "ref1", t0, okGrant, pair("3", t0))
	wantErr(t, err, store.ErrNotFound)
}

func testOAuthRedeemRefused(t *testing.T, s OAuthStore) {
	u := mkUser(t, s, "a@x.dev")
	mkCode(t, s, u.ID, "c1", "code1")
	no := errors.New("wrong verifier")
	_, err := s.RedeemOAuthCode(ctx, "code1", t0, func(*store.OAuthCode) error { return no }, pair("1", t0))
	wantErr(t, err, no)
	// A failed try uses the code up too.
	_, err = s.RedeemOAuthCode(ctx, "code1", t0, okCode, pair("1", t0))
	wantErr(t, err, store.ErrOAuthReused)
	gs, err := s.ListOAuthGrants(ctx, u.ID, t0)
	must(t, err)
	if len(gs) != 0 {
		t.Fatalf("grants after refusal: %+v", gs)
	}
}

func testOAuthRedeemConcurrent(t *testing.T, s OAuthStore) {
	u := mkUser(t, s, "a@x.dev")
	mkCode(t, s, u.ID, "c1", "code1")
	won := race(t, func(n string) error {
		_, err := s.RedeemOAuthCode(ctx, "code1", t0, okCode, pair(n, t0))
		return err
	})
	if won != 1 {
		t.Fatalf("%d redeemed one code, want 1", won)
	}
}

// race runs fn 6 times at once; every loser must get ErrOAuthReused, or
// ErrNotFound once the grant is revoked. It returns the number of winners.
func race(t *testing.T, fn func(n string) error) int {
	t.Helper()
	var wg sync.WaitGroup
	errs := make([]error, 6)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = fn("r" + string(rune('a'+i)))
		}()
	}
	wg.Wait()
	won := 0
	for _, err := range errs {
		if err == nil {
			won++
		} else if !errors.Is(err, store.ErrOAuthReused) && !errors.Is(err, store.ErrNotFound) {
			t.Errorf("loser got %v", err)
		}
	}
	return won
}

func testOAuthRotate(t *testing.T, s OAuthStore) {
	u := mkUser(t, s, "a@x.dev")
	other := connect(t, s, u.ID, "c1", "x")
	g := connect(t, s, u.ID, "c1", "1")
	later := t0.Add(50 * time.Minute)

	no := errors.New("wrong client")
	_, err := s.RotateOAuthRefresh(ctx, "ref1", later, func(*store.OAuthGrant) error { return no }, pair("2", later))
	wantErr(t, err, no)
	// The refusal changed nothing.
	g2, err := s.RotateOAuthRefresh(ctx, "ref1", later, func(c *store.OAuthGrant) error {
		if c.ID != g.ID || c.ClientID != "c1" || c.Resource != "https://r/mcp" {
			t.Errorf("grant = %+v", c)
		}
		return nil
	}, pair("2", later))
	must(t, err)
	if g2.ID != g.ID || !g2.ExpiresAt.Equal(later.Add(60*24*time.Hour)) || g2.LastUsedAt == nil {
		t.Fatalf("rotated grant = %+v", g2)
	}
	if _, _, err := s.OAuthAccessUser(ctx, "acc2", later); err != nil {
		t.Fatalf("new access token: %v", err)
	}
	// An access token is not a refresh token, and the other way round.
	_, err = s.RotateOAuthRefresh(ctx, "acc2", later, okGrant, pair("3", later))
	wantErr(t, err, store.ErrNotFound)
	_, _, err = s.OAuthAccessUser(ctx, "ref2", later)
	wantErr(t, err, store.ErrNotFound)
	// The old refresh token again: the whole family dies, other grants live.
	_, err = s.RotateOAuthRefresh(ctx, "ref1", later, okGrant, pair("4", later))
	wantErr(t, err, store.ErrOAuthReused)
	for _, h := range []string{"acc1", "acc2", "acc4"} {
		_, _, err = s.OAuthAccessUser(ctx, h, later)
		wantErr(t, err, store.ErrNotFound)
	}
	_, err = s.RotateOAuthRefresh(ctx, "ref2", later, okGrant, pair("5", later))
	wantErr(t, err, store.ErrNotFound)
	gs, err := s.ListOAuthGrants(ctx, u.ID, later)
	must(t, err)
	if len(gs) != 1 || gs[0].ID != other.ID {
		t.Fatalf("grants = %+v", gs)
	}
	// An expired refresh token is just invalid.
	_, err = s.RotateOAuthRefresh(ctx, "refx", t0.Add(61*24*time.Hour), okGrant, pair("6", later))
	wantErr(t, err, store.ErrNotFound)
}

func testOAuthRotateConcurrent(t *testing.T, s OAuthStore) {
	u := mkUser(t, s, "a@x.dev")
	connect(t, s, u.ID, "c1", "1")
	won := race(t, func(n string) error {
		_, err := s.RotateOAuthRefresh(ctx, "ref1", t0, okGrant, pair(n, t0))
		return err
	})
	if won != 1 {
		t.Fatalf("%d rotated one refresh token, want 1", won)
	}
	gs, err := s.ListOAuthGrants(ctx, u.ID, t0)
	must(t, err)
	if len(gs) != 0 {
		t.Fatal("a refresh token used twice at once must revoke the grant")
	}
}

func testOAuthAccess(t *testing.T, s OAuthStore) {
	u := mkUser(t, s, "a@x.dev")
	connect(t, s, u.ID, "c1", "1")
	at := t0.Add(59 * time.Minute)
	got, g, err := s.OAuthAccessUser(ctx, "acc1", at)
	must(t, err)
	if got.Email != "a@x.dev" || g.ClientID != "c1" || g.LastUsedAt == nil || !g.LastUsedAt.Equal(at) {
		t.Fatalf("user %+v grant %+v", got, g)
	}
	_, _, err = s.OAuthAccessUser(ctx, "acc1", t0.Add(time.Hour))
	wantErr(t, err, store.ErrNotFound)
	// OAuth tokens live apart from API tokens.
	_, _, err = s.TokenUser(ctx, "acc1")
	wantErr(t, err, store.ErrNotFound)
}

func testOAuthListRevoke(t *testing.T, s OAuthStore) {
	a, b := mkUser(t, s, "a@x.dev"), mkUser(t, s, "b@x.dev")
	g1 := connect(t, s, a.ID, "c1", "1")
	g2 := connect(t, s, a.ID, "c2", "2")
	connect(t, s, b.ID, "c1", "3")
	_, _, err := s.OAuthAccessUser(ctx, "acc1", t0)
	must(t, err)
	gs, err := s.ListOAuthGrants(ctx, a.ID, t0)
	must(t, err)
	if len(gs) != 2 || gs[0].ID != g2.ID || gs[0].LastUsedAt != nil || gs[1].LastUsedAt == nil || gs[1].ClientName != "App c1" {
		t.Fatalf("grants = %+v", gs)
	}
	wantErr(t, s.RevokeOAuthGrant(ctx, b.ID, g1.ID, t0), store.ErrNotFound)
	if _, _, err := s.OAuthAccessUser(ctx, "acc1", t0); err != nil {
		t.Fatalf("another learner revoked the grant: %v", err)
	}
	must(t, s.RevokeOAuthGrant(ctx, a.ID, g1.ID, t0))
	_, _, err = s.OAuthAccessUser(ctx, "acc1", t0)
	wantErr(t, err, store.ErrNotFound)

	wantErr(t, s.RevokeOAuthToken(ctx, "ref2", "c1", t0), store.ErrNotFound) // another client's token
	must(t, s.RevokeOAuthToken(ctx, "ref2", "c2", t0))
	_, _, err = s.OAuthAccessUser(ctx, "acc2", t0)
	wantErr(t, err, store.ErrNotFound)
	if gs, _ := s.ListOAuthGrants(ctx, a.ID, t0); len(gs) != 0 {
		t.Fatalf("after revoke: %+v", gs)
	}
	if gs, _ := s.ListOAuthGrants(ctx, b.ID, t0.Add(61*24*time.Hour)); len(gs) != 0 {
		t.Fatalf("expired grant is listed: %+v", gs)
	}
}

func testOAuthPurge(t *testing.T, s OAuthStore) {
	u := mkUser(t, s, "a@x.dev")
	connect(t, s, u.ID, "used", "1")
	must(t, s.CreateOAuthClient(ctx, &store.OAuthClient{ID: "unused", RedirectURIs: []string{"https://a"}, CreatedAt: t0}))
	now := t0.Add(48 * time.Hour)
	must(t, s.CreateOAuthClient(ctx, &store.OAuthClient{ID: "fresh", RedirectURIs: []string{"https://a"}, CreatedAt: now}))
	must(t, s.PurgeOAuth(ctx, now, now.Add(-30*24*time.Hour), now.Add(-24*time.Hour)))
	for id, kept := range map[string]bool{"used": true, "unused": false, "fresh": true} {
		if _, err := s.OAuthClient(ctx, id); (err == nil) != kept {
			t.Errorf("client %s: %v, want kept=%v", id, err, kept)
		}
	}
	_, err := s.RedeemOAuthCode(ctx, "code1", now, okCode, pair("9", now))
	wantErr(t, err, store.ErrNotFound)
	_, err = s.RotateOAuthRefresh(ctx, "ref1", now, okGrant, pair("2", now))
	must(t, err)

	// Long after the last use everything of the grant goes, then the client.
	now = now.Add(200 * 24 * time.Hour)
	must(t, s.PurgeOAuth(ctx, now, now.Add(-30*24*time.Hour), now.Add(-24*time.Hour)))
	_, err = s.OAuthClient(ctx, "used")
	wantErr(t, err, store.ErrNotFound)
	_, err = s.UserByID(ctx, u.ID)
	must(t, err)
}
