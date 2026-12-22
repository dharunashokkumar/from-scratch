package web

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/api"
	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/learn"
	"github.com/dharunashokkumar/from-scratch/backend/internal/mcpserver"
	"github.com/dharunashokkumar/from-scratch/backend/internal/oauth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/mem"
)

const (
	claudeCallback = "https://claude.ai/api/mcp/auth_callback"
	pw             = "0123456789"
	verifier       = "a-verifier-that-is-long-enough-to-pass-the-43-check"
)

func challengeOf(v string) string {
	sum := sha256.Sum256([]byte(v))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

type testClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *testClock) Now() time.Time      { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *testClock) Add(d time.Duration) { c.mu.Lock(); defer c.mu.Unlock(); c.t = c.t.Add(d) }

// stack is the real site on one mux: pages, /api, /mcp and OAuth, wired like
// cmd/server, on the in-memory store.
type stack struct {
	t    *testing.T
	url  string
	st   *mem.Store
	auth *auth.Service
	clk  *testClock
}

func newStack(t *testing.T) *stack {
	t.Helper()
	srv := httptest.NewUnstartedServer(nil)
	x := &stack{t: t, url: "http://" + srv.Listener.Addr().String(), st: mem.New(), clk: &testClock{t: time.Now()}}
	x.auth = auth.NewService(x.st, auth.Options{Registration: auth.RegistrationOpen, Now: x.clk.Now, MCPChallenge: oauth.Challenge(x.url)})
	oa := oauth.New(x.st, oauth.Options{BaseURL: x.url, Now: x.clk.Now, RegisterLimit: 20})
	lib := func() *content.Library { return &content.Library{Lessons: map[string]*content.Lesson{}} }
	hub := &fakeHub{st: x.st}
	ws, err := New(Deps{Store: x.st, Auth: x.auth, Jobs: hub, Lib: lib, OAuth: oa, BaseURL: x.url})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	ws.Routes(mux)
	api.New(api.Deps{Store: x.st, Auth: x.auth, Jobs: hub, Lib: lib, BaseURL: x.url}).Routes(mux)
	oa.Routes(mux)
	tools := mcpserver.Handler(mcpserver.Deps{Store: x.st, Lib: lib, Learn: learn.New(x.st)})
	mux.Handle("/mcp", oa.Protect(tools, x.auth.LoadUser(x.auth.RequireUser(tools))))
	srv.Config.Handler = mux
	srv.Start()
	t.Cleanup(srv.Close)
	return x
}

func (x *stack) req(method, path, contentType, body, bearer string) (*http.Response, map[string]any) {
	x.t.Helper()
	r, err := http.NewRequest(method, x.url+path, strings.NewReader(body))
	if err != nil {
		x.t.Fatal(err)
	}
	if contentType != "" {
		r.Header.Set("Content-Type", contentType)
	}
	if bearer != "" {
		r.Header.Set("Authorization", "Bearer "+bearer)
	}
	r.Header.Set("Accept", "application/json, text/event-stream")
	res, err := browser(x.t).Do(r)
	if err != nil {
		x.t.Fatal(err)
	}
	var m map[string]any
	_ = json.Unmarshal([]byte(readAll(x.t, res)), &m)
	return res, m
}

func (x *stack) registerApp(uris ...string) string {
	x.t.Helper()
	b, _ := json.Marshal(map[string]any{"client_name": "Claude", "redirect_uris": uris, "grant_types": []string{"authorization_code", "refresh_token"},
		"response_types": []string{"code"}, "token_endpoint_auth_method": "none"})
	res, m := x.req("POST", oauth.PathRegister, "application/json", string(b), "")
	id, _ := m["client_id"].(string)
	if res.StatusCode != 201 || id == "" || m["client_secret"] != nil || m["token_endpoint_auth_method"] != "none" {
		x.t.Fatalf("register: %d %v", res.StatusCode, m)
	}
	return id
}

