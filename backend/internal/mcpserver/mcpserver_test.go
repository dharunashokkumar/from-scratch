package mcpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/learn"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/mem"
)

type env struct {
	srv   *httptest.Server
	st    store.Store
	lib   *content.Library
	learn *learn.Service
	u1    *store.User
	u2    *store.User
}

func newEnv(t *testing.T) *env {
	t.Helper()
	ctx := context.Background()
	lib, probs, err := content.Load(filepath.Join("..", "content", "testdata"), content.Options{D2Path: "/nonexistent/d2"})
	if err != nil {
		t.Fatalf("content.Load: %v", err)
	}
	for _, p := range probs {
		if p.Severity == "error" {
			t.Logf("content problem: %s: %s", p.Path, p.Msg)
		}
	}
	if lib.Lessons["linux-files"] == nil || lib.Lessons["linux-permissions"] == nil || lib.Lessons["dsa-two-sum"] == nil {
		t.Fatalf("fixture lessons missing: %v", lib.Lessons)
	}
	st := mem.New()
	u1 := &store.User{Email: "ada@example.com", Name: "Ada", Role: store.RoleOwner}
	u2 := &store.User{Email: "bob@example.com", Name: "Bob", Role: store.RoleLearner}
	for _, u := range []*store.User{u1, u2} {
		if err := st.CreateUser(ctx, u); err != nil {
			t.Fatal(err)
		}
	}
	ls := learn.New(st)
	h := Handler(Deps{Store: st, Lib: func() *content.Library { return lib }, Learn: ls})
	tokens := map[string]*store.User{"Bearer test": u1, "Bearer test2": u2}
	mw := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := tokens[r.Header.Get("Authorization")]
		if u == nil {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		h.ServeHTTP(w, r.WithContext(auth.WithUser(r.Context(), u)))
	})
	srv := httptest.NewServer(mw)
	t.Cleanup(srv.Close)
	return &env{srv: srv, st: st, lib: lib, learn: ls, u1: u1, u2: u2}
}

type headerRT struct {
	token string
	base  http.RoundTripper
}

func (h headerRT) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+h.token)
	return h.base.RoundTrip(r)
}

func (e *env) connect(t *testing.T, token string) *mcp.ClientSession {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	c := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	hc := &http.Client{Transport: headerRT{token: token, base: http.DefaultTransport}}
	cs, err := c.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: e.srv.URL, HTTPClient: hc, DisableStandaloneSSE: true, MaxRetries: -1}, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

func call(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any, out any) *mcp.CallToolResult {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if args == nil {
		args = map[string]any{}
	}
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: protocol error: %v", name, err)
	}
	if res.IsError {
		if out != nil {
			t.Fatalf("%s: tool error: %s", name, resultText(res))
		}
		return res
	}
	if len(res.Content) == 0 || resultText(res) == "" {
		t.Errorf("%s: no text content", name)
	}
	if out != nil {
		b, err := json.Marshal(res.StructuredContent)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b, out); err != nil {
			t.Fatalf("%s: decode structured: %v\n%s", name, err, b)
		}
	}
	return res
}

func resultText(r *mcp.CallToolResult) string {
	var parts []string
	for _, c := range r.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			parts = append(parts, tc.Text)
		}
	}
	return strings.Join(parts, "\n")
}

func mustToolError(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any, want string) {
	t.Helper()
	res := call(t, cs, name, args, nil)
	if !res.IsError {
		t.Fatalf("%s(%v): want tool error, got %s", name, args, resultText(res))
	}
	if !strings.Contains(resultText(res), want) {
		t.Fatalf("%s: error %q does not contain %q", name, resultText(res), want)
	}
}

func TestUnauthorized(t *testing.T) {
	e := newEnv(t)
	resp, err := http.Post(e.srv.URL, "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d, want 401", resp.StatusCode)
	}
	// Handler itself also rejects a request without a user in ctx.
	rec := httptest.NewRecorder()
	Handler(Deps{Store: e.st}).ServeHTTP(rec, httptest.NewRequest("POST", "/mcp", strings.NewReader(`{}`)))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("bare handler status %d, want 401", rec.Code)
	}
}

