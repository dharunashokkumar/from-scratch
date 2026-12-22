package web

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/learn"
	"github.com/dharunashokkumar/from-scratch/backend/internal/practice"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// The practice fixture (content/testdata/practice) is a made-up 4-question
// set: Section A (Q1-Q2, 2 min), Section B (Q3-Q4, 1 min), 3 minutes in
// all, marking +1 / -0.25 / 0. Its keys are 42, c, d and 1/4.

const pLesson = "apt-practice"

type practiceEnv struct {
	*env
	clk time.Time
}

func newPracticeEnv(t *testing.T) *practiceEnv {
	t.Helper()
	e := newEnv(t)
	plib, probs, err := content.Load("../content/testdata/practice", content.Options{NoD2: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range probs {
		if p.Severity == "error" {
			t.Fatalf("practice fixture: %+v", p)
		}
	}
	e.lib.Tracks = append(e.lib.Tracks, plib.Tracks...)
	for id, l := range plib.Lessons {
		e.lib.Lessons[id] = l
	}
	pe := &practiceEnv{env: e, clk: time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)}
	e.srv.now = func() time.Time { return pe.clk }
	return pe
}

func (e *practiceEnv) advance(d time.Duration) { e.clk = e.clk.Add(d) }

var reAttempt = regexp.MustCompile(`name="a" value="([0-9]+)"`)

func (e *practiceEnv) start() string {
	e.t.Helper()
	w := e.do("POST", "/lessons/"+pLesson+"/practice/start", reqOpt{user: e.learner, form: url.Values{}})
	if w.Code != 303 {
		e.t.Fatalf("start: %d %s", w.Code, w.Body.String())
	}
	b := e.do("GET", "/lessons/"+pLesson+"/practice", reqOpt{user: e.learner}).Body.String()
	m := reAttempt.FindStringSubmatch(b)
	if m == nil {
		e.t.Fatalf("no attempt id on the running page:\n%s", b)
	}
	return m[1]
}

// attempt is the learner's latest attempt, nil when there is none.
func (e *practiceEnv) attempt() *practice.Attempt {
	e.t.Helper()
	a, err := e.srv.practice.Get(context.Background(), e.learner.ID, "apt-practice-lab")
	if err != nil {
		e.t.Fatal(err)
	}
	return a
}

// restart replaces the server with a new one on the same database.
func (e *practiceEnv) restart() {
	e.t.Helper()
	srv, err := New(e.srv.d)
	if err != nil {
		e.t.Fatal(err)
	}
	srv.now = func() time.Time { return e.clk }
	mux := http.NewServeMux()
	srv.Routes(mux)
	e.srv, e.h = srv, mux
}

func (e *practiceEnv) answer(a string, n int, v string, hx bool) (int, string) {
	e.t.Helper()
	w := e.do("POST", "/lessons/"+pLesson+"/practice/answer", reqOpt{user: e.learner, hx: hx,
		form: url.Values{"a": {a}, "n": {strconv.Itoa(n)}, "answer": {v}}})
	return w.Code, w.Body.String() + " " + w.Header().Get("Location")
}

func TestPracticeLinksAndDetection(t *testing.T) {
	e := newPracticeEnv(t)
	for _, p := range []string{"/lessons/" + pLesson + "/lab", "/lessons/" + pLesson + "/full"} {
		b := e.do("GET", p, reqOpt{user: e.learner}).Body.String()
		if !strings.Contains(b, `href="/lessons/`+pLesson+`/practice"`) || !strings.Contains(b, "Practice in the browser") {
			t.Errorf("%s: no practice link", p)
		}
	}
	if b := e.do("GET", "/lessons/linux-files/lab", reqOpt{user: e.learner}).Body.String(); strings.Contains(b, "Practice in the browser") {
		t.Error("ordinary lab shows a practice link")
	}
	checkPage(t, "not practice", e.do("GET", "/lessons/linux-files/practice", reqOpt{user: e.learner}), 404)
	// signed out: sent to login
	if w := e.do("GET", "/lessons/"+pLesson+"/practice", reqOpt{}); w.Code != 303 {
		t.Fatalf("signed out: %d", w.Code)
	}

	w := e.do("GET", "/lessons/"+pLesson+"/practice", reqOpt{user: e.learner})
	checkPage(t, "intro", w, 200)
	b := w.Body.String()
	for _, want := range []string{"A made-up practice set for tests.", "Section A: Quant", "Section B: Verbal", "1 correct, -0.25 wrong, 0 blank",
		"Start the 3-minute timer", "fromscratch lab " + pLesson, "/static/practice.js?v="} {
		if !strings.Contains(b, want) {
			t.Errorf("intro missing %q", want)
		}
	}
	if strings.Contains(b, "answer &lt;question-number&gt;") {
		t.Error("intro shows the terminal instructions")
	}
	if strings.Contains(b, "<script>") {
		t.Error("inline script on the practice page")
	}
}

func TestPracticeFlowNoAIAndScoring(t *testing.T) {
	e := newPracticeEnv(t)
	a := e.start()
	ctx := context.Background()

	evs, _ := e.st.ListEvents(ctx, e.learner.ID, "practice-start", 10)
	if len(evs) != 1 || evs[0].Body != "practice-start apt-practice-lab" || evs[0].Kind != "note" || !evs[0].CreatedAt.Equal(e.clk) {
		t.Fatalf("start event: %+v", evs)
	}
	// starting again while running keeps the same attempt and event count
	if e.start() != a {
		t.Fatal("restart changed the attempt")
	}
	if evs, _ := e.st.ListEvents(ctx, e.learner.ID, "practice-start", 10); len(evs) != 1 {
		t.Fatal("second start event recorded")
	}

	w := e.do("GET", "/lessons/"+pLesson+"/practice", reqOpt{user: e.learner})
	checkPage(t, "running", w, 200)
	run := w.Body.String()
	for _, want := range []string{`data-remaining="180"`, `data-section-remaining="120"`, `id="q1"`, `id="q2"`,
		`type="radio" name="answer" value="c"`, "Submit the set", "Finish this section"} {
		if !strings.Contains(run, want) {
			t.Errorf("running page missing %q", want)
		}
	}
	// No-AI mode: no section B yet, no hints, no tutor, no lesson link
	for _, bad := range []string{`id="q3"`, "A made-up hint", "Explain deeper", "ask-panel", `href="/lessons/` + pLesson + `"`, `href="/lessons/` + pLesson + `#`} {
		if strings.Contains(run, bad) {
			t.Errorf("running page shows %q", bad)
		}
	}
	les := e.do("GET", "/lessons/"+pLesson+"/full", reqOpt{user: e.learner}).Body.String()
	if !strings.Contains(les, "Tutor paused") || strings.Contains(les, "Explain deeper") || strings.Contains(les, "Full lab with hints") {
		t.Error("lesson page must pause the tutor while the set runs")
	}
	if lab := e.do("GET", "/lessons/"+pLesson+"/lab", reqOpt{user: e.learner}).Body.String(); strings.Contains(lab, "A made-up hint") {
		t.Error("lab page shows hints while the set runs")
	}
	if w := e.do("POST", "/lessons/"+pLesson+"/ask", reqOpt{user: e.learner, hx: true, form: url.Values{"kind": {"explain-deeper"}}}); w.Code != 409 || len(e.hub.queued) != 0 {
		t.Fatalf("ask while running: %d, %d jobs", w.Code, len(e.hub.queued))
	}
	// other lessons keep their tutor
	if w := e.do("POST", "/lessons/linux-files/ask", reqOpt{user: e.learner, hx: true, form: url.Values{"kind": {"stuck"}}}); w.Code != 200 {
		t.Fatalf("ask other lesson: %d", w.Code)
	}

	e.advance(10 * time.Second)
	if code, body := e.answer(a, 1, "42", true); code != 200 || !strings.Contains(body, "Saved") {
		t.Fatalf("save q1: %d %s", code, body)
	}
	e.advance(20 * time.Second)
	if code, body := e.answer(a, 2, "(b)", false); code != 303 || !strings.Contains(body, "#q2") {
		t.Fatalf("save q2 (no JS): %d %s", code, body)
	}
	if code, _ := e.answer(a, 3, "d", true); code != 409 {
		t.Fatalf("future section must be refused: %d", code)
	}
	if b := e.do("GET", "/lessons/"+pLesson+"/practice", reqOpt{user: e.learner}).Body.String(); !strings.Contains(b, `class="answered" aria-label="Question 1, answered"`) || !strings.Contains(b, `value="42"`) {
		t.Error("saved answer not shown")
	}

	// section A ends at 2:00; 6 s later it is locked and B is open
	e.advance(2*time.Minute - 30*time.Second + 6*time.Second)
	if code, body := e.answer(a, 2, "c", true); code != 409 || !strings.Contains(body, "locked") {
		t.Fatalf("locked section: %d %s", code, body)
	}
	run = e.do("GET", "/lessons/"+pLesson+"/practice", reqOpt{user: e.learner}).Body.String()
	if !strings.Contains(run, `id="q3"`) || strings.Contains(run, `id="q1"`) || !strings.Contains(run, "locked, 2 of 2 answered") {
		t.Fatal("section B not open after A's time")
	}
	if strings.Contains(run, "Finish this section") {
		t.Error("the last section has no separate finish button")
	}
	e.advance(5 * time.Second)
	if code, _ := e.answer(a, 3, "Option D", true); code != 200 {
		t.Fatalf("save q3: %d", code)
	}

	w = e.do("POST", "/lessons/"+pLesson+"/practice/submit", reqOpt{user: e.learner, form: url.Values{"a": {a}}})
	if w.Code != 303 {
		t.Fatalf("submit: %d", w.Code)
	}
	res := e.do("GET", "/lessons/"+pLesson+"/practice", reqOpt{user: e.learner})
	checkPage(t, "result", res, 200)
	b := res.Body.String()
	// Q1 correct, Q2 wrong (b), Q3 correct, Q4 blank: 2 - 0.25 = 1.75 of 4
	for _, want := range []string{"<strong>1.75</strong>", "out of 4 (44%)", "below 70%", "67% (2 of 3)", "Section A: Quant", "1.75", "0.75 / 2", "1 / 2",
		"Q01 correct", "Q02 wrong", "Q04 blank", "<code>(b)</code>", "time 10 s", "Worked solutions are not in the app yet", `href="/lessons/` + pLesson + `#ask"`} {
		if !strings.Contains(b, want) {
			t.Errorf("result missing %q", want)
		}
	}
	if strings.Contains(b, "<code>c</code>") || strings.Contains(b, "Right answer") {
		t.Error("result must not show the correct answer")
	}
	lrs, _ := e.st.ListLabResults(ctx, e.learner.ID, pLesson, 10)
	if len(lrs) != 1 || lrs[0].Passed || lrs[0].StepsPassed != 2 || lrs[0].StepsTotal != 4 || !strings.Contains(lrs[0].Output, "Q01 correct 10s") {
		t.Fatalf("lab result: %+v", lrs)
	}
	// after submit the tutor is back
	if les := e.do("GET", "/lessons/"+pLesson+"/full", reqOpt{user: e.learner}).Body.String(); !strings.Contains(les, "Explain deeper") {
		t.Error("tutor not back after submit")
	}
	if code, _ := e.answer(a, 4, "1/4", true); code != 409 {
		t.Fatal("answer after submit accepted")
	}
}

func TestPracticeDeadlineSubmitsOnce(t *testing.T) {
	e := newPracticeEnv(t)
	a := e.start()
	for n, v := range map[int]string{1: "42", 2: "c"} {
		if code, _ := e.answer(a, n, v, true); code != 200 {
			t.Fatal("save")
		}
	}
	e.advance(2*time.Minute + time.Second)
	if code, _ := e.answer(a, 3, "d", true); code != 200 {
		t.Fatal("save q3")
	}
	e.advance(time.Minute + 6*time.Second) // past 3:00 + grace
	code, body := e.answer(a, 4, "1/4", false)
	if code != 303 || !strings.Contains(body, "e=over") {
		t.Fatalf("late answer: %d %s", code, body)
	}
	for i := 0; i < 2; i++ {
		b := e.do("GET", "/lessons/"+pLesson+"/practice", reqOpt{user: e.learner}).Body.String()
		if !strings.Contains(b, "<strong>3</strong>") || !strings.Contains(b, "passed") || !strings.Contains(b, "Time taken") || !strings.Contains(b, "3:00") {
			t.Fatalf("auto-submitted result:\n%s", b)
		}
	}
	lrs, _ := e.st.ListLabResults(context.Background(), e.learner.ID, pLesson, 10)
	if len(lrs) != 1 || !lrs[0].Passed || lrs[0].StepsPassed != 3 {
		t.Fatalf("lab result recorded once and passed (3/4 >= 70%%): %+v", lrs)
	}
	if evs, _ := e.st.ListEvents(context.Background(), e.learner.ID, "practice-submit", 10); len(evs) != 1 {
		t.Fatalf("submit events %+v", evs)
	}
	// a new attempt starts clean
	if e.start() == a {
		t.Fatal("new attempt expected")
	}
}

func TestPracticeFinishSectionEarlyAndStale(t *testing.T) {
	e := newPracticeEnv(t)
	a := e.start()
	e.advance(30 * time.Second)
	w := e.do("POST", "/lessons/"+pLesson+"/practice/section", reqOpt{user: e.learner, form: url.Values{"a": {a}, "section": {"0"}}})
	if w.Code != 303 {
		t.Fatalf("finish section: %d", w.Code)
	}
	if code, _ := e.answer(a, 1, "42", true); code != 409 {
		t.Fatal("finished section reopened")
	}
	run := e.do("GET", "/lessons/"+pLesson+"/practice", reqOpt{user: e.learner}).Body.String()
	// B opened at 0:30 with its full minute; the whole set still ends at 3:00
	if !strings.Contains(run, `data-section-remaining="60"`) || !strings.Contains(run, `data-remaining="150"`) {
		t.Fatal("section B windows after early finish")
	}
	// finishing a locked section again is refused
	w = e.do("POST", "/lessons/"+pLesson+"/practice/section", reqOpt{user: e.learner, form: url.Values{"a": {a}, "section": {"0"}}})
	if loc := w.Header().Get("Location"); !strings.Contains(loc, "e=locked") {
		t.Fatalf("refinish: %s", loc)
	}
	if code, body := e.answer("999", 3, "d", true); code != 409 || !strings.Contains(body, "older attempt") {
		t.Fatalf("stale attempt: %d %s", code, body)
	}
	if b := e.do("GET", "/lessons/"+pLesson+"/practice?e=locked", reqOpt{user: e.learner}).Body.String(); !strings.Contains(b, "That section is locked") {
		t.Error("flash message")
	}
}

func TestPracticeCSRF(t *testing.T) {
	e := newPracticeEnv(t)
	w := e.do("POST", "/lessons/"+pLesson+"/practice/start", reqOpt{user: e.learner, form: url.Values{}, noCSRF: true})
	if w.Code != 403 {
		t.Fatalf("start without csrf: %d", w.Code)
	}
	if e.attempt() != nil {
		t.Fatal("attempt started without csrf")
	}
	a := e.start()
	for _, p := range []string{"answer", "section", "submit"} {
		w := e.do("POST", "/lessons/"+pLesson+"/practice/"+p, reqOpt{user: e.learner, csrf: "wrong",
			form: url.Values{"a": {a}, "n": {"1"}, "answer": {"42"}, "section": {"0"}}})
		if w.Code != 403 {
			t.Errorf("%s with a bad token: %d", p, w.Code)
		}
	}
	w = e.do("POST", "/lessons/"+pLesson+"/practice/answer", reqOpt{user: e.learner, form: url.Values{"a": {a}, "n": {"1"}, "answer": {"42"}},
		header: map[string]string{"Origin": "https://evil.example"}})
	if w.Code != 403 {
		t.Fatalf("cross-site answer: %d", w.Code)
	}
	if at := e.attempt(); len(at.Answers) != 0 || at.Submitted {
		t.Fatal("a refused request changed the attempt")
	}
}

func TestPracticeEscapesPromptsAndAnswers(t *testing.T) {
	e := newPracticeEnv(t)
	a := e.start()
	if code, _ := e.answer(a, 1, `<img src=x onerror=alert(1)>`, true); code != 200 {
		t.Fatal("save")
	}
	run := e.do("GET", "/lessons/"+pLesson+"/practice", reqOpt{user: e.learner}).Body.String()
	if strings.Contains(run, "<img src=x") || !strings.Contains(run, "&lt;img src=x onerror=alert(1)&gt;") {
		t.Error("saved answer not escaped in the input value")
	}
	e.advance(2*time.Minute + 6*time.Second)
	run = e.do("GET", "/lessons/"+pLesson+"/practice", reqOpt{user: e.learner}).Body.String()
	if strings.Contains(run, "<script>alert(1)</script>") || strings.Contains(run, "<b>bold</b>") || !strings.Contains(run, "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Error("prompt HTML not escaped")
	}
	e.do("POST", "/lessons/"+pLesson+"/practice/submit", reqOpt{user: e.learner, form: url.Values{"a": {a}}})
	res := e.do("GET", "/lessons/"+pLesson+"/practice", reqOpt{user: e.learner}).Body.String()
	if strings.Contains(res, "<img src=x") || strings.Contains(res, "<script>alert(1)") {
		t.Error("result page not escaped")
	}
}

func TestPracticeSurvivesServerRestart(t *testing.T) {
	e := newPracticeEnv(t)
	a := e.start()
	if code, _ := e.answer(a, 1, "42", true); code != 200 {
		t.Fatal("save")
	}
	e.advance(time.Minute)
	e.restart()

	run := e.do("GET", "/lessons/"+pLesson+"/practice", reqOpt{user: e.learner}).Body.String()
	for _, want := range []string{`name="a" value="` + a + `"`, `data-remaining="120"`, `data-section-remaining="60"`, `value="42"`} {
		if !strings.Contains(run, want) {
			t.Errorf("after a restart the page misses %q", want)
		}
	}
	if les := e.do("GET", "/lessons/"+pLesson+"/full", reqOpt{user: e.learner}).Body.String(); !strings.Contains(les, "Tutor paused") {
		t.Error("the tutor must stay paused after a restart")
	}
	if w := e.do("GET", "/lessons/"+pLesson+"/practice", reqOpt{user: e.owner}); strings.Contains(w.Body.String(), `value="42"`) {
		t.Error("another user sees the learner's attempt")
	}
	if code, _ := e.answer(a, 2, "c", true); code != 200 {
		t.Fatal("save after restart")
	}

	// the time runs out while the server is down: the result is still recorded, once
	e.advance(time.Hour)
	e.restart()
	for range 2 {
		b := e.do("GET", "/lessons/"+pLesson+"/practice", reqOpt{user: e.learner}).Body.String()
		if !strings.Contains(b, "<strong>2</strong>") {
			t.Fatalf("result page:\n%s", b)
		}
	}
	lrs, _ := e.st.ListLabResults(context.Background(), e.learner.ID, pLesson, 10)
	if len(lrs) != 1 || lrs[0].StepsPassed != 2 {
		t.Fatalf("lab results: %+v", lrs)
	}
}

// Finishing the last section submits the set, so its result must be recorded.
func TestPracticeFinishLastSectionRecordsResult(t *testing.T) {
	e := newPracticeEnv(t)
	a := e.start()
	if code, _ := e.answer(a, 1, "42", true); code != 200 {
		t.Fatal("save")
	}
	for _, sec := range []string{"0", "1"} {
		w := e.do("POST", "/lessons/"+pLesson+"/practice/section", reqOpt{user: e.learner, form: url.Values{"a": {a}, "section": {sec}}})
		if w.Code != 303 || strings.Contains(w.Header().Get("Location"), "e=") {
			t.Fatalf("finish section %s: %d %s", sec, w.Code, w.Header().Get("Location"))
		}
	}
	lrs, _ := e.st.ListLabResults(context.Background(), e.learner.ID, pLesson, 10)
	if len(lrs) != 1 || lrs[0].StepsPassed != 1 {
		t.Fatalf("lab results: %+v", lrs)
	}
}

// The library can be reloaded with a shorter set while an attempt runs.
func TestPracticeLabShrinksWhileRunning(t *testing.T) {
	e := newPracticeEnv(t)
	e.start()
	lab := *e.lib.Lessons[pLesson].Lab
	lab.Steps = lab.Steps[:1]
	l := *e.lib.Lessons[pLesson]
	l.Lab = &lab
	e.lib.Lessons[pLesson] = &l
	w := e.do("GET", "/lessons/"+pLesson+"/practice", reqOpt{user: e.learner})
	checkPage(t, "running", w, 200)
	if !strings.Contains(w.Body.String(), "taken out of the set") {
		t.Error("the removed question is not explained")
	}
}

// failingStore refuses to add lab results while down is set.
type failingStore struct {
	store.Store
	down bool
}

func (f *failingStore) AddLabResult(ctx context.Context, r *store.LabResult) error {
	if f.down {
		return errors.New("database down")
	}
	return f.Store.AddLabResult(ctx, r)
}

// A submitted set whose result could not be stored is recorded by the next
// page load, once.
func TestPracticeRecordsResultLater(t *testing.T) {
	results := func(e *practiceEnv) int {
		lrs, err := e.st.ListLabResults(context.Background(), e.learner.ID, pLesson, 10)
		if err != nil {
			t.Fatal(err)
		}
		return len(lrs)
	}
	load := func(e *practiceEnv) {
		checkPage(t, "practice", e.do("GET", "/lessons/"+pLesson+"/practice", reqOpt{user: e.learner}), 200)
	}
	submit := func(e *practiceEnv, a string) {
		if w := e.do("POST", "/lessons/"+pLesson+"/practice/submit", reqOpt{user: e.learner, form: url.Values{"a": {a}}}); w.Code != 303 {
			t.Fatalf("submit: %d", w.Code)
		}
	}

	t.Run("database error", func(t *testing.T) {
		e := newPracticeEnv(t)
		fs := &failingStore{Store: e.st}
		e.srv.d.Learn = learn.New(fs)
		a := e.start()
		fs.down = true
		submit(e, a)
		load(e)
		if n := results(e); n != 0 {
			t.Fatalf("results while down: %d", n)
		}
		fs.down = false
		load(e)
		load(e)
		if n := results(e); n != 1 || !e.attempt().Recorded {
			t.Fatalf("results after recovery: %d, recorded %v", n, e.attempt().Recorded)
		}
	})

	t.Run("server died in between", func(t *testing.T) {
		e := newPracticeEnv(t)
		e.start()
		a := e.attempt()
		if _, first, err := e.srv.practice.Finish(context.Background(), e.learner.ID, "apt-practice-lab", a.ID, true); err != nil || !first {
			t.Fatal(first, err)
		}
		e.restart()
		load(e)
		if n := results(e); n != 0 {
			t.Fatalf("recorded while another request may still be doing it: %d", n)
		}
		e.advance(time.Minute)
		var wg sync.WaitGroup
		for range 8 {
			wg.Go(func() { e.do("GET", "/lessons/"+pLesson+"/practice", reqOpt{user: e.learner}) })
		}
		wg.Wait()
		if n := results(e); n != 1 {
			t.Fatalf("results: %d, want 1", n)
		}
	})
}