func (x *stack) authorizeParams(client string) url.Values {
	return url.Values{"response_type": {"code"}, "client_id": {client}, "redirect_uri": {claudeCallback}, "state": {"st&ate"},
		"code_challenge": {challengeOf(verifier)}, "code_challenge_method": {"S256"}, "scope": {"learn"}, "resource": {x.url + "/mcp"}}
}

var hiddenField = regexp.MustCompile(`<input type="hidden" name="([^"]+)" value="([^"]*)">`)

func hiddenFields(body string) url.Values {
	v := url.Values{}
	form := body[strings.Index(body, `action="/oauth/authorize"`):]
	for _, m := range hiddenField.FindAllStringSubmatch(form, -1) {
		v.Set(m[1], strings.NewReplacer("&amp;", "&", "&#43;", "+", "&#34;", `"`, "&#39;", "'").Replace(m[2]))
	}
	return v
}

// decide opens the consent page and presses a button; it returns the
// parameters the app gets back.
func (x *stack) decide(c *http.Client, params url.Values, action string) url.Values {
	x.t.Helper()
	res, body := getPage(x.t, c, x.url+oauth.PathAuthorize+"?"+params.Encode())
	if res.StatusCode != 200 {
		x.t.Fatalf("consent page: %d\n%s", res.StatusCode, body)
	}
	form := hiddenFields(body)
	form.Set("action", action)
	res, body = postForm(x.t, c, x.url+oauth.PathAuthorize, form)
	refresh, ok := strings.CutPrefix(res.Header.Get("Refresh"), "0;url=")
	if res.StatusCode != 200 || !ok || res.Header.Get("Location") != "" {
		x.t.Fatalf("%s: %d Refresh=%q\n%s", action, res.StatusCode, refresh, body)
	}
	if !strings.HasPrefix(refresh, params.Get("redirect_uri")+"?") {
		x.t.Fatalf("sent to %q", refresh)
	}
	if !strings.Contains(body, "Go back to the app") {
		x.t.Error("no link for browsers without Refresh")
	}
	u, err := url.Parse(refresh)
	if err != nil {
		x.t.Fatal(err)
	}
	return u.Query()
}

func (x *stack) token(form url.Values) (*http.Response, map[string]any) {
	x.t.Helper()
	return x.req("POST", oauth.PathToken, "application/x-www-form-urlencoded", form.Encode(), "")
}

func (x *stack) codeForm(client, code string) url.Values {
	return url.Values{"grant_type": {"authorization_code"}, "client_id": {client}, "code": {code}, "redirect_uri": {claudeCallback},
		"code_verifier": {verifier}, "resource": {x.url + "/mcp"}}
}

func (x *stack) refreshForm(client, tok string) url.Values {
	return url.Values{"grant_type": {"refresh_token"}, "client_id": {client}, "refresh_token": {tok}, "resource": {x.url + "/mcp"}}
}

// connect runs the whole flow for a signed-in browser.
func (x *stack) connect(c *http.Client, client string) (access, refresh string) {
	x.t.Helper()
	code := x.decide(c, x.authorizeParams(client), "allow").Get("code")
	res, m := x.token(x.codeForm(client, code))
	if res.StatusCode != 200 {
		x.t.Fatalf("token: %d %v", res.StatusCode, m)
	}
	access, _ = m["access_token"].(string)
	refresh, _ = m["refresh_token"].(string)
	return access, refresh
}

const whoami = `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"my_state","arguments":{}}}`

func (x *stack) mcp(tok string) (*http.Response, string) {
	x.t.Helper()
	res, m := x.req("POST", "/mcp", "application/json", whoami, tok)
	b, _ := json.Marshal(m)
	return res, string(b)
}

func (x *stack) user(email string) *http.Client {
	x.t.Helper()
	c := browser(x.t)
	signUp(x.t, c, x.url, email, pw)
	return c
}

func wantOAuthErr(t *testing.T, what string, res *http.Response, m map[string]any, status int, code string) {
	t.Helper()
	if res.StatusCode != status || m["error"] != code {
		t.Errorf("%s: %d %v, want %d %s", what, res.StatusCode, m, status, code)
	}
	if m["access_token"] != nil {
		t.Errorf("%s: a token came with the error", what)
	}
}

