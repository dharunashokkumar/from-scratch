package oauth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/mem"
)

// The full flow and its refusals are tested in package web, on the whole site.

func TestCheckRedirectURI(t *testing.T) {
	for _, ok := range []string{
		"https://claude.ai/api/mcp/auth_callback",
		"https://app.example.com:8443/cb?x=1&y=%20",
		"http://localhost:3118/callback",
		"http://127.0.0.1/callback",
		"http://[::1]:9999/callback",
		"https://xn--bcher-kva.example/cb",
	} {
		if err := checkRedirectURI(ok); err != nil {
			t.Errorf("%s: %v", ok, err)
		}
	}
	for _, bad := range []string{
		"",
		"/callback",
		"claude.ai/callback",
		"http://claude.ai/callback",
		"http://localhost.evil.example/cb",
		"http://127.0.0.1.evil.example/cb",
		"https://user@claude.ai/cb",
		"https://claude.ai@evil.example/cb",
		"https://claude.ai/cb#frag",
		"https://claude.ai/cb#",
		"javascript:alert(1)",
		"data:text/html,x",
		"claude://callback",
		"https://",
		"https:///cb",
		"https://ex*mple.com/cb",
		"https://a;b/cb",
		"https://claude.ai/a b",
		"https://claude.ai/\r\nX: y",
		"https://claude.ai/\"onclick",
		"https://cl\u0430ude.ai/cb", // Cyrillic a
		"https://claude.ai\\@evil.example/cb",
		"https://claude.ai/" + strings.Repeat("a", 1000),
	} {
		if err := checkRedirectURI(bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}

func TestResourceOK(t *testing.T) {
	s := New(mem.New(), Options{BaseURL: "https://learn.example.dev/"})
	for v, want := range map[string]bool{
		"":                                  true,
		"https://learn.example.dev/mcp":     true,
		"https://learn.example.dev/mcp/":    true,
		"HTTPS://Learn.Example.dev/mcp":     true,
		"https://learn.example.dev":         false,
		"https://learn.example.dev/MCP":     false,
		"https://learn.example.dev/mcp#x":   false,
		"https://learn.example.dev/mcp?x=1": false,
		"http://learn.example.dev/mcp":      false,
		"https://evil.example/mcp":          false,
	} {
		if got := s.resourceOK(v); got != want {
			t.Errorf("resourceOK(%q) = %v", v, got)
		}
	}
}

func TestCleanClientName(t *testing.T) {
	for in, want := range map[string]string{
		"Claude":                 "Claude",
		"  Claude \n\t Code  ":   "Claude Code",
		"a\u202eb\u200bc\x00d":   "abcd",
		"":                       "An app without a name",
		"\u200b\u200b":           "An app without a name",
		strings.Repeat("é", 100): strings.Repeat("é", 60),
	} {
		if got := cleanClientName(in); got != want {
			t.Errorf("cleanClientName(%q) = %q, want %q", in, got, want)
		}
	}
}

func post(t *testing.T, h http.Handler, ct, body, addr string) (int, map[string]any) {
	t.Helper()
	r := httptest.NewRequest("POST", PathRegister, strings.NewReader(body))
	r.Header.Set("Content-Type", ct)
	r.RemoteAddr = addr
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var m map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &m)
	return w.Code, m
}

func TestRegisterRefusals(t *testing.T) {
	mux := http.NewServeMux()
	New(mem.New(), Options{BaseURL: "https://x.dev"}).Routes(mux)
	const js = "application/json"
	for _, tc := range []struct{ name, ct, body, code string }{
		{"form body", "application/x-www-form-urlencoded", "redirect_uris=https://a", "invalid_client_metadata"},
		{"not JSON", js, "{", "invalid_client_metadata"},
		{"too big", js, `{"redirect_uris":["https://a/cb"],"client_name":"` + strings.Repeat("x", 20<<10) + `"}`, "invalid_client_metadata"},
		{"no redirect", js, `{}`, "invalid_redirect_uri"},
		{"six redirects", js, `{"redirect_uris":["https://a","https://a","https://a","https://a","https://a","https://a"]}`, "invalid_redirect_uri"},
		{"one bad redirect", js, `{"redirect_uris":["https://a/cb","http://evil.example/cb"]}`, "invalid_redirect_uri"},
		{"other grant", js, `{"redirect_uris":["https://a/cb"],"grant_types":["client_credentials"]}`, "invalid_client_metadata"},
		{"implicit", js, `{"redirect_uris":["https://a/cb"],"response_types":["token"]}`, "invalid_client_metadata"},
	} {
		if code, m := post(t, mux, tc.ct, tc.body, "1.1.1.1:1"); code != 400 || m["error"] != tc.code {
			t.Errorf("%s: %d %v, want 400 %s", tc.name, code, m, tc.code)
		}
	}
	// A client that asks for a secret is told it has none.
	code, m := post(t, mux, js, `{"redirect_uris":["https://a/cb"],"token_endpoint_auth_method":"client_secret_basic"}`, "1.1.1.1:1")
	if code != 201 || m["token_endpoint_auth_method"] != "none" || m["client_secret"] != nil {
		t.Errorf("confidential client: %d %v", code, m)
	}
}

func TestRegisterRateLimitAndExpiry(t *testing.T) {
	now := time.Now()
	st := mem.New()
	s := New(st, Options{BaseURL: "https://x.dev", RegisterLimit: 2, Now: func() time.Time { return now }})
	mux := http.NewServeMux()
	s.Routes(mux)
	const body = `{"redirect_uris":["https://a/cb"]}`
	_, m := post(t, mux, "application/json", body, "1.1.1.1:1")
	id := m["client_id"].(string)
	post(t, mux, "application/json", body, "1.1.1.1:2")
	if code, _ := post(t, mux, "application/json", body, "1.1.1.1:3"); code != 429 {
		t.Fatalf("third registration: %d", code)
	}
	if code, _ := post(t, mux, "application/json", body, "2.2.2.2:1"); code != 201 {
		t.Fatalf("other IP: %d", code)
	}
	now = now.Add(11 * time.Minute)
	if code, _ := post(t, mux, "application/json", body, "1.1.1.1:3"); code != 201 {
		t.Fatalf("after the window: %d", code)
	}

	ctx := context.Background()
	if err := s.Purge(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := st.OAuthClient(ctx, id); err != nil {
		t.Fatalf("fresh client purged: %v", err)
	}
	now = now.Add(25 * time.Hour)
	if err := s.Purge(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := st.OAuthClient(ctx, id); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("unused client kept: %v", err)
	}
}
