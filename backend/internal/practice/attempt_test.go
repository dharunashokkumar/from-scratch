package practice

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/mem"
)

// fakeClock is a settable clock.
type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time      { return c.t }
func (c *fakeClock) add(d time.Duration) { c.t = c.t.Add(d) }
func f(v float64) *float64               { return &v }
func newClock() *fakeClock               { return &fakeClock{t: time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)} }
func mustNil(t *testing.T, err error, what string) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
}

const testSalt = "fs-apt:test-practice-lab"

// testStore drives a Store on the in-memory database and fails the test on
// database errors, so the cases below read as rules only.
type testStore struct {
	t  *testing.T
	db *mem.Store
	*Store
}

// newTestStore has users 1..9.
func newTestStore(t *testing.T, c *fakeClock) *testStore {
	t.Helper()
	db := mem.New()
	for i := 1; i <= 9; i++ {
		u := &store.User{Email: string(rune('a'+i)) + "@example.com"}
		mustNil(t, db.CreateUser(context.Background(), u), "user")
		if u.ID != int64(i) {
			t.Fatalf("user id %d, want %d", u.ID, i)
		}
	}
	return &testStore{t: t, db: db, Store: NewStore(db, c.now)}
}

func (s *testStore) start(user int64, p *Plan) (*Attempt, bool) {
	s.t.Helper()
	a, created, err := s.Store.Start(context.Background(), user, p)
	mustNil(s.t, err, "start")
	return a, created
}

func (s *testStore) get(user int64, lab string) *Attempt {
	s.t.Helper()
	a, err := s.Store.Get(context.Background(), user, lab)
	mustNil(s.t, err, "get")
	return a
}

func (s *testStore) running(user int64, lab string) bool {
	s.t.Helper()
	on, err := s.Store.Running(context.Background(), user, lab)
	mustNil(s.t, err, "running")
	return on
}

func (s *testStore) save(user int64, lab string, attempt int64, n int, raw string) (Answer, error) {
	return s.Store.Save(context.Background(), user, lab, attempt, n, raw)
}

func (s *testStore) finishSection(user int64, lab string, attempt int64, idx int) (bool, error) {
	_, submitted, err := s.Store.FinishSection(context.Background(), user, lab, attempt, idx)
	return submitted, err
}

func (s *testStore) finish(user int64, lab string, attempt int64, force bool) (*Attempt, bool, error) {
	return s.Store.Finish(context.Background(), user, lab, attempt, force)
}

// testLab builds a practice lab whose made-up keys are "k1".."kN".
func testLab(n int, limit int, secs []content.LabSection, m *content.Marking) *content.Lab {
	lab := &content.Lab{ID: "test-practice-lab", Kind: "terminal", Practice: true, PracticeSalt: testSalt,
		TimeLimitMinutes: limit, Sections: secs, Marking: m}
	for i := 1; i <= n; i++ {
		lab.Steps = append(lab.Steps, content.LabStep{Prompt: "Q", Answers16: []string{Hash(testSalt, i, answerKey(i))}})
	}
	return lab
}

func answerKey(i int) string { return "k" + string(rune('0'+i%10)) + strings.Repeat("x", i/10) }

