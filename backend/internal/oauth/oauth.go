// Package oauth is the OAuth 2.1 authorization server for the remote MCP
// server at /mcp. A learner pastes https://<host>/mcp into claude.ai; Claude
// then finds everything else by itself:
//
//	POST /mcp                                      -> 401 + WWW-Authenticate: resource_metadata
//	GET  /.well-known/oauth-protected-resource/mcp -> which server issues tokens (RFC 9728)
//	GET  /.well-known/oauth-authorization-server   -> its endpoints (RFC 8414)
//	POST /oauth/register                           -> client_id (RFC 7591)
//	GET  /oauth/authorize                          -> consent page (package web), PKCE S256
//	POST /oauth/token                              -> access + refresh token
//	POST /mcp with the access token
//
// It follows the MCP authorization spec, revision 2026-07-28. Access tokens
// work on /mcp only: they live in their own table, which the website and /api
// never look at.
package oauth

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
	"github.com/dharunashokkumar/from-scratch/backend/protocol"
)

// Endpoint paths.
const (
	PathResourceMeta = "/.well-known/oauth-protected-resource"
	PathServerMeta   = "/.well-known/oauth-authorization-server"
	PathRegister     = "/oauth/register"
	PathAuthorize    = "/oauth/authorize"
	PathToken        = "/oauth/token"
	PathRevoke       = "/oauth/revoke"
)

// Scope is the only scope: use the learner tools at /mcp.
const Scope = "learn"

// Prefixes of the raw values, so a leaked one is easy to recognise.
const (
	clientPrefix  = "fsc_"
	codePrefix    = "fsa_"
	accessPrefix  = "fso_"
	refreshPrefix = "fsr_"
)

// Lifetimes.
const (
	CodeTTL    = time.Minute
	AccessTTL  = time.Hour
	RefreshTTL = 60 * 24 * time.Hour // since the last refresh

	unusedClientTTL = 24 * time.Hour       // registered, never approved by anyone
	endedGrantTTL   = 180 * 24 * time.Hour // keeps the client known for a reconnect
)

// Limits.
const (
	maxBody         = 16 << 10
	maxRedirectURIs = 5
	maxURLLen       = 1000
	maxStateLen     = 4096
	maxNameLen      = 60
)

// Options configures a Service.
type Options struct {
	BaseURL  string                     // public origin, no trailing slash; also the issuer
	Now      func() time.Time           // default time.Now
	ClientIP func(*http.Request) string // for the registration limit
	Log      *slog.Logger

	// RegisterLimit is the number of app registrations per IP in 10 minutes
	// (default 60). claude.ai registers from a few shared addresses, so this
	// must not be small.
	RegisterLimit int
}

// Service is the authorization server.
type Service struct {
	st       store.OAuthStore
	opt      Options
	resource string // the MCP server's canonical URI
	limReg   *auth.Limiter
	limGrant *auth.Limiter
}

// New builds the service.
func New(st store.OAuthStore, opt Options) *Service {
	opt.BaseURL = strings.TrimRight(opt.BaseURL, "/")
	if opt.Now == nil {
		opt.Now = time.Now
	}
	if opt.ClientIP == nil {
		opt.ClientIP = func(r *http.Request) string {
			host, _, _ := net.SplitHostPort(r.RemoteAddr)
			return host
		}
	}
	if opt.Log == nil {
		opt.Log = slog.Default()
	}
	if opt.RegisterLimit <= 0 {
		opt.RegisterLimit = 60
	}
	return &Service{
		st: st, opt: opt, resource: opt.BaseURL + protocol.PathMCP,
		limReg:   auth.NewLimiter(opt.RegisterLimit, 10*time.Minute, opt.Now),
		limGrant: auth.NewLimiter(30, time.Hour, opt.Now),
	}
}

// Resource is the URL a learner pastes into claude.ai.
func (s *Service) Resource() string { return s.resource }

// Challenge is the WWW-Authenticate value of a 401 from /mcp for a public
// origin. It tells an MCP client where to start signing in (RFC 9728, 5.1).
func Challenge(baseURL string) string {
	return fmt.Sprintf(`Bearer realm="from-scratch", resource_metadata="%s%s%s", scope="%s"`,
		strings.TrimRight(baseURL, "/"), PathResourceMeta, protocol.PathMCP, Scope)
}

// Purge deletes expired rows and apps nobody approved. Run it regularly.
func (s *Service) Purge(ctx context.Context) error {
	now := s.opt.Now()
	return s.st.PurgeOAuth(ctx, now, now.Add(-endedGrantTTL), now.Add(-unusedClientTTL))
}

// ---- connected apps (Settings) ----

// App is one connected app as the learner sees it in Settings.
type App struct {
	ID         int64
	Name       string // chosen by the app: untrusted text
	Host       string // where it lives, e.g. "claude.ai"
	Local      bool   // a program on the learner's own computer
	CreatedAt  time.Time
	LastUsedAt *time.Time // nil = never
}

