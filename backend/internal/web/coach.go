package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/coach"
	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/jobs"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

type planItemView struct {
	L     *content.Lesson
	Why   string
	Done  bool
	Now   bool
	Start string // URL of the lesson's next part
}

type ownView struct {
	store.OwnLesson
	URL string // "" until it can be opened
}

type planData struct {
	P       *store.Plan
	Items   []planItemView
	Done    int
	Own     []ownView
	Ask     *store.Turn  // the open question, nil while Claude works
	Before  []store.Turn // the talk before it
	Nth     int          // number of the open or coming question
	Of      int
	Waiting bool // a job of the plan is queued or running
	Writing bool // a lesson is being written
	Asking  bool
	Paused  bool // a stopped interview can go on
	Answers int  // given in the open or stopped interview
	Online  bool // the learner's agent is connected
	Claude  bool // this learner uses Claude Code here
	State   string
	Poll    bool
	Error   string
	Topic   string
	CSRF    string
}

func (s *Server) planData(r *http.Request) (*planData, error) {
	ctx, u := r.Context(), auth.UserFrom(r.Context())
	if err := s.d.Coach.Settle(ctx, u.ID); err != nil {
		return nil, err
	}
	p, err := s.d.Store.GetPlan(ctx, u.ID)
	if errors.Is(err, store.ErrNotFound) {
		p, err = &store.Plan{}, nil
	}
	if err != nil {
		return nil, err
	}
	own, err := s.d.Store.ListOwnLessons(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	sum, err := s.d.Game.Summary(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	d := &planData{P: p, Of: coach.MaxAnswers, Waiting: p.JobID != 0, Asking: p.Status == store.PlanAsking, Paused: coach.Paused(p),
		Online: s.d.Jobs.AgentOnline(u.ID), CSRF: s.d.Auth.CSRFToken(r)}
	d.Claude = d.Online || p.MadeBy == store.PlanByClaude || d.Asking || d.Paused || len(own) > 0

	lib := s.libFor(r)
	for _, it := range p.Items {
		l := lib.Lessons[it.LessonID]
		if l == nil {
			continue
		}
		v := planItemView{L: l, Why: it.Why, Done: sum.UnitsDone[l.ID], Start: "/lessons/" + l.ID}
		if v.Done {
			d.Done++
		} else if sum.Next != nil && sum.Next.Lesson != nil && sum.Next.Lesson.ID == l.ID {
			v.Now, v.Start = true, partURL(l, sum.Next.Part)
		}
		d.Items = append(d.Items, v)
	}
	state := fmt.Sprintf("%d.%v", p.Version, d.Online)
	for _, o := range slices.Backward(own) {
		v := ownView{OwnLesson: o}
		if id := coach.OwnID(o.ID); lib.Lessons[id] != nil {
			v.URL = "/lessons/" + id
		}
		d.Writing = d.Writing || o.Status == store.OwnWriting
		d.Own = append(d.Own, v)
		state += fmt.Sprintf(".%d%s", o.ID, o.Status)
	}
	d.State = state
	for i, t := range p.Talk {
		if t.Who != "coach" {
			d.Nth++
		} else if i == len(p.Talk)-1 && !d.Waiting {
			d.Ask = &p.Talk[i]
			break
		}
		d.Before = append(d.Before, t)
	}
	d.Answers, d.Nth = d.Nth, min(d.Nth+1, d.Of)
	// Who uses Claude waits for the agent too, so the page wakes up when it connects.
	usesClaude := p.Status == store.PlanAsking || p.MadeBy == store.PlanByClaude
	d.Poll = d.Waiting || d.Writing || (usesClaude && !d.Online)
	return d, nil
}

func (s *Server) showPlan(w http.ResponseWriter, r *http.Request, status int, msg string) {
	d, err := s.planData(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	d.Error, d.Topic = msg, r.PostFormValue("topic")
	s.render(w, r, status, "plan", s.newView(r, "Your plan", d))
}

func (s *Server) planPage(w http.ResponseWriter, r *http.Request) {
	s.showPlan(w, r, http.StatusOK, "")
}

// planLive answers the page's polling: nothing while nothing changed, else
// the new page, from which htmx takes the plan.
func (s *Server) planLive(w http.ResponseWriter, r *http.Request) {
	d, err := s.planData(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if r.URL.Query().Get("was") == d.State {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	s.render(w, r, http.StatusOK, "plan", s.newView(r, "Your plan", d))
}

// planDo runs one action and goes back to the plan.
func (s *Server) planDo(w http.ResponseWriter, r *http.Request, fn func(ctx context.Context, userID int64) error) {
	if err := r.ParseForm(); err != nil {
		s.badRequest(w, r, "Could not read the form.")
		return
	}
	err := fn(r.Context(), auth.UserFrom(r.Context()).ID)
	var say *coach.Refused
	switch {
	case err == nil:
		seeOther(w, r, "/plan")
	case errors.As(err, &say):
		s.showPlan(w, r, http.StatusConflict, say.Msg)
	case errors.Is(err, jobs.ErrQueueFull):
		s.showPlan(w, r, http.StatusConflict, "Too many things are waiting for your Claude Code already. Start fromscratch agent and let it finish them.")
	case errors.Is(err, store.ErrNotFound):
		s.notFound(w, r)
	default:
		s.fail(w, r, err)
	}
}

func (s *Server) planInterview(w http.ResponseWriter, r *http.Request) {
	s.planDo(w, r, func(ctx context.Context, id int64) error {
		return s.d.Coach.StartInterview(ctx, id, r.PostFormValue("auto") == "1")
	})
}

func (s *Server) planAnswer(w http.ResponseWriter, r *http.Request) {
	s.planDo(w, r, func(ctx context.Context, id int64) error {
		text := r.PostFormValue("choice")
		if text == "" {
			text = r.PostFormValue("text")
		}
		return s.d.Coach.Answer(ctx, id, text)
	})
}

func (s *Server) planAgain(w http.ResponseWriter, r *http.Request) { s.planDo(w, r, s.d.Coach.Again) }

func (s *Server) planStop(w http.ResponseWriter, r *http.Request) {
	s.planDo(w, r, s.d.Coach.StopInterview)
}

func (s *Server) planContinue(w http.ResponseWriter, r *http.Request) {
	s.planDo(w, r, s.d.Coach.ContinueInterview)
}

func (s *Server) planLook(w http.ResponseWriter, r *http.Request) { s.planDo(w, r, s.d.Coach.Look) }

func (s *Server) planAuto(w http.ResponseWriter, r *http.Request) {
	s.planDo(w, r, func(ctx context.Context, id int64) error {
		return s.d.Coach.SetAuto(ctx, id, r.PostFormValue("auto") == "1")
	})
}

func (s *Server) planLesson(w http.ResponseWriter, r *http.Request) {
	s.planDo(w, r, func(ctx context.Context, id int64) error {
		return s.d.Coach.Ask(ctx, id, r.PostFormValue("topic"), "")
	})
}

func (s *Server) planLessonDelete(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		s.notFound(w, r)
		return
	}
	s.planDo(w, r, func(ctx context.Context, id int64) error { return s.d.Coach.Delete(ctx, id, n) })
}

// ---- the general interview ----

type questionsData struct {
	Tracks []*content.Track
	G      coach.General
	Checks []checkView // second page: does the learner know what they say?
	CSRF   string
}

type checkView struct {
	Name  string
	Track string
	Q     string
	Opts  []string
}

func (s *Server) planQuestions(w http.ResponseWriter, r *http.Request) {
	ts, err := s.d.Coach.Tracks(r.Context(), auth.UserFrom(r.Context()).ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	v := s.newView(r, "A few questions", nil)
	v.D = &questionsData{Tracks: ts, CSRF: v.CSRF}
	s.render(w, r, http.StatusOK, "plan_questions", v)
}

func readGeneral(f url.Values) coach.General {
	g := coach.General{When: f.Get("when"), Known: f["known"], Worry: f.Get("worry")}
	if len(g.Known) > 50 {
		g.Known = g.Known[:50]
	}
	return g
}

// planQuestionsPost takes the answers. When the learner says they know some
// tracks, a short check of those comes first.
func (s *Server) planQuestionsPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		s.badRequest(w, r, "Could not read the form.")
		return
	}
	g := readGeneral(r.PostForm)
	checks := s.d.Coach.Checks(g.Known)
	if len(checks) > 0 && r.PostFormValue("checked") != "1" {
		v := s.newView(r, "A quick check", nil)
		d := &questionsData{G: g, CSRF: v.CSRF}
		for i, c := range checks {
			d.Checks = append(d.Checks, checkView{Name: "c" + strconv.Itoa(i), Track: c.Track.Title, Q: c.E.Q, Opts: c.E.Options})
		}
		v.D = d
		s.render(w, r, http.StatusOK, "plan_questions", v)
		return
	}
	right := make([]bool, len(checks))
	for i, c := range checks {
		right[i], _ = content.CheckExercise(c.E, r.PostFormValue("c"+strconv.Itoa(i)))
	}
	s.planDo(w, r, func(ctx context.Context, id int64) error { return s.d.Coach.SaveGeneral(ctx, id, g, right) })
}
