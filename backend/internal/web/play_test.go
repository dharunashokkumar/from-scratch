package web

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
)

// addExercises puts one exercise of every type on the first part of a lesson.
func addExercises(l *content.Lesson) []*content.Exercise {
	exs := []*content.Exercise{
		{ID: l.ID + "/x-1", Type: "mcq", Q: "Which one?", Options: []string{"left", "right"}, Answer: 1, Explain: "SECRET-WHY one"},
		{ID: l.ID + "/x-2", Type: "truefalse", Q: "Is it?", Answer: true, Explain: "SECRET-WHY two"},
		{ID: l.ID + "/x-3", Type: "fill", Q: "A ___ call", Options: []string{"system", "phone"}, Answer: 0, Explain: "SECRET-WHY three"},
		{ID: l.ID + "/x-4", Type: "order", Q: "Order them", Options: []string{"b", "a"}, Answer: []int{1, 0}, Explain: "SECRET-WHY four"},
		{ID: l.ID + "/x-5", Type: "match", Q: "Match them", Pairs: [][2]string{{"k1", "v1"}, {"k2", "v2"}, {"k3", "v3"}}, Explain: "SECRET-WHY five"},
		{ID: l.ID + "/x-6", Type: "output", Q: "Prints?", Code: "<b>cout</b>", Options: []string{"3", "4"}, Answer: 1, Explain: "SECRET-WHY six"},
	}
	for _, e := range exs {
		l.Parts[0].Cards = append(l.Parts[0].Cards, content.Card{Kind: content.CardExercise, Exercise: e})
	}
	return exs
}

func postJSON(e *env, path string, o reqOpt) (int, map[string]any) {
	e.t.Helper()
	r := e.do("POST", path, o)
	var m map[string]any
	_ = json.Unmarshal(r.Body.Bytes(), &m)
	return r.Code, m
}

func TestPlayerNeverShowsAnswers(t *testing.T) {
	e := newEnv(t)
	l := e.lib.Lessons["linux-files"]
	addExercises(l)
	b := e.do("GET", "/lessons/linux-files/p/see", reqOpt{user: e.learner}).Body.String()
	for _, want := range []string{"Which one?", "Order them", "Match them", "&lt;b&gt;cout&lt;/b&gt;", `data-type="match"`, "player.js"} {
		if !strings.Contains(b, want) {
			t.Errorf("player misses %q", want)
		}
	}
	for _, bad := range []string{"SECRET-WHY", "<b>cout</b>", `data-answer`} {
		if strings.Contains(b, bad) {
			t.Errorf("player shows %q", bad)
		}
	}
	for _, q := range l.Quiz.Questions {
		if q.Explain != "" && strings.Contains(e.do("GET", "/lessons/linux-files/p/quiz", reqOpt{user: e.learner}).Body.String(), q.Explain) {
			t.Error("quiz part shows an explanation before the answer")
		}
	}
}

func TestExerciseCheck(t *testing.T) {
	e := newEnv(t)
	exs := addExercises(e.lib.Lessons["linux-files"])
	matchRaw := func(right bool) string {
		perm := matchPerm(exs[4].ID, 3) // shown position -> pair
		out := make([]string, 3)
		for pos, pair := range perm {
			out[pair] = itoa(pos)
		}
		if !right {
			out[0], out[1] = out[1], out[0]
		}
		return strings.Join(out, ",")
	}
	for _, c := range []struct {
		id, raw string
		ok      bool
	}{
		{exs[0].ID, "1", true}, {exs[0].ID, "0", false}, {exs[1].ID, "true", true}, {exs[2].ID, "1", false},
		{exs[3].ID, "1,0", true}, {exs[4].ID, matchRaw(true), true}, {exs[4].ID, matchRaw(false), false}, {exs[5].ID, "1", true},
	} {
		code, m := postJSON(e, "/exercise", reqOpt{user: e.learner, json: true, form: url.Values{"id": {c.id}, "raw": {c.raw}}})
		if code != 200 || m["ok"] != c.ok || !strings.Contains(m["html"].(string), "SECRET-WHY") {
			t.Errorf("%s %q: %d %v", c.id, c.raw, code, m)
		}
	}
	if code, _ := postJSON(e, "/exercise", reqOpt{user: e.learner, json: true, form: url.Values{"id": {"nope/x-1"}, "raw": {"1"}}}); code != 404 {
		t.Errorf("unknown exercise: %d", code)
	}
	if w := e.do("POST", "/exercise", reqOpt{form: url.Values{"id": {exs[0].ID}, "raw": {"1"}}}); w.Code != http.StatusSeeOther {
		t.Errorf("signed out: %d", w.Code)
	}
}

