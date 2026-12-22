package web

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/learn"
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
func (s *Server) missingPrereqs(l *content.Lesson, pm progressMap) []*content.Lesson {
	var out []*content.Lesson
	for _, id := range l.Prerequisites {
		if pm.status(id) == string(store.ProgressCompleted) {
			continue
		}
		if pl := s.lesson(id); pl != nil {
			out = append(out, pl)
		} else {
			out = append(out, &content.Lesson{ID: id, Title: id})
		}
	}
	return out
}

// ---- home ----

type trackCard struct {
	Track   *content.Track
	Total   int
	Done    int
	Started int
	Pct     int
	Next    *content.Lesson
	Steps   []trackStep // one per lesson, in track order (the dashboard path)
}

// trackStep is one lesson on a track's progress path.
type trackStep struct {
	L      *content.Lesson
	N      int
	Status string // not-started | started | completed
	IsNext bool
}

type resultRow struct {
	At       time.Time
	Lesson   *content.Lesson
	LessonID string
	Kind     string // quiz | lab
	Summary  string
	Passed   bool
}

type homeData struct {
	Tracks      []trackCard
	Lessons     int // lessons in the whole library
	Continue    *content.Lesson
	ContinueWhy string
	Skills      []store.Skill
	Results     []resultRow
	Jobs        []store.Job
	AgentOnline bool
	BaseURL     string
}

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r.Context())
	ctx := r.Context()
	pm, err := s.progressOf(ctx, u)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	d := &homeData{BaseURL: s.d.BaseURL}
	for _, t := range s.lib().Tracks {
		c := trackCard{Track: t, Total: len(t.Lessons)}
		d.Lessons += len(t.Lessons)
		for i, l := range t.Lessons {
			c.Steps = append(c.Steps, trackStep{L: l, N: i + 1, Status: pm.status(l.ID)})
			switch pm.status(l.ID) {
			case string(store.ProgressCompleted):
				c.Done++
			case string(store.ProgressStarted):
				c.Started++
				if c.Next == nil {
					c.Next = l
				}
			default:
				if c.Next == nil {
					c.Next = l
				}
			}
		}
		c.Pct = pct(c.Done, c.Total)
		for i := range c.Steps {
			c.Steps[i].IsNext = c.Next != nil && c.Steps[i].L.ID == c.Next.ID
		}
		d.Tracks = append(d.Tracks, c)
	}
	if u == nil {
		v := s.newView(r, "", d)
		v.Wide = true
		s.render(w, r, http.StatusOK, "landing", v)
		return
	}

	// Continue: the most recently touched unfinished lesson, else the first
	// lesson not completed.
	var latest *store.Progress
	for _, p := range pm {
		if p.Status != store.ProgressStarted || s.lesson(p.LessonID) == nil {
			continue
		}
		if latest == nil || p.UpdatedAt.After(latest.UpdatedAt) {
			p := p
			latest = &p
		}
	}
	if latest != nil {
		d.Continue, d.ContinueWhy = s.lesson(latest.LessonID), "You opened this "+timeago(s.now(), latest.UpdatedAt)+"."
	} else {
		for _, c := range d.Tracks {
			if c.Next != nil {
				d.Continue, d.ContinueWhy = c.Next, "Next up in "+c.Track.Title+"."
				break
			}
		}
	}

	if d.Skills, err = s.d.Store.ListSkills(ctx, u.ID); err != nil {
		s.fail(w, r, err)
		return
	}
	// Show the level the learning rules compute (it can drop after a failed recheck).
	for i := range d.Skills {
		d.Skills[i].Level = learn.EffectiveLevel(d.Skills[i])
	}
	sort.SliceStable(d.Skills, func(i, j int) bool {
		if d.Skills[i].Level != d.Skills[j].Level {
			return d.Skills[i].Level > d.Skills[j].Level
		}
		return d.Skills[i].SkillID < d.Skills[j].SkillID
	})

	qs, err := s.d.Store.ListQuizAttempts(ctx, u.ID, "", 6)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	for _, q := range qs {
		d.Results = append(d.Results, resultRow{At: q.CreatedAt, Lesson: s.lesson(q.LessonID), LessonID: q.LessonID, Kind: "quiz",
			Summary: itoa(q.Correct) + "/" + itoa(q.Total) + " correct", Passed: q.Score >= 0.8})
	}
	labs, err := s.d.Store.ListLabResults(ctx, u.ID, "", 6)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	for _, l := range labs {
		sum := itoa(l.StepsPassed) + "/" + itoa(l.StepsTotal) + " steps"
		d.Results = append(d.Results, resultRow{At: l.CreatedAt, Lesson: s.lesson(l.LessonID), LessonID: l.LessonID, Kind: "lab", Summary: sum, Passed: l.Passed})
	}
	sort.SliceStable(d.Results, func(i, j int) bool { return d.Results[i].At.After(d.Results[j].At) })
	if len(d.Results) > 8 {
		d.Results = d.Results[:8]
	}
	if d.Jobs, err = s.d.Store.ListJobs(ctx, u.ID, 5); err != nil {
		s.fail(w, r, err)
		return
	}
	d.AgentOnline = s.d.Jobs.AgentOnline(u.ID)
	v := s.newView(r, "Dashboard", d)
	v.Wide = true
	s.render(w, r, http.StatusOK, "home", v)
}

// ---- track map ----

type lessonRow struct {
	N       int
	L       *content.Lesson
	Status  string
	Missing []*content.Lesson
	HasLab  bool
	HasQuiz bool
}

type trackData struct {
	Track  *content.Track
	Rows   []lessonRow
	Done   int
	Pct    int
	Signed bool
}

func (s *Server) trackPage(w http.ResponseWriter, r *http.Request) {
	t := s.track(r.PathValue("track"))
	if t == nil {
		s.notFound(w, r)
		return
	}
	u := auth.UserFrom(r.Context())
	pm, err := s.progressOf(r.Context(), u)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	d := &trackData{Track: t, Signed: u != nil}
	for i, l := range t.Lessons {
		row := lessonRow{N: i + 1, L: l, Status: pm.status(l.ID), HasLab: l.Lab != nil, HasQuiz: l.Quiz != nil}
		if u != nil {
			row.Missing = s.missingPrereqs(l, pm)
		}
		if row.Status == string(store.ProgressCompleted) {
			d.Done++
		}
		d.Rows = append(d.Rows, row)
	}
	d.Pct = pct(d.Done, len(t.Lessons))
	v := s.newView(r, t.Title, d)
	v.Wide = true
	s.render(w, r, http.StatusOK, "track", v)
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

func (s *Server) lessonPage(w http.ResponseWriter, r *http.Request) {
	l := s.lesson(r.PathValue("id"))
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
	d := &lessonData{L: l, Track: s.track(l.Track), Status: pm.status(l.ID), Missing: s.missingPrereqs(l, pm),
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
	s.render(w, r, http.StatusOK, "lesson", v)
}

// ---- lab ----

type labData struct {
	L       *content.Lesson
	Lab     *content.Lab
	Cmd     string
	Results []store.LabResult
	Running bool // a timed practice set is running: hints stay hidden
}

func (s *Server) labPage(w http.ResponseWriter, r *http.Request) {
	l := s.lesson(r.PathValue("id"))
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
	d := &labData{L: l, Lab: l.Lab, Cmd: "fromscratch lab " + l.ID, Results: res, Running: s.practiceRunning(r, u, l)}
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
