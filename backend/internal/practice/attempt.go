package practice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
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

// Attempt is one timed run of a practice set. Store hands out copies; change
// an attempt only through Store.
type Attempt struct {
	ID          int64
	UserID      int64
	Plan        *Plan
	Started     time.Time
	Deadline    time.Time
	Answers     map[int]Answer // step n -> answer
	Submitted   bool
	SubmittedAt time.Time
	Recorded    bool        // the result is in the learner's history
	claimed     time.Time   // when a request last set out to record it
	early       []time.Time // per section: when the learner finished it early
	saves       []saveEv
	version     int // row version this copy was read at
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

// ---- store ----

// Backend is where attempts live (store.Store implements it).
type Backend interface {
	CreatePracticeAttempt(ctx context.Context, a *store.PracticeAttempt) error
	LatestPracticeAttempt(ctx context.Context, userID int64, labID string) (*store.PracticeAttempt, error)
	UpdatePracticeAttempt(ctx context.Context, a *store.PracticeAttempt) error
}

// Store applies the attempt rules on top of a Backend. The latest attempt per
// learner and lab counts; the clock keeps running while the server is down.
type Store struct {
	db  Backend
	now func() time.Time
}

// NewStore returns a store on db; now is the clock (time.Now if nil).
func NewStore(db Backend, now func() time.Time) *Store {
	if now == nil {
		now = time.Now
	}
	return &Store{db: db, now: now}
}

// clock is now in the precision the database keeps.
func (s *Store) clock() time.Time { return s.now().UTC().Truncate(time.Microsecond) }

// attemptState is the JSON kept in store.PracticeAttempt.State.
type attemptState struct {
	Plan    Plan           `json:"plan"`
	Keys    [][]string     `json:"keys"` // Plan.answers: fingerprints, never plain answers
	Answers map[int]Answer `json:"answers"`
	Early   []time.Time    `json:"early"`
	Saves   []savedSave    `json:"saves"`

	Recorded bool      `json:"recorded,omitempty"`
	Claimed  time.Time `json:"claimed,omitzero"`
}

type savedSave struct {
	N  int       `json:"n"`
	At time.Time `json:"at"`
}

func (a *Attempt) row() (*store.PracticeAttempt, error) {
	st := attemptState{Plan: *a.Plan, Keys: a.Plan.answers, Answers: a.Answers, Early: a.early,
		Recorded: a.Recorded, Claimed: a.claimed}
	for _, e := range a.saves {
		st.Saves = append(st.Saves, savedSave{N: e.n, At: e.at})
	}
	b, err := json.Marshal(st)
	if err != nil {
		return nil, fmt.Errorf("practice: encode attempt: %w", err)
	}
	r := &store.PracticeAttempt{ID: a.ID, UserID: a.UserID, LessonID: a.Plan.LessonID, LabID: a.Plan.LabID,
		StartedAt: a.Started, Deadline: a.Deadline, Version: a.version, State: b}
	if a.Submitted {
		at := a.SubmittedAt
		r.SubmittedAt = &at
	}
	return r, nil
}

func fromRow(r *store.PracticeAttempt) (*Attempt, error) {
	var st attemptState
	if err := json.Unmarshal(r.State, &st); err != nil {
		return nil, fmt.Errorf("practice: decode attempt %d: %w", r.ID, err)
	}
	if len(st.Plan.Sections) == 0 || len(st.Early) != len(st.Plan.Sections) {
		return nil, fmt.Errorf("practice: decode attempt %d: bad sections", r.ID)
	}
	st.Plan.answers = st.Keys
	if st.Answers == nil {
		st.Answers = map[int]Answer{}
	}
	a := &Attempt{ID: r.ID, UserID: r.UserID, Plan: &st.Plan, Started: r.StartedAt.UTC(), Deadline: r.Deadline.UTC(),
		Answers: st.Answers, early: st.Early, version: r.Version,
		Recorded: st.Recorded, claimed: st.Claimed}
	for _, e := range st.Saves {
		a.saves = append(a.saves, saveEv{n: e.N, at: e.At})
	}
	if r.SubmittedAt != nil {
		a.Submitted, a.SubmittedAt = true, r.SubmittedAt.UTC()
	}
	return a, nil
}

// Get returns the latest attempt, or nil when there is none.
func (s *Store) Get(ctx context.Context, userID int64, labID string) (*Attempt, error) {
	r, err := s.db.LatestPracticeAttempt(ctx, userID, labID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("practice: load attempt: %w", err)
	}
	return fromRow(r)
}

// Start returns the open attempt, or starts a new one. created is true for a
// new attempt. An attempt whose time is up but that is not submitted yet is
// returned too: Finish it first, so its result is not lost.
func (s *Store) Start(ctx context.Context, userID int64, p *Plan) (a *Attempt, created bool, err error) {
	for range 3 {
		cur, err := s.Get(ctx, userID, p.LabID)
		if err != nil {
			return nil, false, err
		}
		if cur != nil && !cur.Submitted {
			return cur, false, nil
		}
		now := s.clock()
		a := &Attempt{UserID: userID, Plan: p, Started: now, Deadline: now.Add(p.Limit),
			Answers: map[int]Answer{}, early: make([]time.Time, len(p.Sections))}
		r, err := a.row()
		if err != nil {
			return nil, false, err
		}
		err = s.db.CreatePracticeAttempt(ctx, r)
		if errors.Is(err, store.ErrConflict) {
			continue // another request started it first
		}
		if err != nil {
			return nil, false, fmt.Errorf("practice: start: %w", err)
		}
		a.ID, a.version = r.ID, r.Version
		return a, true, nil
	}
	return nil, false, fmt.Errorf("practice: start: %w", store.ErrConflict)
}

// maxTries bounds the retries of one change. The page saves every edited
// answer at once when the time ends, so a few dozen writers can meet.
const maxTries = 60

// change loads the latest attempt, applies fn and writes it back. When
// another request wrote first it starts over from the new state. fn returns
// false to leave the attempt as it is. attemptID 0 means the latest.
func (s *Store) change(ctx context.Context, userID int64, labID string, attemptID int64, fn func(a *Attempt, now time.Time) (bool, error)) (*Attempt, bool, error) {
	now := s.clock() // when the request came in: retries must not cost time
	for try := range maxTries {
		a, err := s.Get(ctx, userID, labID)
		if err != nil {
			return nil, false, err
		}
		if a == nil {
			return nil, false, ErrNoAttempt
		}
		if attemptID != 0 && a.ID != attemptID {
			return nil, false, ErrStale
		}
		changed, err := fn(a, now)
		if err != nil || !changed {
			return a, false, err
		}
		r, err := a.row()
		if err != nil {
			return nil, false, err
		}
		err = s.db.UpdatePracticeAttempt(ctx, r)
		if err == nil {
			a.version = r.Version
			return a, true, nil
		}
		if !errors.Is(err, store.ErrConflict) {
			return nil, false, fmt.Errorf("practice: save attempt: %w", err)
		}
		select {
		case <-ctx.Done():
			return nil, false, ctx.Err()
		case <-time.After(time.Duration(rand.IntN(1+min(try, 20))) * time.Millisecond):
		}
	}
	return nil, false, fmt.Errorf("practice: save attempt: %w", store.ErrConflict)
}

// Save stores (or, with a blank raw, clears) the answer to step n.
func (s *Store) Save(ctx context.Context, userID int64, labID string, attemptID int64, n int, raw string) (Answer, error) {
	raw, _, _ = strings.Cut(raw, "\n")
	raw = strings.ReplaceAll(strings.ToValidUTF8(strings.TrimSpace(raw), ""), "\x00", "")
	if len(raw) > MaxAnswer {
		raw = strings.ToValidUTF8(raw[:MaxAnswer], "")
	}
	var ans Answer
	_, _, err := s.change(ctx, userID, labID, attemptID, func(a *Attempt, now time.Time) (bool, error) {
		ans = Answer{}
		if err := a.accepts(n, now); err != nil {
			return false, err
		}
		old, had := a.Answers[n]
		if Blank(raw) {
			delete(a.Answers, n)
			return had, nil
		}
		ans = Answer{Raw: raw, FirstSaved: now, LastSaved: now}
		if had {
			ans.FirstSaved = old.FirstSaved
		}
		a.Answers[n] = ans
		a.saves = append(a.saves, saveEv{n: n, at: now})
		return true, nil
	})
	if err != nil {
		return Answer{}, err
	}
	return ans, nil
}

// FinishSection ends the open section idx now (the next one starts). On the
// last section it submits the attempt; submitted is then true and the caller
// records the result and calls Recorded.
func (s *Store) FinishSection(ctx context.Context, userID int64, labID string, attemptID int64, idx int) (a *Attempt, submitted bool, err error) {
	a, _, err = s.change(ctx, userID, labID, attemptID, func(a *Attempt, now time.Time) (bool, error) {
		submitted = false
		if a.Over(now) {
			return false, ErrOver
		}
		if a.Current(now) != idx {
			return false, ErrSectionLocked
		}
		if idx == len(a.Plan.Sections)-1 {
			a.Submitted, a.SubmittedAt, a.claimed = true, now, now
			submitted = true
			return true, nil
		}
		a.early[idx] = now
		return true, nil
	})
	if err != nil {
		return nil, false, err
	}
	return a, submitted, nil
}

// Finish submits the attempt if it is running and the learner asked
// (force), or if its time is up. It returns the attempt and whether this call
// submitted it. The caller then records the result and calls Recorded.
func (s *Store) Finish(ctx context.Context, userID int64, labID string, attemptID int64, force bool) (*Attempt, bool, error) {
	a, first, err := s.change(ctx, userID, labID, attemptID, func(a *Attempt, now time.Time) (bool, error) {
		if a.Submitted || (!force && !a.Over(now)) {
			return false, nil
		}
		a.Submitted, a.SubmittedAt, a.claimed = true, now, now
		if end := a.endOfTime(); now.After(end) {
			a.SubmittedAt = end // time ran out: the attempt ended at the deadline
		}
		return true, nil
	})
	if err != nil {
		return nil, false, err
	}
	return a, first, nil
}

// claimFor is how long one request has to record a result before another may
// try: longer than the web handler's own limit for it.
const claimFor = 30 * time.Second

// ClaimRecord is for a submitted attempt whose result never got recorded (the
// server died or the database failed in between). ok means this caller, and
// no other, records it now and then calls Recorded.
func (s *Store) ClaimRecord(ctx context.Context, userID int64, labID string, attemptID int64) (a *Attempt, ok bool, err error) {
	return s.change(ctx, userID, labID, attemptID, func(a *Attempt, now time.Time) (bool, error) {
		if !a.Submitted || a.Recorded || now.Sub(a.claimed) < claimFor {
			return false, nil
		}
		a.claimed = now
		return true, nil
	})
}

// Recorded ends a claim: done, or failed and free for the next request.
func (s *Store) Recorded(ctx context.Context, userID int64, labID string, attemptID int64, done bool) error {
	_, _, err := s.change(ctx, userID, labID, attemptID, func(a *Attempt, _ time.Time) (bool, error) {
		a.Recorded, a.claimed = done, time.Time{}
		return true, nil
	})
	return err
}

// endOfTime is when the last section closes.
func (a *Attempt) endOfTime() time.Time {
	ws := a.Windows()
	return ws[len(ws)-1].End
}

// Running reports whether the learner has a running attempt for labID
// (used to switch the tutor and hints off while the timer runs).
func (s *Store) Running(ctx context.Context, userID int64, labID string) (bool, error) {
	a, err := s.Get(ctx, userID, labID)
	if err != nil {
		return false, err
	}
	return a != nil && !a.Over(s.clock()), nil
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
