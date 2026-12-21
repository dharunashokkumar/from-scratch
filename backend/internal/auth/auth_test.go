package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/mem"
)

func TestMain(m *testing.M) {
	defaultParams = argon2Params{Memory: 1024, Time: 1, Threads: 1, SaltLen: 16, KeyLen: 32}
	os.Exit(m.Run())
}

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) Now() time.Time      { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) Add(d time.Duration) { c.mu.Lock(); c.t = c.t.Add(d); c.mu.Unlock() }
func newClock() *clock               { return &clock{t: time.Now()} }

func newSvc(t *testing.T, opt Options) (*Service, *mem.Store) {
	t.Helper()
	st := mem.New()
	return NewService(st, opt), st
}

func TestHashVerifyRoundTrip(t *testing.T) {
	h, err := HashPassword("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "$argon2id$v=19$m=1024,t=1,p=1$") {
		t.Fatalf("PHC = %s", h)
	}
	ok, err := VerifyPassword(h, "correct horse battery")
	if err != nil || !ok {
		t.Fatalf("verify: %v %v", ok, err)
	}
	ok, err = VerifyPassword(h, "wrong horse battery")
	if err != nil || ok {
		t.Fatalf("wrong password accepted: %v %v", ok, err)
	}
	h2, _ := HashPassword("correct horse battery")
	if h == h2 {
		t.Fatal("salt not random")
	}
}

func TestDefaultParamsPHC(t *testing.T) {
	h, err := hashWith("0123456789", argon2Params{Memory: 64 * 1024, Time: 3, Threads: 2, SaltLen: 16, KeyLen: 32})
	if err != nil {
		t.Fatal(err)
	}
	p, salt, key, err := parsePHC(h)
	if err != nil {
		t.Fatal(err)
	}
	if p.Memory != 65536 || p.Time != 3 || p.Threads != 2 || len(salt) != 16 || len(key) != 32 {
		t.Fatalf("params %+v salt %d key %d", p, len(salt), len(key))
	}
	if !strings.HasPrefix(h, "$argon2id$v=19$m=65536,t=3,p=2$") || strings.Contains(h, "=") && strings.HasSuffix(h, "=") {
		t.Fatalf("PHC = %s", h)
	}
	if ok, _ := VerifyPassword(h, "0123456789"); !ok {
		t.Fatal("verify with params parsed from string")
	}
}

func TestParsePHCErrors(t *testing.T) {
	good, _ := HashPassword("0123456789")
	parts := strings.Split(good, "$")
	bad := []string{
		"",
		"plain",
		"$argon2i$v=19$m=1024,t=1,p=1$" + parts[4] + "$" + parts[5],
		"$argon2id$v=16$m=1024,t=1,p=1$" + parts[4] + "$" + parts[5],
		"$argon2id$v=19$m=1024,t=1$" + parts[4] + "$" + parts[5],
		"$argon2id$v=19$m=1024,t=1,p=1,x=2$" + parts[4] + "$" + parts[5],
		"$argon2id$v=19$m=x,t=1,p=1$" + parts[4] + "$" + parts[5],
		"$argon2id$v=19$m=1024,t=1,p=1$!!$" + parts[5],
		"$argon2id$v=19$m=99999999,t=1,p=1$" + parts[4] + "$" + parts[5],
	}
	for _, b := range bad {
		if _, _, _, err := parsePHC(b); err == nil {
			t.Errorf("parsePHC(%q) accepted", b)
		}
		if ok, err := VerifyPassword(b, "0123456789"); ok || err == nil {
			t.Errorf("VerifyPassword(%q) = %v, %v", b, ok, err)
		}
	}
}