func TestFinishPartPaysOnce(t *testing.T) {
	e := newEnv(t)
	for i, want := range []string{`data-count="10"`, "already earned"} {
		code, m := postJSON(e, "/lessons/linux-files/p/see/finish", reqOpt{user: e.learner, json: true, form: url.Values{}})
		if code != 200 || m["passed"] != true || !strings.Contains(m["html"].(string), want) {
			t.Fatalf("finish %d: %d %v", i, code, m)
		}
	}
	if b := e.do("GET", "/", reqOpt{user: e.learner}).Body.String(); !strings.Contains(b, "10 of 20 XP") || !strings.Contains(b, "nd-done") {
		t.Error("home does not show the finished part")
	}
	code, m := postJSON(e, "/lessons/linux-files/p/quiz/finish", reqOpt{user: e.learner, json: true, form: url.Values{}})
	if code != 200 || m["passed"] != false || !strings.Contains(m["html"].(string), "Try the quiz again") {
		t.Errorf("empty quiz: %d %v", code, m)
	}
	if w := e.do("POST", "/lessons/linux-files/p/do/finish", reqOpt{user: e.learner, form: url.Values{}}); w.Code != 404 {
		t.Errorf("a lab must not be finishable by a click: %d", w.Code)
	}
}

func TestTryOnlyTheFirstLesson(t *testing.T) {
	e := newEnv(t)
	first := e.srv.firstLesson()
	exs := addExercises(first)
	other := e.lib.Lessons["dsa-two-sum"]
	if other == first {
		other = e.lib.Lessons["linux-files"]
	}
	foreign := addExercises(other)
	checkPage(t, "/try", e.do("GET", "/try", reqOpt{}), 200)
	if code, m := postJSON(e, "/try/exercise", reqOpt{json: true, form: url.Values{"id": {exs[0].ID}, "raw": {"1"}}}); code != 200 || m["ok"] != true {
		t.Errorf("try: %d %v", code, m)
	}
	if code, _ := postJSON(e, "/try/exercise", reqOpt{json: true, form: url.Values{"id": {foreign[0].ID}, "raw": {"1"}}}); code != 404 {
		t.Errorf("another lesson's exercise without an account: %d", code)
	}
}

func TestWelcomeSettingsReminder(t *testing.T) {
	e := newEnv(t)
	w := e.do("POST", "/welcome", reqOpt{user: e.learner, form: url.Values{"experience": {"new"}, "goal": {"30"}, "timezone": {"Asia/Kolkata"}}})
	if w.Code != 303 || !strings.HasPrefix(w.Header().Get("Location"), "/lessons/") {
		t.Fatalf("welcome: %d %s", w.Code, w.Header().Get("Location"))
	}
	if w := e.do("POST", "/settings", reqOpt{user: e.learner, form: url.Values{"goal": {"33"}}}); w.Code != 400 {
		t.Errorf("a goal of 33: %d", w.Code)
	}
	if w := e.do("GET", "/reminder.ics", reqOpt{user: e.learner}); w.Code != 303 {
		t.Errorf("reminder without a time: %d", w.Code)
	}
	if w := e.do("POST", "/settings", reqOpt{user: e.learner, form: url.Values{"goal": {"20"}, "remind": {"19:30"}}}); w.Code != 303 {
		t.Fatalf("settings: %d %s", w.Code, w.Body.String())
	}
	b := e.do("GET", "/reminder.ics", reqOpt{user: e.learner}).Body.String()
	if !strings.Contains(b, "T193000\r\n") || !strings.Contains(b, "RRULE:FREQ=DAILY\r\n") {
		t.Errorf("calendar file: %s", b)
	}
}

func TestDownload(t *testing.T) {
	e := newEnv(t)
	dir := t.TempDir()
	for _, f := range []string{"fromscratch-linux-amd64", "SHA256SUMS", "secret"} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	e.srv.d.DownloadDir = dir
	for p, want := range map[string]int{"fromscratch-linux-amd64": 200, "SHA256SUMS": 200, "secret": 404, "fromscratch-darwin-arm64": 404, "..%2fsecret": 404} {
		if w := e.do("GET", "/download/"+p, reqOpt{}); w.Code != want {
			t.Errorf("%s: %d, want %d", p, w.Code, want)
		}
	}
	if b := e.do("GET", "/connect", reqOpt{user: e.learner}).Body.String(); !strings.Contains(b, "/download/fromscratch-linux-amd64") || strings.Contains(b, "darwin-arm64") {
		t.Error("connect page must offer exactly the built tools")
	}
}