// The way claude.ai does it, starting from nothing but the URL. The learner
// has no account yet and signs up on the way.
func TestOAuthHappyPath(t *testing.T) {
	x := newStack(t)

	// 1. No token: 401 that points at the metadata.
	res, _ := x.mcp("")
	ch := res.Header.Get("WWW-Authenticate")
	m := regexp.MustCompile(`resource_metadata="([^"]+)"`).FindStringSubmatch(ch)
	if res.StatusCode != 401 || m == nil || !strings.Contains(ch, `scope="learn"`) {
		t.Fatalf("401: %d %q", res.StatusCode, ch)
	}

	// 2. Metadata, at the pointer and at both well-known addresses.
	for _, p := range []string{strings.TrimPrefix(m[1], x.url), "/.well-known/oauth-protected-resource"} {
		res, doc := x.req("GET", p, "", "", "")
		as, _ := doc["authorization_servers"].([]any)
		if res.StatusCode != 200 || doc["resource"] != x.url+"/mcp" || len(as) != 1 || as[0] != x.url {
			t.Fatalf("%s: %d %v", p, res.StatusCode, doc)
		}
	}
	_, as := x.req("GET", "/.well-known/oauth-authorization-server", "", "", "")
	for k, want := range map[string]any{
		"issuer": x.url, "authorization_endpoint": x.url + "/oauth/authorize", "token_endpoint": x.url + "/oauth/token",
		"registration_endpoint": x.url + "/oauth/register", "authorization_response_iss_parameter_supported": true,
	} {
		if as[k] != want {
			t.Errorf("metadata %s = %v, want %v", k, as[k], want)
		}
	}
	if b, _ := json.Marshal(as["code_challenge_methods_supported"]); string(b) != `["S256"]` {
		t.Errorf("PKCE methods %s", b)
	}

	// 3. Register, open the consent page signed out, sign up, come back.
	client := x.registerApp(claudeCallback)
	params := x.authorizeParams(client)
	c := browser(t)
	res, _ = getPage(t, c, x.url+oauth.PathAuthorize+"?"+params.Encode())
	loc, err := url.Parse(res.Header.Get("Location"))
	if err != nil || res.StatusCode != 303 || loc.Path != "/login" {
		t.Fatalf("signed out: %d %v", res.StatusCode, loc)
	}
	_, body := getPage(t, c, x.url+loc.String())
	signup := regexp.MustCompile(`href="(/register\?next=[^"]+)"`).FindStringSubmatch(body)
	if signup == nil {
		t.Fatal("the login page does not carry next to the sign-up page")
	}
	_, body = getPage(t, c, x.url+strings.ReplaceAll(signup[1], "&amp;", "&"))
	next := regexp.MustCompile(`name="next" value="([^"]+)"`).FindStringSubmatch(body)
	if next == nil {
		t.Fatal("no next on the sign-up page")
	}
	res, _ = postForm(t, c, x.url+"/register", url.Values{"email": {"a@x.dev"}, "name": {"A"}, "password": {pw},
		"next": {strings.ReplaceAll(next[1], "&amp;", "&")}})
	back, err := url.Parse(res.Header.Get("Location"))
	if err != nil || back.Path != oauth.PathAuthorize || back.Query().Encode() != params.Encode() {
		t.Fatalf("after sign-up: %v\nwant the consent page with %s", back, params.Encode())
	}

	// 4. The consent page says who, where and what, and cannot be framed.
	res, body = getPage(t, c, x.url+back.String())
	for _, want := range []string{"Connect Claude?", "claude.ai", "a@x.dev", "your learning history", "see or change your password"} {
		if !strings.Contains(body, want) {
			t.Errorf("consent page lacks %q", want)
		}
	}
	if res.Header.Get("X-Frame-Options") != "DENY" || !strings.Contains(strings.Join(res.Header.Values("Content-Security-Policy"), ","), "frame-ancestors 'none'") {
		t.Errorf("consent page can be framed: %v", res.Header)
	}

	// 5. Allow. The app gets a code, its state and our issuer.
	got := x.decide(c, params, "allow")
	if got.Get("code") == "" || got.Get("state") != "st&ate" || got.Get("iss") != x.url || got.Has("error") {
		t.Fatalf("callback %v", got)
	}

	// 6. Exchange, then use the tools as this learner.
	res, tok := x.token(x.codeForm(client, got.Get("code")))
	access, _ := tok["access_token"].(string)
	refresh, _ := tok["refresh_token"].(string)
	if res.StatusCode != 200 || access == "" || refresh == "" || tok["token_type"] != "Bearer" || tok["expires_in"] != 3600.0 ||
		tok["scope"] != "learn" || res.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("token: %d %v", res.StatusCode, tok)
	}
	if res, body := x.mcp(access); res.StatusCode != 200 || !strings.Contains(body, "a@x.dev") {
		t.Fatalf("tool call: %d %s", res.StatusCode, body)
	}

	// 7. An hour later the access token is dead and the refresh token works.
	x.clk.Add(61 * time.Minute)
	if res, _ := x.mcp(access); res.StatusCode != 401 || !strings.Contains(res.Header.Get("WWW-Authenticate"), `error="invalid_token"`) {
		t.Fatalf("expired access token: %d", res.StatusCode)
	}
	res, tok = x.token(x.refreshForm(client, refresh))
	access2, _ := tok["access_token"].(string)
	if res.StatusCode != 200 || tok["refresh_token"] == refresh {
		t.Fatalf("refresh: %d %v", res.StatusCode, tok)
	}
	if res, _ := x.mcp(access2); res.StatusCode != 200 {
		t.Fatalf("refreshed token: %d", res.StatusCode)
	}
}

