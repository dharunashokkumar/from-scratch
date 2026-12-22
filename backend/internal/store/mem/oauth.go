package mem

import (
	"context"
	"slices"
	"sort"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

var _ store.OAuthStore = (*Store)(nil)

// oauthState holds the OAuth rows; its zero value is ready to use. Guarded by
// Store.mu like everything else.
type oauthState struct {
	clients map[string]*store.OAuthClient
	codes   map[string]*oauthCode
	grants  map[int64]*store.OAuthGrant
	tokens  map[string]*oauthToken
}

type oauthCode struct {
	store.OAuthCode
	used    bool
	grantID int64 // 0 = none
}

type oauthToken struct {
	grantID int64
	refresh bool
	expires time.Time
	used    bool
}

func (o *oauthState) init() {
	if o.clients == nil {
		o.clients = map[string]*store.OAuthClient{}
		o.codes = map[string]*oauthCode{}
		o.grants = map[int64]*store.OAuthGrant{}
		o.tokens = map[string]*oauthToken{}
	}
}

func (o *oauthState) revoke(grantID int64, now time.Time) {
	if g := o.grants[grantID]; g != nil && g.RevokedAt == nil {
		now = norm(now)
		g.RevokedAt = &now
	}
}

func (o *oauthState) addPair(grantID int64, p store.OAuthPair) {
	o.tokens[p.AccessHash] = &oauthToken{grantID: grantID, expires: norm(p.AccessExpires)}
	o.tokens[p.RefreshHash] = &oauthToken{grantID: grantID, refresh: true, expires: norm(p.RefreshExpires)}
}

func cloneGrant(g *store.OAuthGrant) *store.OAuthGrant {
	c := *g
	c.LastUsedAt, c.RevokedAt = cloneTime(g.LastUsedAt), cloneTime(g.RevokedAt)
	return &c
}

func (s *Store) CreateOAuthClient(ctx context.Context, c *store.OAuthClient) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.oauth.init()
	if s.oauth.clients[c.ID] != nil {
		return store.ErrConflict
	}
	c.CreatedAt = norm(c.CreatedAt)
	x := *c
	x.RedirectURIs = slices.Clone(c.RedirectURIs)
	s.oauth.clients[c.ID] = &x
	return nil
}

func (s *Store) OAuthClient(ctx context.Context, id string) (*store.OAuthClient, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.oauth.clients[id]
	if c == nil {
		return nil, store.ErrNotFound
	}
	x := *c
	x.RedirectURIs = slices.Clone(c.RedirectURIs)
	return &x, nil
}

func (s *Store) CreateOAuthCode(ctx context.Context, c *store.OAuthCode) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.oauth.init()
	if s.oauth.clients[c.ClientID] == nil || s.users[c.UserID] == nil {
		return store.ErrNotFound
	}
	if s.oauth.codes[c.CodeHash] != nil {
		return store.ErrConflict
	}
	c.CreatedAt, c.ExpiresAt = norm(c.CreatedAt), norm(c.ExpiresAt)
	s.oauth.codes[c.CodeHash] = &oauthCode{OAuthCode: *c}
	return nil
}

func (s *Store) RedeemOAuthCode(ctx context.Context, codeHash string, now time.Time, check func(*store.OAuthCode) error, p store.OAuthPair) (*store.OAuthGrant, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.oauth.codes[codeHash]
	if c == nil {
		return nil, store.ErrNotFound
	}
	if c.used {
		s.oauth.revoke(c.grantID, now)
		return nil, store.ErrOAuthReused
	}
	c.used = true
	arg := c.OAuthCode
	if err := check(&arg); err != nil {
		return nil, err
	}
	g := &store.OAuthGrant{ID: s.id(), UserID: c.UserID, ClientID: c.ClientID, ClientName: s.oauth.clients[c.ClientID].Name,
		RedirectURI: c.RedirectURI, Scope: c.Scope, Resource: c.Resource, CreatedAt: norm(now), ExpiresAt: norm(p.RefreshExpires)}
	s.oauth.grants[g.ID] = g
	c.grantID = g.ID
	s.oauth.addPair(g.ID, p)
	return cloneGrant(g), nil
}

