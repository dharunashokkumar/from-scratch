package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/practice"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// Browser practice sets (aptitude-style labs, see package practice).
//
// The clock is the server's: an attempt starts on POST .../practice/start,
// answers are refused after a section's end or the deadline (plus
// practice.Grace), and any request that finds the time up submits the
// attempt and records the lab result once. Attempts live in the database, so
// a restart or a deploy does not end a running set.

type practiceView struct {
	L       *content.Lesson
	Lab     *content.Lab
	Plan    *practice.Plan
	CSRF    string
	Cmd     string
	State   string // intro | running | done
	Flash   string
	Intro   []string
	Marking string // "+1 correct, -0.25 wrong, 0 blank"
	Minutes int
	N       int

	// running
	AttemptID    int64
	Remaining    int // seconds to the deadline
	SecRemaining int // seconds to the end of the open section
	SecName      string
	SecIndex     int
	IsLast       bool
	Windows      []windowRow
	Questions    []practiceQ
	Answered     int

	// done
	Result *practiceResult
}

type windowRow struct {
	Name     string
	State    string // done | now | next
	Minutes  int
	Answered int
	Total    int
	Early    bool
}

type practiceQ struct {
	practice.Question
	Saved     string // raw saved answer
	SavedNorm string // normalised (to tick the saved option)
	Pos, Of   int    // position in the open section
	NextN     int    // next question in the section, 0 if last
	PrevN     int
}

type practiceResult struct {
	Score, Max string
	Pct        int
	Passed     bool
	Correct    int
	Wrong      int
	Blank      int
	Attempted  int
	Accuracy   string
	Taken      string
	When       time.Time
	Named      bool
	Sections   []practiceSecRow
	Rows       []practiceRow
}

type practiceSecRow struct {
	Name                                 string
	Questions, Attempted, Correct, Wrong int
	Score, Max                           string
	Used                                 string
	Early                                bool
}

type practiceRow struct {
	N       int
	Label   string
	Excerpt string
	Raw     string
	Status  string
	Time    string
}

// practiceLesson returns the lesson when its lab is a practice set.
func (s *Server) practiceLesson(r *http.Request) *content.Lesson {
	l := s.lesson(r, r.PathValue("id"))
	if l == nil || l.Lab == nil || !l.Lab.Practice {
		return nil
	}
	return l
}

// practiceRunning reports whether u has a running timed attempt on l's
// lab: hints and the tutor are off for that lesson until it ends.
func (s *Server) practiceRunning(r *http.Request, u *store.User, l *content.Lesson) bool {
	if u == nil || l == nil || l.Lab == nil || !l.Lab.Practice {
		return false
	}
	on, err := s.practice.Running(r.Context(), u.ID, l.Lab.ID)
	if err != nil {
		// Keep help off when we cannot tell: No-AI mode must not leak hints.
		s.log.Error("practice running", "lesson", l.ID, "err", err)
		return true
	}
	return on
}

// settlePractice submits u's attempt on l if its time is up (the deadline
// counts as submit) and records the result. It returns the latest attempt,
// nil when there is none or l has no practice set.
func (s *Server) settlePractice(ctx context.Context, u *store.User, l *content.Lesson) (*practice.Attempt, error) {
	if u == nil || l == nil || l.Lab == nil || !l.Lab.Practice {
		return nil, nil
	}
	a, err := s.practice.Get(ctx, u.ID, l.Lab.ID)
	if err != nil || a == nil {
		return a, err
	}
	if a.Submitted {
		if !a.Recorded {
			// An earlier request submitted it but could not record it.
			b, ok, err := s.practice.ClaimRecord(ctx, u.ID, l.Lab.ID, a.ID)
			if err != nil {
				s.log.Error("claim practice result", "lesson", l.ID, "err", err)
			} else if ok {
				s.recordPractice(ctx, u, l, b)
			}
		}
		return a, nil
	}
	now := s.now()
	if !a.Over(now) && a.Current(now) >= 0 {
		return a, nil
	}
	return s.finishPractice(ctx, u, l, a.ID)
}

