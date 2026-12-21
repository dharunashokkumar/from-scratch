package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// Registration modes.
const (
	RegistrationOpen      = "open"       // anyone may register
	RegistrationFirstOnly = "first-only" // only the first user (owner) may self-register
	RegistrationClosed    = "closed"     // v0: treated like first-only
)

// APITokenPrefix starts every raw API token.
const APITokenPrefix = "fst_"

// Extra errors (beyond iface.go).
var (
	ErrTooManyAttempts = errStr("too many login attempts, try again later")
	ErrInvalidEmail    = errStr("enter a valid email address")
	ErrDeviceInvalid   = errStr("unknown or expired code")
	ErrDeviceUsed      = errStr("this code was already used")
)

// Options configures a Service.
type Options struct {
	CookieSecure bool
	SessionTTL   time.Duration // default 30 days
	Registration string        // open | first-only (default) | closed
	Now          func() time.Time
	Secret       []byte // HMAC key for CSRF tokens; nil = random per process
	TrustProxy   bool   // client IP from CF-Connecting-IP / X-Forwarded-For

	// Login rate limit: at most LoginAttempts failures per IP+email per LoginWindow.
	LoginAttempts int           // default 10
	LoginWindow   time.Duration // default 10 min

	DeviceTTL      time.Duration // default 10 min
	DeviceInterval time.Duration // default 5 s
}

// Service implements Authenticator on top of a store.Store.
type Service struct {
	st   store.Store
	opt  Options
	now  func() time.Time
	sec  []byte
	regM sync.Mutex // serialises Register so only one first user becomes owner

	limiter *limiter

	devMu    sync.Mutex
	lastPoll map[string]time.Time // device code hash -> last poll
}

var _ Authenticator = (*Service)(nil)

// NewService builds the auth service.
func NewService(st store.Store, cfg Options) *Service {
	if cfg.SessionTTL <= 0 {
		cfg.SessionTTL = 30 * 24 * time.Hour
	}
	if cfg.Registration == "" {
		cfg.Registration = RegistrationFirstOnly
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.LoginAttempts <= 0 {
		cfg.LoginAttempts = 10
	}
	if cfg.LoginWindow <= 0 {
		cfg.LoginWindow = 10 * time.Minute
	}
	if cfg.DeviceTTL <= 0 {
		cfg.DeviceTTL = 10 * time.Minute
	}
	if cfg.DeviceInterval <= 0 {
		cfg.DeviceInterval = 5 * time.Second
	}
	sec := cfg.Secret
	if len(sec) == 0 {
		sec = make([]byte, 32)
		if _, err := rand.Read(sec); err != nil {
			panic(err)
		}
	}
	return &Service{
		st: st, opt: cfg, now: cfg.Now, sec: sec,
		limiter:  newLimiter(cfg.LoginAttempts, cfg.LoginWindow, cfg.Now),
		lastPoll: map[string]time.Time{},
	}
}

// HashToken returns the SHA-256 hex digest stored for a raw token.
func HashToken(raw string) string {
	h := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(h[:])
}

func randToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand never fails on supported platforms
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// NormalizeEmail trims and lower-cases an email address.
func NormalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

func validEmail(e string) bool {
	if len(e) > 254 || strings.ContainsAny(e, " \t\r\n<>\"") {
		return false
	}
	local, domain, ok := strings.Cut(e, "@")
	return ok && local != "" && domain != "" && !strings.Contains(domain, "@") && !strings.HasPrefix(domain, ".") && !strings.HasSuffix(domain, ".")
}

// Register creates a user; the first user ever becomes owner.
func (s *Service) Register(ctx context.Context, email, name, password string) (string, *store.User, error) {
	email = NormalizeEmail(email)
	if !validEmail(email) {
		return "", nil, ErrInvalidEmail
	}
	if utf8.RuneCountInString(password) < MinPasswordLen {
		return "", nil, ErrWeakPassword
	}
	if len(password) > 1024 {
		return "", nil, errStr("password is too long")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name, _, _ = strings.Cut(email, "@")
	}
	if utf8.RuneCountInString(name) > 100 {
		name = string([]rune(name)[:100])
	}

	s.regM.Lock()
	defer s.regM.Unlock()
	n, err := s.st.CountUsers(ctx)
	if err != nil {
		return "", nil, err
	}
	if n > 0 && s.opt.Registration != RegistrationOpen {
		return "", nil, ErrRegistrationClosed
	}
	if _, err := s.st.UserByEmail(ctx, email); err == nil {
		return "", nil, ErrEmailTaken
	} else if !errors.Is(err, store.ErrNotFound) {
		return "", nil, err
	}
	phc, err := HashPassword(password)
	if err != nil {
		return "", nil, err
	}
	role := store.RoleLearner
	if n == 0 {
		role = store.RoleOwner
	}
	u := &store.User{Email: email, Name: name, PasswordHash: phc, Role: role}
	if err := s.st.CreateUser(ctx, u); err != nil {
		if errors.Is(err, store.ErrConflict) {
			return "", nil, ErrEmailTaken
		}
		return "", nil, err
	}
	tok, err := s.newSession(ctx, u.ID)
	if err != nil {
		return "", nil, err
	}
	return tok, u, nil
}

// Login checks the password and returns a new session token. Failures are
// rate-limited per client IP (from the request context, see LoadUser) + email.
func (s *Service) Login(ctx context.Context, email, password string) (string, *store.User, error) {
	email = NormalizeEmail(email)
	key := clientIPFrom(ctx) + "|" + email
	if !s.limiter.allow(key) {
		return "", nil, ErrTooManyAttempts
	}
	u, err := s.st.UserByEmail(ctx, email)
	if err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			return "", nil, err
		}
		_, _ = VerifyPassword(dummyPHC(), password)
		s.limiter.fail(key)
		return "", nil, ErrBadCredentials
	}
	ok, err := VerifyPassword(u.PasswordHash, password)
	if err != nil || !ok {
		s.limiter.fail(key)
		return "", nil, ErrBadCredentials
	}
	s.limiter.reset(key)
	tok, err := s.newSession(ctx, u.ID)
	if err != nil {
		return "", nil, err
	}
	return tok, u, nil
}