func (s *Store) RotateOAuthRefresh(ctx context.Context, refreshHash string, now time.Time, check func(*store.OAuthGrant) error, p store.OAuthPair) (*store.OAuthGrant, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := s.oauth.tokens[refreshHash]
	if t == nil || !t.refresh {
		return nil, store.ErrNotFound
	}
	g := s.oauth.grants[t.grantID]
	if g.RevokedAt != nil {
		return nil, store.ErrNotFound
	}
	if t.used {
		s.oauth.revoke(g.ID, now)
		return nil, store.ErrOAuthReused
	}
	if !t.expires.After(now) {
		return nil, store.ErrNotFound
	}
	if err := check(cloneGrant(g)); err != nil {
		return nil, err
	}
	t.used = true
	at := norm(now)
	g.ExpiresAt, g.LastUsedAt = norm(p.RefreshExpires), &at
	s.oauth.addPair(g.ID, p)
	return cloneGrant(g), nil
}

func (s *Store) OAuthAccessUser(ctx context.Context, accessHash string, now time.Time) (*store.User, *store.OAuthGrant, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := s.oauth.tokens[accessHash]
	if t == nil || t.refresh || !t.expires.After(now) {
		return nil, nil, store.ErrNotFound
	}
	g := s.oauth.grants[t.grantID]
	u := s.users[g.UserID]
	if g.RevokedAt != nil || u == nil {
		return nil, nil, store.ErrNotFound
	}
	at := norm(now)
	g.LastUsedAt = &at
	c := *u
	return &c, cloneGrant(g), nil
}

func (s *Store) ListOAuthGrants(ctx context.Context, userID int64, now time.Time) ([]store.OAuthGrant, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []store.OAuthGrant{}
	for _, g := range s.oauth.grants {
		if g.UserID == userID && g.RevokedAt == nil && g.ExpiresAt.After(now) {
			out = append(out, *cloneGrant(g))
		}
	}
	sort.Slice(out, func(i, j int) bool { return newer(out[i].CreatedAt, out[i].ID, out[j].CreatedAt, out[j].ID) })
	return out, nil
}

func (s *Store) RevokeOAuthGrant(ctx context.Context, userID, grantID int64, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if g := s.oauth.grants[grantID]; g == nil || g.UserID != userID {
		return store.ErrNotFound
	}
	s.oauth.revoke(grantID, now)
	return nil
}

func (s *Store) RevokeOAuthToken(ctx context.Context, tokenHash, clientID string, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := s.oauth.tokens[tokenHash]
	if t == nil || s.oauth.grants[t.grantID].ClientID != clientID {
		return store.ErrNotFound
	}
	s.oauth.revoke(t.grantID, now)
	return nil
}

func (s *Store) PurgeOAuth(ctx context.Context, now, grantCutoff, clientCutoff time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	o := &s.oauth
	for id, g := range o.grants {
		if g.ExpiresAt.Before(grantCutoff) || g.RevokedAt != nil && g.RevokedAt.Before(grantCutoff) {
			delete(o.grants, id)
		}
	}
	inUse := map[string]bool{}
	for _, g := range o.grants {
		inUse[g.ClientID] = true
	}
	for h, c := range o.codes {
		if c.ExpiresAt.Before(now.Add(-24*time.Hour)) || c.grantID != 0 && o.grants[c.grantID] == nil {
			delete(o.codes, h)
		} else {
			inUse[c.ClientID] = true
		}
	}
	for h, t := range o.tokens {
		if t.expires.Before(now) || o.grants[t.grantID] == nil {
			delete(o.tokens, h)
		}
	}
	for id, c := range o.clients {
		if c.CreatedAt.Before(clientCutoff) && !inUse[id] {
			delete(o.clients, id)
		}
	}
	return nil
}