// finishPractice submits the attempt and records its result the first time.
// A stale or missing attempt changes nothing; the latest one is returned.
func (s *Server) finishPractice(ctx context.Context, u *store.User, l *content.Lesson, attemptID int64) (*practice.Attempt, error) {
	a, first, err := s.practice.Finish(ctx, u.ID, l.Lab.ID, attemptID, true)
	if errors.Is(err, practice.ErrStale) || errors.Is(err, practice.ErrNoAttempt) {
		return s.practice.Get(ctx, u.ID, l.Lab.ID)
	}
	if err != nil {
		return nil, err
	}
	if first {
		s.recordPractice(ctx, u, l, a)
	}
	return a, nil
}

// recordPractice stores the result of a submitted attempt this request has
// claimed. If it fails, the next page load tries again (settlePractice).
func (s *Server) recordPractice(ctx context.Context, u *store.User, l *content.Lesson, a *practice.Attempt) {
	// Already submitted: a closed tab must not lose the result.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()
	res := a.Score(s.now())
	lr := &store.LabResult{LabID: l.Lab.ID, Passed: res.Passed, StepsPassed: res.Correct, StepsTotal: a.Plan.N, Output: res.Summary()}
	var err error
	if res.Passed { // paid once however often it is asked for, so a retry is safe
		err = s.d.Game.LabPassed(ctx, u.ID, l.ID)
	}
	if err == nil {
		err = s.d.Learn.LabResult(ctx, u.ID, l, lr)
	}
	if err != nil {
		s.log.Error("record practice result", "lesson", l.ID, "err", err)
	}
	if e := s.practice.Recorded(ctx, u.ID, l.Lab.ID, a.ID, err == nil); e != nil {
		s.log.Error("mark practice result recorded", "lesson", l.ID, "err", e)
	}
	if err != nil {
		return
	}
	ev := &store.LearnerEvent{UserID: u.ID, Kind: store.EventNote, LessonID: l.ID, CreatedAt: s.now(),
		Body: fmt.Sprintf("practice-submit %s score %s/%s, %d correct, %d wrong, %d blank, time %s",
			l.Lab.ID, practice.Num(res.Score), practice.Num(res.Max), res.Correct, res.Wrong, res.Blank, practice.Clock(res.Taken))}
	if err := s.d.Store.AddEvent(ctx, ev); err != nil {
		s.log.Warn("practice submit event", "lesson", l.ID, "err", err)
	}
}

var practiceFlash = map[string]string{
	"locked": "That section is locked. Its time ended, so the answer was not saved.",
	"over":   "Time is up. The answer was not saved.",
	"stale":  "This page was from an older attempt. It has been reloaded.",
	"notyet": "That section has not started yet.",
	"none":   "There is no running attempt. Press Start to begin.",
	"bad":    "There is no such question in this set.",
}

// practiceErrCode names the message for a refused request; "" means err is
// not a refusal but a failure (database down).
func practiceErrCode(err error) string {
	switch {
	case errors.Is(err, practice.ErrSectionLocked):
		return "locked"
	case errors.Is(err, practice.ErrOver):
		return "over"
	case errors.Is(err, practice.ErrStale):
		return "stale"
	case errors.Is(err, practice.ErrNotYet):
		return "notyet"
	case errors.Is(err, practice.ErrNoAttempt):
		return "none"
	case errors.Is(err, practice.ErrBadQuestion):
		return "bad"
	}
	return ""
}

func markingText(sc content.Scoring) string {
	sign := func(f float64) string {
		if f > 0 {
			return "+" + practice.Num(f)
		}
		return practice.Num(f)
	}
	return sign(sc.Correct) + " correct, " + sign(sc.Wrong) + " wrong, " + sign(sc.Blank) + " blank"
}

func (s *Server) practicePage(w http.ResponseWriter, r *http.Request) {
	l := s.practiceLesson(r)
	if l == nil {
		s.notFound(w, r)
		return
	}
	plan, err := practice.PlanFor(l.ID, l.Lab)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	u := auth.UserFrom(r.Context())
	a, err := s.settlePractice(r.Context(), u, l)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	v := s.newView(r, "Practice: "+l.Title, nil)
	d := &practiceView{L: l, Lab: l.Lab, Plan: plan, CSRF: v.CSRF, Cmd: "fromscratch lab " + l.ID, State: "intro",
		Flash: practiceFlash[r.URL.Query().Get("e")], Marking: markingText(plan.Scoring),
		Minutes: int(plan.Limit / time.Minute), N: plan.N}
	for _, p := range strings.Split(l.Lab.PracticeIntro, "\n") {
		if p = strings.TrimSpace(p); p != "" {
			d.Intro = append(d.Intro, p)
		}
	}
	now := s.now()
	switch {
	case a != nil && !a.Submitted:
		d.State = "running"
		s.fillRunning(d, a, now)
	case a != nil:
		d.State = "done"
		d.Result = buildPracticeResult(a, now)
		practiceRows(d.Result, a, l.Lab, now)
	}
	v.D = d
	s.render(w, r, http.StatusOK, "practice", v)
}

