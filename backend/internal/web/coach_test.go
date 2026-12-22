package web

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// answerJob finishes the newest queued job as the learner's Claude would.
func (e *env) answerJob(out string) {
	e.t.Helper()
	ctx := context.Background()
	j, err := e.st.ClaimNextJob(ctx, e.learner.ID)
	if err != nil {
		e.t.Fatal(err)
	}
	if err := e.st.AppendJobOutput(ctx, j.ID, out); err != nil {
		e.t.Fatal(err)
	}
	if err := e.st.FinishJob(ctx, j.ID, store.JobDone, ""); err != nil {
		e.t.Fatal(err)
	}
}

func TestPlanPages(t *testing.T) {
	e := newEnv(t)
	page := func(path string, code int, want ...string) string {
		t.Helper()
		w := e.do("GET", path, reqOpt{user: e.learner})
		checkPage(t, path, w, code)
		b := w.Body.String()
		for _, x := range want {
			if !strings.Contains(b, x) {
				t.Errorf("%s: %q is missing", path, x)
			}
		}
		return b
	}
	post := func(path string, code int, form url.Values) {
		t.Helper()
		if w := e.do("POST", path, reqOpt{user: e.learner, form: form}); w.Code != code {
			t.Fatalf("POST %s: %d, want %d", path, w.Code, code)
		}
	}
	page("/plan", 200, "Make this path yours", "/plan/questions", "/connect#coach")
	page("/", 200, "Make this path yours")
	if w := e.do("GET", "/plan", reqOpt{}); w.Code != http.StatusSeeOther {
		t.Errorf("signed out: %d", w.Code)
	}
	if w := e.do("POST", "/plan/interview", reqOpt{user: e.learner, form: url.Values{}, noCSRF: true}); w.Code != http.StatusForbidden {
		t.Errorf("without a form token: %d", w.Code)
	}

	// Offline: the page says what to start. Then a question with a hostile text.
	post("/plan/interview", 303, url.Values{"auto": {"1"}})
	page("/plan", 200, "fromscratch agent", "Your interview")
	post("/plan/answer", 409, url.Values{"text": {"too early"}})
	e.hub.online = true
	page("/plan", 200, "Claude is thinking")
	e.answerJob("@@@ question\nWhich <b>job</b>?\n@@@ choices\n- Backend\n- <i>DevOps</i>\n@@@ end")
	b := page("/plan", 200, "Which &lt;b&gt;job&lt;/b&gt;?", `value="Backend"`, "Question 1, at most 8")
	if strings.Contains(b, "<b>job") || strings.Contains(b, "<i>DevOps") {
		t.Error("text from Claude is not escaped")
	}
	if strings.Contains(b, "hx-trigger=\"every") {
		t.Error("the page polls while the learner writes an answer")
	}
	post("/plan/answer", 303, url.Values{"choice": {"Backend"}})
	page("/plan", 200, "What you both said before", "Question 2")
	post("/plan/stop", 303, url.Values{})
	page("/", 200, "Finish your interview")
	b = page("/plan", 200, "You stopped after 1 answer.", "/plan/continue", "start over")
	if strings.Contains(b, "What you both said before") {
		t.Error("a stopped interview still shows the talk")
	}
	post("/plan/continue", 303, url.Values{})
	page("/plan", 200, "Your interview", "Claude is thinking", "Question 2")
	post("/plan/stop", 303, url.Values{})
	post("/plan/interview", 303, url.Values{}) // start over
	e.answerJob("@@@ question\nA fresh start?\n@@@ end")
	if b = page("/plan", 200, "A fresh start?", "Question 1,"); strings.Contains(b, "What you both said before") {
		t.Error("starting over kept the old answers")
	}
	post("/plan/stop", 303, url.Values{})
	page("/", 200, "Make this path yours")

	// The fixed questions.
	page("/plan/questions", 200, "Three questions")
	post("/plan/questions", 303, url.Values{"when": {"later"}})
	page("/plan", 200, "from your answers", "Your plan")
	page("/", 200, "See it")
	page("/tracks/mine", 200, "Made for you")

	// Polling is quiet while nothing changes.
	post("/plan/lessons", 303, url.Values{"topic": {"pointers"}})
	b = page("/plan", 200, "pointers", "Claude is writing it")
	_, was, _ := strings.Cut(b, "/plan/live?was=")
	was, _, _ = strings.Cut(was, `"`)
	if w := e.do("GET", "/plan/live?was="+was, reqOpt{user: e.learner, hx: true}); w.Code != http.StatusNoContent {
		t.Errorf("poll without a change: %d", w.Code)
	}
	if w := e.do("GET", "/plan/live?was=x", reqOpt{user: e.learner, hx: true}); w.Code != 200 || !strings.Contains(w.Body.String(), `id="plan"`) {
		t.Errorf("poll after a change: %d", w.Code)
	}
	post("/plan/lessons", 409, url.Values{"topic": {" "}})
	if w := e.do("POST", "/plan/lessons/1/delete", reqOpt{user: e.owner, form: url.Values{}}); w.Code != 404 {
		t.Errorf("another person deletes the lesson: %d", w.Code)
	}
	post("/plan/lessons/1/delete", 303, url.Values{})
	post("/plan/look", 303, url.Values{})
	page("/plan", 200, "Claude is looking at your results now")
	post("/plan/auto", 303, url.Values{"auto": {"0"}})
}