func TestRegisterLogin(t *testing.T) {
	ctx := context.Background()
	s, st := newSvc(t, Options{})
	if _, _, err := s.Register(ctx, "a@x.dev", "A", "short"); !errors.Is(err, ErrWeakPassword) {
		t.Fatalf("weak: %v", err)
	}
	if _, _, err := s.Register(ctx, "not-an-email", "A", "0123456789"); !errors.Is(err, ErrInvalidEmail) {
		t.Fatalf("email: %v", err)
	}
	tok, u, err := s.Register(ctx, "  Owner@X.dev ", "", "0123456789")
	if err != nil {
		t.Fatal(err)
	}
	if u.Role != store.RoleOwner || u.Email != "owner@x.dev" || u.Name != "owner" || tok == "" {
		t.Fatalf("first user: %+v", u)
	}
	if strings.Contains(u.PasswordHash, "0123456789") || !strings.HasPrefix(u.PasswordHash, "$argon2id$") {
		t.Fatal("password not hashed")
	}
	// first-only: nobody else may register
	if _, _, err := s.Register(ctx, "b@x.dev", "B", "0123456789"); !errors.Is(err, ErrRegistrationClosed) {
		t.Fatalf("second user with first-only: %v", err)
	}
	// open registration: second user is a learner; duplicate email rejected
	s2 := NewService(st, Options{Registration: RegistrationOpen})
	_, u2, err := s2.Register(ctx, "b@x.dev", "B", "0123456789")
	if err != nil || u2.Role != store.RoleLearner {
		t.Fatalf("second user: %+v %v", u2, err)
	}
	if _, _, err := s2.Register(ctx, "B@x.dev", "B", "0123456789"); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("dup: %v", err)
	}

	if _, _, err := s.Login(ctx, "owner@x.dev", "wrongwrongwrong"); !errors.Is(err, ErrBadCredentials) {
		t.Fatalf("wrong password: %v", err)
	}
	if _, _, err := s.Login(ctx, "nobody@x.dev", "0123456789"); !errors.Is(err, ErrBadCredentials) {
		t.Fatalf("unknown user: %v", err)
	}
	tok2, lu, err := s.Login(ctx, "OWNER@x.dev", "0123456789")
	if err != nil || lu.ID != u.ID || tok2 == tok {
		t.Fatalf("login: %v %+v", err, lu)
	}
	if got, err := st.SessionUser(ctx, HashToken(tok2), time.Now()); err != nil || got.ID != u.ID {
		t.Fatalf("session stored by hash: %v", err)
	}
	if err := s.Logout(ctx, tok2); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SessionUser(ctx, HashToken(tok2), time.Now()); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("session after logout: %v", err)
	}
}

func TestLoginRateLimit(t *testing.T) {
	ctx := WithClientIP(context.Background(), "1.2.3.4")
	clk := newClock()
	s, _ := newSvc(t, Options{Now: clk.Now, LoginAttempts: 3, LoginWindow: time.Minute})
	if _, _, err := s.Register(ctx, "a@x.dev", "A", "0123456789"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if _, _, err := s.Login(ctx, "a@x.dev", "nopenopenope"); !errors.Is(err, ErrBadCredentials) {
			t.Fatalf("attempt %d: %v", i, err)
		}
	}
	if _, _, err := s.Login(ctx, "a@x.dev", "0123456789"); !errors.Is(err, ErrTooManyAttempts) {
		t.Fatalf("want rate limit, got %v", err)
	}
	// other IP is not limited
	if _, _, err := s.Login(WithClientIP(context.Background(), "5.6.7.8"), "a@x.dev", "0123456789"); err != nil {
		t.Fatalf("other ip: %v", err)
	}
	clk.Add(2 * time.Minute)
	if _, _, err := s.Login(ctx, "a@x.dev", "0123456789"); err != nil {
		t.Fatalf("after window: %v", err)
	}
}

// testServer: /api/me (RequireUser), /page (RequireUser), /owner (RequireOwner),
// POST /form (CSRF + RequireUser) and /csrf (prints the token).
func testServer(s *Service) *httptest.Server {
	mux := http.NewServeMux()
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("hello " + UserFrom(r.Context()).Email))
	})
	mux.Handle("GET /api/me", s.RequireUser(ok))
	mux.Handle("GET /page", s.RequireUser(ok))
	mux.Handle("GET /owner", s.RequireOwner(ok))
	mux.Handle("POST /form", s.RequireUser(ok))
	mux.Handle("POST /login", ok)
	mux.Handle("GET /csrf", s.RequireUser(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(s.CSRFToken(r)))
	})))
	return httptest.NewServer(s.LoadUser(s.CSRF(mux)))
}