func (s *Server) fillRunning(d *practiceView, a *practice.Attempt, now time.Time) {
	p := a.Plan
	d.Plan, d.AttemptID = p, a.ID
	d.Remaining = secondsUntil(now, a.Deadline)
	cur := a.Current(now)
	ws := a.Windows()
	for _, w := range ws {
		row := windowRow{Name: w.Name, Minutes: w.Minutes, Total: w.To - w.From + 1, Early: w.Early}
		for n := w.From; n <= w.To; n++ {
			if _, ok := a.Answers[n]; ok {
				row.Answered++
			}
		}
		switch {
		case w.Index < cur:
			row.State = "done"
		case w.Index == cur:
			row.State = "now"
		default:
			row.State = "next"
		}
		d.Windows = append(d.Windows, row)
	}
	d.Answered = len(a.Answers)
	if cur < 0 {
		return
	}
	w := ws[cur]
	d.SecIndex, d.SecName, d.IsLast = cur, w.Name, cur == len(ws)-1
	d.SecRemaining = secondsUntil(now, w.End)
	for n := w.From; n <= w.To; n++ {
		prompt := "This question was taken out of the set after you started. Leave it blank."
		if n <= len(d.Lab.Steps) { // the lab may have changed since the attempt started
			prompt = d.Lab.Steps[n-1].Prompt
		}
		q := practiceQ{Question: practice.ParsePrompt(n, prompt), Pos: n - w.From + 1, Of: w.To - w.From + 1}
		if ans, ok := a.Answers[n]; ok {
			q.Saved, q.SavedNorm = ans.Raw, practice.Normalize(ans.Raw)
		}
		if n < w.To {
			q.NextN = n + 1
		}
		if n > w.From {
			q.PrevN = n - 1
		}
		d.Questions = append(d.Questions, q)
	}
}

func secondsUntil(now, t time.Time) int {
	d := t.Sub(now)
	if d <= 0 {
		return 0
	}
	return int((d + time.Second - 1) / time.Second)
}

func buildPracticeResult(a *practice.Attempt, now time.Time) *practiceResult {
	r := a.Score(now)
	out := &practiceResult{Score: practice.Num(r.Score), Max: practice.Num(r.Max), Passed: r.Passed,
		Correct: r.Correct, Wrong: r.Wrong, Blank: r.Blank, Attempted: r.Attempted,
		Taken: practice.Clock(r.Taken), When: a.SubmittedAt, Named: a.Plan.Named}
	if r.Max > 0 && r.Score > 0 {
		out.Pct = int(r.Score/r.Max*100 + 0.5)
	}
	out.Accuracy = "no answers"
	if r.Attempted > 0 {
		out.Accuracy = fmt.Sprintf("%d%% (%d of %d)", int(r.Accuracy*100+0.5), r.Correct, r.Attempted)
	}
	for _, sr := range r.Sections {
		out.Sections = append(out.Sections, practiceSecRow{Name: sr.Name, Questions: sr.Questions, Attempted: sr.Attempted,
			Correct: sr.Correct, Wrong: sr.Wrong, Score: practice.Num(sr.Score), Max: practice.Num(sr.Max), Used: practice.Clock(sr.Used), Early: sr.Early})
	}
	return out
}

// practiceRows adds the per-question rows (needs the lab prompts).
func practiceRows(res *practiceResult, a *practice.Attempt, lab *content.Lab, now time.Time) {
	r := a.Score(now)
	for _, q := range r.Questions {
		row := practiceRow{N: q.N, Raw: q.Raw, Status: q.Status, Time: "-"}
		if q.N <= len(lab.Steps) {
			pq := practice.ParsePrompt(q.N, lab.Steps[q.N-1].Prompt)
			row.Label = pq.Label
			if len(pq.Parts) > 0 && len(pq.Parts[0].Lines) > 0 {
				row.Excerpt = excerpt(pq.Parts[0].Lines[0], 110)
			}
		}
		if q.Seconds >= 0 {
			row.Time = strconv.Itoa(q.Seconds) + " s"
		}
		res.Rows = append(res.Rows, row)
	}
}

