package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/jobs"
	"github.com/dharunashokkumar/from-scratch/backend/internal/learn"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/mem"
	"github.com/dharunashokkumar/from-scratch/backend/protocol"
)

type fixture struct {
	t     *testing.T
	st    *mem.Store
	auth  *auth.Service
	srv   *httptest.Server
	lib   *content.Library
	user  *store.User
	token string // bearer
	sess  string // cookie
}

func setup(t *testing.T) *fixture {
	t.Helper()
	lib, _, err := content.Load("../content/testdata", content.Options{D2Path: "/nonexistent/d2"})
	if err != nil {
		t.Fatal(err)
	}
	if len(lib.Lessons) == 0 {
		t.Fatal("fixture library is empty")
	}
	st := mem.New()
	as := auth.NewService(st, auth.Options{})
	sess, u, err := as.Register(context.Background(), "o@x.dev", "Owner", "0123456789")
	if err != nil {
		t.Fatal(err)
	}
	tok, _, err := as.CreateAPIToken(context.Background(), u, "test")
	if err != nil {
		t.Fatal(err)
	}
	hub := jobs.NewHub(st, slog.New(slog.NewTextHandler(io.Discard, nil)))
	a := New(Deps{Store: st, Lib: func() *content.Library { return lib }, Auth: as, Jobs: hub,
		Learn: learn.New(st), BaseURL: "https://prep.example/", Version: "test-1"})
	mux := http.NewServeMux()
	a.Routes(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return &fixture{t: t, st: st, auth: as, srv: srv, lib: lib, user: u, token: tok, sess: sess}
}

type req struct {
	method, path, body string
	hdr                map[string]string
}

func (f *fixture) do(r req) (*http.Response, []byte) {
	f.t.Helper()
	hr, _ := http.NewRequest(r.method, f.srv.URL+r.path, strings.NewReader(r.body))
	if r.body != "" && hr.Header.Get("Content-Type") == "" {
		hr.Header.Set("Content-Type", "application/json")
	}
	for k, v := range r.hdr {
		hr.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(hr)
	if err != nil {
		f.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res, b
}

func (f *fixture) bearer() map[string]string {
	return map[string]string{"Authorization": "Bearer " + f.token}
}

func TestHealthz(t *testing.T) {
	f := setup(t)
	res, b := f.do(req{method: "GET", path: "/healthz"})
	var h struct {
		Status, Version string
		Lessons         int
	}
	if err := json.Unmarshal(b, &h); err != nil || res.StatusCode != 200 {
		t.Fatalf("%d %s", res.StatusCode, b)
	}
	if h.Status != "ok" || h.Version != "test-1" || h.Lessons != len(f.lib.Lessons) {
		t.Fatalf("%+v", h)
	}
}

func TestAuthRequired(t *testing.T) {
	f := setup(t)
	for _, p := range []string{"/api/me", "/api/lessons/linux-files/lab", "/api/jobs/1", "/api/tokens", "/api/agent/ws"} {
		res, b := f.do(req{method: "GET", path: p})
		if res.StatusCode != 401 || !strings.Contains(string(b), "unauthorized") {
			t.Errorf("%s: %d %s", p, res.StatusCode, b)
		}
	}
	res, b := f.do(req{method: "GET", path: "/api/me", hdr: f.bearer()})
	var me protocol.Me
	_ = json.Unmarshal(b, &me)
	if res.StatusCode != 200 || me.Email != "o@x.dev" || me.Role != "owner" {
		t.Fatalf("me: %d %s", res.StatusCode, b)
	}
	res, _ = f.do(req{method: "GET", path: "/api/nope", hdr: f.bearer()})
	if res.StatusCode != 404 {
		t.Fatalf("unknown api path: %d", res.StatusCode)
	}
}

func TestDeviceEndpoints(t *testing.T) {
	f := setup(t)
	res, b := f.do(req{method: "POST", path: protocol.PathDeviceCode, body: `{"client_name":"laptop"}`})
	if res.StatusCode != 200 {
		t.Fatalf("%d %s", res.StatusCode, b)
	}
	var dc protocol.DeviceCodeResponse
	_ = json.Unmarshal(b, &dc)
	if dc.DeviceCode == "" || len(dc.UserCode) != 9 || dc.Interval != 5 || dc.ExpiresIn != 600 ||
		dc.VerificationURI != "https://prep.example/device" || dc.VerificationURIComplete != "https://prep.example/device?code="+dc.UserCode {
		t.Fatalf("%+v", dc)
	}

	poll := func() (int, protocol.ErrorResponse, protocol.TokenResponse) {
		res, b := f.do(req{method: "POST", path: protocol.PathDeviceToken, body: `{"device_code":"` + dc.DeviceCode + `"}`})
		var e protocol.ErrorResponse
		var tr protocol.TokenResponse
		_ = json.Unmarshal(b, &e)
		_ = json.Unmarshal(b, &tr)
		return res.StatusCode, e, tr
	}
	if code, e, _ := poll(); code != 400 || e.Error != protocol.ErrAuthorizationPending {
		t.Fatalf("pending: %d %+v", code, e)
	}
	if code, e, _ := poll(); code != 400 || e.Error != protocol.ErrSlowDown {
		t.Fatalf("slow_down: %d %+v", code, e)
	}
	if err := f.auth.ApproveDevice(context.Background(), dc.UserCode, f.user); err != nil {
		t.Fatal(err)
	}
	// Wait out the 5 s interval would be slow; use a fresh code with a service
	// whose interval is short instead.
	if res, _ := f.do(req{method: "POST", path: protocol.PathDeviceToken, body: `{}`}); res.StatusCode != 400 {
		t.Fatalf("missing device code: %d", res.StatusCode)
	}
	if res, b := f.do(req{method: "POST", path: protocol.PathDeviceToken, body: `{"device_code":"bogus"}`}); res.StatusCode != 400 || !strings.Contains(string(b), "invalid_grant") {
		t.Fatalf("bogus: %d %s", res.StatusCode, b)
	}
}

func TestDeviceTokenIssued(t *testing.T) {
	st := mem.New()
	as := auth.NewService(st, auth.Options{DeviceInterval: time.Millisecond})
	_, u, err := as.Register(context.Background(), "o@x.dev", "O", "0123456789")
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	New(Deps{Store: st, Auth: as, BaseURL: "http://x"}).Routes(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()
	post := func(path, body string) (int, []byte) {
		res, err := http.Post(srv.URL+path, "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, b
	}
	_, b := post(protocol.PathDeviceCode, `{"client_name":"box"}`)
	var dc protocol.DeviceCodeResponse
	_ = json.Unmarshal(b, &dc)
	if err := as.ApproveDevice(context.Background(), dc.UserCode, u); err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	code, b := post(protocol.PathDeviceToken, `{"device_code":"`+dc.DeviceCode+`"}`)
	var tr protocol.TokenResponse
	_ = json.Unmarshal(b, &tr)
	if code != 200 || !strings.HasPrefix(tr.AccessToken, "fst_") || tr.TokenType != "Bearer" || tr.User.Email != "o@x.dev" {
		t.Fatalf("token: %d %s", code, b)
	}
	time.Sleep(5 * time.Millisecond)
	code, b = post(protocol.PathDeviceToken, `{"device_code":"`+dc.DeviceCode+`"}`)
	if code != 400 || !strings.Contains(string(b), protocol.ErrExpiredToken) {
		t.Fatalf("second poll: %d %s", code, b)
	}
	// The issued token works.
	r, _ := http.NewRequest("GET", srv.URL+"/api/me", nil)
	r.Header.Set("Authorization", "Bearer "+tr.AccessToken)
	res, err := http.DefaultClient.Do(r)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("me with device token: %v %d", err, res.StatusCode)
	}
	res.Body.Close()
}

func TestLabSpecAndFiles(t *testing.T) {
	f := setup(t)
	res, b := f.do(req{method: "GET", path: "/api/lessons/dsa-two-sum/lab", hdr: f.bearer()})
	if res.StatusCode != 200 {
		t.Fatalf("%d %s", res.StatusCode, b)
	}
	var spec protocol.LabSpec
	_ = json.Unmarshal(b, &spec)
	if spec.LessonID != "dsa-two-sum" || spec.ID != "dsa-two-sum-lab" || spec.Kind != "cpp" || spec.Starter != "main.cpp" ||
		len(spec.Tests) != 2 || spec.Tests[0].Expected != "0 1" || len(spec.Steps) != 1 {
		t.Fatalf("spec %+v", spec)
	}
	if res, _ := f.do(req{method: "GET", path: "/api/lessons/nope/lab", hdr: f.bearer()}); res.StatusCode != 404 {
		t.Fatalf("unknown lesson: %d", res.StatusCode)
	}

	res, b = f.do(req{method: "GET", path: "/api/lessons/dsa-two-sum/files/main.cpp", hdr: f.bearer()})
	want, _ := os.ReadFile(filepath.Join(f.lib.Lessons["dsa-two-sum"].Dir, "main.cpp"))
	if res.StatusCode != 200 || !bytes.Equal(b, want) || res.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("starter: %d %q", res.StatusCode, b)
	}
	for _, p := range []string{
		"/api/lessons/dsa-two-sum/files/..%2F..%2Ftrack.yaml",
		"/api/lessons/dsa-two-sum/files/%2E%2E",
		"/api/lessons/dsa-two-sum/files/..%5Ctrack.yaml",
		"/api/lessons/dsa-two-sum/files/%2Fetc%2Fpasswd",
		"/api/lessons/dsa-two-sum/files/missing.txt",
		"/api/lessons/dsa-two-sum/files/.hidden",
	} {
		res, b := f.do(req{method: "GET", path: p, hdr: f.bearer()})
		if res.StatusCode != 404 {
			t.Errorf("%s: %d %s", p, res.StatusCode, b)
		}
	}
	// "../" collapsed by the client or mux must not escape either.
	res, _ = f.do(req{method: "GET", path: "/api/lessons/dsa-two-sum/files/../../../../etc/passwd", hdr: f.bearer()})
	if res.StatusCode == 200 {
		t.Fatal("traversal served a file")
	}
}

func TestLabFileSymlinkAndDirBlocked(t *testing.T) {
	dir := t.TempDir()
	lessonDir := filepath.Join(dir, "lesson")
	_ = os.MkdirAll(filepath.Join(lessonDir, "sub"), 0o755)
	secret := filepath.Join(dir, "secret.txt")
	_ = os.WriteFile(secret, []byte("secret"), 0o644)
	if err := os.Symlink(secret, filepath.Join(lessonDir, "link.txt")); err != nil {
		t.Skip("symlinks unsupported:", err)
	}
	_ = os.WriteFile(filepath.Join(lessonDir, "big.bin"), make([]byte, MaxLabFile+1), 0o644)
	_ = os.WriteFile(filepath.Join(lessonDir, "ok.sh"), []byte("echo ok"), 0o644)
	lib := &content.Library{Lessons: map[string]*content.Lesson{"l": {ID: "l", Dir: lessonDir}}}

	st := mem.New()
	as := auth.NewService(st, auth.Options{})
	_, u, _ := as.Register(context.Background(), "o@x.dev", "O", "0123456789")
	tok, _, _ := as.CreateAPIToken(context.Background(), u, "t")
	mux := http.NewServeMux()
	New(Deps{Store: st, Auth: as, Lib: func() *content.Library { return lib }}).Routes(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()
	get := func(name string) int {
		r, _ := http.NewRequest("GET", srv.URL+"/api/lessons/l/files/"+name, nil)
		r.Header.Set("Authorization", "Bearer "+tok)
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	if c := get("link.txt"); c != 404 {
		t.Errorf("symlink: %d", c)
	}
	if c := get("sub"); c != 404 {
		t.Errorf("dir: %d", c)
	}
	if c := get("big.bin"); c != 413 {
		t.Errorf("big: %d", c)
	}
	if c := get("ok.sh"); c != 200 {
		t.Errorf("ok: %d", c)
	}
}

func TestLabResultRaisesSkills(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	l := f.lib.Lessons["linux-files"]
	body := `{"lab_id":"` + l.Lab.ID + `","passed":true,"steps_passed":1,"steps_total":1,"output":"` + strings.Repeat("x", 20000) + `"}`
	res, b := f.do(req{method: "POST", path: "/api/lessons/linux-files/lab/result", body: body, hdr: f.bearer()})
	if res.StatusCode != 204 {
		t.Fatalf("%d %s", res.StatusCode, b)
	}
	skills, _ := f.st.ListSkills(ctx, f.user.ID)
	if len(skills) != len(l.Skills) {
		t.Fatalf("skills %+v", skills)
	}
	// How far one passed lab raises a skill is learn's rule (DESIGN 2.2: at
	// most one level per session beyond 0 -> 1); the API only has to route
	// the result there.
	for _, s := range skills {
		if s.Level < store.SkillSeen || len(s.Evidence) == 0 {
			t.Errorf("skill %s level %d evidence %d", s.SkillID, s.Level, len(s.Evidence))
		}
	}
	rs, _ := f.st.ListLabResults(ctx, f.user.ID, "linux-files", 10)
	if len(rs) != 1 || !rs[0].Passed || len(rs[0].Output) != MaxLabOutput {
		t.Fatalf("results %+v", rs)
	}
	ps, _ := f.st.ListProgress(ctx, f.user.ID)
	if len(ps) != 1 || ps[0].Status != store.ProgressCompleted {
		t.Fatalf("progress %+v", ps)
	}
	// A failed run pays nothing, a passed one pays the lab XP once.
	xpToday := func() int {
		var st struct {
			Skills  map[string]any `json:"skills"`
			XPToday int            `json:"xp_today"`
			Streak  int            `json:"streak"`
			Goal    int            `json:"daily_goal"`
		}
		_, b := f.do(req{method: "GET", path: protocol.PathState, hdr: f.bearer()})
		if err := json.Unmarshal(b, &st); err != nil || st.Goal != 20 || st.Streak != 1 || len(st.Skills) == 0 {
			t.Fatalf("state %s %v", b, err)
		}
		return st.XPToday
	}
	for _, passed := range []string{"false", "true"} {
		body := `{"passed":` + passed + `,"steps_passed":1,"steps_total":1}`
		if res, b := f.do(req{method: "POST", path: "/api/lessons/linux-permissions/lab/result", body: body, hdr: f.bearer()}); res.StatusCode != 204 {
			t.Fatalf("%d %s", res.StatusCode, b)
		}
		want := map[string]int{"false": 30, "true": 60}[passed]
		if got := xpToday(); got != want {
			t.Fatalf("XP today after passed=%s: %d, want %d", passed, got, want)
		}
	}

	if res, _ := f.do(req{method: "POST", path: "/api/lessons/linux-files/lab/result", body: `{"lab_id":"other"}`, hdr: f.bearer()}); res.StatusCode != 400 {
		t.Fatalf("wrong lab id: %d", res.StatusCode)
	}
	if res, _ := f.do(req{method: "POST", path: "/api/lessons/linux-files/lab/result", body: `not json`, hdr: f.bearer()}); res.StatusCode != 400 {
		t.Fatalf("bad json: %d", res.StatusCode)
	}
}

func TestJobs(t *testing.T) {
	f := setup(t)
	j := &store.Job{UserID: f.user.ID, Kind: store.JobAsk, Prompt: "p", LessonID: "linux-files"}
	if err := f.st.CreateJob(context.Background(), j); err != nil {
		t.Fatal(err)
	}
	res, b := f.do(req{method: "GET", path: "/api/jobs/" + itoa(j.ID), hdr: f.bearer()})
	var jj JobJSON
	_ = json.Unmarshal(b, &jj)
	if res.StatusCode != 200 || jj.ID != j.ID || jj.Status != "queued" || jj.LessonID != "linux-files" {
		t.Fatalf("%d %s", res.StatusCode, b)
	}
	if res, _ := f.do(req{method: "GET", path: "/api/jobs/999", hdr: f.bearer()}); res.StatusCode != 404 {
		t.Fatalf("missing job: %d", res.StatusCode)
	}
}

func itoa(n int64) string { b, _ := json.Marshal(n); return string(b) }

func TestTokens(t *testing.T) {
	f := setup(t)
	// A key cannot make another key.
	if res, b := f.do(req{method: "POST", path: "/api/tokens", body: `{"name":"ci"}`, hdr: f.bearer()}); res.StatusCode != 403 || strings.Contains(string(b), "fst_") {
		t.Fatalf("bearer create: %d %s", res.StatusCode, b)
	}

	// cookie create needs CSRF
	cookie := map[string]string{"Cookie": auth.SessionCookie + "=" + f.sess}
	if res, _ := f.do(req{method: "POST", path: "/api/tokens", body: `{"name":"web"}`, hdr: cookie}); res.StatusCode != 403 {
		t.Fatalf("cookie without csrf: %d", res.StatusCode)
	}
	// get the CSRF token the way templates do
	r := httptest.NewRequest("GET", "/", nil)
	r.AddCookie(&http.Cookie{Name: auth.SessionCookie, Value: f.sess})
	var csrf string
	f.auth.LoadUser(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { csrf = f.auth.CSRFToken(r) })).ServeHTTP(httptest.NewRecorder(), r)
	if csrf == "" {
		t.Fatal("no csrf token")
	}
	withCSRF := map[string]string{"Cookie": cookie["Cookie"], "X-CSRF-Token": csrf}
	res, b := f.do(req{method: "POST", path: "/api/tokens", body: `{"name":"ci"}`, hdr: withCSRF})
	var tj TokenJSON
	_ = json.Unmarshal(b, &tj)
	if res.StatusCode != 201 || !strings.HasPrefix(tj.Token, "fst_") || tj.Name != "ci" {
		t.Fatalf("cookie with csrf: %d %s", res.StatusCode, b)
	}
	if res, _ := f.do(req{method: "POST", path: "/api/tokens", body: `{"name":" "}`, hdr: withCSRF}); res.StatusCode != 400 {
		t.Fatalf("empty name: %d", res.StatusCode)
	}

	res, b = f.do(req{method: "GET", path: "/api/tokens", hdr: f.bearer()})
	var list struct{ Tokens []TokenJSON }
	_ = json.Unmarshal(b, &list)
	if res.StatusCode != 200 || len(list.Tokens) != 2 || strings.Contains(string(b), "fst_") || strings.Contains(string(b), "hash") {
		t.Fatalf("list: %d %s", res.StatusCode, b)
	}

	if res, _ := f.do(req{method: "DELETE", path: "/api/tokens/" + itoa(tj.ID), hdr: f.bearer()}); res.StatusCode != 204 {
		t.Fatalf("revoke: %d", res.StatusCode)
	}
	if res, _ := f.do(req{method: "GET", path: "/api/me", hdr: map[string]string{"Authorization": "Bearer " + tj.Token}}); res.StatusCode != 401 {
		t.Fatalf("revoked token still works: %d", res.StatusCode)
	}
	if res, _ := f.do(req{method: "DELETE", path: "/api/tokens/99999", hdr: f.bearer()}); res.StatusCode != 404 {
		t.Fatalf("revoke missing: %d", res.StatusCode)
	}
}