func TestListTools(t *testing.T) {
	e := newEnv(t)
	cs := e.connect(t, "test")
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tl := range res.Tools {
		names = append(names, tl.Name)
		if tl.Description == "" || tl.InputSchema == nil {
			t.Errorf("tool %s lacks description or schema", tl.Name)
		}
	}
	sort.Strings(names)
	want := []string{"get_lesson", "leave_message", "my_history", "my_state", "propose_change", "record_result", "search_lessons", "set_goal"}
	if strings.Join(names, ",") != strings.Join(want, ",") {
		t.Fatalf("tools = %v, want %v", names, want)
	}
	if ir := cs.InitializeResult(); ir != nil && ir.ServerInfo != nil && ir.ServerInfo.Name != "from-scratch" {
		t.Errorf("server name %q", ir.ServerInfo.Name)
	}
}

func TestGetLessonHidesAnswers(t *testing.T) {
	e := newEnv(t)
	cs := e.connect(t, "test")
	var out LessonOut
	res := call(t, cs, "get_lesson", map[string]any{"id": "linux-files"}, &out)
	if out.ID != "linux-files" || out.Track != "linux" || len(out.Skills) != 3 {
		t.Fatalf("metadata: %+v", out)
	}
	if !strings.Contains(out.Body, "## Learn") {
		t.Errorf("body not raw markdown: %q", out.Body)
	}
	keys := map[string]string{}
	for _, s := range out.Sections {
		keys[s.Key] = s.Markdown
	}
	for _, k := range []string{"why", "picture", "learn", "do", "check", "interview"} {
		if _, ok := keys[k]; !ok {
			t.Errorf("missing section %s in %v", k, out.Sections)
		}
	}
	if !strings.Contains(keys["learn"], "**path**") || strings.Contains(keys["learn"], "<") {
		t.Errorf("learn section not markdown: %q", keys["learn"])
	}
	if len(out.Diagrams) == 0 || out.Diagrams[0].Source == "" {
		t.Errorf("diagram source missing: %+v", out.Diagrams)
	}
	if out.Lab == nil || len(out.Lab.Steps) == 0 {
		t.Errorf("lab missing")
	}
	if len(out.Quiz) != 3 || out.Quiz[0].Q == "" || len(out.Quiz[0].Options) != 3 {
		t.Fatalf("quiz: %+v", out.Quiz)
	}
	raw, _ := json.Marshal(res.StructuredContent)
	all := string(raw) + resultText(res)
	for _, leak := range []string{"ls lists directory contents", "The root is a single slash", `"answer"`, `"explain"`, "absolute path starts at"} {
		if strings.Contains(all, leak) {
			t.Errorf("leaked %q", leak)
		}
	}
	if !out.AnswersHidden || out.AnswersNote == "" || len(out.Interview) != 1 || out.Interview[0].Answer != "" || out.Interview[0].Mode != "no-ai" {
		t.Fatalf("interview: hidden=%v note=%q %+v", out.AnswersHidden, out.AnswersNote, out.Interview)
	}
	if len(out.Interview[0].FollowUps) != 2 {
		t.Errorf("follow-ups: %v", out.Interview[0].FollowUps)
	}

	mustToolError(t, cs, "get_lesson", map[string]any{"id": "linux-file"}, "did you mean: linux-files")
	mustToolError(t, cs, "get_lesson", map[string]any{"id": "permisions"}, "linux-permissions")
}

