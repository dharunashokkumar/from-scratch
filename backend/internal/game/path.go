package game

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/learn"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// unit is one lesson on the learner's path.
type unit struct {
	track  *content.Track
	lesson *content.Lesson
}

// pathUnits lists the lessons of a path in order, each once. An unknown path
// falls back to the first one, a library without paths to all its tracks.
func pathUnits(lib *content.Library, pathID string) []unit {
	p := lib.Path(pathID)
	if p == nil && len(lib.Paths) > 0 {
		p = lib.Paths[0]
	}
	tracks := lib.Tracks
	if p != nil {
		tracks = nil
		for _, sec := range p.Sections {
			if len(sec.Tracks) > 0 {
				tracks = append(tracks, sec.Tracks...)
				continue
			}
			for _, id := range sec.TrackIDs {
				for _, t := range lib.Tracks {
					if t.ID == id {
						tracks = append(tracks, t)
					}
				}
			}
		}
	}
	var out []unit
	seen := map[string]bool{}
	for _, t := range tracks {
		if t == nil {
			continue
		}
		for _, l := range learn.TrackLessons(lib, t) {
			if !seen[l.ID] {
				seen[l.ID] = true
				out = append(out, unit{t, l})
			}
		}
	}
	return out
}

// firstOpen is the first required part that is not done, or nil.
func firstOpen(l *content.Lesson, done map[string]bool) *content.Part {
	for i := range l.Parts {
		if p := &l.Parts[i]; !p.Optional && !done[p.ID] {
			return p
		}
	}
	return nil
}

// requiredDone: the lesson has required parts and all of them are done.
func requiredDone(l *content.Lesson, done map[string]bool) bool {
	n := 0
	for i := range l.Parts {
		if !l.Parts[i].Optional {
			n++
		}
	}
	return n > 0 && firstOpen(l, done) == nil
}

// next picks the one thing to do now. An unfinished unit of the path where the
// learner already finished a part comes first (the newest one), then the first
// unfinished unit in path order. Only opening a lesson page does not count as
// starting it. nil when every unit of the path is finished.
func (st *state) next() *Next {
	open := map[string]*Next{}
	var first *Next
	for _, u := range st.path {
		if st.units[u.lesson.ID] {
			continue
		}
		p := firstOpen(u.lesson, st.done[u.lesson.ID])
		if p == nil {
			continue // no parts at all
		}
		n := &Next{Lesson: u.lesson, Part: p, Track: u.track}
		open[u.lesson.ID] = n
		if first == nil {
			first = n
		}
	}
	for i := len(st.parts) - 1; i >= 0; i-- { // newest first
		d := st.parts[i]
		l := st.lib.Lessons[d.LessonID]
		if n := open[d.LessonID]; n != nil && l != nil {
			if p := l.Part(d.PartID); p != nil && !p.Optional {
				return n
			}
		}
	}
	return first
}

// pathDone: the path has units and every one is finished.
func (st *state) pathDone() bool {
	for _, u := range st.path {
		if !st.units[u.lesson.ID] {
			return false
		}
	}
	return len(st.path) > 0
}

// Weak is a lesson whose newest check failed: the one to open again.
type Weak struct {
	LessonID string    `json:"lesson_id"`
	Title    string    `json:"title"`
	Skills   []string  `json:"skills"`
	Score    int       `json:"score" jsonschema:"0-100, the newest quiz or teach-back"`
	At       time.Time `json:"at"`
}

// maxWeak is how many weak lessons are reported.
const maxWeak = 5

// weak finds lessons whose newest quiz (website or tutor) or teach-back is
// below the pass mark, newest first.
func (s *Service) weak(ctx context.Context, userID int64, lib *content.Library) ([]Weak, error) {
	last := map[string]Weak{}
	see := func(lessonID string, score float64, at time.Time) {
		l := lib.Lessons[lessonID]
		if l == nil {
			return
		}
		if w, ok := last[lessonID]; ok && !at.After(w.At) {
			return
		}
		last[lessonID] = Weak{LessonID: lessonID, Title: l.Title, Skills: append([]string{}, l.Skills...), Score: int(score*100 + 0.5), At: at}
	}
	qs, err := s.Store.ListQuizAttempts(ctx, userID, "", 200)
	if err != nil {
		return nil, fmt.Errorf("load quiz attempts: %w", err)
	}
	for _, q := range qs {
		see(q.LessonID, q.Score, q.CreatedAt)
	}
	evs, err := s.Store.ListEvents(ctx, userID, "", 200)
	if err != nil {
		return nil, fmt.Errorf("load results: %w", err)
	}
	for _, e := range evs {
		if e.Kind == store.EventResult && e.Score != nil &&
			(strings.HasPrefix(e.Body, learn.KindQuiz) || strings.HasPrefix(e.Body, learn.KindTeachCheck)) {
			see(e.LessonID, *e.Score, e.CreatedAt)
		}
	}
	out := []Weak{}
	for _, w := range last {
		if w.Score < learn.PassExplain {
			out = append(out, w)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].At.Equal(out[j].At) {
			return out[i].At.After(out[j].At)
		}
		return out[i].LessonID < out[j].LessonID
	})
	if len(out) > maxWeak {
		out = out[:maxWeak]
	}
	return out, nil
}

// Snapshot is the game part of the learner state for the AI tutor (my_state)
// and GET /api/state.
type Snapshot struct {
	Path       string    `json:"path" jsonschema:"the learner's goal: placement, backend or devops"`
	Streak     int       `json:"streak" jsonschema:"days in a row with XP"`
	XPToday    int       `json:"xp_today"`
	DailyGoal  int       `json:"daily_goal" jsonschema:"XP a day the learner chose"`
	DueReviews int       `json:"due_reviews" jsonschema:"exercises answered wrong earlier that are due again on the website"`
	WeakSkills []Weak    `json:"weak_skills" jsonschema:"lessons whose newest quiz or teach-back was below 70, newest first"`
	NextPart   *NextPart `json:"next_part,omitempty" jsonschema:"what to learn next; absent when the path is finished"`
}

// NextPart is Next as plain data.
type NextPart struct {
	LessonID    string `json:"lesson_id"`
	LessonTitle string `json:"lesson_title"`
	Track       string `json:"track"`
	Part        string `json:"part" jsonschema:"part id for record_result: see, learn-1, quiz, ..."`
	PartTitle   string `json:"part_title"`
	Minutes     int    `json:"minutes"`
}

func (s *Service) Snapshot(ctx context.Context, userID int64) (Snapshot, error) {
	st, err := s.load(ctx, userID)
	if err != nil {
		return Snapshot{}, err
	}
	out := Snapshot{Path: st.prefs.PathID, Streak: st.run.Streak, XPToday: st.run.xp[st.today], DailyGoal: st.prefs.DailyXP}
	due, err := s.dueIn(ctx, st.lib, userID, 0)
	if err != nil {
		return Snapshot{}, err
	}
	out.DueReviews = len(due)
	if out.WeakSkills, err = s.weak(ctx, userID, st.lib); err != nil {
		return Snapshot{}, err
	}
	if n := st.next(); n != nil {
		out.NextPart = &NextPart{LessonID: n.Lesson.ID, LessonTitle: n.Lesson.Title, Track: n.Track.ID,
			Part: n.Part.ID, PartTitle: n.Part.Title, Minutes: n.Part.Minutes}
	}
	return out, nil
}