func noRedirect() *http.Client {
	return &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func do(t *testing.T, c *http.Client, method, u string, body string, hdr map[string]string) (*http.Response, string) {
	t.Helper()
	var rd *strings.Reader
	if body != "" {
		rd = strings.NewReader(body)
	} else {
		rd = strings.NewReader("")
	}
	req, _ := http.NewRequest(method, u, rd)
	if body != "" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var b strings.Builder
	buf := make([]byte, 4096)
	for {
		n, err := res.Body.Read(buf)
		b.Write(buf[:n])
		if err != nil {
			break
		}
	}
	return res, b.String()
}

func TestMiddlewareCookieBearerCSRF(t *testing.T) {
	ctx := context.Background()
	s, st := newSvc(t, Options{})
	ts := testServer(s)
	defer ts.Close()
	c := noRedirect()

	// anonymous: HTML redirect vs API 401
	res, _ := do(t, c, "GET", ts.URL+"/page?x=1", "", nil)
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/login?next="+url.QueryEscape("/page?x=1") {
		t.Fatalf("html anon: %d %s", res.StatusCode, res.Header.Get("Location"))
	}
	res, body := do(t, c, "GET", ts.URL+"/api/me", "", nil)
	if res.StatusCode != 401 || !strings.Contains(body, `"error":"unauthorized"`) || !strings.HasPrefix(res.Header.Get("WWW-Authenticate"), "Bearer") {
		t.Fatalf("api anon: %d %s", res.StatusCode, body)
	}
	res, _ = do(t, c, "GET", ts.URL+"/page", "", map[string]string{"HX-Request": "true"})
	if res.StatusCode != 401 || !strings.HasPrefix(res.Header.Get("HX-Redirect"), "/login?next=") {
		t.Fatalf("htmx anon: %d", res.StatusCode)
	}

	// cookie session
	tok, u, err := s.Register(ctx, "o@x.dev", "O", "0123456789")
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	s.SetSessionCookie(rec, tok)
	ck := rec.Result().Cookies()[0]
	if ck.Name != SessionCookie || !ck.HttpOnly || ck.SameSite != http.SameSiteLaxMode || ck.Secure {
		t.Fatalf("cookie %+v", ck)
	}
	cookie := map[string]string{"Cookie": SessionCookie + "=" + tok}
	res, body = do(t, c, "GET", ts.URL+"/page", "", cookie)
	if res.StatusCode != 200 || body != "hello o@x.dev" {
		t.Fatalf("cookie page: %d %s", res.StatusCode, body)
	}
	res, _ = do(t, c, "GET", ts.URL+"/owner", "", cookie)
	if res.StatusCode != 200 {
		t.Fatalf("owner: %d", res.StatusCode)
	}

	// CSRF
	_, csrf := do(t, c, "GET", ts.URL+"/csrf", "", cookie)
	if csrf == "" {
		t.Fatal("empty csrf token")
	}
	res, _ = do(t, c, "POST", ts.URL+"/form", "a=b", cookie)
	if res.StatusCode != 403 {
		t.Fatalf("POST without csrf: %d", res.StatusCode)
	}
	res, _ = do(t, c, "POST", ts.URL+"/form", "csrf=wrong", cookie)
	if res.StatusCode != 403 {
		t.Fatalf("POST wrong csrf: %d", res.StatusCode)
	}
	res, _ = do(t, c, "POST", ts.URL+"/form", "csrf="+url.QueryEscape(csrf), cookie)
	if res.StatusCode != 200 {
		t.Fatalf("POST form csrf: %d", res.StatusCode)
	}
	res, _ = do(t, c, "POST", ts.URL+"/form", "", map[string]string{"Cookie": cookie["Cookie"], "X-CSRF-Token": csrf})
	if res.StatusCode != 200 {
		t.Fatalf("POST header csrf: %d", res.StatusCode)
	}
	res, _ = do(t, c, "POST", ts.URL+"/login", "a=b", cookie)
	if res.StatusCode != 200 {
		t.Fatalf("login exempt: %d", res.StatusCode)
	}

	// bearer
	raw, at, err := s.CreateAPIToken(ctx, u, "laptop")
	if err != nil || !strings.HasPrefix(raw, "fst_") || at.TokenHash != HashToken(raw) {
		t.Fatalf("token: %v %+v", err, at)
	}
	bearer := map[string]string{"Authorization": "Bearer " + raw}
	res, body = do(t, c, "GET", ts.URL+"/api/me", "", bearer)
	if res.StatusCode != 200 || body != "hello o@x.dev" {
		t.Fatalf("bearer: %d %s", res.StatusCode, body)
	}
	res, _ = do(t, c, "POST", ts.URL+"/form", "a=b", bearer)
	if res.StatusCode != 200 {
		t.Fatalf("bearer POST is CSRF-exempt: %d", res.StatusCode)
	}
	// invalid bearer is not rescued by a cookie
	res, _ = do(t, c, "GET", ts.URL+"/api/me", "", map[string]string{"Authorization": "Bearer fst_nope", "Cookie": cookie["Cookie"]})
	if res.StatusCode != 401 {
		t.Fatalf("bad bearer: %d", res.StatusCode)
	}
	if err := st.RevokeAPIToken(ctx, u.ID, at.ID); err != nil {
		t.Fatal(err)
	}
	res, _ = do(t, c, "GET", ts.URL+"/api/me", "", bearer)
	if res.StatusCode != 401 {
		t.Fatalf("revoked bearer: %d", res.StatusCode)
	}

	// learner gets 403 on owner routes
	s2 := NewService(st, Options{Registration: RegistrationOpen})
	ltok, _, err := s2.Register(ctx, "l@x.dev", "L", "0123456789")
	if err != nil {
		t.Fatal(err)
	}
	res, _ = do(t, c, "GET", ts.URL+"/owner", "", map[string]string{"Cookie": SessionCookie + "=" + ltok})
	if res.StatusCode != 403 {
		t.Fatalf("learner owner route: %d", res.StatusCode)
	}

	// expired session
	clk := newClock()
	s3 := NewService(st, Options{Now: clk.Now, SessionTTL: time.Hour})
	_, _, err = s3.Login(ctx, "o@x.dev", "0123456789")
	if err != nil {
		t.Fatal(err)
	}
	stok, _ := s3.newSession(ctx, u.ID)
	ts3 := httptest.NewServer(s3.RequireUser(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})))
	defer ts3.Close()
	clk.Add(2 * time.Hour)
	res, _ = do(t, c, "GET", ts3.URL+"/x", "", map[string]string{"Cookie": SessionCookie + "=" + stok})
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("expired session: %d", res.StatusCode)
	}
}

