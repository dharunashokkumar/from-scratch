package learn

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// State is the learner snapshot shared by the MCP tool my_state and the REST
// endpoint GET /api/state. The first three fields are the harness contract
// (docs/requests/harness.md): now, skills, pending_proposals.
type State struct {
	Now              StateNow              `json:"now"`
	Skills           map[string]SkillState `json:"skills" jsonschema:"skill id -> effective level (DESIGN.md 2.2 rules), last update date and evidence count"`
	PendingProposals int                   `json:"pending_proposals" jsonschema:"the learner's proposals still open in the review queue"`

	User          StateUser       `json:"user"`
	Tracks        []TrackProgress `json:"tracks"`
	NextLessons   []NextLesson    `json:"next_lessons" jsonschema:"first not-completed lesson of each track whose prerequisites are completed"`
	RecentResults []RecentResult  `json:"recent_results" jsonschema:"last 5 results (record_result, website quizzes, lab runs), newest first"`
	OpenJobs      int             `json:"open_jobs" jsonschema:"queued or running website jobs for the learner's local agent"`
	GeneratedAt   string          `json:"generated_at"`
}

// StateNow mirrors learner/now.md. The server keeps no goal or deadline yet,
// so those are "-" (now.md's "none"); track and lesson come from the most
// recently touched unfinished lesson, else the first next lesson.
type StateNow struct {
	Track    string `json:"track"`
	Lesson   string `json:"lesson"`
	Goal     string `json:"goal"`
	Deadline string `json:"deadline"`
}

type SkillState struct {
	Level         int           `json:"level" jsonschema:"0 unseen, 1 seen, 2 can explain, 3 can implement, 4 interview-ready"`
	Updated       string        `json:"updated" jsonschema:"YYYY-MM-DD (UTC) of the newest evidence"`
	EvidenceCount int           `json:"evidence_count"`
	LevelName     string        `json:"level_name"`
	Track         string        `json:"track,omitempty"`
	UpdatedAt     string        `json:"updated_at,omitempty" jsonschema:"RFC 3339"`
	Last          *EvidenceItem `json:"last,omitempty"`
}

type EvidenceItem struct {
	At   string `json:"at"`
	Kind string `json:"kind" jsonschema:"view, quiz, lab, teach-check, mock, drill, ..."`
	Ref  string `json:"ref,omitempty"`
	Note string `json:"note,omitempty" jsonschema:"starts with L<from>-><to> pass|fail"`
}

type StateUser struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type TrackProgress struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Completed int    `json:"completed"`
	Started   int    `json:"started"`
	Total     int    `json:"total"`
}

type NextLesson struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Track   string `json:"track"`
	Level   int    `json:"level"`
	Minutes int    `json:"minutes"`
	Status  string `json:"status" jsonschema:"not-started or started"`
}

type RecentResult struct {
	At     string `json:"at"`
	Source string `json:"source" jsonschema:"record_result, quiz (website) or lab (website/CLI run)"`
	Kind   string `json:"kind"`
	Ref    string `json:"ref"`
	Score  int    `json:"score" jsonschema:"0-100"`
}

const recentN = 5

