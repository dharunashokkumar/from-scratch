package practice

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
)

// Grace is how long after a deadline an answer is still taken (network and
// the auto-save at zero).
const Grace = 5 * time.Second

// PassFraction: an attempt passes at 70% of the maximum score.
const PassFraction = 0.7

// MaxAnswer caps one saved answer (bytes).
const MaxAnswer = 200

var (
	ErrNoAttempt     = errors.New("practice: no running attempt")
	ErrStale         = errors.New("practice: this page belongs to an older attempt")
	ErrOver          = errors.New("practice: time is up")
	ErrSectionLocked = errors.New("practice: this section is locked")
	ErrNotYet        = errors.New("practice: this section has not started")
	ErrBadQuestion   = errors.New("practice: no such question")
)

// Section is a timed block of questions [From, To] (1-based, inclusive).
type Section struct {
	Name    string
	From    int
	To      int
	Minutes int
}

// Plan is what an attempt needs from the lab, copied at start so a content
// reload does not change a running attempt.
type Plan struct {
	LessonID string
	LabID    string
	Salt     string
	N        int
	Limit    time.Duration
	Sections []Section // at least one; covers 1..N back to back
	Named    bool      // the lab names its sections (else one implicit section)
	Scoring  content.Scoring
	answers  [][]string // accepted fingerprints per step (index n-1)
}

// PlanFor builds the plan of a practice lab. The time limit is
// time_limit_minutes, else the sum of the section minutes, else one minute
// per question.
func PlanFor(lessonID string, lab *content.Lab) (*Plan, error) {
	if lab == nil || !lab.Practice {
		return nil, errors.New("practice: not a practice set")
	}
	p := &Plan{LessonID: lessonID, LabID: lab.ID, Salt: lab.PracticeSalt, N: len(lab.Steps), Scoring: lab.Scoring()}
	for _, st := range lab.Steps {
		p.answers = append(p.answers, slices.Clone(st.Answers16))
	}
	sum := 0
	for _, s := range lab.Sections {
		if len(s.Steps) != 2 {
			continue
		}
		p.Sections = append(p.Sections, Section{Name: s.Name, From: s.Steps[0], To: s.Steps[1], Minutes: s.Minutes})
		sum += s.Minutes
	}
	minutes := lab.TimeLimitMinutes
	if minutes <= 0 {
		minutes = sum
	}
	if minutes <= 0 {
		minutes = p.N
	}
	p.Limit = time.Duration(minutes) * time.Minute
	p.Named = len(p.Sections) > 0
	if !p.Named {
		p.Sections = []Section{{Name: "All questions", From: 1, To: p.N, Minutes: minutes}}
	}
	return p, nil
}

// SectionOf returns the index of the section holding step n.
func (p *Plan) SectionOf(n int) int {
	for i, s := range p.Sections {
		if n >= s.From && n <= s.To {
			return i
		}
	}
	return -1
}

// Answer is the learner's saved answer to one question.
type Answer struct {
	Raw        string
	FirstSaved time.Time
	LastSaved  time.Time
}

// Window is when one section is open.
type Window struct {
	Section
	Index int
	Start time.Time
	End   time.Time
	Early bool // the learner finished it before its time ran out
}

// Attempt is one timed run of a practice set. Values handed out by Store
// are copies; change an attempt only through Store.
type Attempt struct {
	ID          int64
	UserID      int64
	Plan        *Plan
	Started     time.Time
	Deadline    time.Time
	Answers     map[int]Answer // step n -> answer
	Submitted   bool
	SubmittedAt time.Time
	early       []time.Time // per section: when the learner finished it early
	saves       []saveEv
}

type saveEv struct {
	n  int
	at time.Time
}

