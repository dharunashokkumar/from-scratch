package store

import (
	"context"
	"errors"
	"time"
)

// ErrOAuthReused means a one-time code or a rotated refresh token was
// presented a second time. The store has already revoked its grant.
var ErrOAuthReused = errors.New("oauth credential used twice")

// OAuthClient is an app that registered itself. It has no secret.
type OAuthClient struct {
	ID           string
	Name         string // chosen by the app: untrusted text
	RedirectURIs []string
	CreatedAt    time.Time
}

// OAuthCode is a pending authorization code.
type OAuthCode struct {
	CodeHash      string
	ClientID      string
	UserID        int64
	RedirectURI   string
	CodeChallenge string // PKCE S256
	Scope         string
	Resource      string
	CreatedAt     time.Time
	ExpiresAt     time.Time
}

// OAuthGrant is one learner's connection to one app (a token family).
type OAuthGrant struct {
	ID          int64
	UserID      int64
	ClientID    string
	ClientName  string // read-only, from the client
	RedirectURI string
	Scope       string
	Resource    string
	CreatedAt   time.Time
	ExpiresAt   time.Time
	LastUsedAt  *time.Time
	RevokedAt   *time.Time
}

// OAuthPair is a new access and refresh token (hashes only).
type OAuthPair struct {
	AccessHash     string
	AccessExpires  time.Time
	RefreshHash    string
	RefreshExpires time.Time // also becomes the grant's ExpiresAt
}

// OAuthStore persists the OAuth server's state. store/pg and store/mem both
// implement it. now is always the caller's clock.
type OAuthStore interface {
	CreateOAuthClient(ctx context.Context, c *OAuthClient) error
	OAuthClient(ctx context.Context, id string) (*OAuthClient, error) // ErrNotFound

	CreateOAuthCode(ctx context.Context, c *OAuthCode) error
	// RedeemOAuthCode uses up a code and, if check accepts it, creates the
	// grant with its first token pair, all in one step. The code is used up
	// even when check fails (its error is returned). A second use revokes the
	// grant made by the first and returns ErrOAuthReused. Unknown code:
	// ErrNotFound. check must not call the store.
	RedeemOAuthCode(ctx context.Context, codeHash string, now time.Time, check func(*OAuthCode) error, p OAuthPair) (*OAuthGrant, error)

	// RotateOAuthRefresh swaps a refresh token for a new pair in one step.
	// ErrNotFound: unknown, expired or revoked. ErrOAuthReused: it was already
	// swapped, and the grant is now revoked. When check fails nothing changes
	// and its error is returned. check must not call the store.
	RotateOAuthRefresh(ctx context.Context, refreshHash string, now time.Time, check func(*OAuthGrant) error, p OAuthPair) (*OAuthGrant, error)

	// OAuthAccessUser resolves a live access token and records the use.
	OAuthAccessUser(ctx context.Context, accessHash string, now time.Time) (*User, *OAuthGrant, error)

	// ListOAuthGrants returns the user's live grants, newest first.
	ListOAuthGrants(ctx context.Context, userID int64, now time.Time) ([]OAuthGrant, error)
	// RevokeOAuthGrant ends one of the user's grants; ErrNotFound if it is not theirs.
	RevokeOAuthGrant(ctx context.Context, userID, grantID int64, now time.Time) error
	// RevokeOAuthToken ends the grant an access or refresh token belongs to,
	// if it belongs to clientID; ErrNotFound otherwise.
	RevokeOAuthToken(ctx context.Context, tokenHash, clientID string, now time.Time) error

	// PurgeOAuth deletes expired tokens, codes a day after they expired (so a
	// late second use is still noticed), grants that ended before
	// grantCutoff, and clients registered before clientCutoff that no grant
	// or code refers to.
	PurgeOAuth(ctx context.Context, now, grantCutoff, clientCutoff time.Time) error
}
