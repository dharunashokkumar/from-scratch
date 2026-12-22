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
	"strconv"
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
	ErrTooManyAttempts = errStr("too many attempts, try again later")
	ErrBusy            = errStr("the server is busy, try again in a moment")
	ErrPasswordTooLong = errStr("password is too long")
	ErrSamePassword    = errStr("the new password is the same as the old one")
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

	// MCPChallenge is the WWW-Authenticate header of a 401 from /mcp; it
	// points MCP clients at the OAuth server. "" = the plain Bearer challenge.
	MCPChallenge string

	// AllowOwnerSignup lets the first web sign-up become the owner when
	// Registration is open. Without it an open platform only gets an owner from
	// `fromscratch-server create-user --owner`, never from a stranger who
	// happens to be first. first-only and closed are not affected.
	AllowOwnerSignup bool

	// Login rate limit per LoginWindow: at most LoginAttempts failures per
	// IP+email, 5x that per IP (one IP trying many emails) and 10x that per
	// email (many IPs trying one email).
	LoginAttempts int           // default 10
	LoginWindow   time.Duration // default 10 min

	// Registration rate limit: at most RegisterAttempts per IP per hour (a
	// college often shares one IP) and 5 per email per hour.
	RegisterAttempts int // default 30

	DeviceTTL      time.Duration // default 10 min
	DeviceInterval time.Duration // default 5 s
}

// Store is what the auth service needs from the database.
type Store interface {
	store.Store
	store.AccountStore
}

// Service implements Authenticator on top of a Store.
type Service struct {
	st   Store
	opt  Options
	now  func() time.Time
	sec  []byte
	regM sync.Mutex // serialises Register so only one first user becomes owner

	limIPEmail, limIP, limEmail *Limiter // failed logins
	limRegIP, limRegEmail       *Limiter // sign-ups
	limPassword                 *Limiter // failed password changes, per user
	limDevice                   *Limiter // new device codes, per IP

	devMu    sync.Mutex
	lastPoll map[string]time.Time // device code hash -> last poll
}

var _ Authenticator = (*Service)(nil)

// NewService builds the auth service.
func NewService(st Store, cfg Options) *Service {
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
	if cfg.RegisterAttempts <= 0 {
		cfg.RegisterAttempts = 30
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
		limIPEmail:  NewLimiter(cfg.LoginAttempts, cfg.LoginWindow, cfg.Now),
		limIP:       NewLimiter(5*cfg.LoginAttempts, cfg.LoginWindow, cfg.Now),
		limEmail:    NewLimiter(10*cfg.LoginAttempts, cfg.LoginWindow, cfg.Now),
		limRegIP:    NewLimiter(cfg.RegisterAttempts, time.Hour, cfg.Now),
		limRegEmail: NewLimiter(5, time.Hour, cfg.Now),
		limPassword: NewLimiter(cfg.LoginAttempts, cfg.LoginWindow, cfg.Now),
		limDevice:   NewLimiter(30, 10*time.Minute, cfg.Now),
		lastPoll:    map[string]time.Time{},
	}
}

// HashToken returns the SHA-256 hex digest stored for a raw token.
func HashToken(raw string) string {
	h := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(h[:])
}

// RandToken returns 256 random bits as URL-safe text.
func RandToken() string { return randToken() }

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

func checkNewPassword(password string) error {
	if utf8.RuneCountInString(password) < MinPasswordLen {
		return ErrWeakPassword
	}
	if len(password) > MaxPasswordLen {
		return ErrPasswordTooLong
	}
	return nil
}

func cleanName(name, email string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name, _, _ = strings.Cut(email, "@")
	}
	if utf8.RuneCountInString(name) > 100 {
		name = string([]rune(name)[:100])
	}
	return name
}

// Register creates a user from the web form and signs them in. With
// first-only (and closed) the first user ever becomes owner and nobody else
// can register. With open everyone is a learner, unless AllowOwnerSignup is
// set and the platform has no users yet.
func (s *Service) Register(ctx context.Context, email, name, password string) (string, *store.User, error) {
	email = NormalizeEmail(email)
	if !validEmail(email) {
		return "", nil, ErrInvalidEmail
	}
	if err := checkNewPassword(password); err != nil {
		return "", nil, err
	}
	name = cleanName(name, email)

	n, err := s.st.CountUsers(ctx)
	if err != nil {
		return "", nil, err
	}
	if n > 0 && s.opt.Registration != RegistrationOpen {
		return "", nil, ErrRegistrationClosed
	}
	if !s.limRegIP.Take(IPKey(clientIPFrom(ctx))) || !s.limRegEmail.Take(email) {
		return "", nil, ErrTooManyAttempts
	}
	// Hash before the email lookup, so a taken email takes as long to answer
	// as a free one, and outside the lock, so sign-ups do not queue on it.
	phc, err := hashCtx(ctx, password, defaultParams)
	if err != nil {
		return "", nil, err
	}

	s.regM.Lock()
	defer s.regM.Unlock()
	if n, err = s.st.CountUsers(ctx); err != nil {
		return "", nil, err
	}
	if n > 0 && s.opt.Registration != RegistrationOpen {
		return "", nil, ErrRegistrationClosed
	}
	u := &store.User{Email: email, Name: name, PasswordHash: phc, Role: store.RoleLearner}
	if n == 0 && (s.opt.Registration != RegistrationOpen || s.opt.AllowOwnerSignup) {
		err = s.st.CreateOwner(ctx, u)
	} else {
		err = s.st.CreateUser(ctx, u)
	}
	switch {
	case errors.Is(err, store.ErrConflict):
		return "", nil, ErrEmailTaken
	case errors.Is(err, store.ErrOwnerExists): // another process was faster
		return "", nil, ErrRegistrationClosed
	case err != nil:
		return "", nil, err
	}
	tok, err := s.newSession(ctx, u.ID)
	if err != nil {
		return "", nil, err
	}
	return tok, u, nil
}