func TestTimerEnforcedServerSide(t *testing.T) {
	c := newClock()
	s := newTestStore(t, c)
	p, err := PlanFor("lesson", testLab(3, 2, nil, nil))
	mustNil(t, err, "plan")
	a, created := s.start(7, p)
	if !created || a.Deadline != c.t.Add(2*time.Minute) {
		t.Fatalf("start: %v %v", created, a.Deadline)
	}
	// starting again while running returns the same attempt (no timer reset)
	c.add(30 * time.Second)
	if b, created := s.start(7, p); created || b.ID != a.ID {
		t.Fatal("restart while running must return the running attempt")
	}
	_, err = s.save(7, p.LabID, a.ID, 1, "k1")
	mustNil(t, err, "save in time")
	if _, err := s.save(7, p.LabID, a.ID+1, 2, "x"); !errors.Is(err, ErrStale) {
		t.Fatalf("stale attempt id: %v", err)
	}
	c.t = a.Deadline.Add(4 * time.Second) // inside the grace
	_, err = s.save(7, p.LabID, a.ID, 2, "k2")
	mustNil(t, err, "save in grace")
	if !s.running(7, p.LabID) {
		t.Fatal("still running inside the grace")
	}
	c.t = a.Deadline.Add(6 * time.Second)
	if _, err := s.save(7, p.LabID, a.ID, 3, "k3"); !errors.Is(err, ErrOver) {
		t.Fatalf("after deadline+grace: %v", err)
	}
	if s.running(7, p.LabID) {
		t.Fatal("not running after the deadline")
	}
	// the deadline counts as submit: Finish without force submits once
	got, first, err := s.finish(7, p.LabID, 0, false)
	mustNil(t, err, "finish")
	if !first || !got.Submitted || !got.SubmittedAt.Equal(a.Deadline) {
		t.Fatalf("auto-submit: first=%v submitted=%v at=%v", first, got.Submitted, got.SubmittedAt)
	}
	if _, again, _ := s.finish(7, p.LabID, 0, true); again {
		t.Fatal("second finish must not record again")
	}
	r := got.Score(c.t)
	if r.Correct != 2 || r.Blank != 1 || r.Taken != 2*time.Minute {
		t.Fatalf("result %+v", r)
	}
	// a new attempt can start after submit
	if b, created := s.start(7, p); !created || b.ID == a.ID || len(b.Answers) != 0 {
		t.Fatal("new attempt after submit")
	}
}

func TestSectionsLockInOrder(t *testing.T) {
	c := newClock()
	s := newTestStore(t, c)
	secs := []content.LabSection{{Name: "Section A: Quant", Steps: []int{1, 2}, Minutes: 2}, {Name: "Section B: Verbal", Steps: []int{3, 4}, Minutes: 3}}
	p, _ := PlanFor("lesson", testLab(4, 10, secs, nil))
	if p.Limit != 10*time.Minute || len(p.Sections) != 2 || !p.Named {
		t.Fatalf("plan %+v", p)
	}
	a, _ := s.start(1, p)
	if _, err := s.save(1, p.LabID, a.ID, 3, "k3"); !errors.Is(err, ErrNotYet) {
		t.Fatalf("future section: %v", err)
	}
	_, err := s.save(1, p.LabID, a.ID, 1, "k1")
	mustNil(t, err, "save A")
	c.add(2*time.Minute + 3*time.Second) // A ended 3 s ago: grace
	_, err = s.save(1, p.LabID, a.ID, 2, "wrong")
	mustNil(t, err, "grace save in A")
	c.add(3 * time.Second) // 6 s after A's end
	if _, err := s.save(1, p.LabID, a.ID, 2, "k2"); !errors.Is(err, ErrSectionLocked) {
		t.Fatalf("A must be locked: %v", err)
	}
	if cur := s.get(1, p.LabID).Current(c.t); cur != 1 {
		t.Fatalf("current %d, want 1", cur)
	}
	_, err = s.save(1, p.LabID, a.ID, 3, "k3")
	mustNil(t, err, "save B")
	// a locked section cannot be finished or reopened
	if _, err := s.finishSection(1, p.LabID, a.ID, 0); !errors.Is(err, ErrSectionLocked) {
		t.Fatalf("finish locked: %v", err)
	}
	// finishing the last section submits
	sub, err := s.finishSection(1, p.LabID, a.ID, 1)
	mustNil(t, err, "finish B")
	if !sub {
		t.Fatal("finishing the last section must submit")
	}
	if _, err := s.save(1, p.LabID, a.ID, 4, "k4"); !errors.Is(err, ErrOver) {
		t.Fatalf("after submit: %v", err)
	}
	r := s.get(1, p.LabID).Score(c.t)
	if r.Sections[0].Correct != 1 || r.Sections[0].Wrong != 1 || r.Sections[1].Correct != 1 || r.Sections[1].Blank != 1 {
		t.Fatalf("sections %+v", r.Sections)
	}
}