func TestOAuthAuthorizeRefusals(t *testing.T) {
	x := newStack(t)
	client := x.registerApp(claudeCallback, "https://claude.ai/other?x=1")
	c := x.user("a@x.dev")
	set := func(k string, v ...string) func(url.Values) { return func(q url.Values) { q[k] = v } }
	for name, change := range map[string]func(url.Values){
		"unknown client":           set("client_id", "fsc_nope"),
		"no client":                set("client_id"),
		"other redirect":           set("redirect_uri", "https://evil.example/cb"),
		"no redirect":              set("redirect_uri"),
		"redirect plus slash":      set("redirect_uri", claudeCallback+"/"),
		"redirect plus query":      set("redirect_uri", claudeCallback+"?a=b"),
		"redirect in other case":   set("redirect_uri", "https://claude.ai/API/mcp/auth_callback"),
		"implicit flow":            set("response_type", "token"),
		"no PKCE":                  set("code_challenge"),
		"plain PKCE":               set("code_challenge_method", "plain"),
		"PKCE method left out":     set("code_challenge_method"),
		"short challenge":          set("code_challenge", "abc"),
		"unknown scope":            set("scope", "admin"),
		"other resource":           set("resource", "https://evil.example/mcp"),
		"the site as the resource": set("resource", x.url),
		"redirect sent twice":      set("redirect_uri", claudeCallback, claudeCallback),
		"huge state":               set("state", strings.Repeat("x", 5000)),
	} {
		q := x.authorizeParams(client)
		change(q)
		res, body := getPage(t, c, x.url+oauth.PathAuthorize+"?"+q.Encode())
		if res.StatusCode != 400 || !strings.Contains(body, "Could not connect") {
			t.Errorf("%s: GET %d", name, res.StatusCode)
		}
		// The same request posted directly, past the page.
		_, page := getPage(t, c, x.url+oauth.PathAuthorize+"?"+x.authorizeParams(client).Encode())
		q.Set("csrf", csrfFrom(t, page))
		q.Set("action", "allow")
		res2, _ := postForm(t, c, x.url+oauth.PathAuthorize, q)
		if res2.StatusCode != 400 {
			t.Errorf("%s: POST %d", name, res2.StatusCode)
		}
		for _, r := range []*http.Response{res, res2} {
			if r.Header.Get("Location") != "" || r.Header.Get("Refresh") != "" {
				t.Errorf("%s: a refused request must not redirect", name)
			}
		}
	}

	// A client that names no resource means our only one.
	q := x.authorizeParams(client)
	q.Del("resource")
	if res, _ := getPage(t, c, x.url+oauth.PathAuthorize+"?"+q.Encode()); res.StatusCode != 200 {
		t.Errorf("no resource: %d", res.StatusCode)
	}
}

