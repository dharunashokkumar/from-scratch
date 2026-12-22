package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/dharunashokkumar/from-scratch/backend/internal/config"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/pg/pgtest"
)

// The wiring of newApp on Postgres: an open sign-up is a learner, connects an
// app, and the app's token opens /mcp only. The refusals are tested one by one
// in internal/web.
func TestConnectAppOnRealServer(t *testing.T) {
	srv := httptest.NewUnstartedServer(nil)
	defer srv.Close()
	base := "http://" + srv.Listener.Addr().String()
	for k, v := range map[string]string{
		"FS_DATABASE_URL": pgtest.URL(t), "FS_CONTENT_DIR": "../../internal/content/testdata", "FS_UI_DIR": "../../../ui",
		"FS_D2_PATH": "/nonexistent/d2", "FS_BASE_URL": base, "FS_REGISTRATION": "open",
	} {
		t.Setenv(k, v)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a, err := newApp(ctx, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	defer a.store.Close()
	srv.Config.Handler = a.handler
	srv.Start()

	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	send := func(method, path, ct, body, bearer string) (*http.Response, string) {
		t.Helper()
		r, _ := http.NewRequest(method, base+path, strings.NewReader(body))
		r.Header.Set("Content-Type", ct)
		r.Header.Set("Accept", "application/json, text/event-stream")
		if bearer != "" {
			r.Header.Set("Authorization", "Bearer "+bearer)
		}
		res, err := c.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res, string(b)
	}
	const formCT, js = "application/x-www-form-urlencoded", "application/json"
	str := func(body, key string) string {
		var m map[string]any
		_ = json.Unmarshal([]byte(body), &m)
		s, _ := m[key].(string)
		return s
	}

	res, _ := send("POST", "/mcp", js, "{}", "")
	if want := `resource_metadata="` + base + `/.well-known/oauth-protected-resource/mcp"`; res.StatusCode != 401 || !strings.Contains(res.Header.Get("WWW-Authenticate"), want) {
		t.Fatalf("401: %d %q", res.StatusCode, res.Header.Get("WWW-Authenticate"))
	}

	send("POST", "/register", formCT, url.Values{"email": {"first@x.dev"}, "password": {"0123456789"}}.Encode(), "")
	if ok, err := a.store.HasOwner(ctx); err != nil || ok {
		t.Fatalf("the first stranger on an open site became the owner (%v)", err)
	}

	const callback, verifier = "https://claude.ai/api/mcp/auth_callback", "0123456789012345678901234567890123456789012345"
	sum := sha256.Sum256([]byte(verifier))
	_, body := send("POST", "/oauth/register", js, `{"client_name":"Claude","redirect_uris":["`+callback+`"]}`, "")
	client := str(body, "client_id")
	q := url.Values{"response_type": {"code"}, "client_id": {client}, "redirect_uri": {callback}, "state": {"s"},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "code_challenge_method": {"S256"}, "resource": {base + "/mcp"}}
	res, body = send("GET", "/oauth/authorize?"+q.Encode(), formCT, "", "")
	csrf := regexp.MustCompile(`name="csrf" value="([^"]+)"`).FindStringSubmatch(body)
	if res.StatusCode != 200 || csrf == nil || res.Header.Get("X-Frame-Options") != "DENY" {
		t.Fatalf("consent page: %d", res.StatusCode)
	}
	q.Set("csrf", csrf[1])
	q.Set("action", "allow")
	res, _ = send("POST", "/oauth/authorize", formCT, q.Encode(), "")
	back, err := url.Parse(strings.TrimPrefix(res.Header.Get("Refresh"), "0;url="))
	if err != nil || back.Query().Get("code") == "" {
		t.Fatalf("allow: %d %q", res.StatusCode, res.Header.Get("Refresh"))
	}
	_, body = send("POST", "/oauth/token", formCT, url.Values{"grant_type": {"authorization_code"}, "client_id": {client}, "redirect_uri": {callback},
		"code": {back.Query().Get("code")}, "code_verifier": {verifier}, "resource": {base + "/mcp"}}.Encode(), "")
	tok := str(body, "access_token")
	if tok == "" {
		t.Fatalf("token: %s", body)
	}
	if res, body := send("POST", "/mcp", js, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"my_state","arguments":{}}}`, tok); res.StatusCode != 200 || !strings.Contains(body, "first@x.dev") {
		t.Fatalf("mcp: %d %s", res.StatusCode, body)
	}
	if res, _ := send("GET", "/api/me", js, "", tok); res.StatusCode != 401 {
		t.Fatalf("/api/me with an OAuth token: %d", res.StatusCode)
	}

	// Nothing secret is stored in clear.
	var leaks int
	if err := a.store.Pool().QueryRow(ctx, `SELECT (SELECT count(*) FROM oauth_tokens WHERE token_hash !~ '^[0-9a-f]{64}$')
		+ (SELECT count(*) FROM oauth_codes WHERE code_hash !~ '^[0-9a-f]{64}$')`).Scan(&leaks); err != nil || leaks != 0 {
		t.Fatalf("%d rows without a hash, %v", leaks, err)
	}
}