func ts(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// LevelName is the name of a skill level (0-4).
func LevelName(l int) string {
	if l >= 0 && l < len(store.SkillLevelNames) {
		return store.SkillLevelNames[l]
	}
	return "unknown"
}

// State builds the learner snapshot. lib may be nil (tracks, next lessons and
// skill tracks are then empty).
func (s *Service) State(ctx context.Context, userID int64, lib *content.Library) (State, error) {
	out := State{
		Now:           StateNow{Track: "-", Lesson: "-", Goal: "-", Deadline: "-"},
		Skills:        map[string]SkillState{},
		Tracks:        []TrackProgress{},
		NextLessons:   []NextLesson{},
		RecentResults: []RecentResult{},
		GeneratedAt:   ts(s.now()),
	}
	st := s.Store

	u, err := st.UserByID(ctx, userID)
	if err != nil {
		return out, err
	}
	out.User = StateUser{ID: u.ID, Name: u.Name, Email: u.Email, Role: string(u.Role)}

	skills, err := st.ListSkills(ctx, userID)
	if err != nil {
		return out, err
	}
	skillTrack := map[string]string{}
	if lib != nil {
		ids := make([]string, 0, len(lib.Lessons))
		for id := range lib.Lessons {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			l := lib.Lessons[id]
			for _, sk := range l.Skills {
				if _, ok := skillTrack[sk]; !ok {
					skillTrack[sk] = l.Track
				}
			}
		}
	}
	for _, sk := range skills {
		h := historyOf(&sk)
		ss := SkillState{Level: h.level, LevelName: LevelName(h.level), EvidenceCount: h.count, Track: skillTrack[sk.SkillID], UpdatedAt: ts(h.updated)}
		if !h.updated.IsZero() {
			ss.Updated = h.updated.UTC().Format("2006-01-02")
		}
		if n := len(sk.Evidence); n > 0 {
			e := sk.Evidence[n-1]
			ss.Last = &EvidenceItem{At: ts(e.At), Kind: e.Source, Ref: e.Ref, Note: e.Note}
		}
		out.Skills[sk.SkillID] = ss
	}

	progress, err := st.ListProgress(ctx, userID)
	if err != nil {
		return out, err
	}
	status := map[string]store.ProgressStatus{}
	for _, p := range progress {
		if status[p.LessonID] != store.ProgressCompleted {
			status[p.LessonID] = p.Status
		}
	}
	if lib != nil {
		for _, tr := range lib.Tracks {
			tp := TrackProgress{ID: tr.ID, Title: tr.Title}
			for _, l := range TrackLessons(lib, tr) {
				tp.Total++
				switch status[l.ID] {
				case store.ProgressCompleted:
					tp.Completed++
				case store.ProgressStarted:
					tp.Started++
				}
			}
			if l := firstOpen(lib, tr, status); l != nil && prereqsDone(lib, l, status) {
				s := "not-started"
				if status[l.ID] == store.ProgressStarted {
					s = "started"
				}
				out.NextLessons = append(out.NextLessons, NextLesson{ID: l.ID, Title: l.Title, Track: tr.ID, Level: l.Level, Minutes: l.Minutes, Status: s})
			}
			out.Tracks = append(out.Tracks, tp)
		}
	}
	out.Now.Track, out.Now.Lesson = current(lib, progress, out.NextLessons)

	if err := s.recent(ctx, userID, &out); err != nil {
		return out, err
	}

	jobs, err := st.ListJobs(ctx, userID, 200)
	if err != nil {
		return out, err
	}
	for _, j := range jobs {
		if j.Status == store.JobQueued || j.Status == store.JobRunning {
			out.OpenJobs++
		}
	}

	ps, err := st.ListProposals(ctx, store.ProposalOpen, 1000)
	if err != nil {
		return out, err
	}
	for _, p := range ps {
		if p.UserID == userID {
			out.PendingProposals++
		}
	}
	return out, nil
}

// current picks now.track/now.lesson: the most recently updated started
// lesson, else the first next lesson, else "-".
func current(lib *content.Library, progress []store.Progress, next []NextLesson) (string, string) {
	var best *store.Progress
	for i := range progress {
		p := &progress[i]
		if p.Status != store.ProgressStarted {
			continue
		}
		if best == nil || p.UpdatedAt.After(best.UpdatedAt) {
			best = p
		}
	}
	if best != nil {
		track := "-"
		if lib != nil {
			if l := lib.Lessons[best.LessonID]; l != nil && l.Track != "" {
				track = l.Track
			}
		}
		return track, best.LessonID
	}
	if len(next) > 0 {
		return next[0].Track, next[0].ID
	}
	return "-", "-"
}

func (s *Service) recent(ctx context.Context, userID int64, out *State) error {
	type item struct {
		at time.Time
		r  RecentResult
	}
	var items []item
	evs, err := s.Store.ListEvents(ctx, userID, "", 100)
	if err != nil {
		return err
	}
	n := 0
	for _, e := range evs {
		if e.Kind != store.EventResult || n >= recentN {
			continue
		}
		n++
		sc := 0
		if e.Score != nil {
			sc = int(*e.Score*100 + 0.5)
		}
		kind := e.Body
		if i := strings.IndexAny(kind, " :"); i >= 0 {
			kind = kind[:i]
		}
		if k, ok := NormalizeKind(kind); ok {
			kind = k
		}
		items = append(items, item{e.CreatedAt, RecentResult{At: ts(e.CreatedAt), Source: "record_result", Kind: kind, Ref: e.LessonID, Score: sc}})
	}
	qa, err := s.Store.ListQuizAttempts(ctx, userID, "", recentN)
	if err != nil {
		return err
	}
	for _, a := range qa {
		items = append(items, item{a.CreatedAt, RecentResult{At: ts(a.CreatedAt), Source: "quiz", Kind: KindQuiz, Ref: a.LessonID, Score: int(a.Score*100 + 0.5)}})
	}
	lr, err := s.Store.ListLabResults(ctx, userID, "", recentN)
	if err != nil {
		return err
	}
	for _, r := range lr {
		sc := 0
		if r.Passed {
			sc = 100
		} else if r.StepsTotal > 0 {
			sc = 100 * r.StepsPassed / r.StepsTotal
		}
		items = append(items, item{r.CreatedAt, RecentResult{At: ts(r.CreatedAt), Source: "lab", Kind: KindLab, Ref: r.LessonID, Score: sc}})
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].at.After(items[j].at) })
	for i := 0; i < len(items) && i < recentN; i++ {
		out.RecentResults = append(out.RecentResults, items[i].r)
	}
	return nil
}

// TrackLessons returns the track's lessons in order (Track.Lessons, or Order
// looked up in the library).
func TrackLessons(lib *content.Library, tr *content.Track) []*content.Lesson {
	if len(tr.Lessons) > 0 {
		return tr.Lessons
	}
	var ls []*content.Lesson
	for _, id := range tr.Order {
		if l := lib.Lessons[id]; l != nil {
			ls = append(ls, l)
		}
	}
	return ls
}

func firstOpen(lib *content.Library, tr *content.Track, status map[string]store.ProgressStatus) *content.Lesson {
	for _, l := range TrackLessons(lib, tr) {
		if status[l.ID] != store.ProgressCompleted {
			return l
		}
	}
	return nil
}

// prereqsDone: every prerequisite lesson that exists in the library is completed.
func prereqsDone(lib *content.Library, l *content.Lesson, status map[string]store.ProgressStatus) bool {
	for _, p := range l.Prerequisites {
		if _, ok := lib.Lessons[p]; !ok {
			continue
		}
		if status[p] != store.ProgressCompleted {
			return false
		}
	}
	return true
}