// Apps lists the learner's connected apps, newest first.
func (s *Service) Apps(ctx context.Context, userID int64) ([]App, error) {
	gs, err := s.st.ListOAuthGrants(ctx, userID, s.opt.Now())
	if err != nil {
		return nil, err
	}
	out := make([]App, 0, len(gs))
	for _, g := range gs {
		host, local := redirectHost(g.RedirectURI)
		out = append(out, App{ID: g.ID, Name: g.ClientName, Host: host, Local: local, CreatedAt: g.CreatedAt, LastUsedAt: g.LastUsedAt})
	}
	return out, nil
}

// Disconnect ends one connection at once. store.ErrNotFound if it is not the
// learner's.
func (s *Service) Disconnect(ctx context.Context, userID, appID int64) error {
	return s.st.RevokeOAuthGrant(ctx, userID, appID, s.opt.Now())
}

// ---- authorization request ----

// AuthRequest is a checked authorization request, ready for the consent page.
type AuthRequest struct {
	ClientID      string
	ClientName    string
	RedirectURI   string
	RedirectHost  string // shown on the consent page
	Local         bool   // the redirect goes to the learner's own computer
	State         string
	CodeChallenge string
	Scope         string
	Resource      string
}

// RequestError says why an authorization request was refused, in words for
// the person looking at the page.
type RequestError struct{ Msg string }

func (e *RequestError) Error() string { return e.Msg }

func refuse(format string, a ...any) error { return &RequestError{Msg: fmt.Sprintf(format, a...)} }

// authorizeParams are the parameters we read; none may appear twice.
var authorizeParams = []string{"response_type", "client_id", "redirect_uri", "state", "scope", "resource", "code_challenge", "code_challenge_method"}

// codeChallenge is a base64url SHA-256: exactly 43 characters.
var codeChallenge = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)

// CheckRequest validates the parameters of an authorization request. A bad
// one is never answered with a redirect: anyone can register an app, so an
// automatic redirect would turn this address into an open redirector.
func (s *Service) CheckRequest(ctx context.Context, q url.Values) (*AuthRequest, error) {
	for _, p := range authorizeParams {
		if len(q[p]) > 1 {
			return nil, refuse("The app sent %s twice.", p)
		}
	}
	c, err := s.st.OAuthClient(ctx, q.Get("client_id"))
	if errors.Is(err, store.ErrNotFound) {
		return nil, refuse("This app is not known here. Remove the connector in the app and add it again.")
	}
	if err != nil {
		return nil, err
	}
	r := &AuthRequest{
		ClientID: c.ID, ClientName: c.Name, RedirectURI: q.Get("redirect_uri"), State: q.Get("state"),
		CodeChallenge: q.Get("code_challenge"), Scope: Scope, Resource: s.resource,
	}
	if !slices.Contains(c.RedirectURIs, r.RedirectURI) {
		return nil, refuse("The app asked to send you to an address it did not register.")
	}
	r.RedirectHost, r.Local = redirectHost(r.RedirectURI)
	if q.Get("response_type") != "code" {
		return nil, refuse("The app asked for a kind of sign-in this site does not offer.")
	}
	if q.Get("code_challenge_method") != "S256" || !codeChallenge.MatchString(r.CodeChallenge) {
		return nil, refuse("The app did not protect this sign-in with PKCE (S256).")
	}
	if len(r.State) > maxStateLen {
		return nil, refuse("The app sent too much data.")
	}
	if sc := q.Get("scope"); sc != "" && !slices.Contains(strings.Fields(sc), Scope) {
		return nil, refuse("The app asked for a permission that does not exist here.")
	}
	if !s.resourceOK(q.Get("resource")) {
		return nil, refuse("The app wants access to a different server. The address to connect is %s", s.resource)
	}
	return r, nil
}

// resourceOK checks an RFC 8707 resource indicator. This server protects one
// resource, so a client that names none means that one.
func (s *Service) resourceOK(v string) bool {
	if v == "" {
		return true
	}
	u, err := url.Parse(v)
	if err != nil || u.Fragment != "" {
		return false
	}
	u.Scheme, u.Host = strings.ToLower(u.Scheme), strings.ToLower(u.Host)
	return strings.TrimSuffix(u.String(), "/") == s.resource
}

// Form returns the request as query parameters, to rebuild the address of the
// consent page.
func (r *AuthRequest) Form() url.Values {
	return url.Values{
		"response_type": {"code"}, "client_id": {r.ClientID}, "redirect_uri": {r.RedirectURI}, "state": {r.State},
		"code_challenge": {r.CodeChallenge}, "code_challenge_method": {"S256"}, "scope": {r.Scope}, "resource": {r.Resource},
	}
}

// ErrTooMany means the learner approved too many apps in the last hour.
var ErrTooMany = errors.New("too many apps connected in the last hour")