func excerpt(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := strings.LastIndex(s[:n], " ")
	if cut < n/2 {
		cut = n
	}
	return strings.TrimRight(s[:cut], " ,.;:") + "..."
}

func (s *Server) practiceStart(w http.ResponseWriter, r *http.Request) {
	l := s.practiceLesson(r)
	if l == nil {
		s.notFound(w, r)
		return
	}
	plan, err := practice.PlanFor(l.ID, l.Lab)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	u := auth.UserFrom(r.Context())
	if _, err := s.settlePractice(r.Context(), u, l); err != nil {
		s.fail(w, r, err)
		return
	}
	_, created, err := s.practice.Start(r.Context(), u.ID, plan)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if created {
		ev := &store.LearnerEvent{UserID: u.ID, Kind: store.EventNote, LessonID: l.ID, Body: "practice-start " + l.Lab.ID, CreatedAt: s.now()}
		if err := s.d.Store.AddEvent(r.Context(), ev); err != nil {
			s.log.Warn("practice start event", "lesson", l.ID, "err", err)
		}
	}
	seeOther(w, r, "/lessons/"+l.ID+"/practice")
}

func formInt(r *http.Request, name string) int64 {
	n, _ := strconv.ParseInt(strings.TrimSpace(r.PostFormValue(name)), 10, 64)
	return n
}

func (s *Server) practiceAnswer(w http.ResponseWriter, r *http.Request) {
	l := s.practiceLesson(r)
	if l == nil {
		s.notFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		s.badRequest(w, r, "Could not read the answer.")
		return
	}
	u := auth.UserFrom(r.Context())
	n := int(formInt(r, "n"))
	raw := r.PostFormValue("answer")
	if r.PostFormValue("clear") != "" {
		raw = ""
	}
	base := "/lessons/" + l.ID + "/practice"
	_, err := s.practice.Save(r.Context(), u.ID, l.Lab.ID, formInt(r, "a"), n, raw)
	if err != nil {
		code := practiceErrCode(err)
		if code == "" {
			s.fail(w, r, err)
			return
		}
		if _, err := s.settlePractice(r.Context(), u, l); err != nil {
			s.fail(w, r, err)
			return
		}
		if isHX(r) {
			w.Header().Set("X-Practice-Reload", "1")
			s.fragment(w, r, http.StatusConflict, "notice", map[string]any{"Kind": "no", "Text": practiceFlash[code]})
			return
		}
		seeOther(w, r, base+"?e="+code)
		return
	}
	if isHX(r) {
		msg := "Saved"
		if practice.Blank(raw) {
			msg = "Cleared"
		}
		s.fragment(w, r, http.StatusOK, "practice-saved", msg)
		return
	}
	next := n
	if r.PostFormValue("next") != "" && formInt(r, "next") > 0 {
		next = int(formInt(r, "next"))
	}
	seeOther(w, r, base+"#q"+strconv.Itoa(next))
}

func (s *Server) practiceSection(w http.ResponseWriter, r *http.Request) {
	l := s.practiceLesson(r)
	if l == nil {
		s.notFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		s.badRequest(w, r, "Could not read the form.")
		return
	}
	u := auth.UserFrom(r.Context())
	base := "/lessons/" + l.ID + "/practice"
	done, submitted, err := s.practice.FinishSection(r.Context(), u.ID, l.Lab.ID, formInt(r, "a"), int(formInt(r, "section")))
	if err != nil {
		code := practiceErrCode(err)
		if code == "" {
			s.fail(w, r, err)
			return
		}
		if _, err := s.settlePractice(r.Context(), u, l); err != nil {
			s.fail(w, r, err)
			return
		}
		seeOther(w, r, base+"?e="+code)
		return
	}
	if submitted {
		s.recordPractice(r.Context(), u, l, done)
	}
	seeOther(w, r, base)
}

func (s *Server) practiceSubmit(w http.ResponseWriter, r *http.Request) {
	l := s.practiceLesson(r)
	if l == nil {
		s.notFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		s.badRequest(w, r, "Could not read the form.")
		return
	}
	u := auth.UserFrom(r.Context())
	if _, err := s.finishPractice(r.Context(), u, l, formInt(r, "a")); err != nil {
		s.fail(w, r, err)
		return
	}
	seeOther(w, r, "/lessons/"+l.ID+"/practice")
}