func (s *Service) newSession(ctx context.Context, userID int64) (string, error) {
	raw := randToken()
	now := s.now()
	err := s.st.CreateSession(ctx, &store.Session{TokenHash: HashToken(raw), UserID: userID, ExpiresAt: now.Add(s.opt.SessionTTL), CreatedAt: now})
	return raw, err
}

// Logout deletes the session.
func (s *Service) Logout(ctx context.Context, sessionToken string) error {
	if sessionToken == "" {
		return nil
	}
	err := s.st.DeleteSession(ctx, HashToken(sessionToken))
	if errors.Is(err, store.ErrNotFound) {
		return nil
	}
	return err
}

// SetSessionCookie writes the session cookie.
func (s *Service) SetSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name: SessionCookie, Value: token, Path: "/",
		MaxAge: int(s.opt.SessionTTL / time.Second), HttpOnly: true,
		Secure: s.opt.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
}

// ClearSessionCookie removes the session cookie.
func (s *Service) ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: SessionCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true,
		Secure: s.opt.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
}

// CreateAPIToken creates a bearer token; the raw value is returned once.
func (s *Service) CreateAPIToken(ctx context.Context, u *store.User, name string) (string, *store.APIToken, error) {
	if u == nil {
		return "", nil, errStr("no user")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = "token"
	}
	if utf8.RuneCountInString(name) > 100 {
		name = string([]rune(name)[:100])
	}
	raw := APITokenPrefix + randToken()
	t := &store.APIToken{UserID: u.ID, Name: name, TokenHash: HashToken(raw), CreatedAt: s.now()}
	if err := s.st.CreateAPIToken(ctx, t); err != nil {
		return "", nil, err
	}
	return raw, t, nil
}

// csrfFor derives the CSRF token for a session token hash.
func (s *Service) csrfFor(sessionHash string) string {
	m := hmac.New(sha256.New, s.sec)
	m.Write([]byte("csrf:"))
	m.Write([]byte(sessionHash))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// CSRFToken returns the CSRF token for the request's cookie session, or "".
func (s *Service) CSRFToken(r *http.Request) string {
	ai := authInfoFrom(r.Context())
	if ai == nil || ai.method != methodCookie {
		return ""
	}
	return s.csrfFor(ai.sessionHash)
}
