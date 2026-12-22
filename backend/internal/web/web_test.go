package web

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/jobs"
	"github.com/dharunashokkumar/from-scratch/backend/internal/learn"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/mem"
)

// ---- fakes ----

// fakeAuth authenticates by the X-Test-User header (user id).
type fakeAuth struct {
	st        store.Store
	mu        sync.Mutex
	approved  []string
	denied    []string
	devices   map[string]*store.DeviceCode
	loggedOut []string
}

func (f *fakeAuth) Register(ctx context.Context, email, name, password string) (string, *store.User, error) {
	if len(password) < 10 {
		return "", nil, auth.ErrWeakPassword
	}
	u := &store.User{Email: email, Name: name, Role: store.RoleLearner}
	if err := f.st.CreateUser(ctx, u); err != nil {
		return "", nil, auth.ErrEmailTaken
	}
	return "sess-" + strconv.FormatInt(u.ID, 10), u, nil
}

func (f *fakeAuth) Login(ctx context.Context, email, password string) (string, *store.User, error) {
	u, err := f.st.UserByEmail(ctx, email)
	if err != nil || password != "correct-horse" {
		return "", nil, auth.ErrBadCredentials
	}
	return "sess-" + strconv.FormatInt(u.ID, 10), u, nil
}

func (f *fakeAuth) Logout(ctx context.Context, tok string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.loggedOut = append(f.loggedOut, tok)
	return nil
}

func (f *fakeAuth) SetSessionCookie(w http.ResponseWriter, tok string) {
	http.SetCookie(w, &http.Cookie{Name: auth.SessionCookie, Value: tok, Path: "/", HttpOnly: true})
}

func (f *fakeAuth) ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: auth.SessionCookie, Value: "", Path: "/", MaxAge: -1})
}

func (f *fakeAuth) CreateAPIToken(ctx context.Context, u *store.User, name string) (string, *store.APIToken, error) {
	raw := "fst_testtoken" + name
	sum := sha256.Sum256([]byte(raw))
	t := &store.APIToken{UserID: u.ID, Name: name, TokenHash: hex.EncodeToString(sum[:])}
	if err := f.st.CreateAPIToken(ctx, t); err != nil {
		return "", nil, err
	}
	return raw, t, nil
}

func (f *fakeAuth) LookupDevice(ctx context.Context, code string) (*store.DeviceCode, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	d, ok := f.devices[code]
	if !ok {
		return nil, store.ErrNotFound
	}
	c := *d
	return &c, nil
}

func (f *fakeAuth) ApproveDevice(ctx context.Context, code string, u *store.User) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.approved = append(f.approved, code+"@"+strconv.FormatInt(u.ID, 10))
	return nil
}

func (f *fakeAuth) DenyDevice(ctx context.Context, code string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.denied = append(f.denied, code)
	return nil
}