// Windows lays the sections back to back from the start. A section ends
// when its minutes run out, when the learner finishes it early, or at the
// overall deadline, whichever is first.
func (a *Attempt) Windows() []Window {
	out := make([]Window, len(a.Plan.Sections))
	start := a.Started
	for i, s := range a.Plan.Sections {
		w := Window{Section: s, Index: i, Start: start, End: start.Add(time.Duration(s.Minutes) * time.Minute)}
		if e := a.early[i]; !e.IsZero() && e.Before(w.End) {
			w.End, w.Early = e, true
		}
		if w.Start.After(a.Deadline) {
			w.Start = a.Deadline
		}
		if w.End.After(a.Deadline) {
			w.End = a.Deadline
		}
		out[i] = w
		start = w.End
	}
	return out
}

// Current is the open section at now, or -1 when every section has ended.
func (a *Attempt) Current(now time.Time) int {
	for _, w := range a.Windows() {
		if now.Before(w.End) {
			return w.Index
		}
	}
	return -1
}

// Over reports whether the attempt can take no more answers at now.
func (a *Attempt) Over(now time.Time) bool {
	if a.Submitted {
		return true
	}
	if now.After(a.Deadline.Add(Grace)) {
		return true
	}
	ws := a.Windows()
	last := ws[len(ws)-1]
	if last.Early {
		return !now.Before(last.End)
	}
	return now.After(last.End.Add(Grace))
}

// accepts checks that step n can be answered at now.
func (a *Attempt) accepts(n int, now time.Time) error {
	if a.Submitted || a.Over(now) {
		return ErrOver
	}
	i := a.Plan.SectionOf(n)
	if i < 0 {
		return ErrBadQuestion
	}
	w := a.Windows()[i]
	if now.Before(w.Start) {
		return ErrNotYet
	}
	end := w.End
	if !w.Early {
		end = end.Add(Grace)
	}
	if now.After(end) || (w.Early && !now.Before(w.End)) {
		return ErrSectionLocked
	}
	return nil
}

func (a *Attempt) clone() *Attempt {
	c := *a
	c.Answers = make(map[int]Answer, len(a.Answers))
	for k, v := range a.Answers {
		c.Answers[k] = v
	}
	c.early = slices.Clone(a.early)
	c.saves = slices.Clone(a.saves)
	return &c
}

// ---- store ----

type key struct {
	user int64
	lab  string
}

// Store keeps attempts in memory, one (the latest) per learner and lab.
// v0: attempts are lost on restart; a finished attempt's result is also
// stored as a lab result (persistent), so progress is kept.
type Store struct {
	mu   sync.Mutex
	now  func() time.Time
	next int64
	m    map[key]*Attempt
}

// NewStore returns an empty store; now is the clock (time.Now if nil).
func NewStore(now func() time.Time) *Store {
	if now == nil {
		now = time.Now
	}
	return &Store{now: now, m: map[key]*Attempt{}}
}

// Get returns a copy of the latest attempt, or nil.
func (s *Store) Get(userID int64, labID string) *Attempt {
	s.mu.Lock()
	defer s.mu.Unlock()
	if a := s.m[key{userID, labID}]; a != nil {
		return a.clone()
	}
	return nil
}

// Start returns the running attempt, or starts a new one. created is true
// for a new attempt.
func (s *Store) Start(userID int64, p *Plan) (a *Attempt, created bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	k := key{userID, p.LabID}
	if cur := s.m[k]; cur != nil && !cur.Over(now) {
		return cur.clone(), false
	}
	s.next++
	a = &Attempt{ID: s.next, UserID: userID, Plan: p, Started: now, Deadline: now.Add(p.Limit),
		Answers: map[int]Answer{}, early: make([]time.Time, len(p.Sections))}
	s.m[k] = a
	return a.clone(), true
}

func (s *Store) running(userID int64, labID string, attemptID int64) (*Attempt, error) {
	a := s.m[key{userID, labID}]
	if a == nil {
		return nil, ErrNoAttempt
	}
	if attemptID != 0 && a.ID != attemptID {
		return nil, ErrStale
	}
	return a, nil
}