func TestDeviceFlow(t *testing.T) {
	ctx := context.Background()
	clk := newClock()
	s, st := newSvc(t, Options{Now: clk.Now})
	_, u, err := s.Register(ctx, "o@x.dev", "O", "0123456789")
	if err != nil {
		t.Fatal(err)
	}

	raw, d, err := s.StartDevice(ctx, "laptop")
	if err != nil {
		t.Fatal(err)
	}
	if len(d.UserCode) != 9 || d.UserCode[4] != '-' || NormalizeUserCode(d.UserCode) != d.UserCode {
		t.Fatalf("user code %q", d.UserCode)
	}
	for _, r := range strings.ReplaceAll(d.UserCode, "-", "") {
		if !strings.ContainsRune(userCodeAlphabet, r) {
			t.Fatalf("bad char in %q", d.UserCode)
		}
	}
	if d.DeviceCodeHash != HashToken(raw) || d.ExpiresAt.Sub(d.CreatedAt) != 10*time.Minute {
		t.Fatalf("device %+v", d)
	}

	if _, _, code := s.PollDevice(ctx, raw); code != DeviceErrPending {
		t.Fatalf("first poll: %s", code)
	}
	if _, _, code := s.PollDevice(ctx, raw); code != DeviceErrSlowDown {
		t.Fatalf("fast poll: %s", code)
	}
	clk.Add(5 * time.Second)
	if _, _, code := s.PollDevice(ctx, raw); code != DeviceErrPending {
		t.Fatalf("poll after interval: %s", code)
	}

	// lookup accepts sloppy formatting
	lc := strings.ToLower(strings.ReplaceAll(d.UserCode, "-", " "))
	if got, err := s.LookupDevice(ctx, lc); err != nil || got.DeviceCodeHash != d.DeviceCodeHash {
		t.Fatalf("lookup %q: %v", lc, err)
	}
	if _, err := s.LookupDevice(ctx, "AAAA-AAAA"); err == nil {
		t.Fatal("lookup of bogus code")
	}
	if err := s.ApproveDevice(ctx, lc, u); err != nil {
		t.Fatal(err)
	}
	if err := s.ApproveDevice(ctx, d.UserCode, u); !errors.Is(err, ErrDeviceUsed) {
		t.Fatalf("double approve: %v", err)
	}
	clk.Add(5 * time.Second)
	tok, pu, code := s.PollDevice(ctx, raw)
	if code != "" || !strings.HasPrefix(tok, "fst_") || pu.ID != u.ID {
		t.Fatalf("approved poll: %q %q", tok, code)
	}
	toks, _ := st.ListAPITokens(ctx, u.ID)
	if len(toks) != 1 || toks[0].Name != "cli: laptop" {
		t.Fatalf("tokens %+v", toks)
	}
	if got, _ := st.DeviceByHash(ctx, d.DeviceCodeHash); got.Status != store.DeviceConsumed {
		t.Fatalf("status %s", got.Status)
	}
	clk.Add(5 * time.Second)
	if tok2, _, code := s.PollDevice(ctx, raw); tok2 != "" || code != DeviceErrExpired {
		t.Fatalf("consumed poll: %q %q", tok2, code)
	}

	// denied
	raw2, d2, _ := s.StartDevice(ctx, "")
	if err := s.DenyDevice(ctx, d2.UserCode); err != nil {
		t.Fatal(err)
	}
	if _, _, code := s.PollDevice(ctx, raw2); code != DeviceErrAccessDenied {
		t.Fatalf("denied: %s", code)
	}

	// expired
	raw3, d3, _ := s.StartDevice(ctx, "x")
	clk.Add(11 * time.Minute)
	if _, _, code := s.PollDevice(ctx, raw3); code != DeviceErrExpired {
		t.Fatalf("expired: %s", code)
	}
	if err := s.ApproveDevice(ctx, d3.UserCode, u); !errors.Is(err, ErrDeviceInvalid) {
		t.Fatalf("approve expired: %v", err)
	}

	// unknown
	if _, _, code := s.PollDevice(ctx, "nope"); code != DeviceErrInvalidGrant {
		t.Fatalf("unknown: %s", code)
	}
}