func TestOAuthConsentNeedsBrowserAndCSRF(t *testing.T) {
	x := newStack(t)
	client := x.registerApp(claudeCallback)
	c := x.user("a@x.dev")
	params := x.authorizeParams(client)
	form := x.authorizeParams(client)
	form.Set("action", "allow")

	if res, _ := postForm(t, c, x.url+oauth.PathAuthorize, form); res.StatusCode != 403 || res.Header.Get("Refresh") != "" {
		t.Errorf("no csrf: %d", res.StatusCode)
	}
	// Another learner's CSRF token.
	other := x.user("b@x.dev")
	_, page := getPage(t, other, x.url+oauth.PathAuthorize+"?"+params.Encode())
	form.Set("csrf", csrfFrom(t, page))
	if res, _ := postForm(t, c, x.url+oauth.PathAuthorize, form); res.StatusCode != 403 {
		t.Errorf("foreign csrf: %d", res.StatusCode)
	}
	// Signed out: back to sign-in, no code.
	if res, _ := postForm(t, browser(t), x.url+oauth.PathAuthorize, form); res.StatusCode != 303 || !strings.HasPrefix(res.Header.Get("Location"), "/login?next=%2Foauth%2Fauthorize") {
		t.Errorf("signed out: %d %s", res.StatusCode, res.Header.Get("Location"))
	}
	// An API token must not be able to approve an app.
	_, u, err := x.auth.Login(context.Background(), "a@x.dev", pw)
	if err != nil {
		t.Fatal(err)
	}
	raw, _, err := x.auth.CreateAPIToken(context.Background(), u, "t")
	if err != nil {
		t.Fatal(err)
	}
	if res, _ := x.req("POST", oauth.PathAuthorize, "application/x-www-form-urlencoded", form.Encode(), raw); res.StatusCode != 403 {
		t.Errorf("API token: %d", res.StatusCode)
	}
	// Deny gives an error and no code; no button pressed is refused.
	got := x.decide(c, params, "deny")
	if got.Get("error") != "access_denied" || got.Has("code") || got.Get("state") != "st&ate" || got.Get("iss") != x.url {
		t.Errorf("deny: %v", got)
	}
	_, page = getPage(t, c, x.url+oauth.PathAuthorize+"?"+params.Encode())
	form.Set("csrf", csrfFrom(t, page))
	form.Del("action")
	if res, _ := postForm(t, c, x.url+oauth.PathAuthorize, form); res.StatusCode != 400 {
		t.Errorf("no action: %d", res.StatusCode)
	}
}