// CreateUser makes an account with a random password, for the create-user
// command. It ignores the registration mode. owner fails with
// store.ErrOwnerExists when the platform has one.
func (s *Service) CreateUser(ctx context.Context, email, name string, owner bool) (password string, u *store.User, err error) {
	email = NormalizeEmail(email)
	if !validEmail(email) {
		return "", nil, ErrInvalidEmail
	}
	password = randToken()[:24] // 144 bits
	phc, err := hashCtx(ctx, password, defaultParams)
	if err != nil {
		return "", nil, err
	}
	u = &store.User{Email: email, Name: cleanName(name, email), PasswordHash: phc, Role: store.RoleLearner}
	if owner {
		err = s.st.CreateOwner(ctx, u)
	} else {
		err = s.st.CreateUser(ctx, u)
	}
	if errors.Is(err, store.ErrConflict) {
		err = ErrEmailTaken
	}
	if err != nil {
		return "", nil, err
	}
	return password, u, nil
}

// Login checks the password and returns a new session token. Failures are
// rate-limited per client IP (from the request context, see LoadUser), per
// email, and per both.
func (s *Service) Login(ctx context.Context, email, password string) (string, *store.User, error) {
	email = NormalizeEmail(email)
	if !validEmail(email) || len(password) > MaxPasswordLen {
		return "", nil, ErrBadCredentials // no such account can exist
	}
	ip := IPKey(clientIPFrom(ctx))
	both := ip + "|" + email
	if !s.limIP.Take(ip) {
		return "", nil, ErrTooManyAttempts
	}
	if !s.limIPEmail.Take(both) {
		s.limIP.Release(ip)
		return "", nil, ErrTooManyAttempts
	}
	if !s.limEmail.Take(email) {
		s.limIP.Release(ip)
		s.limIPEmail.Release(both)
		return "", nil, ErrTooManyAttempts
	}
	notCounted := func() { // the attempt was not a wrong password
		s.limIP.Release(ip)
		s.limIPEmail.Release(both)
		s.limEmail.Release(email)
	}

	u, err := s.st.UserByEmail(ctx, email)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		notCounted()
		return "", nil, err
	}
	phc := dummyPHC()
	if u != nil {
		phc = u.PasswordHash
	}
	ok, err := verifyCtx(ctx, phc, password)
	if errors.Is(err, ErrBusy) || ctx.Err() != nil {
		notCounted()
		return "", nil, errors.Join(err, ctx.Err())
	}
	if err != nil || !ok || u == nil {
		return "", nil, ErrBadCredentials
	}
	notCounted()
	s.limIPEmail.Reset(both)
	tok, err := s.newSession(ctx, u.ID)
	if err != nil {
		return "", nil, err
	}
	return tok, u, nil
}

// ChangePassword sets a new password after checking the current one, and signs
// out every other browser. sessionToken is the raw cookie value of the session
// that stays signed in. API tokens and connected apps are not touched.
func (s *Service) ChangePassword(ctx context.Context, userID int64, sessionToken, current, next string) error {
	if err := checkNewPassword(next); err != nil {
		return err
	}
	if len(current) > MaxPasswordLen {
		return ErrBadCredentials
	}
	key := strconv.FormatInt(userID, 10)
	if !s.limPassword.Take(key) {
		return ErrTooManyAttempts
	}
	u, err := s.st.UserByID(ctx, userID)
	if err != nil {
		s.limPassword.Release(key)
		return err
	}
	ok, err := verifyCtx(ctx, u.PasswordHash, current)
	if errors.Is(err, ErrBusy) || ctx.Err() != nil {
		s.limPassword.Release(key)
		return errors.Join(err, ctx.Err())
	}
	if err != nil || !ok {
		return ErrBadCredentials
	}
	s.limPassword.Release(key)
	if current == next {
		return ErrSamePassword
	}
	phc, err := hashCtx(ctx, next, defaultParams)
	if err != nil {
		return err
	}
	return s.st.ChangePassword(ctx, userID, phc, HashToken(sessionToken))
}

// PurgeExpired deletes sessions and device codes that ended over a day ago.
func (s *Service) PurgeExpired(ctx context.Context) error {
	return s.st.PurgeLogins(ctx, s.now().Add(-24*time.Hour))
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