// Approve issues a code for user and returns the address to send the browser to.
func (s *Service) Approve(ctx context.Context, r *AuthRequest, userID int64) (string, error) {
	if !s.limGrant.Take(strconv.FormatInt(userID, 10)) {
		return "", ErrTooMany
	}
	now := s.opt.Now()
	raw := codePrefix + auth.RandToken()
	err := s.st.CreateOAuthCode(ctx, &store.OAuthCode{
		CodeHash: auth.HashToken(raw), ClientID: r.ClientID, UserID: userID, RedirectURI: r.RedirectURI,
		CodeChallenge: r.CodeChallenge, Scope: r.Scope, Resource: r.Resource, CreatedAt: now, ExpiresAt: now.Add(CodeTTL),
	})
	if err != nil {
		return "", fmt.Errorf("oauth: store code: %w", err)
	}
	return s.callback(r, "code", raw), nil
}

// Deny returns the address that tells the app the learner said no.
func (s *Service) Deny(r *AuthRequest) string { return s.callback(r, "error", "access_denied") }

// callback appends the response to the redirect URI. iss (RFC 9207) lets a
// client that talks to several servers notice a mix-up.
func (s *Service) callback(r *AuthRequest, key, value string) string {
	q := url.Values{key: {value}, "iss": {s.opt.BaseURL}}
	if r.State != "" {
		q.Set("state", r.State)
	}
	sep := "?"
	if strings.Contains(r.RedirectURI, "?") {
		sep = "&"
	}
	return r.RedirectURI + sep + q.Encode()
}

// ---- tokens ----

func newPair(now time.Time) (access, refresh string, p store.OAuthPair) {
	access, refresh = accessPrefix+auth.RandToken(), refreshPrefix+auth.RandToken()
	return access, refresh, store.OAuthPair{
		AccessHash: auth.HashToken(access), AccessExpires: now.Add(AccessTTL),
		RefreshHash: auth.HashToken(refresh), RefreshExpires: now.Add(RefreshTTL),
	}
}

// verifierOK checks a PKCE verifier (RFC 7636, 4.6).
func verifierOK(challenge, verifier string) bool {
	if len(verifier) < 43 || len(verifier) > 128 {
		return false
	}
	sum := sha256.Sum256([]byte(verifier))
	return subtle.ConstantTimeCompare([]byte(base64.RawURLEncoding.EncodeToString(sum[:])), []byte(challenge)) == 1
}

// Protect guards the MCP endpoint. A request with an OAuth access token goes
// to next with its user in the context; anything else goes to other, which
// knows API tokens and answers 401 with the challenge.
func (s *Service) Protect(next, other http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		scheme, tok, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		tok = strings.TrimSpace(tok)
		if !strings.EqualFold(scheme, "Bearer") || !strings.HasPrefix(tok, accessPrefix) {
			other.ServeHTTP(w, r)
			return
		}
		u, g, err := s.st.OAuthAccessUser(r.Context(), auth.HashToken(tok), s.opt.Now())
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			s.serverError(w, r, err)
			return
		}
		if err != nil || g.Resource != s.resource {
			w.Header().Set("WWW-Authenticate", Challenge(s.opt.BaseURL)+`, error="invalid_token", error_description="the token is unknown, expired or disconnected"`)
			writeError(w, http.StatusUnauthorized, "invalid_token", "the token is unknown, expired or disconnected")
			return
		}
		next.ServeHTTP(w, r.WithContext(auth.WithUser(r.Context(), u)))
	})
}

// ---- redirect URIs and names ----

var hostname = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9.-]*[A-Za-z0-9])?$`)

func isLoopback(host string) bool { return host == "localhost" || host == "127.0.0.1" || host == "::1" }

// checkRedirectURI accepts https anywhere, and plain http only on the
// learner's own computer.
func checkRedirectURI(raw string) error {
	if raw == "" || len(raw) > maxURLLen {
		return errors.New("must be 1 to 1000 characters")
	}
	for _, r := range raw {
		if r <= ' ' || r > '~' || strings.ContainsRune(`"'<>\^{|}`+"`", r) {
			return errors.New("contains a character that must be percent-encoded")
		}
	}
	u, err := url.Parse(raw)
	switch {
	case err != nil || u.Host == "" || u.Opaque != "":
		return errors.New("must be an absolute URL")
	case strings.Contains(raw, "#"):
		return errors.New("must not have a fragment")
	case u.User != nil:
		return errors.New("must not contain a user name")
	case !hostname.MatchString(u.Hostname()) && u.Hostname() != "::1":
		return errors.New("has a bad host name")
	case u.Scheme == "https", u.Scheme == "http" && isLoopback(u.Hostname()):
		return nil
	}
	return errors.New("must be https, or http on localhost")
}

func redirectHost(raw string) (host string, local bool) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", false
	}
	return u.Host, isLoopback(u.Hostname())
}

// cleanClientName makes an app's own name safe to show: no control or
// invisible characters (which could reorder the text around it), one line.
func cleanClientName(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case !unicode.IsGraphic(r) || r == utf8.RuneError:
			return -1
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > maxNameLen {
		s = strings.TrimSpace(string(r[:maxNameLen]))
	}
	if s == "" {
		return "An app without a name"
	}
	return s
}
