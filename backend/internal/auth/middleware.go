package auth

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
	"github.com/dharunashokkumar/from-scratch/backend/protocol"
)

type authMethod int

const (
	methodNone authMethod = iota
	methodCookie
	methodBearer
)

type authInfo struct {
	method      authMethod
	sessionHash string // cookie sessions
	token       *store.APIToken
}

type infoKey struct{}
type ipKey struct{}

func authInfoFrom(ctx context.Context) *authInfo {
	ai, _ := ctx.Value(infoKey{}).(*authInfo)
	return ai
}

// IsBearer reports whether the request was authenticated with an API token.
func IsBearer(r *http.Request) bool {
	ai := authInfoFrom(r.Context())
	return ai != nil && ai.method == methodBearer
}

// TokenFrom returns the API token used for the request, if any.
func TokenFrom(ctx context.Context) *store.APIToken {
	if ai := authInfoFrom(ctx); ai != nil {
		return ai.token
	}
	return nil
}

// WithClientIP stores the client IP (used for login rate limiting).
func WithClientIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, ipKey{}, ip)
}

func clientIPFrom(ctx context.Context) string {
	ip, _ := ctx.Value(ipKey{}).(string)
	return ip
}

// ClientIP returns the request's client IP. Proxy headers count only with
// TrustProxy: CF-Connecting-IP, which Cloudflare overwrites, else the last
// X-Forwarded-For entry, the one our own proxy added (the client can write
// anything into the earlier ones).
func (s *Service) ClientIP(r *http.Request) string {
	if s.opt.TrustProxy {
		xff := strings.Join(r.Header.Values("X-Forwarded-For"), ",")
		for _, v := range []string{r.Header.Get("CF-Connecting-IP"), xff[strings.LastIndex(xff, ",")+1:]} {
			if a, err := netip.ParseAddr(strings.TrimSpace(v)); err == nil {
				return a.String()
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// LimitDeviceCodes rate-limits POST /api/device/code per client IP: anyone can
// call it without signing in and every call writes a row.
func (s *Service) LimitDeviceCodes(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == protocol.PathDeviceCode && !s.limDevice.Take(IPKey(s.ClientIP(r))) {
			w.Header().Set("Retry-After", "600")
			writeJSONError(w, http.StatusTooManyRequests, "slow_down", "too many device logins from this address, try again in 10 minutes")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func bearerToken(r *http.Request) (string, bool) {
	h := r.Header.Get("Authorization")
	if h == "" {
		return "", false
	}
	scheme, tok, ok := strings.Cut(h, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return "", true // header present but not usable
	}
	return strings.TrimSpace(tok), true
}

// LoadUser resolves the user from "Authorization: Bearer" or the session
// cookie. A request that carries an Authorization header is judged by it
// alone (an invalid bearer token is not rescued by a cookie). Never rejects.
// It also records the client IP for Login's rate limit. Idempotent: a request
// that already went through LoadUser is passed on unchanged.
func (s *Service) LoadUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if authInfoFrom(ctx) != nil {
			next.ServeHTTP(w, r)
			return
		}
		ctx = WithClientIP(ctx, s.ClientIP(r))
		ai := &authInfo{}
		if tok, present := bearerToken(r); present {
			if tok != "" {
				if u, t, err := s.st.TokenUser(ctx, HashToken(tok)); err == nil {
					ai.method, ai.token = methodBearer, t
					ctx = WithUser(ctx, u)
				}
			}
		} else if c, err := r.Cookie(SessionCookie); err == nil && c.Value != "" {
			h := HashToken(c.Value)
			if u, err := s.st.SessionUser(ctx, h, s.now()); err == nil {
				ai.method, ai.sessionHash = methodCookie, h
				ctx = WithUser(ctx, u)
			}
		}
		ctx = context.WithValue(ctx, infoKey{}, ai)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func isMCPPath(p string) bool {
	return p == protocol.PathMCP || strings.HasPrefix(p, protocol.PathMCP+"/")
}

func isAPIPath(p string) bool { return strings.HasPrefix(p, "/api/") || isMCPPath(p) }

func writeJSONError(w http.ResponseWriter, status int, code, desc string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": code, "error_description": desc})
}

func (s *Service) unauthorized(w http.ResponseWriter, r *http.Request) {
	if isAPIPath(r.URL.Path) || IsBearer(r) || r.Header.Get("Authorization") != "" {
		challenge := `Bearer realm="from-scratch"`
		if isMCPPath(r.URL.Path) && s.opt.MCPChallenge != "" {
			challenge = s.opt.MCPChallenge
		}
		w.Header().Set("WWW-Authenticate", challenge)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"unauthorized"}` + "\n"))
		return
	}
	next := "/"
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		next = r.URL.RequestURI()
	}
	loc := "/login?next=" + url.QueryEscape(next)
	if r.Header.Get("HX-Request") == "true" {
		// htmx swaps would land the login page inside a fragment; ask for a full redirect.
		w.Header().Set("HX-Redirect", loc)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	http.Redirect(w, r, loc, http.StatusSeeOther)
}

// RequireUser rejects requests without a user: HTML -> 303 /login?next=...,
// /api/* and /mcp -> 401 JSON. It runs LoadUser itself if needed.
func (s *Service) RequireUser(next http.Handler) http.Handler {
	return s.LoadUser(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if UserFrom(r.Context()) == nil {
			s.unauthorized(w, r)
			return
		}
		next.ServeHTTP(w, r)
	}))
}

// RequireOwner is RequireUser plus 403 for non-owners.
func (s *Service) RequireOwner(next http.Handler) http.Handler {
	return s.RequireUser(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if UserFrom(r.Context()).Role != store.RoleOwner {
			if isAPIPath(r.URL.Path) {
				writeJSONError(w, http.StatusForbidden, "forbidden", "owner only")
				return
			}
			http.Error(w, "Forbidden: owner only", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	}))
}

// CSRFExempt lists POST paths that are never CSRF-checked: login/register
// forms (protected by SameSite=Lax only, v0) and the unauthenticated device
// endpoints used by the CLI.
var CSRFExempt = map[string]bool{
	"/login":            true,
	"/register":         true,
	"/api/device/code":  true,
	"/api/device/token": true,
}

// ErrCSRF is returned (as 403) when the CSRF token is missing or wrong.
var ErrCSRF = errors.New("invalid or missing CSRF token")

// CSRF enforces the CSRF token on POST/PUT/PATCH/DELETE requests that are
// authenticated by the session cookie: form field "csrf" or header
// X-CSRF-Token. Bearer and unauthenticated requests pass. Runs LoadUser.
func (s *Service) CSRF(next http.Handler) http.Handler {
	return s.LoadUser(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace:
			next.ServeHTTP(w, r)
			return
		}
		ai := authInfoFrom(r.Context())
		if ai == nil || ai.method != methodCookie || CSRFExempt[r.URL.Path] {
			next.ServeHTTP(w, r)
			return
		}
		got := r.Header.Get("X-CSRF-Token")
		if got == "" {
			got = r.PostFormValue("csrf") // parses urlencoded and multipart bodies
		}
		want := s.csrfFor(ai.sessionHash)
		if got == "" || subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
			if isAPIPath(r.URL.Path) {
				writeJSONError(w, http.StatusForbidden, "csrf", ErrCSRF.Error())
				return
			}
			http.Error(w, "Forbidden: "+ErrCSRF.Error()+". Reload the page and try again.", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	}))
}