// Save stores (or, with a blank raw, clears) the answer to step n.
func (s *Store) Save(userID int64, labID string, attemptID int64, n int, raw string) (Answer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, err := s.running(userID, labID, attemptID)
	if err != nil {
		return Answer{}, err
	}
	now := s.now()
	if err := a.accepts(n, now); err != nil {
		return Answer{}, err
	}
	raw, _, _ = strings.Cut(raw, "\n")
	raw = strings.TrimSpace(raw)
	if len(raw) > MaxAnswer {
		raw = raw[:MaxAnswer]
	}
	if Blank(raw) {
		delete(a.Answers, n)
		return Answer{}, nil
	}
	old, had := a.Answers[n]
	ans := Answer{Raw: raw, FirstSaved: now, LastSaved: now}
	if had {
		ans.FirstSaved = old.FirstSaved
	}
	a.Answers[n] = ans
	a.saves = append(a.saves, saveEv{n: n, at: now})
	return ans, nil
}

// FinishSection ends the open section idx now (the next one starts). On the
// last section it submits the attempt; submitted is then true.
func (s *Store) FinishSection(userID int64, labID string, attemptID int64, idx int) (submitted bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, err := s.running(userID, labID, attemptID)
	if err != nil {
		return false, err
	}
	now := s.now()
	if a.Over(now) {
		return false, ErrOver
	}
	if a.Current(now) != idx {
		return false, ErrSectionLocked
	}
	if idx == len(a.Plan.Sections)-1 {
		a.Submitted, a.SubmittedAt = true, now
		return true, nil
	}
	a.early[idx] = now
	return false, nil
}

// Finish submits the attempt if it is running and the learner asked
// (force), or if its time is up. It returns a copy and whether this call
// submitted it (so the caller records the result exactly once).
func (s *Store) Finish(userID int64, labID string, attemptID int64, force bool) (*Attempt, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, err := s.running(userID, labID, attemptID)
	if err != nil {
		return nil, false, err
	}
	if a.Submitted {
		return a.clone(), false, nil
	}
	now := s.now()
	if !force && !a.Over(now) {
		return a.clone(), false, nil
	}
	a.Submitted = true
	a.SubmittedAt = now
	if end := a.endOfTime(); now.After(end) {
		a.SubmittedAt = end // time ran out: the attempt ended at the deadline
	}
	return a.clone(), true, nil
}

// endOfTime is when the last section closes.
func (a *Attempt) endOfTime() time.Time {
	ws := a.Windows()
	return ws[len(ws)-1].End
}

// Running reports whether the learner has a running attempt for labID
// (used to switch the tutor and hints off while the timer runs).
func (s *Store) Running(userID int64, labID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.m[key{userID, labID}]
	return a != nil && !a.Over(s.now())
}

// ---- scoring ----

// Result statuses for one question.
const (
	StatusCorrect = "correct"
	StatusWrong   = "wrong"
	StatusBlank   = "blank"
)

type QResult struct {
	N       int
	Section int
	Raw     string
	Status  string
	Points  float64
	Seconds int // approximate time spent before the first save; -1 if blank
}

type SectionResult struct {
	Name      string
	Questions int
	Attempted int
	Correct   int
	Wrong     int
	Blank     int
	Score     float64
	Max       float64
	Used      time.Duration
	Early     bool
}

type Result struct {
	Score     float64
	Max       float64
	Correct   int
	Wrong     int
	Blank     int
	Attempted int
	Accuracy  float64 // correct / attempted; 0 when nothing attempted
	Passed    bool
	Taken     time.Duration
	Scoring   content.Scoring
	Questions []QResult
	Sections  []SectionResult
}

// Correct reports whether raw is an accepted answer to step n.
func (p *Plan) Correct(n int, raw string) bool {
	if n < 1 || n > len(p.answers) || Blank(raw) {
		return false
	}
	return slices.Contains(p.answers[n-1], Hash(p.Salt, n, raw))
}

