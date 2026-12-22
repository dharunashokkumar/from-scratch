// Package auth: passwords (argon2id), browser sessions, API tokens, device-code
// login, and HTTP middleware.
//
// SKELETON (owned by platform core). The server workstream implements Service
// (service.go) satisfying Authenticator; the web UI depends only on this file.
package auth

import (
	"context"
	"net/http"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

type ctxKey struct{}

// WithUser stores the authenticated user in ctx.
func WithUser(ctx context.Context, u *store.User) context.Context {
	return context.WithValue(ctx, ctxKey{}, u)
}

// UserFrom returns the authenticated user or nil.
func UserFrom(ctx context.Context) *store.User {
	u, _ := ctx.Value(ctxKey{}).(*store.User)
	return u
}

// SessionCookie is the browser session cookie name.
const SessionCookie = "fs_session"

// Authenticator is what the web UI and API handlers need.
type Authenticator interface {
	// Register creates a user (see Service.Register for who becomes owner) and returns a
	// new session token for the browser cookie.
	Register(ctx context.Context, email, name, password string) (sessionToken string, u *store.User, err error)
	// Login checks the password and returns a new session token.
	Login(ctx context.Context, email, password string) (sessionToken string, u *store.User, err error)
	Logout(ctx context.Context, sessionToken string) error

	// SetSessionCookie / ClearSessionCookie write the cookie (HttpOnly, SameSite=Lax, Secure per config).
	SetSessionCookie(w http.ResponseWriter, token string)
	ClearSessionCookie(w http.ResponseWriter)

	// CreateAPIToken returns the raw token once (prefix "fst_").
	CreateAPIToken(ctx context.Context, u *store.User, name string) (raw string, t *store.APIToken, err error)

	// Device flow, browser side.
	LookupDevice(ctx context.Context, userCode string) (*store.DeviceCode, error)
	ApproveDevice(ctx context.Context, userCode string, u *store.User) error
	DenyDevice(ctx context.Context, userCode string) error

	// Middleware.
	// LoadUser resolves the user from the session cookie or an
	// "Authorization: Bearer <token>" header and puts it in the request ctx
	// (WithUser). Never rejects.
	LoadUser(next http.Handler) http.Handler
	// RequireUser: HTML requests without a user are redirected to
	// /login?next=<path>; requests under /api/ or /mcp get 401 JSON.
	RequireUser(next http.Handler) http.Handler
	// RequireOwner: like RequireUser, plus 403 if role != owner.
	RequireOwner(next http.Handler) http.Handler
	// CSRF: for cookie-authenticated unsafe methods, require a matching
	// "csrf" form field or X-CSRF-Token header (htmx sends it via hx-headers).
	// Bearer-authenticated requests are exempt.
	CSRFToken(r *http.Request) string
}

// Errors returned by Register/Login.
var (
	ErrBadCredentials     = errStr("invalid email or password")
	ErrEmailTaken         = errStr("email already registered")
	ErrWeakPassword       = errStr("password must be at least 10 characters")
	ErrRegistrationClosed = errStr("registration is invite-only")
)

type errStr string

func (e errStr) Error() string { return string(e) }