func TestOAuthTokenRefusals(t *testing.T) {
	x := newStack(t)
	client, client2 := x.registerApp(claudeCallback), x.registerApp(claudeCallback)
	c := x.user("a@x.dev")
	newCode := func() string { return x.decide(c, x.authorizeParams(client), "allow").Get("code") }

	for name, tc := range map[string]struct {
		change func(url.Values)
		status int
		code   string
	}{
		"wrong verifier":   {func(f url.Values) { f.Set("code_verifier", strings.Repeat("x", 50)) }, 400, "invalid_grant"},
		"no verifier":      {func(f url.Values) { f.Del("code_verifier") }, 400, "invalid_grant"},
		"challenge itself": {func(f url.Values) { f.Set("code_verifier", challengeOf(verifier)) }, 400, "invalid_grant"},
		"wrong redirect":   {func(f url.Values) { f.Set("redirect_uri", "https://evil.example/cb") }, 400, "invalid_grant"},
		"no redirect":      {func(f url.Values) { f.Del("redirect_uri") }, 400, "invalid_grant"},
		"wrong resource":   {func(f url.Values) { f.Set("resource", "https://evil.example/mcp") }, 400, "invalid_target"},
		"another client":   {func(f url.Values) { f.Set("client_id", client2) }, 400, "invalid_grant"},
		"unknown client":   {func(f url.Values) { f.Set("client_id", "fsc_nope") }, 401, "invalid_client"},
		"unknown code":     {func(f url.Values) { f.Set("code", "fsa_nope") }, 400, "invalid_grant"},
		"other grant type": {func(f url.Values) { f.Set("grant_type", "password") }, 400, "unsupported_grant_type"},
		"code sent twice":  {func(f url.Values) { f.Add("code", "x") }, 400, "invalid_request"},
	} {
		f := x.codeForm(client, newCode())
		tc.change(f)
		res, m := x.token(f)
		wantOAuthErr(t, name, res, m, tc.status, tc.code)
	}

	code := newCode()
	x.clk.Add(61 * time.Second)
	res, m := x.token(x.codeForm(client, code))
	wantOAuthErr(t, "expired code", res, m, 400, "invalid_grant")

	// A wrong try uses the code up.
	code = newCode()
	bad := x.codeForm(client, code)
	bad.Set("code_verifier", strings.Repeat("x", 50))
	x.token(bad)
	res, m = x.token(x.codeForm(client, code))
	wantOAuthErr(t, "code after a wrong try", res, m, 400, "invalid_grant")

	// A code used twice also ends the connection the first use made.
	code = newCode()
	_, m = x.token(x.codeForm(client, code))
	access, _ := m["access_token"].(string)
	if res, _ := x.mcp(access); res.StatusCode != 200 {
		t.Fatalf("first use: %d", res.StatusCode)
	}
	res, m = x.token(x.codeForm(client, code))
	wantOAuthErr(t, "code used twice", res, m, 400, "invalid_grant")
	if res, _ := x.mcp(access); res.StatusCode != 401 {
		t.Errorf("token of a replayed code: %d", res.StatusCode)
	}

	res, m = x.req("POST", oauth.PathToken, "application/json", `{"grant_type":"authorization_code"}`, "")
	wantOAuthErr(t, "JSON body", res, m, 400, "invalid_request")
}

func TestOAuthRefreshRefusals(t *testing.T) {
	x := newStack(t)
	client, client2 := x.registerApp(claudeCallback), x.registerApp(claudeCallback)
	c := x.user("a@x.dev")
	access, refresh := x.connect(c, client)
	bystander, _ := x.connect(c, client)

	res, m := x.token(x.refreshForm(client2, refresh))
	wantOAuthErr(t, "another client", res, m, 400, "invalid_grant")
	f := x.refreshForm(client, refresh)
	f.Set("resource", "https://evil.example/mcp")
	res, m = x.token(f)
	wantOAuthErr(t, "wrong resource", res, m, 400, "invalid_target")
	res, m = x.token(x.refreshForm(client, access))
	wantOAuthErr(t, "access token as refresh token", res, m, 400, "invalid_grant")
	if res, _ := x.mcp(refresh); res.StatusCode != 401 {
		t.Errorf("refresh token on /mcp: %d", res.StatusCode)
	}

	res, m = x.token(x.refreshForm(client, refresh))
	access2, _ := m["access_token"].(string)
	refresh2, _ := m["refresh_token"].(string)
	if res.StatusCode != 200 {
		t.Fatalf("refresh: %d %v", res.StatusCode, m)
	}
	// The old one again: someone copied it, so the whole family ends.
	res, m = x.token(x.refreshForm(client, refresh))
	wantOAuthErr(t, "refresh token used twice", res, m, 400, "invalid_grant")
	res, m = x.token(x.refreshForm(client, refresh2))
	wantOAuthErr(t, "the newest refresh token", res, m, 400, "invalid_grant")
	for _, a := range []string{access, access2} {
		if res, _ := x.mcp(a); res.StatusCode != 401 {
			t.Errorf("access token after reuse: %d", res.StatusCode)
		}
	}
	if res, _ := x.mcp(bystander); res.StatusCode != 200 {
		t.Errorf("a separate connection ended too: %d", res.StatusCode)
	}

	_, old := x.connect(c, client)
	x.clk.Add(61 * 24 * time.Hour)
	res, m = x.token(x.refreshForm(client, old))
	wantOAuthErr(t, "expired refresh token", res, m, 400, "invalid_grant")
}