func TestFinishSectionEarlyStartsNext(t *testing.T) {
	c := newClock()
	s := newTestStore(t, c)
	secs := []content.LabSection{{Name: "A", Steps: []int{1, 1}, Minutes: 5}, {Name: "B", Steps: []int{2, 2}, Minutes: 5}}
	p, _ := PlanFor("l", testLab(2, 0, secs, nil))
	if p.Limit != 10*time.Minute {
		t.Fatalf("limit from sections: %v", p.Limit)
	}
	a, _ := s.start(1, p)
	c.add(time.Minute)
	if sub, err := s.finishSection(1, p.LabID, a.ID, 0); err != nil || sub {
		t.Fatalf("finish A: %v %v", sub, err)
	}
	// no grace after an early finish
	if _, err := s.save(1, p.LabID, a.ID, 1, "k1"); !errors.Is(err, ErrSectionLocked) {
		t.Fatalf("A after early finish: %v", err)
	}
	ws := s.get(1, p.LabID).Windows()
	if !ws[0].Early || !ws[1].Start.Equal(c.t) || !ws[1].End.Equal(c.t.Add(5*time.Minute)) {
		t.Fatalf("windows %+v", ws)
	}
	// B is still cut at the overall deadline (start + 10 min)
	c.add(5*time.Minute + 6*time.Second)
	if _, err := s.save(1, p.LabID, a.ID, 2, "k2"); !errors.Is(err, ErrOver) {
		t.Fatalf("B after its time: %v", err)
	}
}

func TestDeadlineCutsSections(t *testing.T) {
	c := newClock()
	s := newTestStore(t, c)
	secs := []content.LabSection{{Name: "A", Steps: []int{1, 1}, Minutes: 5}, {Name: "B", Steps: []int{2, 2}, Minutes: 5}}
	p, _ := PlanFor("l", testLab(2, 7, secs, nil))
	a, _ := s.start(1, p)
	ws := a.Windows()
	if !ws[1].End.Equal(a.Started.Add(7 * time.Minute)) {
		t.Fatalf("B must end at the deadline: %v", ws[1].End)
	}
}

func TestMarkingMath(t *testing.T) {
	c := newClock()
	s := newTestStore(t, c)
	p, _ := PlanFor("l", testLab(8, 10, nil, &content.Marking{Correct: f(1), Wrong: f(-0.25)}))
	a, _ := s.start(1, p)
	answers := map[int]string{1: "k1", 2: "K1", 3: " k3 ", 4: "nope", 5: "nope", 6: "k6"}
	for n := 1; n <= 8; n++ {
		if v, ok := answers[n]; ok {
			c.add(10 * time.Second)
			_, err := s.save(1, p.LabID, a.ID, n, v)
			mustNil(t, err, "save")
		}
	}
	// clearing an answer makes it blank again
	_, err := s.save(1, p.LabID, a.ID, 6, "   ")
	mustNil(t, err, "clear")
	got, _, _ := s.finish(1, p.LabID, a.ID, true)
	r := got.Score(c.t)
	// correct: 1, 3 (case and spaces normalised away); wrong: 2, 4, 5; blank: 6, 7, 8
	if r.Correct != 2 || r.Wrong != 3 || r.Blank != 3 || r.Attempted != 5 {
		t.Fatalf("counts %+v", r)
	}
	if r.Score != 2-0.75 || r.Max != 8 || r.Passed {
		t.Fatalf("score %v/%v passed=%v", r.Score, r.Max, r.Passed)
	}
	if r.Accuracy != 0.4 {
		t.Fatalf("accuracy %v", r.Accuracy)
	}
	if r.Questions[0].Seconds != 10 || r.Questions[2].Seconds != 10 || r.Questions[5].Seconds != -1 {
		t.Fatalf("seconds %+v", r.Questions)
	}
	if Num(r.Score) != "1.25" || Num(-0.25) != "-0.25" || Num(7) != "7" {
		t.Fatal("Num")
	}
	if !strings.Contains(r.Summary(), "score 1.25/8, 2 correct, 3 wrong, 3 blank (marking 1/-0.25/0)") || !strings.Contains(r.Summary(), "Q01 correct 10s") {
		t.Fatalf("summary %q", r.Summary())
	}

	// default marking: wrong costs nothing; pass at 70%
	p2, _ := PlanFor("l", testLab(10, 10, nil, nil))
	b, _ := s.start(2, p2)
	for n := 1; n <= 7; n++ {
		_, _ = s.save(2, p2.LabID, b.ID, n, answerKey(n))
	}
	_, _ = s.save(2, p2.LabID, b.ID, 8, "wrong")
	got, _, _ = s.finish(2, p2.LabID, b.ID, true)
	if r := got.Score(c.t); r.Score != 7 || !r.Passed {
		t.Fatalf("default marking %+v", r)
	}
}

