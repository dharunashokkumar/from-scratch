package web

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/game"
	"github.com/dharunashokkumar/from-scratch/backend/internal/learn"
)

// The player shows one part, one card at a time. The same template serves a
// part (/lessons/{id}/p/{part}), the review session (/review) and the account
// free first part (/try); they differ in where answers go and what the end is.

type playerData struct {
	Mode     string // part | review | try
	Heading  string // h1, e.g. the part title
	Sub      string // small line above it, e.g. the lesson title
	Kind     string // part kind
	Lesson   *content.Lesson
	Part     *content.Part
	Cards    []cardView
	CheckURL string // POST: one answer
	DoneURL  string // POST: the whole part; "" = show the ready-made end screen
	Close    string // where the close button goes
	Next     string // where a part without a reward goes on (do)
	PlaceKey string // key under which the page remembers the card
	Better   *content.Lesson
	Lab      *labLinks
}

// labLinks are the ways to do a lab, simplest first.
type labLinks struct {
	Lesson   *content.Lesson
	Lab      *content.Lab
	Explorer string // godbolt link, "" when it does not fit
	Cmd      string
}

func newLabLinks(l *content.Lesson) *labLinks {
	if l.Lab == nil {
		return nil
	}
	return &labLinks{Lesson: l, Lab: l.Lab, Explorer: explorerURL(l.Lab), Cmd: "fromscratch lab " + l.ID}
}

// explorerURL opens a C++ lab's starter file in Compiler Explorer, so nothing
// has to be installed. Empty when the lab is not C++ or has no starter.
func explorerURL(lab *content.Lab) string {
	if lab == nil || lab.Kind != "cpp" || strings.TrimSpace(lab.StarterSource) == "" {
		return ""
	}
	if ext := filepath.Ext(lab.Starter); ext != ".cpp" && ext != ".cc" && ext != "" {
		return ""
	}
	stdin := ""
	if len(lab.Tests) > 0 {
		stdin = lab.Tests[0].Input
	}
	state := map[string]any{"sessions": []any{map[string]any{
		"id": 1, "language": "c++", "source": lab.StarterSource,
		"compilers": []any{},
		"executors": []any{map[string]any{
			"arguments": "", "stdin": stdin, "stdinVisible": stdin != "",
			"compiler": map[string]any{"id": "g142", "libs": []any{}, "options": "-std=c++20 -Wall"},
		}},
	}}}
	b, err := json.Marshal(state)
	if err != nil {
		return ""
	}
	// Standard base64; "/" and "+" have to be escaped inside a path.
	enc := strings.NewReplacer("/", "%2F", "+", "%2B").Replace(base64.StdEncoding.EncodeToString(b))
	u := "https://godbolt.org/clientstate/" + enc
	if len(u) > 16000 { // longer addresses are refused by some servers
		return ""
	}
	return u
}

func (s *Server) partPage(w http.ResponseWriter, r *http.Request) {
	l := s.lesson(r, r.PathValue("id"))
	if l == nil {
		s.notFound(w, r)
		return
	}
	p := l.Part(r.PathValue("part"))
	if p == nil {
		s.notFound(w, r)
		return
	}
	u := auth.UserFrom(r.Context())
	ctx := r.Context()
	if err := s.d.Learn.Viewed(ctx, u.ID, l); err != nil {
		s.log.Warn("record view", "lesson", l.ID, "err", err)
	}
	d := &playerData{Mode: "part", Heading: p.Title, Sub: l.Title, Kind: p.Kind, Lesson: l, Part: p, Lab: newLabLinks(l),
		CheckURL: "/exercise", DoneURL: partURL(l, p) + "/finish", Close: "/",
		PlaceKey: strconv.FormatInt(u.ID, 10) + ":" + l.ID + "/" + p.ID}
	d.Cards, _ = cardViews(p)
	if p.Kind == content.PartDo {
		// A lab pays out when its checks pass, not when its text is read.
		d.DoneURL, d.Next = "", "/"
		if n := nextInLesson(l, p.ID); n != nil {
			d.Next = partURL(l, n)
		}
	}
	pm, err := s.progressOf(ctx, u)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if ms := s.missingPrereqs(r, l, pm); len(ms) > 0 && p.ID == content.PartSee {
		d.Better = ms[0]
	}
	v := s.newView(r, p.Title+": "+l.Title, d)
	v.Shell = shellFocus
	s.render(w, r, http.StatusOK, "player", v)
}

func partURL(l *content.Lesson, p *content.Part) string { return "/lessons/" + l.ID + "/p/" + p.ID }

// nextInLesson is the part after id that the path goes on with (optional
// parts are skipped), or nil at the end of the lesson.
func nextInLesson(l *content.Lesson, id string) *content.Part {
	seen := false
	for i := range l.Parts {
		p := &l.Parts[i]
		if seen && !p.Optional {
			return p
		}
		seen = seen || p.ID == id
	}
	return nil
}

// checked is the outcome of one answer, shown in the bottom sheet.
type checked struct {
	OK      bool
	Want    string
	Explain string
	Back    string // full page only: where to go on
}