func TestRecordResultRaisesSkillsAndUnlocksAnswers(t *testing.T) {
	e := newEnv(t)
	cs := e.connect(t, "test")
	var out RecordOut
	// Old names and an old 0..1 fraction still work: explain -> teach-check, 0.9 -> 90.
	call(t, cs, "record_result", map[string]any{"lesson_id": "linux-files", "kind": "explain", "score": 0.9, "notes": "explained paths well"}, &out)
	if !out.Passed || out.Score != 90 || out.Kind != "teach-check" || !out.Recorded || out.Duplicate || len(out.Skills) != 3 || len(out.Changes) != 3 {
		t.Fatalf("record: %+v", out)
	}
	for _, s := range out.Skills {
		if s.Level != store.SkillCanExplain || s.LevelName != "can explain" || s.LastEvidence == nil || s.LastEvidence.Source != "teach-check" {
			t.Errorf("skill %+v", s)
		}
	}
	for _, c := range out.Changes {
		if c.From != 0 || c.To != 2 {
			t.Errorf("change %+v", c)
		}
	}
	// Below the bar: recorded, no raise.
	var low RecordOut
	call(t, cs, "record_result", map[string]any{"lesson_id": "linux-permissions", "kind": "quiz", "score": 55}, &low)
	if low.Passed || low.Score != 55 || !low.Recorded {
		t.Fatalf("low: %+v", low)
	}
	for _, s := range low.Skills {
		if s.Level != 0 {
			t.Errorf("skill raised on fail: %+v", s)
		}
	}
	mustToolError(t, cs, "record_result", map[string]any{"lesson_id": "linux-files", "kind": "exam", "score": 1}, "kind must be one of")
	mustToolError(t, cs, "record_result", map[string]any{"lesson_id": "linux-files", "kind": "quiz", "score": 150}, "score must be")
	mustToolError(t, cs, "record_result", map[string]any{"lesson_id": "nope", "kind": "quiz", "score": 1}, "unknown lesson id")
	mustToolError(t, cs, "record_result", map[string]any{"lesson_id": "linux-file", "kind": "quiz", "score": 1}, "did you mean: linux-files")
	mustToolError(t, cs, "record_result", map[string]any{"lesson_id": "chapter:x", "kind": "quiz", "score": 1}, "unknown prefix")

	// Answers unlock now that every skill of linux-files is >= 2.
	var l LessonOut
	call(t, cs, "get_lesson", map[string]any{"id": "linux-files"}, &l)
	if l.AnswersHidden || !strings.Contains(l.Interview[0].Answer, "absolute path starts at") || strings.Contains(l.Interview[0].Answer, "<p>") {
		t.Fatalf("answers not unlocked: hidden=%v %+v", l.AnswersHidden, l.Interview)
	}
	// Quiz answers stay hidden regardless.
	if strings.Contains(mustJSON(t, l.Quiz), "ls lists") {
		t.Errorf("quiz explain leaked after unlock")
	}
}

func TestRecordResultTargetsAndRetries(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	cs := e.connect(t, "test")

	var r RecordOut
	call(t, cs, "record_result", map[string]any{"lesson_id": "round:dsa-oa", "kind": "mock", "score": 70, "notes": "no-ai"}, &r)
	if r.TargetKind != "round" || r.LessonID != "round:dsa-oa" || len(r.Changes) != 0 || !r.Recorded {
		t.Fatalf("round: %+v", r)
	}
	call(t, cs, "record_result", map[string]any{"lesson_id": "topic:umask", "kind": "teach-check", "score": 80}, &r)
	if r.TargetKind != "topic" || len(r.Skills) != 1 || r.Skills[0].ID != "umask" || r.Skills[0].Level != 2 {
		t.Fatalf("topic: %+v", r)
	}
	call(t, cs, "record_result", map[string]any{"lesson_id": "lab:dsa-two-sum-lab", "kind": "lab", "score": 100, "notes": "lab=dsa-two-sum-lab; passed=3/3; hints=0"}, &r)
	if r.TargetKind != "lab" || r.Lesson != "dsa-two-sum" || len(r.Skills) != 1 || r.Skills[0].ID != "hash-map" || !r.Passed {
		t.Fatalf("lab: %+v", r)
	}
	// hash-map was unseen: a lab pass only marks it seen (labs need level 2 first).
	if r.Skills[0].Level != 1 {
		t.Errorf("lab from unseen: %+v", r.Skills[0])
	}
	call(t, cs, "record_result", map[string]any{"lesson_id": "gaps", "kind": "quiz", "score": 40}, &r)
	if r.TargetKind != "other" || len(r.Changes) != 0 {
		t.Fatalf("gaps: %+v", r)
	}

	// Offline retry with a client key: recorded once.
	args := map[string]any{"lesson_id": "linux-permissions", "kind": "quiz", "score": 80, "notes": "N=5", "client_key": "pending-1"}
	call(t, cs, "record_result", args, &r)
	if r.Duplicate || !r.Recorded {
		t.Fatalf("first: %+v", r)
	}
	res := call(t, cs, "record_result", args, &r)
	if !r.Duplicate || r.Recorded || !strings.Contains(resultText(res), "Already recorded") {
		t.Fatalf("retry: %+v", r)
	}
	// Identical call without a key within 10 minutes: also once.
	delete(args, "client_key")
	args["notes"] = "N=6"
	call(t, cs, "record_result", args, &r)
	call(t, cs, "record_result", args, &r)
	if !r.Duplicate {
		t.Fatalf("no-key retry: %+v", r)
	}
	evs, _ := e.st.ListEvents(ctx, e.u1.ID, "linux-permissions", 50)
	if len(evs) != 2 {
		t.Fatalf("events %d, want 2: %+v", len(evs), evs)
	}
	mustToolError(t, cs, "record_result", map[string]any{"lesson_id": "gaps", "kind": "quiz", "score": 1, "client_key": "bad key"}, "client_key")
}