func TestParsePrompt(t *testing.T) {
	q := ParsePrompt(2, "[Section A: Quant (10 Qs, 14 min)]\nQ02. Ravi and Anu share money. How much more does Ravi get?\n   (a) Rs 1,600\n   (b) Rs 1,800\n   (c) Rs 2,000\n   (d) Rs 2,700\n\nAnswer with the option letter: answer 2 <letter>")
	if q.Label != "Q02" || q.Kind != "letter" || len(q.Options) != 4 || q.Options[1] != (Option{"b", "Rs 1,800"}) {
		t.Fatalf("%+v", q)
	}
	if len(q.Parts) != 1 || q.Parts[0].Lines[0] != "Ravi and Anu share money. How much more does Ravi get?" {
		t.Fatalf("parts %+v", q.Parts)
	}

	q = ParsePrompt(1, "Q01. Sales of a shop\n\n  Year     P     Q\n  2021   240   160\n\nBy what percent did P grow?\n\nAnswer with the number only, no units: answer 1 <number>")
	if q.Kind != "number" || q.Format != "Type the number only, no units." || len(q.Parts) != 3 || !q.Parts[1].Table || q.Parts[1].Lines[0] != "Year     P     Q" {
		t.Fatalf("table %+v", q)
	}

	long := strings.Repeat("word ", 16) // 80 chars
	q = ParsePrompt(3, "Q03. Passage 1\n"+long+"\n"+long+"\nend.\n\nArrange.\nP: one\nQ: "+long+"\nR: three\n\nAnswer with a fraction in lowest terms, like 1/8: answer 3 <your answer>")
	if q.Kind != "text" || q.Format != "Type a fraction in lowest terms, like 1/8." {
		t.Fatalf("format %+v", q)
	}
	if got := q.Parts[0].Lines; len(got) != 2 || got[0] != "Passage 1" || !strings.HasSuffix(got[1], " end.") {
		t.Fatalf("unwrap %q", got)
	}
	if got := q.Parts[1].Lines; len(got) != 4 || got[2] != "Q: "+strings.TrimSpace(long) {
		t.Fatalf("items %q", got)
	}
	// a lone "(a)" line is not an option list
	q = ParsePrompt(4, "Q04. Choose (a) or not.\n   (a) only one\n\nAnswer with the option letter: answer 4 <letter>")
	if q.Options != nil || q.Format != "Type the option letter." {
		t.Fatalf("lone option %+v", q)
	}
}