// exercisePost checks one answer of a signed-in learner. The page sends
// id + raw and gets JSON; without JavaScript the check button posts the whole
// card form and gets a small page.
func (s *Server) exercisePost(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r.Context())
	s.answer(w, r, nil, func(ctx context.Context, e *content.Exercise, raw string) (checked, error) {
		ok, want, explain, err := s.d.Game.AnswerExercise(ctx, u.ID, e.ID, raw)
		return checked{OK: ok, Want: want, Explain: explain}, err
	})
}

// answer reads the exercise and the raw answer, runs check and writes the
// result. allow (when set) limits which exercises may be asked for.
func (s *Server) answer(w http.ResponseWriter, r *http.Request, allow func(*content.Exercise) bool, check func(context.Context, *content.Exercise, string) (checked, error)) {
	if err := r.ParseForm(); err != nil {
		s.badRequest(w, r, "Could not read the answer.")
		return
	}
	id, n := r.PostFormValue("id"), -1
	if id == "" { // plain form: check=<n>, x<n>=<exercise id>
		var err error
		if n, err = strconv.Atoi(r.PostFormValue("check")); err != nil || n < 0 || n > 999 {
			s.badRequest(w, r, "Pick an answer first.")
			return
		}
		id = r.PostFormValue("x" + strconv.Itoa(n))
	}
	e, _ := s.libFor(r).Exercise(id)
	if e == nil || (allow != nil && !allow(e)) {
		s.notFound(w, r)
		return
	}
	raw := r.PostFormValue("raw")
	if n >= 0 {
		raw = formRaw(r, e, n)
	}
	res, err := check(r.Context(), e, serverRaw(e, raw))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if strings.Contains(r.Header.Get("Accept"), "application/json") {
		b, err := s.fragmentBytes("sheet", res)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		writeJSON(w, map[string]any{"ok": res.OK, "want": res.Want, "html": string(b)})
		return
	}
	res.Back = safeNext(r.PostFormValue("back"))
	v := s.newView(r, "Your answer", res)
	s.render(w, r, http.StatusOK, "checked", v)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

// finishView is the end screen of a part or a review session.
type finishView struct {
	Mode     string // part | review
	R        game.Reward
	Goal     int
	GoalPct  int // 0..100 of today's goal
	Passed   bool
	Quiz     bool
	Correct  int
	Total    int
	Lesson   *content.Lesson
	Part     *content.Part
	Next     string // the one Continue button
	NextText string // what it leads to
	Lab      bool   // unit done and its lab is still open
	Retry    string
}

func (s *Server) partFinish(w http.ResponseWriter, r *http.Request) {
	l := s.lesson(r, r.PathValue("id"))
	if l == nil {
		s.notFound(w, r)
		return
	}
	p := l.Part(r.PathValue("part"))
	if p == nil || p.Kind == content.PartDo {
		s.notFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		s.badRequest(w, r, "Could not read the answers.")
		return
	}
	u := auth.UserFrom(r.Context())
	ctx := r.Context()
	f := &finishView{Mode: "part", Lesson: l, Part: p, Quiz: p.Kind == content.PartQuiz, Retry: partURL(l, p)}
	var answers []string
	if f.Quiz {
		_, exs := cardViews(p)
		for i, e := range exs {
			raw := serverRaw(e, formRaw(r, e, i))
			answers = append(answers, raw)
			if ok, _ := content.CheckExercise(e, raw); ok {
				f.Correct++
			}
		}
		f.Total = len(exs)
	}
	rw, passed, err := s.d.Game.FinishPart(ctx, u.ID, l, p.ID, answers)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	f.R, f.Passed = rw, passed
	if err := s.fillFinish(ctx, u.ID, f); err != nil {
		s.fail(w, r, err)
		return
	}
	switch n := nextInLesson(l, p.ID); {
	case n != nil:
		f.Next, f.NextText = partURL(l, n), n.Title
	case rw.Next != nil && rw.Next.Lesson != nil && rw.Next.Part != nil:
		f.Next, f.NextText = partURL(rw.Next.Lesson, rw.Next.Part), rw.Next.Lesson.Title
	default:
		f.Next = "/"
	}
	f.Lab = f.Quiz && passed && l.Lab != nil
	s.finishOut(w, r, f)
}

func (s *Server) fillFinish(ctx context.Context, userID int64, f *finishView) error {
	pr, err := s.d.Game.Prefs(ctx, userID)
	if err != nil {
		return err
	}
	f.Goal = pr.DailyXP
	f.GoalPct = pct(f.R.XPToday, f.Goal)
	return nil
}

func (s *Server) finishOut(w http.ResponseWriter, r *http.Request, f *finishView) {
	if strings.Contains(r.Header.Get("Accept"), "application/json") {
		b, err := s.fragmentBytes("finish", f)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		writeJSON(w, map[string]any{"passed": f.Passed, "html": string(b)})
		return
	}
	v := s.newView(r, "Done", f)
	v.Shell = shellFocus
	s.render(w, r, http.StatusOK, "finished", v)
}

// ---- review session ----

// reviewSize is how many due mistakes one session shows.
const reviewSize = 10

type reviewEmpty struct {
	Next *game.Next
}

func (s *Server) reviewSession(w http.ResponseWriter, r *http.Request) {
	// The owner's queue lived here before; its links carry ?status=.
	if st := r.URL.Query().Get("status"); st != "" {
		http.Redirect(w, r, "/review-queue?"+r.URL.RawQuery, http.StatusMovedPermanently)
		return
	}
	u := auth.UserFrom(r.Context())
	ids, err := s.d.Game.DueReviews(r.Context(), u.ID, reviewSize)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	d := &playerData{Mode: "review", Heading: "Review your mistakes", Kind: "review", CheckURL: "/exercise", DoneURL: "/review/finish", Close: "/"}
	n := 0
	for _, id := range ids {
		e, l := s.libFor(r).Exercise(id)
		if e == nil { // the lesson changed since
			continue
		}
		c := &content.Card{Kind: content.CardExercise, Exercise: e}
		if l != nil {
			c.Title = l.Title
		}
		d.Cards = append(d.Cards, cardView{N: n + 1, Card: c, Kind: content.CardExercise, Title: c.Title, Ex: newExView(e, n)})
		n++
	}
	if n == 0 {
		sum, err := s.d.Game.Summary(r.Context(), u.ID)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		s.render(w, r, http.StatusOK, "review_empty", s.newView(r, "Review", &reviewEmpty{Next: sum.Next}))
		return
	}
	v := s.newView(r, "Review", d)
	v.Shell = shellFocus
	s.render(w, r, http.StatusOK, "player", v)
}

func (s *Server) reviewFinish(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r.Context())
	rw, err := s.d.Game.FinishReview(r.Context(), u.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	f := &finishView{Mode: "review", R: rw, Passed: true, Next: "/"}
	if err := s.fillFinish(r.Context(), u.ID, f); err != nil {
		s.fail(w, r, err)
		return
	}
	if rw.Next != nil && rw.Next.Lesson != nil && rw.Next.Part != nil {
		f.Next, f.NextText = partURL(rw.Next.Lesson, rw.Next.Part), rw.Next.Lesson.Title
	}
	s.finishOut(w, r, f)
}

// ---- /try: the first part, no account ----

// firstLesson is the first lesson a newcomer meets: the first available track
// of the first path, or simply the first lesson of the library.
func (s *Server) firstLesson() *content.Lesson {
	lib := s.lib()
	for _, p := range lib.Paths {
		for _, sec := range p.Sections {
			for _, t := range sec.Tracks {
				if len(t.Lessons) > 0 && len(t.Lessons[0].Parts) > 0 {
					return t.Lessons[0]
				}
			}
		}
	}
	for _, t := range lib.Tracks {
		if len(t.Lessons) > 0 && len(t.Lessons[0].Parts) > 0 {
			return t.Lessons[0]
		}
	}
	return nil
}

func (s *Server) tryPage(w http.ResponseWriter, r *http.Request) {
	l := s.firstLesson()
	if auth.UserFrom(r.Context()) != nil || l == nil {
		seeOther(w, r, "/")
		return
	}
	p := &l.Parts[0]
	d := &playerData{Mode: "try", Heading: p.Title, Sub: l.Title, Kind: p.Kind, Lesson: l, Part: p, CheckURL: "/try/exercise", Close: "/", PlaceKey: "try:" + l.ID}
	d.Cards, _ = cardViews(p)
	v := s.newView(r, "Try the first part", d)
	v.Shell = shellFocus
	s.render(w, r, http.StatusOK, "player", v)
}

// tryExercise checks an answer for a visitor. Only the first lesson's
// exercises can be asked for, and nothing is stored.
func (s *Server) tryExercise(w http.ResponseWriter, r *http.Request) {
	first := s.firstLesson()
	allow := func(e *content.Exercise) bool {
		_, l := s.lib().Exercise(e.ID)
		return first != nil && l != nil && l.ID == first.ID
	}
	s.answer(w, r, allow, func(_ context.Context, e *content.Exercise, raw string) (checked, error) {
		ok, want := content.CheckExercise(e, raw)
		return checked{OK: ok, Want: want, Explain: e.Explain}, nil
	})
}

// sampleExercise is the real exercise shown on the landing page.
func (s *Server) sampleExercise() *exView {
	l := s.firstLesson()
	if l == nil {
		return nil
	}
	// The visitor has read nothing yet, so the questions about the big picture and the quiz basics
	// come before the ones that belong to a later part.
	var first *content.Exercise
	for _, kind := range []string{"see", "quiz", "learn"} {
		for i := range l.Parts {
			if l.Parts[i].Kind != kind {
				continue
			}
			for j := range l.Parts[i].Cards {
				e := l.Parts[i].Cards[j].Exercise
				if e == nil {
					continue
				}
				if e.Type == "mcq" && len(e.Q) < 160 {
					return newExView(e, 0)
				}
				if first == nil {
					first = e
				}
			}
		}
	}
	if first == nil {
		return nil
	}
	return newExView(first, 0)
}

// quizPassPercent is shown wherever a quiz explains its pass mark.
const quizPassPercent = int(learn.PassScore * 100)
