package web

import (
	"context"
	"net/http"
	"strconv"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// ---- shared progress helpers ----

type progressMap map[string]store.Progress

func (s *Server) progressOf(ctx context.Context, u *store.User) (progressMap, error) {
	m := progressMap{}
	if u == nil {
		return m, nil
	}
	ps, err := s.d.Store.ListProgress(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	for _, p := range ps {
		m[p.LessonID] = p
	}
	return m, nil
}

func (m progressMap) status(id string) string {
	if p, ok := m[id]; ok {
		return string(p.Status)
	}
	return "not-started"
}

// missingPrereqs lists prerequisite lessons not yet completed.
func (s *Server) missingPrereqs(r *http.Request, l *content.Lesson, pm progressMap) []*content.Lesson {
	var out []*content.Lesson
	for _, id := range l.Prerequisites {
		if pm.status(id) == string(store.ProgressCompleted) {
			continue
		}
		if pl := s.lesson(r, id); pl != nil {
			out = append(out, pl)
		} else {
			out = append(out, &content.Lesson{ID: id, Title: id})
		}
	}
	return out
}

// ---- lesson ----

type lessonData struct {
	L           *content.Lesson
	Track       *content.Track
	Status      string
	Missing     []*content.Lesson
	Prev, Next  *content.Lesson
	N, Of       int // position in the track (1-based) and track length
	LabResults  []store.LabResult
	Quiz        *quizForm
	AgentOnline bool
	LabCmd      string
	CSRF        string
	// PracticeRunning: a timed practice set of this lesson is running, so
	// the tutor panel is replaced by a note (No-AI mode).
	PracticeRunning bool
}

// lessonFull is the whole lesson on one page: every section, the ask panel,
// the quiz. The bite-size overview is lessonPage (map.go).
func (s *Server) lessonFull(w http.ResponseWriter, r *http.Request) {
	l := s.lesson(r, r.PathValue("id"))
	if l == nil {
		s.notFound(w, r)
		return
	}
	u := auth.UserFrom(r.Context())
	ctx := r.Context()
	if err := s.d.Learn.Viewed(ctx, u.ID, l); err != nil {
		s.log.Warn("record view", "lesson", l.ID, "err", err)
	}
	pm, err := s.progressOf(ctx, u)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	v := s.newView(r, l.Title, nil)
	d := &lessonData{L: l, Track: s.track(r, l.Track), Status: pm.status(l.ID), Missing: s.missingPrereqs(r, l, pm),
		AgentOnline: s.d.Jobs.AgentOnline(u.ID), LabCmd: "fromscratch lab " + l.ID, CSRF: v.CSRF}
	if d.Track != nil {
		for i, tl := range d.Track.Lessons {
			if tl.ID != l.ID {
				continue
			}
			d.N, d.Of = i+1, len(d.Track.Lessons)
			if i > 0 {
				d.Prev = d.Track.Lessons[i-1]
			}
			if i+1 < len(d.Track.Lessons) {
				d.Next = d.Track.Lessons[i+1]
			}
		}
	}
	if _, err := s.settlePractice(ctx, u, l); err != nil {
		s.fail(w, r, err)
		return
	}
	d.PracticeRunning = s.practiceRunning(r, u, l)
	if l.Lab != nil {
		if d.LabResults, err = s.d.Store.ListLabResults(ctx, u.ID, l.ID, 3); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	if l.Quiz != nil {
		d.Quiz = newQuizForm(l, v.CSRF)
	}
	v.D, v.Wide = d, true
	s.render(w, r, http.StatusOK, "lesson_full", v)
}

// ---- lab ----

type labData struct {
	L       *content.Lesson
	Lab     *content.Lab
	Cmd     string
	Results []store.LabResult
	Running bool // a timed practice set is running: hints stay hidden
	Links   *labLinks
}

func (s *Server) labPage(w http.ResponseWriter, r *http.Request) {
	l := s.lesson(r, r.PathValue("id"))
	if l == nil || l.Lab == nil {
		s.notFound(w, r)
		return
	}
	u := auth.UserFrom(r.Context())
	if _, err := s.settlePractice(r.Context(), u, l); err != nil {
		s.fail(w, r, err)
		return
	}
	res, err := s.d.Store.ListLabResults(r.Context(), u.ID, l.ID, 10)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	d := &labData{L: l, Lab: l.Lab, Cmd: "fromscratch lab " + l.ID, Results: res, Running: s.practiceRunning(r, u, l), Links: newLabLinks(l)}
	s.render(w, r, http.StatusOK, "lab", s.newView(r, "Lab: "+l.Title, d))
}

// ---- changelog ----

func (s *Server) changelogPage(w http.ResponseWriter, r *http.Request) {
	es, err := s.d.Store.ListChangelog(r.Context(), 200)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "changelog", s.newView(r, "Changelog", es))
}

func itoa(n int) string { return strconv.Itoa(n) }