// An OAuth token opens /mcp and nothing else.
func TestOAuthTokenOnlyOnMCP(t *testing.T) {
	x := newStack(t)
	client := x.registerApp(claudeCallback)
	access, refresh := x.connect(x.user("a@x.dev"), client)
	for _, tok := range []string{access, refresh} {
		for _, p := range []string{"/api/me", "/api/state", "/api/tokens"} {
			if res, _ := x.req("GET", p, "", "", tok); res.StatusCode != 401 {
				t.Errorf("GET %s: %d, want 401", p, res.StatusCode)
			}
		}
		if res, _ := x.req("POST", "/api/tokens", "application/json", `{"name":"x"}`, tok); res.StatusCode != 401 {
			t.Errorf("POST /api/tokens: %d", res.StatusCode)
		}
		for _, p := range []string{"/settings/tokens", "/settings/password", "/changelog"} {
			if res, _ := x.req("GET", p, "", "", tok); res.StatusCode != 401 {
				t.Errorf("GET %s: %d, want 401", p, res.StatusCode)
			}
		}
	}
	if res, _ := x.mcp(access); res.StatusCode != 200 {
		t.Errorf("/mcp: %d", res.StatusCode)
	}
	// The token in the address is not accepted.
	if res, _ := x.req("POST", "/mcp?access_token="+access, "application/json", whoami, ""); res.StatusCode != 401 {
		t.Errorf("token in the query: %d", res.StatusCode)
	}
}

func TestConnectedAppsBelongToOneLearner(t *testing.T) {
	x := newStack(t)
	client := x.registerApp(claudeCallback)
	a, b := x.user("a@x.dev"), x.user("b@x.dev")
	accessA, _ := x.connect(a, client)
	accessB, _ := x.connect(b, client)

	// Each token acts as its own learner.
	ctx := context.Background()
	for email, tok := range map[string]string{"a@x.dev": accessA, "b@x.dev": accessB} {
		res, body := x.mcp(tok)
		other := map[string]string{"a@x.dev": "b@x.dev", "b@x.dev": "a@x.dev"}[email]
		if res.StatusCode != 200 || !strings.Contains(body, email) || strings.Contains(body, other) {
			t.Errorf("%s: %d %s", email, res.StatusCode, body)
		}
	}
	ua, _ := x.st.UserByEmail(ctx, "a@x.dev")
	ub, _ := x.st.UserByEmail(ctx, "b@x.dev")
	oa := oauth.New(x.st, oauth.Options{BaseURL: x.url, Now: x.clk.Now})
	apps, err := oa.Apps(ctx, ua.ID)
	if err != nil || len(apps) != 1 || apps[0].Name != "Claude" || apps[0].Host != "claude.ai" || apps[0].Local || apps[0].LastUsedAt == nil {
		t.Fatalf("apps: %+v %v", apps, err)
	}
	path := x.url + "/settings/apps/" + strconv.FormatInt(apps[0].ID, 10) + "/disconnect"
	csrfOf := func(c *http.Client) url.Values {
		_, page := getPage(t, c, x.url+"/settings/password")
		return url.Values{"csrf": {csrfFrom(t, page)}}
	}
	if res, _ := postForm(t, a, path, nil); res.StatusCode != 403 {
		t.Errorf("no csrf: %d", res.StatusCode)
	}
	if res, _ := postForm(t, b, path, csrfOf(b)); res.StatusCode != 404 {
		t.Errorf("b disconnects a's app: %d", res.StatusCode)
	}
	if res, _ := x.mcp(accessA); res.StatusCode != 200 {
		t.Fatalf("a's app after b's try: %d", res.StatusCode)
	}
	if res, _ := postForm(t, a, path, csrfOf(a)); res.StatusCode != 303 {
		t.Errorf("disconnect: %d", res.StatusCode)
	}
	if res, _ := x.mcp(accessA); res.StatusCode != 401 {
		t.Errorf("a's app after disconnect: %d", res.StatusCode)
	}
	if res, _ := x.mcp(accessB); res.StatusCode != 200 {
		t.Errorf("b's app: %d", res.StatusCode)
	}
	if apps, _ := oa.Apps(ctx, ua.ID); len(apps) != 0 {
		t.Errorf("a's list: %+v", apps)
	}
	if apps, _ := oa.Apps(ctx, ub.ID); len(apps) != 1 {
		t.Errorf("b's list: %+v", apps)
	}
}