// A restart is a new Store on the same database: everything about a running
// attempt must come back, including what is only used for scoring.
func TestAttemptSurvivesRestart(t *testing.T) {
	c := newClock()
	s := newTestStore(t, c)
	secs := []content.LabSection{{Name: "A", Steps: []int{1, 2}, Minutes: 5}, {Name: "B", Steps: []int{3, 3}, Minutes: 5}}
	p, err := PlanFor("lesson", testLab(3, 0, secs, &content.Marking{Correct: f(2), Wrong: f(-0.5)}))
	mustNil(t, err, "plan")
	a, _ := s.start(1, p)
	c.add(20 * time.Second)
	_, err = s.save(1, p.LabID, a.ID, 1, "k1")
	mustNil(t, err, "save 1")
	c.add(10 * time.Second)
	_, err = s.save(1, p.LabID, a.ID, 2, "nope")
	mustNil(t, err, "save 2")
	_, err = s.finishSection(1, p.LabID, a.ID, 0)
	mustNil(t, err, "finish A")
	before := s.get(1, p.LabID)

	s = &testStore{t: t, db: s.db, Store: NewStore(s.db, c.now)}
	after := s.get(1, p.LabID)
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("attempt changed over a restart:\n%+v\n%+v", before, after)
	}
	if !s.running(1, p.LabID) {
		t.Fatal("must still be running")
	}
	if b, created := s.start(1, p); created || b.ID != a.ID {
		t.Fatal("start after a restart must return the running attempt")
	}
	c.add(5 * time.Second)
	_, err = s.save(1, p.LabID, a.ID, 3, "k3")
	mustNil(t, err, "save after restart")
	got, first, err := s.finish(1, p.LabID, a.ID, true)
	mustNil(t, err, "finish")
	r := got.Score(c.t)
	if !first || r.Correct != 2 || r.Wrong != 1 || r.Score != 3.5 || r.Max != 6 || !r.Sections[0].Early {
		t.Fatalf("first=%v result %+v", first, r)
	}
	if r.Questions[0].Seconds != 20 || r.Questions[1].Seconds != 10 || r.Questions[2].Seconds != 5 {
		t.Fatalf("seconds %+v", r.Questions)
	}
	// time that ran out while the server was down counts
	b, _ := s.start(1, p)
	c.add(time.Hour)
	s = &testStore{t: t, db: s.db, Store: NewStore(s.db, c.now)}
	if s.running(1, p.LabID) {
		t.Fatal("the clock must keep running while the server is down")
	}
	// it is not replaced before its result is taken
	if x, created := s.start(1, p); created || x.ID != b.ID {
		t.Fatal("an unsubmitted attempt must not be replaced")
	}
	got, first, err = s.finish(1, p.LabID, 0, false)
	mustNil(t, err, "auto finish")
	if !first || !got.SubmittedAt.Equal(b.Started.Add(10*time.Minute)) {
		t.Fatalf("first=%v at=%v", first, got.SubmittedAt)
	}
}

// The page saves every edited answer at once when time runs out, and two
// tabs can submit together: no answer is lost, one submit wins.
func TestParallelSavesAndSubmits(t *testing.T) {
	c := newClock()
	s := newTestStore(t, c)
	const n = 30
	p, _ := PlanFor("l", testLab(n, 10, nil, nil))
	a, _ := s.start(1, p)
	var wg sync.WaitGroup
	errs := make([]error, n)
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = s.save(1, p.LabID, a.ID, i+1, answerKey(i+1))
		}()
	}
	wg.Wait()
	for i, err := range errs {
		mustNil(t, err, "save "+Num(float64(i+1)))
	}
	if got := len(s.get(1, p.LabID).Answers); got != n {
		t.Fatalf("%d answers saved, want %d", got, n)
	}
	firsts := make([]bool, 8)
	for i := range firsts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, firsts[i], errs[i] = s.finish(1, p.LabID, a.ID, true)
		}()
	}
	wg.Wait()
	won := 0
	for i, first := range firsts {
		mustNil(t, errs[i], "finish")
		if first {
			won++
		}
	}
	if won != 1 {
		t.Fatalf("%d submits recorded, want 1", won)
	}
}

func TestSaveKeepsOnlyStorableText(t *testing.T) {
	c := newClock()
	s := newTestStore(t, c)
	p, _ := PlanFor("l", testLab(1, 10, nil, nil))
	a, _ := s.start(1, p)
	// NUL and broken UTF-8 cannot be stored in Postgres jsonb
	ans, err := s.save(1, p.LabID, a.ID, 1, "4\x002\xff")
	mustNil(t, err, "save")
	if ans.Raw != "42" {
		t.Fatalf("raw %q", ans.Raw)
	}
	ans, err = s.save(1, p.LabID, a.ID, 1, strings.Repeat("\u20b9", MaxAnswer))
	mustNil(t, err, "save long")
	if len(ans.Raw) > MaxAnswer || !utf8.ValidString(ans.Raw) {
		t.Fatalf("cut inside a character: %d bytes", len(ans.Raw))
	}
}