// Score grades the attempt (as of its submit time, or now if running).
func (a *Attempt) Score(now time.Time) Result {
	p := a.Plan
	end := now
	if a.Submitted {
		end = a.SubmittedAt
	}
	r := Result{Scoring: p.Scoring, Max: float64(p.N) * p.Scoring.Correct}
	secs := a.questionSeconds()
	ws := a.Windows()
	for _, w := range ws {
		used := w.End.Sub(w.Start)
		if end.Before(w.End) {
			used = end.Sub(w.Start)
		}
		if used < 0 {
			used = 0
		}
		r.Sections = append(r.Sections, SectionResult{Name: w.Name, Questions: w.To - w.From + 1, Used: used, Early: w.Early,
			Max: float64(w.To-w.From+1) * p.Scoring.Correct})
	}
	for n := 1; n <= p.N; n++ {
		q := QResult{N: n, Section: p.SectionOf(n), Seconds: -1}
		ans, ok := a.Answers[n]
		sr := &r.Sections[q.Section]
		switch {
		case !ok:
			q.Status, q.Points = StatusBlank, p.Scoring.Blank
			r.Blank++
			sr.Blank++
		case p.Correct(n, ans.Raw):
			q.Status, q.Points, q.Raw = StatusCorrect, p.Scoring.Correct, ans.Raw
			r.Correct++
			sr.Correct++
		default:
			q.Status, q.Points, q.Raw = StatusWrong, p.Scoring.Wrong, ans.Raw
			r.Wrong++
			sr.Wrong++
		}
		if ok {
			q.Seconds = secs[n]
			sr.Attempted++
		}
		sr.Score += q.Points
		r.Score += q.Points
		r.Questions = append(r.Questions, q)
	}
	r.Attempted = r.Correct + r.Wrong
	if r.Attempted > 0 {
		r.Accuracy = float64(r.Correct) / float64(r.Attempted)
	}
	r.Passed = r.Max > 0 && r.Score >= PassFraction*r.Max-1e-9
	r.Taken = end.Sub(a.Started)
	if r.Taken > p.Limit {
		r.Taken = p.Limit
	}
	return r
}

// questionSeconds approximates time per question from save timestamps: the
// time from the previous save (or the start of the question's section) to
// the question's first save.
func (a *Attempt) questionSeconds() map[int]int {
	out := map[int]int{}
	ws := a.Windows()
	evs := slices.Clone(a.saves)
	sort.SliceStable(evs, func(i, j int) bool { return evs[i].at.Before(evs[j].at) })
	var prev time.Time
	for _, e := range evs {
		if _, done := out[e.n]; !done {
			if _, still := a.Answers[e.n]; still {
				from := prev
				if i := a.Plan.SectionOf(e.n); i >= 0 && ws[i].Start.After(from) {
					from = ws[i].Start
				}
				out[e.n] = int(e.at.Sub(from).Round(time.Second) / time.Second)
			}
		}
		prev = e.at
	}
	// a question cleared and saved again keeps its first-save time; one
	// that ends blank has no time.
	for n := range out {
		if _, ok := a.Answers[n]; !ok {
			delete(out, n)
		}
	}
	return out
}

// Summary is the short text stored with the lab result.
func (r Result) Summary() string {
	var b strings.Builder
	fmt.Fprintf(&b, "browser practice: score %s/%s, %d correct, %d wrong, %d blank (marking %s/%s/%s), time %s\n",
		Num(r.Score), Num(r.Max), r.Correct, r.Wrong, r.Blank, Num(r.Scoring.Correct), Num(r.Scoring.Wrong), Num(r.Scoring.Blank), Clock(r.Taken))
	for i, q := range r.Questions {
		if i > 0 {
			b.WriteString(", ")
		}
		t := "-"
		if q.Seconds >= 0 {
			t = fmt.Sprintf("%ds", q.Seconds)
		}
		fmt.Fprintf(&b, "Q%02d %s %s", q.N, q.Status, t)
	}
	return b.String()
}

// Num formats a score without trailing zeros: 7, 6.75, -0.25.
func Num(f float64) string {
	s := fmt.Sprintf("%.2f", f)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "-0" {
		s = "0"
	}
	return s
}

// Clock formats a duration as m:ss (h:mm:ss past an hour).
func Clock(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	sec := int(d.Round(time.Second) / time.Second)
	h, m, s := sec/3600, sec/60%60, sec%60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}