func TestOAuthRevokeEndpoint(t *testing.T) {
	x := newStack(t)
	client, client2 := x.registerApp(claudeCallback), x.registerApp(claudeCallback)
	access, refresh := x.connect(x.user("a@x.dev"), client)
	revoke := func(client, tok string) int {
		f := url.Values{"client_id": {client}, "token": {tok}}
		res, _ := x.req("POST", oauth.PathRevoke, "application/x-www-form-urlencoded", f.Encode(), "")
		return res.StatusCode
	}
	if revoke(client2, refresh) != 200 || revoke(client, "nope") != 200 {
		t.Error("the answer must not tell whether a token exists")
	}
	if res, _ := x.mcp(access); res.StatusCode != 200 {
		t.Fatalf("another client ended the connection: %d", res.StatusCode)
	}
	revoke(client, refresh)
	if res, _ := x.mcp(access); res.StatusCode != 401 {
		t.Errorf("after revoke: %d", res.StatusCode)
	}
}

// The name comes from the app, so it is hostile text.
func TestConsentEscapesAppName(t *testing.T) {
	x := newStack(t)
	b, _ := json.Marshal(map[string]any{"client_name": "<script>x</script>\u202e\u0000 A\n\nB", "redirect_uris": []string{"http://localhost:3118/callback"}})
	res, m := x.req("POST", oauth.PathRegister, "application/json", string(b), "")
	if res.StatusCode != 201 || m["client_name"] != "<script>x</script> A B" {
		t.Fatalf("register: %d %q", res.StatusCode, m["client_name"])
	}
	q := x.authorizeParams(m["client_id"].(string))
	q.Set("redirect_uri", "http://localhost:3118/callback")
	_, body := getPage(t, x.user("a@x.dev"), x.url+oauth.PathAuthorize+"?"+q.Encode())
	if strings.Contains(body, "<script>x") {
		t.Error("the app name is not escaped")
	}
	if !strings.Contains(body, "localhost:3118") || !strings.Contains(body, "runs on your own computer") {
		t.Error("no warning for an app on localhost")
	}
}

// An access key must not be able to make another one: ending the first would
// then not end the access.
func TestKeyCannotMakeKey(t *testing.T) {
	x := newStack(t)
	x.user("k@x.dev")
	u, err := x.st.UserByEmail(context.Background(), "k@x.dev")
	if err != nil {
		t.Fatal(err)
	}
	raw, _, err := x.auth.CreateAPIToken(context.Background(), u, "t")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"/connect/token", "/settings/tokens"} {
		if res, _ := x.req("POST", p, "application/x-www-form-urlencoded", "name=x", raw); res.StatusCode != http.StatusForbidden {
			t.Errorf("POST %s with a key: %d, want 403", p, res.StatusCode)
		}
	}
	if ts, _ := x.st.ListAPITokens(context.Background(), u.ID); len(ts) != 1 {
		t.Errorf("%d keys, want 1", len(ts))
	}
}