func (f *fakeAuth) LoadUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if v := r.Header.Get("X-Test-User"); v != "" {
			id, _ := strconv.ParseInt(v, 10, 64)
			if u, err := f.st.UserByID(r.Context(), id); err == nil {
				r = r.WithContext(auth.WithUser(r.Context(), u))
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (f *fakeAuth) RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if auth.UserFrom(r.Context()) == nil {
			http.Redirect(w, r, "/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (f *fakeAuth) RequireOwner(next http.Handler) http.Handler {
	return f.RequireUser(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if auth.UserFrom(r.Context()).Role != store.RoleOwner {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	}))
}

func (f *fakeAuth) CSRFToken(r *http.Request) string {
	u := auth.UserFrom(r.Context())
	if u == nil || r.Header.Get("Authorization") != "" {
		return ""
	}
	return fmt.Sprintf("csrf-%d", u.ID)
}

// fakeHub stores jobs and replays a scripted list of events per job.
type fakeHub struct {
	st     store.Store
	mu     sync.Mutex
	online bool
	queued []*store.Job
	script []jobs.Event // emitted (with JobID set) on Subscribe
}

func (h *fakeHub) Enqueue(ctx context.Context, j *store.Job) error {
	if err := h.st.CreateJob(ctx, j); err != nil {
		return err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.queued = append(h.queued, j)
	return nil
}

func (h *fakeHub) Subscribe(ctx context.Context, userID, jobID int64) (<-chan jobs.Event, func(), error) {
	j, err := h.st.GetJob(ctx, userID, jobID)
	if err != nil {
		return nil, nil, err
	}
	h.mu.Lock()
	script := append([]jobs.Event{{JobID: jobID, Chunk: j.Output, Status: j.Status}}, h.script...)
	h.mu.Unlock()
	ch := make(chan jobs.Event, len(script))
	for _, e := range script {
		e.JobID = jobID
		ch <- e
	}
	close(ch)
	return ch, func() {}, nil
}

func (h *fakeHub) AgentOnline(int64) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.online
}

func (h *fakeHub) Cancel(ctx context.Context, userID, jobID int64) error {
	return h.st.FinishJob(ctx, jobID, store.JobCancelled, "")
}

// ---- harness ----

type env struct {
	t       *testing.T
	st      *mem.Store
	lib     *content.Library
	auth    *fakeAuth
	hub     *fakeHub
	srv     *Server
	h       http.Handler
	owner   *store.User
	learner *store.User
}

func newEnv(t *testing.T) *env {
	t.Helper()
	st := mem.New()
	lib, probs, err := content.Load("../content/testdata", content.Options{NoD2: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range probs {
		if p.Severity == "error" {
			t.Fatalf("content problem: %+v", p)
		}
	}
	e := &env{t: t, st: st, lib: lib}
	e.auth = &fakeAuth{st: st, devices: map[string]*store.DeviceCode{}}
	e.hub = &fakeHub{st: st}
	ctx := context.Background()
	e.owner = &store.User{Email: "owner@example.com", Name: "Owner", Role: store.RoleOwner}
	e.learner = &store.User{Email: "learner@example.com", Name: "Learner", Role: store.RoleLearner}
	for _, u := range []*store.User{e.owner, e.learner} {
		if err := st.CreateUser(ctx, u); err != nil {
			t.Fatal(err)
		}
		if err := st.SavePrefs(ctx, &store.Prefs{UserID: u.ID, PathID: "placement", DailyXP: 20, Timezone: "Asia/Kolkata", Onboarded: true}); err != nil {
			t.Fatal(err)
		}
	}
	e.srv, err = New(Deps{Store: st, Lib: func() *content.Library { return e.lib }, Auth: e.auth, Jobs: e.hub, Learn: learn.New(st), BaseURL: "https://prep.example.com"})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	e.srv.Routes(mux)
	e.h = mux
	return e
}

type reqOpt struct {
	user   *store.User
	form   url.Values
	hx     bool
	json   bool
	noCSRF bool
	csrf   string
	header map[string]string
}

func (e *env) do(method, path string, o reqOpt) *httptest.ResponseRecorder {
	e.t.Helper()
	var body io.Reader
	if o.form != nil {
		body = strings.NewReader(o.form.Encode())
	}
	r := httptest.NewRequest(method, path, body)
	if o.form != nil {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if o.user != nil {
		r.Header.Set("X-Test-User", strconv.FormatInt(o.user.ID, 10))
		if method == http.MethodPost && !o.noCSRF {
			tok := o.csrf
			if tok == "" {
				tok = fmt.Sprintf("csrf-%d", o.user.ID)
			}
			r.Header.Set("X-CSRF-Token", tok)
		}
	}
	if o.hx {
		r.Header.Set("HX-Request", "true")
	}
	if o.json {
		r.Header.Set("Accept", "application/json")
	}
	for k, v := range o.header {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, r)
	return w
}

func checkPage(t *testing.T, path string, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	if w.Code != want {
		t.Fatalf("%s: status %d, want %d\n%s", path, w.Code, want, w.Body.String())
	}
	b := w.Body.String()
	for _, bad := range []string{"&lt;no value&gt;", "<no value>", "ZgotmplZ", "template:"} {
		if strings.Contains(b, bad) {
			t.Errorf("%s: body contains %q", path, bad)
		}
	}
}

// seed creates rows so every branch of every page renders.
func (e *env) seed() {
	e.t.Helper()
	ctx := context.Background()
	u := e.owner
	must := func(err error) {
		e.t.Helper()
		if err != nil {
			e.t.Fatal(err)
		}
	}
	must(e.srv.d.Learn.Viewed(ctx, u.ID, e.lib.Lessons["linux-files"]))
	_, err := e.srv.d.Learn.SubmitQuiz(ctx, u.ID, e.lib.Lessons["linux-files"], []string{"1", "/", "1,2,0"})
	must(err)
	must(e.srv.d.Learn.LabResult(ctx, u.ID, e.lib.Lessons["linux-files"], &store.LabResult{LabID: "linux-files-lab", Passed: true, StepsPassed: 1, StepsTotal: 1}))
	must(e.st.AddProposal(ctx, &store.Proposal{UserID: e.learner.ID, Kind: "lesson", Target: "linux-files", Reason: "clearer", Content: "--- a/lesson.md\n+++ b/lesson.md\n@@ -1 +1 @@\n-old line\n+new <b>line</b>\n"}))
	must(e.st.AddProposal(ctx, &store.Proposal{UserID: e.learner.ID, Kind: "feature", Target: "ui", Reason: "idea", Content: "plain text idea"}))
	must(e.st.AddChangelog(ctx, &store.ChangelogEntry{Kind: "system", Summary: "hello"}))
	_, _, err = e.auth.CreateAPIToken(ctx, u, "laptop")
	must(err)
}

// ---- tests ----

func TestPagesRenderSignedIn(t *testing.T) {
	e := newEnv(t)
	e.seed()
	e.auth.devices["ABCD-EFGH"] = &store.DeviceCode{UserCode: "ABCD-EFGH", ClientName: "cli on laptop", Status: store.DevicePending}

	// a job so /jobs/{id} renders (queued and done variants)
	w := e.do("POST", "/lessons/linux-files/ask", reqOpt{user: e.owner, form: url.Values{"kind": {"stuck"}}, hx: true})
	checkPage(t, "ask", w, 200)
	j1 := e.hub.queued[0]
	w = e.do("POST", "/lessons/linux-files/ask", reqOpt{user: e.owner, form: url.Values{"kind": {"ask"}, "text": {"why?"}}, hx: true})
	checkPage(t, "ask2", w, 200)
	j2 := e.hub.queued[1]
	_ = e.st.AppendJobOutput(context.Background(), j2.ID, "## Answer\n\n```\n[a]->[b]\n```\n<script>x</script>")
	_ = e.st.FinishJob(context.Background(), j2.ID, store.JobDone, "")

	paths := []string{
		"/", "/tracks/linux", "/tracks/dsa",
		"/lessons/linux-files", "/lessons/linux-permissions", "/lessons/dsa-two-sum",
		"/lessons/linux-files/quiz", "/lessons/dsa-two-sum/quiz",
		"/lessons/linux-files/lab", "/lessons/dsa-two-sum/lab",
		"/interview", "/interview?mode=ai-pair",
		"/lessons/linux-files/interview", "/lessons/linux-files/interview?mode=ai-pair",
		"/lessons/linux-permissions/interview",
		"/review", "/review-queue", "/review-queue?status=all", "/review-queue?status=approved",
		"/tracks", "/me", "/settings", "/connect", "/welcome", "/lessons/linux-files/full", "/lessons/linux-files/p/see", "/lessons/linux-files/p/quiz",
		"/settings/tokens", "/device", "/device?code=ABCD-EFGH", "/device?code=NOPE-NOPE",
		"/changelog",
		fmt.Sprintf("/jobs/%d", j1.ID), fmt.Sprintf("/jobs/%d", j2.ID),
	}
	for _, p := range paths {
		checkPage(t, p, e.do("GET", p, reqOpt{user: e.owner}), 200)
	}
	// learner (no data) too
	for _, p := range []string{"/", "/tracks/linux", "/lessons/linux-files", "/interview", "/settings/tokens", "/changelog"} {
		checkPage(t, "learner "+p, e.do("GET", p, reqOpt{user: e.learner}), 200)
	}
	// done job renders markdown without raw HTML
	b := e.do("GET", fmt.Sprintf("/jobs/%d", j2.ID), reqOpt{user: e.owner}).Body.String()
	if !strings.Contains(b, "<h2") || strings.Contains(b, "<script>x</script>") {
		t.Errorf("job markdown not rendered safely:\n%s", b)
	}
	// prerequisites: the learner has not completed linux-files
	if b := e.do("GET", "/lessons/linux-permissions", reqOpt{user: e.learner}).Body.String(); !strings.Contains(b, "This builds on") {
		t.Error("missing prerequisite notice")
	}
	// the path
	home := e.do("GET", "/", reqOpt{user: e.owner}).Body.String()
	for _, want := range []string{"first step", `data-now`, "Today", "in a row", "Your path", "Linux from zero"} {
		if !strings.Contains(home, want) {
			t.Errorf("home missing %q", want)
		}
	}
	if !strings.Contains(home, `hx-headers="{&#34;X-CSRF-Token&#34;:&#34;csrf-`) {
		t.Errorf("body hx-headers missing csrf")
	}
	// lesson: picture first
	les := e.do("GET", "/lessons/linux-permissions/full", reqOpt{user: e.owner}).Body.String()
	pi, wi := strings.Index(les, `id="picture"`), strings.Index(les, `id="why"`)
	if pi < 0 || wi < 0 || pi > wi {
		t.Errorf("picture section must come before why (%d, %d)", pi, wi)
	}
	for _, want := range []string{"Explain deeper", "I'm stuck", "Make me a lab", "fromscratch lab linux-permissions", "Interview angle"} {
		if !strings.Contains(les, want) {
			t.Errorf("lesson page missing %q", want)
		}
	}
}

func TestPagesRenderSignedOut(t *testing.T) {
	e := newEnv(t)
	for _, p := range []string{"/", "/login", "/register", "/tracks/linux", "/login?next=/lessons/linux-files"} {
		checkPage(t, p, e.do("GET", p, reqOpt{}), 200)
	}
	if b := e.do("GET", "/", reqOpt{}).Body.String(); !strings.Contains(b, "Linux from zero") || !strings.Contains(b, "Create a free account") {
		t.Errorf("landing missing tracks or register link")
	}
	w := e.do("GET", "/lessons/linux-files", reqOpt{})
	if w.Code != http.StatusSeeOther || !strings.HasPrefix(w.Header().Get("Location"), "/login?next=") {
		t.Fatalf("signed-out lesson: %d %s", w.Code, w.Header().Get("Location"))
	}
}

func TestNotFound(t *testing.T) {
	e := newEnv(t)
	for _, p := range []string{"/lessons/nope", "/tracks/nope", "/nope", "/jobs/999", "/lessons/nope/quiz", "/static/nope.css"} {
		w := e.do("GET", p, reqOpt{user: e.owner})
		checkPage(t, p, w, 404)
	}
	if b := e.do("GET", "/lessons/nope", reqOpt{user: e.owner}).Body.String(); !strings.Contains(b, "Page not found") {
		t.Error("404 page text")
	}
}

// Every page loads htmx and its SSE extension from this server, in order.
func TestPagesLoadHTMX(t *testing.T) {
	e := newEnv(t)
	b := e.do("GET", "/login", reqOpt{}).Body.String()
	last := -1
	for _, f := range []string{"htmx.min.js", "sse.js", "app.js"} {
		i := strings.Index(b, `<script src="/static/`+f+`?v=`)
		if i <= last {
			t.Errorf("%s missing or out of order", f)
		}
		last = i
		if w := e.do("GET", "/static/"+f, reqOpt{}); w.Code != 200 || w.Body.Len() == 0 {
			t.Errorf("%s: %d", f, w.Code)
		}
	}
	if !strings.Contains(b, `"allowEval":false`) {
		t.Error("htmx must not evaluate code from attributes")
	}
}

func TestStatic(t *testing.T) {
	e := newEnv(t)
	home := e.do("GET", "/", reqOpt{}).Body.String()
	i := strings.Index(home, "/static/app.css?v=")
	if i < 0 {
		t.Fatal("no hashed css link")
	}
	href := home[i : i+strings.Index(home[i:], `"`)]
	w := e.do("GET", href, reqOpt{})
	if w.Code != 200 || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") || !strings.Contains(w.Header().Get("Content-Type"), "text/css") {
		t.Fatalf("static: %d %v", w.Code, w.Header())
	}
	if w := e.do("GET", "/static/app.js", reqOpt{}); w.Code != 200 || w.Header().Get("Cache-Control") != "public, max-age=3600" {
		t.Fatalf("app.js: %d %v", w.Code, w.Header())
	}
}

func TestQuizScoresAndRaisesSkills(t *testing.T) {
	e := newEnv(t)
	u := e.learner
	// wrong answers: no skill raise
	w := e.do("POST", "/lessons/linux-files/quiz", reqOpt{user: u, hx: true, form: url.Values{"q0": {"0"}, "q1": {"/home"}}})
	checkPage(t, "quiz wrong", w, 200)
	if !strings.Contains(w.Body.String(), "0%") || !strings.Contains(w.Body.String(), "Not quite") {
		t.Errorf("wrong quiz result: %s", w.Body.String())
	}
	sk, _ := e.st.ListSkills(context.Background(), u.ID)
	if len(sk) != 0 {
		t.Fatalf("skills raised on fail: %+v", sk)
	}
	// right answers with the order selects
	w = e.do("POST", "/lessons/linux-files/quiz", reqOpt{user: u, hx: true, form: url.Values{
		"q0": {"1"}, "q1": {"/"}, "q2_p1": {"1"}, "q2_p2": {"2"}, "q2_p3": {"0"},
	}})
	checkPage(t, "quiz right", w, 200)
	b := w.Body.String()
	if !strings.Contains(b, "100%") || !strings.Contains(b, "3 of 3 correct") || !strings.Contains(b, "unseen → can explain") {
		t.Errorf("right quiz result: %s", b)
	}
	if strings.Contains(b, "<html") {
		t.Error("htmx quiz POST returned a full page")
	}
	levels, _ := e.srv.skillLevels(httptest.NewRequest("GET", "/", nil), u)
	for _, s := range []string{"ls", "cd", "paths"} {
		if levels[s] != store.SkillCanExplain {
			t.Errorf("skill %s = %d, want %d", s, levels[s], store.SkillCanExplain)
		}
	}
	// non-htmx POST renders the full quiz page with the result
	w = e.do("POST", "/lessons/linux-files/quiz", reqOpt{user: u, form: url.Values{"q0": {"1"}, "q1": {"/"}, "q2": {"1,2,0"}}})
	checkPage(t, "quiz full", w, 200)
	if !strings.Contains(w.Body.String(), "<html") || !strings.Contains(w.Body.String(), "100%") {
		t.Error("full-page quiz result")
	}
}

func TestAskEnqueuesJob(t *testing.T) {
	e := newEnv(t)
	w := e.do("POST", "/lessons/linux-permissions/ask", reqOpt{user: e.learner, hx: true, form: url.Values{"kind": {"explain-deeper"}, "text": {"why octal?"}}})
	checkPage(t, "ask", w, 200)
	if len(e.hub.queued) != 1 {
		t.Fatalf("queued %d jobs", len(e.hub.queued))
	}
	j := e.hub.queued[0]
	if j.Kind != store.JobExplainDeeper || j.LessonID != "linux-permissions" || j.UserID != e.learner.ID {
		t.Errorf("job: %+v", j)
	}
	for _, want := range []string{"linux-permissions", "File permissions", "get_lesson", "my_state", "why octal?", "Understand it simply", "read-only"} {
		if !strings.HasPrefix(j.Prompt, "Explain deeper on linux-permissions: why octal?\n") {
			t.Errorf("first line must follow the kit format: %q", j.Prompt)
		}
		if !strings.Contains(j.Prompt, want) {
			t.Errorf("prompt missing %q:\n%s", want, j.Prompt)
		}
	}
	b := w.Body.String()
	if !strings.Contains(b, fmt.Sprintf(`sse-connect="/jobs/%d/stream?from=0"`, j.ID)) || !strings.Contains(b, "offline") {
		t.Errorf("fragment: %s", b)
	}
	ev, _ := e.st.ListEvents(context.Background(), e.learner.ID, "", 10)
	if len(ev) != 1 || ev[0].Kind != store.EventExplain || !strings.Contains(ev[0].Body, "why octal?") {
		t.Errorf("events: %+v", ev)
	}
	// online agent: no offline notice
	e.hub.online = true
	w = e.do("POST", "/lessons/linux-permissions/ask", reqOpt{user: e.learner, hx: true, form: url.Values{"kind": {"make-lab"}}})
	if strings.Contains(w.Body.String(), "is offline") {
		t.Error("offline notice shown while online")
	}
	// non-htmx: redirect to the job page
	w = e.do("POST", "/lessons/linux-permissions/ask", reqOpt{user: e.learner, form: url.Values{"kind": {"stuck"}}})
	if w.Code != http.StatusSeeOther || !strings.HasPrefix(w.Header().Get("Location"), "/jobs/") {
		t.Errorf("non-hx ask: %d %s", w.Code, w.Header().Get("Location"))
	}
	// empty free-form ask: notice, no job
	n := len(e.hub.queued)
	w = e.do("POST", "/lessons/linux-permissions/ask", reqOpt{user: e.learner, hx: true, form: url.Values{"kind": {"ask"}}})
	if len(e.hub.queued) != n || !strings.Contains(w.Body.String(), "Type your question") {
		t.Errorf("empty ask enqueued or no notice")
	}
	// bad kind
	if w := e.do("POST", "/lessons/linux-permissions/ask", reqOpt{user: e.learner, form: url.Values{"kind": {"rm-rf"}}}); w.Code != 400 {
		t.Errorf("bad kind: %d", w.Code)
	}
	// interview (ai-pair) job
	w = e.do("POST", "/lessons/linux-files/ask", reqOpt{user: e.learner, hx: true, form: url.Values{"kind": {"interview"}, "q": {"0"}, "text": {"absolute starts at /"}}})
	checkPage(t, "interview ask", w, 200)
	last := e.hub.queued[len(e.hub.queued)-1]
	if last.Kind != store.JobInterview || !strings.Contains(last.Prompt, "absolute and a relative path") || !strings.HasPrefix(last.Prompt, "Mock interview on linux-files: ") {
		t.Errorf("interview job: %+v", last)
	}
}

func TestJobStreamSSE(t *testing.T) {
	e := newEnv(t)
	e.do("POST", "/lessons/linux-files/ask", reqOpt{user: e.learner, hx: true, form: url.Values{"kind": {"stuck"}}})
	j := e.hub.queued[0]
	ctx := context.Background()
	_ = e.st.AppendJobOutput(ctx, j.ID, "hello <b>")
	e.hub.script = []jobs.Event{
		{Status: store.JobRunning},
		{Chunk: "world\nline2", Status: store.JobRunning},
		{Status: store.JobDone, Done: true},
	}
	srv := httptest.NewServer(e.h)
	defer srv.Close()
	get := func(path string, hdr map[string]string) string {
		req, _ := http.NewRequest("GET", srv.URL+path, nil)
		req.Header.Set("X-Test-User", strconv.FormatInt(e.learner.ID, 10))
		for k, v := range hdr {
			req.Header.Set(k, v)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") || resp.Header.Get("X-Accel-Buffering") != "no" {
			t.Fatalf("stream: %d %v", resp.StatusCode, resp.Header)
		}
		b, _ := io.ReadAll(resp.Body)
		return string(b)
	}
	body := get(fmt.Sprintf("/jobs/%d/stream", j.ID), nil)
	for _, want := range []string{"event: chunk", "data: hello &lt;b&gt;", "data: world", "data: line2", "event: status", "event: done", "job-final"} {
		if !strings.Contains(body, want) {
			t.Errorf("stream missing %q:\n%s", want, body)
		}
	}
	// resume from a byte offset: replay skips what the page already showed
	body = get(fmt.Sprintf("/jobs/%d/stream?from=6", j.ID), nil)
	if strings.Contains(body, "data: hello") || !strings.Contains(body, "data: &lt;b&gt;\n") || !strings.Contains(body, "data: world") {
		t.Errorf("from=6 stream:\n%s", body)
	}
	body = get(fmt.Sprintf("/jobs/%d/stream", j.ID), map[string]string{"Last-Event-ID": "20"})
	if strings.Contains(body, "event: chunk") {
		t.Errorf("Last-Event-ID at end should send no chunk:\n%s", body)
	}
	// other user's job
	req, _ := http.NewRequest("GET", srv.URL+fmt.Sprintf("/jobs/%d/stream", j.ID), nil)
	req.Header.Set("X-Test-User", strconv.FormatInt(e.owner.ID, 10))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 404 {
		t.Errorf("foreign job stream: %d", resp.StatusCode)
	}
}

func TestJobStreamHeartbeat(t *testing.T) {
	e := newEnv(t)
	e.do("POST", "/lessons/linux-files/ask", reqOpt{user: e.learner, hx: true, form: url.Values{"kind": {"stuck"}}})
	j := e.hub.queued[0]
	old := heartbeat
	heartbeat = 20 * time.Millisecond
	defer func() { heartbeat = old }()
	// a hub whose channel stays open until the request ends
	e.srv.d.Jobs = &blockingHub{fakeHub: e.hub}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancel()
	r := httptest.NewRequest("GET", fmt.Sprintf("/jobs/%d/stream", j.ID), nil).WithContext(ctx)
	r.Header.Set("X-Test-User", strconv.FormatInt(e.learner.ID, 10))
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, r)
	if !strings.Contains(w.Body.String(), ": ping") {
		t.Errorf("no heartbeat:\n%s", w.Body.String())
	}
}

type blockingHub struct{ *fakeHub }

func (b *blockingHub) Subscribe(ctx context.Context, userID, jobID int64) (<-chan jobs.Event, func(), error) {
	if _, err := b.st.GetJob(ctx, userID, jobID); err != nil {
		return nil, nil, err
	}
	return make(chan jobs.Event), func() {}, nil
}

func TestCSRF(t *testing.T) {
	e := newEnv(t)
	form := url.Values{"kind": {"stuck"}}
	if w := e.do("POST", "/lessons/linux-files/ask", reqOpt{user: e.learner, form: form, noCSRF: true}); w.Code != 403 {
		t.Errorf("no token: %d", w.Code)
	}
	if w := e.do("POST", "/lessons/linux-files/ask", reqOpt{user: e.learner, form: form, csrf: "csrf-999"}); w.Code != 403 {
		t.Errorf("wrong token: %d", w.Code)
	}
	if len(e.hub.queued) != 0 {
		t.Fatal("job enqueued without a valid token")
	}
	// form field works
	f := url.Values{"kind": {"stuck"}, "csrf": {fmt.Sprintf("csrf-%d", e.learner.ID)}}
	if w := e.do("POST", "/lessons/linux-files/ask", reqOpt{user: e.learner, form: f, noCSRF: true}); w.Code != http.StatusSeeOther {
		t.Errorf("form token: %d", w.Code)
	}
	// cross-origin is refused even with the token
	if w := e.do("POST", "/lessons/linux-files/ask", reqOpt{user: e.learner, form: form, header: map[string]string{"Origin": "https://evil.example"}}); w.Code != 403 {
		t.Errorf("cross-origin: %d", w.Code)
	}
	// configured base URL origin is accepted
	if w := e.do("POST", "/lessons/linux-files/ask", reqOpt{user: e.learner, form: form, header: map[string]string{"Origin": "https://prep.example.com"}}); w.Code != http.StatusSeeOther {
		t.Errorf("base-url origin: %d", w.Code)
	}
	// bearer requests are exempt
	if w := e.do("POST", "/lessons/linux-files/ask", reqOpt{user: e.learner, form: form, noCSRF: true, header: map[string]string{"Authorization": "Bearer fst_x"}}); w.Code != http.StatusSeeOther {
		t.Errorf("bearer: %d", w.Code)
	}
	// logout without token is refused for a signed-in user
	if w := e.do("POST", "/logout", reqOpt{user: e.learner, noCSRF: true}); w.Code != 403 {
		t.Errorf("logout no token: %d", w.Code)
	}
}

func TestReviewOwnerOnly(t *testing.T) {
	e := newEnv(t)
	e.seed()
	if w := e.do("GET", "/review-queue", reqOpt{user: e.learner}); w.Code != 403 {
		t.Fatalf("learner /review: %d", w.Code)
	}
	if w := e.do("POST", "/review/1", reqOpt{user: e.learner, form: url.Values{"decision": {"approve"}}}); w.Code != 403 {
		t.Fatalf("learner POST /review: %d", w.Code)
	}
	ps, _ := e.st.ListProposals(context.Background(), store.ProposalOpen, 10)
	if len(ps) != 2 {
		t.Fatalf("proposals: %d", len(ps))
	}
	page := e.do("GET", "/review-queue", reqOpt{user: e.owner}).Body.String()
	if !strings.Contains(page, `<span class="add">&#43;new &lt;b&gt;line&lt;/b&gt;</span>`) || !strings.Contains(page, `<span class="del">-old line</span>`) {
		t.Errorf("diff not colored/escaped:\n%s", page)
	}
	var diffID int64
	for _, p := range ps {
		if p.Kind == "lesson" {
			diffID = p.ID
		}
	}
	w := e.do("POST", fmt.Sprintf("/review/%d", diffID), reqOpt{user: e.owner, form: url.Values{"decision": {"approve"}, "note": {"good"}}})
	if w.Code != http.StatusSeeOther {
		t.Fatalf("approve: %d %s", w.Code, w.Body.String())
	}
	p, _ := e.st.GetProposal(context.Background(), diffID)
	if p.Status != store.ProposalApproved || p.ReviewNote != "good" || p.ReviewerID == nil || *p.ReviewerID != e.owner.ID {
		t.Errorf("proposal after approve: %+v", p)
	}
	cl, _ := e.st.ListChangelog(context.Background(), 10)
	found := false
	for _, c := range cl {
		found = found || (c.Kind == "proposal" && strings.Contains(c.Summary, "Approved proposal") && c.Ref == fmt.Sprintf("proposal:%d", diffID))
	}
	if !found {
		t.Errorf("no changelog entry: %+v", cl)
	}
}

func TestDeviceApproveDeny(t *testing.T) {
	e := newEnv(t)
	e.auth.devices["WDJB-MJHT"] = &store.DeviceCode{UserCode: "WDJB-MJHT", ClientName: "laptop <b>", Status: store.DevicePending}
	page := e.do("GET", "/device?code=wdjb-mjht", reqOpt{user: e.learner})
	checkPage(t, "device", page, 200)
	if !strings.Contains(page.Body.String(), "laptop &lt;b&gt;") || !strings.Contains(page.Body.String(), "Approve") {
		t.Errorf("device page: %s", page.Body.String())
	}
	w := e.do("POST", "/device", reqOpt{user: e.learner, form: url.Values{"code": {"WDJB-MJHT"}, "action": {"approve"}}})
	checkPage(t, "approve", w, 200)
	if len(e.auth.approved) != 1 || e.auth.approved[0] != fmt.Sprintf("WDJB-MJHT@%d", e.learner.ID) {
		t.Errorf("approved: %v", e.auth.approved)
	}
	e.do("POST", "/device", reqOpt{user: e.learner, form: url.Values{"code": {"WDJB-MJHT"}, "action": {"deny"}}})
	if len(e.auth.denied) != 1 {
		t.Errorf("denied: %v", e.auth.denied)
	}
	if w := e.do("POST", "/device", reqOpt{user: e.learner, form: url.Values{"code": {"NOPE"}, "action": {"approve"}}}); w.Code != 400 {
		t.Errorf("unknown code: %d", w.Code)
	}
	if w := e.do("GET", "/device?code=WDJB-MJHT", reqOpt{}); w.Code != http.StatusSeeOther {
		t.Errorf("signed-out device page: %d", w.Code)
	}
}

func TestXSSEscaped(t *testing.T) {
	e := newEnv(t)
	l := e.lib.Lessons["linux-files"]
	l.Title = `<script>alert(1)</script>`
	l.Quiz.Questions[0].Q = `<img src=x onerror=alert(2)>`
	l.Quiz.Questions[0].Options = []string{`<script>alert(3)</script>`, "ls", "rm"}
	l.Interview[0].Question = `<script>alert(4)</script>`
	for _, p := range []string{"/lessons/linux-files", "/tracks/linux", "/lessons/linux-files/quiz", "/lessons/linux-files/interview", "/interview", "/"} {
		w := e.do("GET", p, reqOpt{user: e.owner})
		checkPage(t, p, w, 200)
		b := w.Body.String()
		if strings.Contains(b, "<script>alert") || strings.Contains(b, "<img src=x") {
			t.Errorf("%s: unescaped user/content text", p)
		}
	}
	b := e.do("GET", "/lessons/linux-files", reqOpt{user: e.owner}).Body.String()
	if !strings.Contains(b, "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Error("escaped title missing")
	}
	// a learner's question is escaped in the stream and never echoed raw
	w := e.do("POST", "/lessons/linux-files/ask", reqOpt{user: e.owner, hx: true, form: url.Values{"kind": {"ask"}, "text": {"<script>alert(5)</script>"}}})
	if strings.Contains(w.Body.String(), "<script>alert") {
		t.Error("ask fragment echoes raw script")
	}
	// token names escaped
	e.do("POST", "/settings/tokens", reqOpt{user: e.owner, form: url.Values{"name": {"<b>x</b>"}}})
	if b := e.do("GET", "/settings/tokens", reqOpt{user: e.owner}).Body.String(); strings.Contains(b, "<b>x</b>") {
		t.Error("token name not escaped")
	}
}

func TestInterviewGrade(t *testing.T) {
	e := newEnv(t)
	u := e.learner
	w := e.do("POST", "/lessons/linux-files/interview/grade", reqOpt{user: u, hx: true, form: url.Values{"q": {"0"}, "grade": {"partly"}, "answer": {"starts at slash"}}})
	checkPage(t, "grade partly", w, 200)
	levels, _ := e.srv.skillLevels(httptest.NewRequest("GET", "/", nil), u)
	if levels["paths"] != 0 {
		t.Fatalf("partly raised skills: %v", levels)
	}
	w = e.do("POST", "/lessons/linux-files/interview/grade", reqOpt{user: u, hx: true, form: url.Values{"q": {"0"}, "grade": {"nailed"}}})
	checkPage(t, "grade nailed", w, 200)
	if !strings.Contains(w.Body.String(), "No-AI mock") || !strings.Contains(w.Body.String(), "a week later") {
		t.Errorf("nailed: %s", w.Body.String())
	}
	// DESIGN 2.2: a passing mock from level 0 only marks the skill seen; level 4 needs level 3 for 7 days.
	levels, _ = e.srv.skillLevels(httptest.NewRequest("GET", "/", nil), u)
	if levels["paths"] != store.SkillSeen {
		t.Errorf("nailed skills: %v", levels)
	}
	ev, _ := e.st.ListEvents(context.Background(), u.ID, "self-grade", 10)
	if len(ev) != 3 || ev[0].Kind != store.EventResult || ev[1].Kind != store.EventNote { // 2 self-grade notes + 1 result
		t.Errorf("self-grade events: %+v", ev)
	}
	if w := e.do("POST", "/lessons/linux-files/interview/grade", reqOpt{user: u, form: url.Values{"q": {"9"}, "grade": {"nailed"}}}); w.Code != 400 {
		t.Errorf("bad q: %d", w.Code)
	}
}

func TestLoginRegisterLogout(t *testing.T) {
	e := newEnv(t)
	w := e.do("POST", "/login", reqOpt{form: url.Values{"email": {"learner@example.com"}, "password": {"correct-horse"}, "next": {"//evil.example/x"}}})
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/" {
		t.Fatalf("login with evil next: %d %q", w.Code, w.Header().Get("Location"))
	}
	if !strings.Contains(w.Header().Get("Set-Cookie"), auth.SessionCookie) {
		t.Error("no session cookie")
	}
	w = e.do("POST", "/login", reqOpt{form: url.Values{"email": {"learner@example.com"}, "password": {"correct-horse"}, "next": {"/lessons/linux-files"}}})
	if w.Header().Get("Location") != "/lessons/linux-files" {
		t.Errorf("next not honored: %q", w.Header().Get("Location"))
	}
	w = e.do("POST", "/login", reqOpt{form: url.Values{"email": {"learner@example.com"}, "password": {"nope"}}})
	checkPage(t, "bad login", w, 401)
	if !strings.Contains(w.Body.String(), "Wrong email or password") {
		t.Error("bad login message")
	}
	w = e.do("POST", "/register", reqOpt{form: url.Values{"email": {"new@example.com"}, "name": {"New"}, "password": {"short"}}})
	checkPage(t, "weak", w, 400)
	w = e.do("POST", "/register", reqOpt{form: url.Values{"email": {"new@example.com"}, "name": {"New"}, "password": {"long-enough-pw"}}})
	if w.Code != http.StatusSeeOther {
		t.Errorf("register: %d", w.Code)
	}
	// signed in: GET /login redirects
	if w := e.do("GET", "/login?next=/interview", reqOpt{user: e.learner}); w.Header().Get("Location") != "/interview" {
		t.Errorf("login while signed in: %d %q", w.Code, w.Header().Get("Location"))
	}
	// logout
	r := httptest.NewRequest("POST", "/logout", nil)
	r.Header.Set("X-Test-User", strconv.FormatInt(e.learner.ID, 10))
	r.Header.Set("X-CSRF-Token", fmt.Sprintf("csrf-%d", e.learner.ID))
	r.AddCookie(&http.Cookie{Name: auth.SessionCookie, Value: "sess-x"})
	rw := httptest.NewRecorder()
	e.h.ServeHTTP(rw, r)
	if rw.Code != http.StatusSeeOther || len(e.auth.loggedOut) != 1 || e.auth.loggedOut[0] != "sess-x" {
		t.Errorf("logout: %d %v", rw.Code, e.auth.loggedOut)
	}
	// cross-site login form post is refused
	if w := e.do("POST", "/login", reqOpt{form: url.Values{"email": {"a"}, "password": {"b"}}, header: map[string]string{"Origin": "https://evil.example"}}); w.Code != 403 {
		t.Errorf("cross-site login: %d", w.Code)
	}
}

func TestTokens(t *testing.T) {
	e := newEnv(t)
	w := e.do("POST", "/settings/tokens", reqOpt{user: e.learner, form: url.Values{"name": {"laptop"}}})
	checkPage(t, "create token", w, 200)
	if !strings.Contains(w.Body.String(), "fst_testtokenlaptop") || w.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("raw token not shown once")
	}
	if b := e.do("GET", "/settings/tokens", reqOpt{user: e.learner}).Body.String(); strings.Contains(b, "fst_testtokenlaptop") {
		t.Error("raw token shown again")
	}
	ts, _ := e.st.ListAPITokens(context.Background(), e.learner.ID)
	w = e.do("POST", fmt.Sprintf("/settings/tokens/%d/revoke", ts[0].ID), reqOpt{user: e.learner})
	if w.Code != http.StatusSeeOther {
		t.Fatalf("revoke: %d", w.Code)
	}
	ts, _ = e.st.ListAPITokens(context.Background(), e.learner.ID)
	if ts[0].RevokedAt == nil {
		t.Error("not revoked")
	}
}

func TestDevModeReadsDisk(t *testing.T) {
	st := mem.New()
	lib, _, err := content.Load("../content/testdata", content.Options{NoD2: true})
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(Deps{Store: st, Lib: func() *content.Library { return lib }, Auth: &fakeAuth{st: st}, Jobs: &fakeHub{st: st}, DevMode: true, UIDir: "../../../ui"})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	s.Routes(mux)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	checkPage(t, "dev /", w, 200)
	if _, err := New(Deps{Store: st, Lib: func() *content.Library { return lib }, Auth: &fakeAuth{st: st}, Jobs: &fakeHub{st: st}, DevMode: true}); err == nil {
		t.Error("DevMode without UIDir should fail")
	}
}

func TestSafeNext(t *testing.T) {
	cases := map[string]string{
		"":                 "/",
		"/lessons/x":       "/lessons/x",
		"/a?b=c":           "/a?b=c",
		"//evil.com":       "/",
		"/\\evil.com":      "/",
		"https://evil.com": "/",
		"evil":             "/",
		"/x\r\nSet-Cookie": "/",
	}
	for in, want := range cases {
		if got := safeNext(in); got != want {
			t.Errorf("safeNext(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDiffLines(t *testing.T) {
	_, isDiff := diffLines("just a note\nwith two lines")
	if isDiff {
		t.Error("plain text detected as diff")
	}
	lines, isDiff := diffLines("@@ -1 +1 @@\n-a\n+b\n c")
	if !isDiff || lines[1].Class != "del" || lines[2].Class != "add" || lines[0].Class != "hunk" || lines[3].Class != "" {
		t.Errorf("diff lines: %+v", lines)
	}
}

func TestWriteEventMultiline(t *testing.T) {
	w := httptest.NewRecorder()
	writeEvent(w, "chunk", "5", "a\r\nb")
	if got := w.Body.String(); got != "event: chunk\nid: 5\ndata: a\ndata: b\n\n" {
		t.Errorf("got %q", got)
	}
}

// The "Understand it simply" block renders between Picture and Why when the
// lesson has it, and D2 diagrams get their natural width as --dw.
func TestLessonSimplyAndDiagramWidth(t *testing.T) {
	e := newEnv(t)
	l := e.lib.Lessons["linux-permissions"]
	old := l.Sections["simply"]
	l.Sections["simply"] = template.HTML("<p>🏠 <strong>Real-life picture.</strong> A file is a notebook.</p><pre><code>ios::app  add at the end</code></pre>")
	defer func() { l.Sections["simply"] = old }()
	les := e.do("GET", "/lessons/linux-permissions/full", reqOpt{user: e.owner}).Body.String()
	pi, si, wi := strings.Index(les, `id="picture"`), strings.Index(les, `id="simply"`), strings.Index(les, `id="why"`)
	if pi < 0 || si < 0 || wi < 0 || !(pi < si && si < wi) {
		t.Errorf("want picture < simply < why, got %d %d %d", pi, si, wi)
	}
	if !strings.Contains(les, "💡") || !strings.Contains(les, "Understand it simply") || !strings.Contains(les, "ios::app  add at the end") {
		t.Errorf("simply block not rendered")
	}

	in := template.HTML(`<figure class="diagram"><svg xmlns="http://www.w3.org/2000/svg" data-d2-version="v0.7.1" preserveAspectRatio="xMinYMin meet" viewBox="0 0 3429 570"><svg class="d2-svg" width="3429" height="570" viewBox="-101 -78 3429 570"></svg></svg></figure>`)
	out := string(sizeDiagrams(in))
	if !strings.Contains(out, `<svg style="--dw:3429" xmlns=`) || strings.Count(out, "--dw") != 1 {
		t.Errorf("sizeDiagrams: %s", out)
	}
	if got := sizeDiagrams(template.HTML(`<svg viewBox="0 0 10 10"></svg>`)); strings.Contains(string(got), "--dw") {
		t.Errorf("non-d2 svg changed: %s", got)
	}
}