func TestStateHistoryAndScoping(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	a := e.connect(t, "test")
	b := e.connect(t, "test2")

	// u1: passes the linux-files lab, a quiz, a question event, and an agent result.
	if err := e.learn.LabResult(ctx, e.u1.ID, e.lib.Lessons["linux-files"], &store.LabResult{LabID: "linux-files-lab", Passed: true, StepsPassed: 2, StepsTotal: 2}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.learn.SubmitQuiz(ctx, e.u1.ID, e.lib.Lessons["linux-files"], []string{"1", "/", "1,2,0"}); err != nil {
		t.Fatal(err)
	}
	if err := e.st.AddEvent(ctx, &store.LearnerEvent{UserID: e.u1.ID, Kind: store.EventQuestion, LessonID: "linux-permissions", Body: "why is umask subtractive?", CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := e.st.CreateJob(ctx, &store.Job{UserID: e.u1.ID, Kind: store.JobAsk, Prompt: "x", Status: store.JobQueued, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	call(t, a, "record_result", map[string]any{"lesson_id": "dsa-two-sum", "kind": "explain", "score": 100, "notes": "hash map tradeoffs"}, &RecordOut{})

	var s1 learn.State
	res := call(t, a, "my_state", nil, &s1)
	if s1.User.Email != "ada@example.com" || s1.User.Role != "owner" || s1.User.Name != "Ada" {
		t.Fatalf("user: %+v", s1.User)
	}
	// Lab before quiz: the lab only marks seen, the quiz then raises to 2.
	if s1.Skills["ls"].Level != 2 || s1.Skills["hash-map"].Level != 2 || s1.Skills["ls"].EvidenceCount != 2 || s1.Skills["ls"].Updated == "" {
		t.Errorf("skills: %+v", s1.Skills)
	}
	if s1.Now.Track != "dsa" || s1.Now.Lesson != "dsa-two-sum" || s1.Now.Goal != "-" || s1.Now.Deadline != "-" {
		t.Errorf("now: %+v", s1.Now)
	}
	tp := map[string]learn.TrackProgress{}
	for _, x := range s1.Tracks {
		tp[x.ID] = x
	}
	if tp["linux"].Completed != 1 || tp["linux"].Total != 2 || tp["dsa"].Total != 1 {
		t.Errorf("tracks: %+v", s1.Tracks)
	}
	if got := nextIDs(s1.NextLessons); got != "dsa-two-sum,linux-permissions" {
		t.Errorf("next = %s", got)
	}
	if len(s1.RecentResults) != 3 || s1.RecentResults[0].Ref != "dsa-two-sum" || s1.RecentResults[0].Kind != "teach-check" || s1.RecentResults[0].Score != 100 {
		t.Errorf("recent: %+v", s1.RecentResults)
	}
	if s1.OpenJobs != 1 || s1.PendingProposals != 0 {
		t.Errorf("open jobs %d, proposals %d", s1.OpenJobs, s1.PendingProposals)
	}
	raw := mustJSON(t, res.StructuredContent)
	for _, k := range []string{`"now":{`, `"skills":{`, `"pending_proposals":0`, `"evidence_count":`, `"updated":"`, `"goal":"-"`, `"deadline":"-"`} {
		if !strings.Contains(raw, k) {
			t.Errorf("my_state JSON lacks %s: %s", k, raw)
		}
	}

	var h1 HistoryOut
	call(t, a, "my_history", nil, &h1)
	types := map[string]int{}
	for _, it := range h1.Items {
		types[it.Type]++
	}
	if types["event"] != 2 || types["quiz"] != 1 || types["lab"] != 1 {
		t.Errorf("history types: %v (%+v)", types, h1.Items)
	}
	var hq HistoryOut
	call(t, a, "my_history", map[string]any{"query": "UMASK"}, &hq)
	if len(hq.Items) != 1 || hq.Items[0].LessonID != "linux-permissions" {
		t.Errorf("history query: %+v", hq.Items)
	}
	var hl HistoryOut
	call(t, a, "my_history", map[string]any{"query": "linux-files"}, &hl)
	for _, it := range hl.Items {
		if it.LessonID != "linux-files" {
			t.Errorf("history linux-files returned %+v", it)
		}
	}
	if len(hl.Items) != 2 {
		t.Errorf("history linux-files: %d items", len(hl.Items))
	}
	var hlim HistoryOut
	call(t, a, "my_history", map[string]any{"limit": 2}, &hlim)
	if len(hlim.Items) != 2 {
		t.Errorf("limit: %d", len(hlim.Items))
	}

	// u2 sees none of it.
	var s2 learn.State
	call(t, b, "my_state", nil, &s2)
	if s2.User.Email != "bob@example.com" || len(s2.Skills) != 0 || len(s2.RecentResults) != 0 || s2.OpenJobs != 0 {
		t.Errorf("u2 state leaked: %+v", s2)
	}
	if got := nextIDs(s2.NextLessons); got != "dsa-two-sum,linux-files" {
		t.Errorf("u2 next = %s", got)
	}
	var h2 HistoryOut
	call(t, b, "my_history", nil, &h2)
	if len(h2.Items) != 0 {
		t.Errorf("u2 history leaked: %+v", h2.Items)
	}
	var l2 LessonOut
	call(t, b, "get_lesson", map[string]any{"id": "linux-files"}, &l2)
	if !l2.AnswersHidden {
		t.Errorf("u2 sees answers unlocked by u1")
	}
}

func nextIDs(n []learn.NextLesson) string {
	var ids []string
	for _, x := range n {
		ids = append(ids, x.ID)
	}
	sort.Strings(ids)
	return strings.Join(ids, ",")
}

func TestSearchLessons(t *testing.T) {
	e := newEnv(t)
	cs := e.connect(t, "test")
	var out SearchOut
	call(t, cs, "search_lessons", map[string]any{"q": "Permissions"}, &out)
	if len(out.Hits) == 0 || out.Hits[0].ID != "linux-permissions" {
		t.Fatalf("permissions: %+v", out.Hits)
	}
	call(t, cs, "search_lessons", map[string]any{"q": "chmod"}, &out)
	if len(out.Hits) == 0 || out.Hits[0].ID != "linux-permissions" || out.Hits[0].Snippet == "" {
		t.Fatalf("chmod: %+v", out.Hits)
	}
	call(t, cs, "search_lessons", map[string]any{"q": "hash", "track": "dsa"}, &out)
	if len(out.Hits) != 1 || out.Hits[0].ID != "dsa-two-sum" || out.Hits[0].Track != "dsa" {
		t.Fatalf("dsa hash: %+v", out.Hits)
	}
	call(t, cs, "search_lessons", map[string]any{"q": "path", "track": "dsa"}, &out)
	for _, h := range out.Hits {
		if h.Track != "dsa" {
			t.Errorf("track filter leaked %s", h.ID)
		}
	}
	call(t, cs, "search_lessons", map[string]any{"q": "linux", "limit": 1}, &out)
	if len(out.Hits) != 1 || out.Total < 2 {
		t.Errorf("limit: %d hits, total %d", len(out.Hits), out.Total)
	}
	call(t, cs, "search_lessons", map[string]any{"q": "zzzqqq"}, &out)
	if len(out.Hits) != 0 {
		t.Errorf("nonsense matched: %+v", out.Hits)
	}
	mustToolError(t, cs, "search_lessons", map[string]any{"q": "  "}, "q must not be empty")
	mustToolError(t, cs, "search_lessons", map[string]any{"q": "x", "track": "cooking"}, "unknown track")
}

func TestProposeChange(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	cs := e.connect(t, "test2")
	var out ProposeOut
	res := call(t, cs, "propose_change", map[string]any{
		"kind": "quiz", "target": "linux-permissions", "diff_or_content": "--- a/quiz.yaml\n+++ b/quiz.yaml\n", "reason": "learner kept confusing 644 and 755",
	}, &out)
	if out.ID == 0 || out.Status != "open" || out.ReviewURL != "/review-queue" || !strings.Contains(resultText(res), "/review-queue") {
		t.Fatalf("propose: %+v", out)
	}
	ps, err := e.st.ListProposals(ctx, store.ProposalOpen, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(ps) != 1 || ps[0].ID != out.ID || ps[0].UserID != e.u2.ID || ps[0].Kind != "quiz" || ps[0].Status != store.ProposalOpen {
		t.Fatalf("stored proposals: %+v", ps)
	}
	cl, err := e.st.ListChangelog(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(cl) != 1 || cl[0].Kind != "proposal" || cl[0].UserID == nil || *cl[0].UserID != e.u2.ID || !strings.Contains(cl[0].Ref, "proposal:") {
		t.Fatalf("changelog: %+v", cl)
	}
	for _, k := range []string{"diagram", "ui", "feature", "lesson", "fix", "lab", "interview"} {
		var o ProposeOut
		call(t, cs, "propose_change", map[string]any{"kind": k, "target": "linux-files", "diff_or_content": "Problem: x. Change: y. Acceptance test: z.", "reason": "r"}, &o)
		if o.ID == 0 {
			t.Errorf("kind %s not queued", k)
		}
	}
	var st learn.State
	call(t, cs, "my_state", nil, &st)
	if st.PendingProposals != 8 {
		t.Errorf("pending proposals %d, want 8", st.PendingProposals)
	}
	mustToolError(t, cs, "propose_change", map[string]any{"kind": "rewrite", "target": "x", "diff_or_content": "y", "reason": "z"}, "kind must be one of")
	mustToolError(t, cs, "propose_change", map[string]any{"kind": "fix", "target": "x", "diff_or_content": strings.Repeat("a", maxProposal+1), "reason": "z"}, "limit is")
	mustToolError(t, cs, "propose_change", map[string]any{"kind": "fix", "target": "x", "diff_or_content": "y", "reason": " "}, "reason must not be empty")
	if ps, _ := e.st.ListProposals(ctx, "", 20); len(ps) != 8 {
		t.Fatalf("rejected proposals were stored: %d", len(ps))
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSplitSections(t *testing.T) {
	body := "intro line\n\n## Why it matters\nbecause\n\n## Learn\n```sh\n## not a heading\n```\ntext\n## Extra Notes!\nx\n"
	s := splitSections(body)
	if len(s) != 4 || s[0].Key != "intro" || s[1].Key != "why" || s[2].Key != "learn" || s[3].Key != "extra-notes" {
		t.Fatalf("%+v", s)
	}
	if !strings.Contains(s[2].Markdown, "## not a heading") || !strings.HasSuffix(s[2].Markdown, "text") {
		t.Fatalf("fence handling: %q", s[2].Markdown)
	}
}

func TestHTMLToText(t *testing.T) {
	got := htmlToText("<p>An <code>abs</code> path &amp; <strong>more</strong></p>\n<ul><li>one</li><li>two</li></ul>")
	if !strings.Contains(got, "An `abs` path & **more**") || !strings.Contains(got, "- one") || strings.Contains(got, "<") {
		t.Fatalf("%q", got)
	}
}

// Stateless: no Mcp-Session-Id, and a public Host header (as forwarded by a
// local reverse proxy / tunnel) is accepted.
func TestStatelessBehindProxy(t *testing.T) {
	e := newEnv(t)
	body := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"curl","version":"1"}}}`
	req, _ := http.NewRequest("POST", e.srv.URL, strings.NewReader(body))
	req.Host = "learn.example.com"
	req.Header.Set("Authorization", "Bearer test")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var msg struct {
		Result struct {
			ServerInfo struct{ Name string } `json:"serverInfo"`
		} `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&msg); err != nil {
		t.Fatalf("status %d: %v", resp.StatusCode, err)
	}
	if resp.StatusCode != 200 || msg.Result.ServerInfo.Name != "from-scratch" {
		t.Fatalf("status %d, server %q", resp.StatusCode, msg.Result.ServerInfo.Name)
	}
	if sid := resp.Header.Get("Mcp-Session-Id"); sid != "" {
		t.Fatalf("stateless server set Mcp-Session-Id %q", sid)
	}
}
