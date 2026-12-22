package web

import (
	"context"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/mem"
)

// realAuth serves the pages with the real auth service (the other tests use a
// fake one).
func realAuth(t *testing.T) (*httptest.Server, *auth.Service, *mem.Store) {
	t.Helper()
	st := mem.New()
	as := auth.NewService(st, auth.Options{Registration: auth.RegistrationOpen, LoginAttempts: 3})
	s, err := New(Deps{Store: st, Auth: as, Jobs: &fakeHub{st: st}, Lib: func() *content.Library { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	s.Routes(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, as, st
}

func browser(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

var csrfField = regexp.MustCompile(`name="csrf" value="([^"]+)"`)

func csrfFrom(t *testing.T, body string) string {
	t.Helper()
	m := csrfField.FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("no csrf field in page:\n%s", body)
	}
	return m[1]
}

func getPage(t *testing.T, c *http.Client, u string) (*http.Response, string) {
	t.Helper()
	res, err := c.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	return res, readAll(t, res)
}

func postForm(t *testing.T, c *http.Client, u string, form url.Values) (*http.Response, string) {
	t.Helper()
	res, err := c.PostForm(u, form)
	if err != nil {
		t.Fatal(err)
	}
	return res, readAll(t, res)
}

func readAll(t *testing.T, res *http.Response) string {
	t.Helper()
	defer res.Body.Close()
	var b strings.Builder
	buf := make([]byte, 8192)
	for {
		n, err := res.Body.Read(buf)
		b.Write(buf[:n])
		if err != nil {
			return b.String()
		}
	}
}

func signUp(t *testing.T, c *http.Client, base, email, pw string) {
	t.Helper()
	res, body := postForm(t, c, base+"/register", url.Values{"email": {email}, "name": {"N"}, "password": {pw}})
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("register %s: %d\n%s", email, res.StatusCode, body)
	}
}

func TestChangePasswordPage(t *testing.T) {
	srv, as, _ := realAuth(t)
	here, there := browser(t), browser(t)
	signUp(t, here, srv.URL, "a@x.dev", "0123456789")
	if res, _ := postForm(t, there, srv.URL+"/login", url.Values{"email": {"a@x.dev"}, "password": {"0123456789"}}); res.StatusCode != http.StatusSeeOther {
		t.Fatalf("second browser: %d", res.StatusCode)
	}
	page := srv.URL + "/settings/password"
	res, body := getPage(t, here, page)
	if res.StatusCode != 200 {
		t.Fatalf("page: %d", res.StatusCode)
	}
	csrf := csrfFrom(t, body)
	try := func(form url.Values) (int, string) {
		res, body := postForm(t, here, page, form)
		return res.StatusCode, body
	}
	if c, _ := try(url.Values{"current": {"0123456789"}, "new": {"better-password"}, "again": {"better-password"}}); c != 403 {
		t.Fatalf("no csrf: %d", c)
	}
	if c, b := try(url.Values{"csrf": {csrf}, "current": {"0123456789"}, "new": {"better-password"}, "again": {"typo-password"}}); c != 400 || !strings.Contains(b, "not the same") {
		t.Fatalf("mismatch: %d", c)
	}
	if c, b := try(url.Values{"csrf": {csrf}, "current": {"wrong-password"}, "new": {"better-password"}, "again": {"better-password"}}); c != 400 || !strings.Contains(b, "current password is wrong") {
		t.Fatalf("wrong current: %d", c)
	}
	if c, b := try(url.Values{"csrf": {csrf}, "current": {"0123456789"}, "new": {"better-password"}, "again": {"better-password"}}); c != 200 || !strings.Contains(b, "Password changed") {
		t.Fatalf("change: %d", c)
	}
	if res, _ := getPage(t, here, page); res.StatusCode != 200 {
		t.Errorf("this browser was signed out: %d", res.StatusCode)
	}
	if res, _ := getPage(t, there, page); res.StatusCode != http.StatusSeeOther {
		t.Errorf("the other browser is still signed in: %d", res.StatusCode)
	}

	// An API token is not a browser session.
	_, u, err := as.Login(context.Background(), "a@x.dev", "better-password")
	if err != nil {
		t.Fatal(err)
	}
	raw, _, err := as.CreateAPIToken(context.Background(), u, "t")
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest("POST", page, strings.NewReader("current=better-password&new=evil-password&again=evil-password"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Bearer "+raw)
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 403 {
		t.Errorf("password change with an API token: %d", res.StatusCode)
	}
}

func TestLoginAndRegisterLimitsShowPlainly(t *testing.T) {
	srv, _, _ := realAuth(t)
	c := browser(t)
	signUp(t, c, srv.URL, "a@x.dev", "0123456789")
	anon := browser(t)
	var res *http.Response
	var body string
	for i := 0; i < 4; i++ {
		res, body = postForm(t, anon, srv.URL+"/login", url.Values{"email": {"a@x.dev"}, "password": {"wrong-password"}})
	}
	if res.StatusCode != 429 || res.Header.Get("Retry-After") == "" || !strings.Contains(body, "Wait 10 minutes") {
		t.Errorf("login limit: %d", res.StatusCode)
	}
	for i := 0; i < 5; i++ {
		res, body = postForm(t, anon, srv.URL+"/register", url.Values{"email": {"a@x.dev"}, "password": {"0123456789"}})
	}
	if res.StatusCode != 429 || !strings.Contains(body, "in an hour") {
		t.Errorf("register limit: %d", res.StatusCode)
	}
}
