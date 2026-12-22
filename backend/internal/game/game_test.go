package game

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/learn"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/mem"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/pg/pgtest"
)

func TestMain(m *testing.M) { pgtest.Main(m) }

var ctx = context.Background()

// lesson has the parts see, learn-1, do, quiz (2 questions, answer 0) and interview.
func lesson(id, track string) *content.Lesson {
	l := &content.Lesson{ID: id, Track: track, Title: "Title of " + id, Skills: []string{id + "-skill"},
		Lab:  &content.Lab{ID: id + "-lab"},
		Quiz: &content.Quiz{Questions: []content.Question{{Type: "mcq", Options: []string{"a", "b"}, Answer: 0}, {Type: "mcq", Options: []string{"a", "b"}, Answer: 0}}}}
	quiz := content.Part{ID: "quiz", Kind: content.PartQuiz, Title: "Quiz", Minutes: 3}
	for i := range l.Quiz.Questions {
		quiz.Cards = append(quiz.Cards, content.Card{Kind: content.CardQuiz, Exercise: &content.Exercise{ID: fmt.Sprintf("%s/q-%d", id, i), Explain: "because"}})
	}
	l.Parts = []content.Part{
		{ID: "see", Kind: content.PartSee, Title: "See " + id, Minutes: 4},
		{ID: "learn-1", Kind: content.PartLearn, Title: "Learn " + id, Minutes: 5},
		{ID: "do", Kind: content.PartDo, Title: "Lab", Optional: true},
		quiz,
		{ID: "interview", Kind: content.PartInterview, Title: "Interview", Optional: true},
	}
	return l
}

func testLib() *content.Library {
	lib := &content.Library{Lessons: map[string]*content.Lesson{}}
	for _, t := range [][]string{{"zero", "a1", "a2"}, {"more", "b1"}, {"ops", "c1"}} {
		tr := &content.Track{ID: t[0], Title: t[0]}
		for _, id := range t[1:] {
			l := lesson(id, t[0])
			lib.Lessons[id] = l
			tr.Lessons = append(tr.Lessons, l)
			tr.Order = append(tr.Order, id)
		}
		lib.Tracks = append(lib.Tracks, tr)
	}
	// "more" comes first on the path although "zero" is first in the library.
	lib.Paths = []*content.Path{
		{ID: "placement", Sections: []content.PathSection{{TrackIDs: []string{"more"}}, {Tracks: []*content.Track{lib.Tracks[0]}}}},
		{ID: "devops", Sections: []content.PathSection{{TrackIDs: []string{"ops"}}}},
	}
	return lib
}

type fix struct {
	*Service
	t   *testing.T
	st  store.Store
	at  time.Time
	uid int64
}

func newFix(t *testing.T, st store.Store) *fix {
	t.Helper()
	f := &fix{t: t, st: st, at: time.Date(2026, 12, 21, 4, 30, 0, 0, time.UTC)} // Monday 10:00 in India
	lib := testLib()
	clock := func() time.Time { return f.at }
	ls := learn.New(st)
	ls.Now = clock
	f.Service = New(st, ls, func() *content.Library { return lib })
	f.Now = clock
	f.findExercise = func(lib *content.Library, id string) (*content.Exercise, *content.Lesson) {
		for _, l := range lib.Lessons {
			for _, p := range l.Parts {
				for _, c := range p.Cards {
					if c.Exercise != nil && c.Exercise.ID == id {
						return c.Exercise, l
					}
				}
			}
		}
		return nil, nil
	}
	f.checkExercise = func(e *content.Exercise, raw string) (bool, string) { return raw == "0", "a" }
	f.uid = f.user("asha@example.com")
	return f
}

func (f *fix) user(email string) int64 {
	f.t.Helper()
	u := &store.User{Email: email, Name: "Asha Rao"}
	if err := f.st.CreateUser(ctx, u); err != nil {
		f.t.Fatal(err)
	}
	return u.ID
}

func (f *fix) finish(lessonID, part string, answers ...string) Reward {
	f.t.Helper()
	r, passed, err := f.FinishPart(ctx, f.uid, f.lib().Lessons[lessonID], part, answers)
	if err != nil || !passed {
		f.t.Fatalf("FinishPart(%s/%s) passed %v, err %v", lessonID, part, passed, err)
	}
	return r
}

func (f *fix) summary() *Summary {
	f.t.Helper()
	s, err := f.Summary(ctx, f.uid)
	if err != nil {
		f.t.Fatal(err)
	}
	return s
}

func nextOf(n *Next) string {
	if n == nil {
		return "-"
	}
	return n.Track.ID + ":" + n.Lesson.ID + "/" + n.Part.ID
}

func TestUnitFromStartToFinish(t *testing.T) {
	t.Parallel()
	f := newFix(t, mem.New())
	s := f.summary()
	if nextOf(s.Next) != "more:b1/see" || s.Streak != 0 || s.XPToday != 0 || s.GoalMet || len(s.Messages) != 1 || s.Messages[0].From != FromSystem {
		t.Fatalf("new learner: %+v, next %s", s, nextOf(s.Next))
	}

	r := f.finish("b1", "see")
	if r.XP != 10 || r.XPToday != 10 || !r.StreakUp || r.Streak != 1 || r.GoalJustMet || r.UnitDone || nextOf(r.Next) != "more:b1/learn-1" {
		t.Fatalf("see: %+v", r)
	}
	if len(r.NewBadges) != 1 || r.NewBadges[0].ID != "first-step" || r.NewBadges[0].At == nil || !r.NewBadges[0].At.Equal(f.at) {
		t.Fatalf("badges: %+v", r.NewBadges)
	}
	if r = f.finish("b1", "see"); r.XP != 0 || r.XPToday != 10 || r.StreakUp || len(r.NewBadges) != 0 {
		t.Fatalf("see again: %+v", r)
	}
	if r = f.finish("b1", "learn-1"); r.XP != 10 || r.StreakUp || !r.GoalJustMet || r.UnitDone || nextOf(r.Next) != "more:b1/quiz" {
		t.Fatalf("learn-1: %+v", r)
	}

	// Quiz below 70: nothing is marked, the wrong question goes to the review list.
	r, passed, err := f.FinishPart(ctx, f.uid, f.lib().Lessons["b1"], "quiz", []string{"0", "1"})
	if err != nil || passed || r.XP != 0 || r.XPToday != 20 || r.Streak != 1 || nextOf(r.Next) != "more:b1/quiz" {
		t.Fatalf("failed quiz: %+v passed %v err %v", r, passed, err)
	}
	if _, err := f.st.GetReview(ctx, f.uid, "b1/q-1"); err != nil {
		t.Fatalf("wrong quiz answer not on the review list: %v", err)
	}
	if _, err := f.st.GetReview(ctx, f.uid, "b1/q-0"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("right quiz answer on the review list: %v", err)
	}
	if s := f.summary(); s.UnitsDone["b1"] || s.PartsDone["b1"]["quiz"] {
		t.Fatalf("failed quiz marked something: %+v", s)
	}

	r = f.finish("b1", "quiz", "0", "0")
	if r.XP != 20 || !r.UnitDone || r.GoalJustMet || nextOf(r.Next) != "zero:a1/see" {
		t.Fatalf("quiz: %+v", r)
	}
	if len(r.NewBadges) != 1 || r.NewBadges[0].ID != "unit-1" {
		t.Fatalf("badges: %+v", r.NewBadges)
	}
	ps, _ := f.st.ListProgress(ctx, f.uid)
	if len(ps) != 1 || ps[0].LessonID != "b1" || ps[0].Status != store.ProgressCompleted {
		t.Fatalf("progress: %+v", ps)
	}
	if r = f.finish("b1", "quiz", "0", "0"); r.XP != 0 || r.UnitDone {
		t.Fatalf("quiz again: %+v", r)
	}
	s = f.summary()
	if s.XPTotal != 40 || !s.GoalMet || !s.UnitsDone["b1"] || s.Crowned["b1"] || s.PartsDone["b1"][store.UnitPart] || s.Week[0].State != DayDone || s.Week[0].XP != 40 {
		t.Fatalf("summary: %+v", s)
	}
}

func TestOptionalParts(t *testing.T) {
	t.Parallel()
	f := newFix(t, mem.New())
	if _, passed, err := f.FinishPart(ctx, f.uid, f.lib().Lessons["b1"], "do", nil); err != nil || passed {
		t.Fatalf("lab part without a passed lab: passed %v err %v", passed, err)
	}
	if r := f.finish("b1", "interview"); r.XP != XPInterview || r.UnitDone {
		t.Fatalf("interview: %+v", r)
	}
	for range 2 {
		if err := f.LabPassed(ctx, f.uid, "b1"); err != nil {
			t.Fatal(err)
		}
	}
	s := f.summary()
	if s.XPTotal != XPInterview+XPLab || !s.Crowned["b1"] || s.UnitsDone["b1"] || nextOf(s.Next) != "more:b1/see" {
		t.Fatalf("after the lab: %+v, next %s", s, nextOf(s.Next))
	}
	if r := f.finish("b1", "do"); r.XP != 0 {
		t.Fatalf("lab part after the lab: %+v", r)
	}
	if err := f.LabPassed(ctx, f.uid, "gone-lesson"); err != nil {
		t.Fatalf("lab of a removed lesson: %v", err)
	}
	for _, id := range []string{"learn-9", "", store.UnitPart} {
		if _, _, err := f.FinishPart(ctx, f.uid, f.lib().Lessons["b1"], id, nil); !errors.Is(err, ErrUnknownPart) {
			t.Errorf("part %q: %v", id, err)
		}
	}
	if _, _, err := f.FinishPart(ctx, f.uid, nil, "see", nil); !errors.Is(err, ErrUnknownPart) {
		t.Errorf("no lesson: %v", err)
	}
}

func TestNext(t *testing.T) {
	t.Parallel()
	f := newFix(t, mem.New())
	want := func(what, next string) {
		t.Helper()
		if got := nextOf(f.summary().Next); got != next {
			t.Fatalf("%s: next %s, want %s", what, got, next)
		}
	}
	// Opening a page is not starting a unit.
	if err := f.Learn.Viewed(ctx, f.uid, f.lib().Lessons["a2"]); err != nil {
		t.Fatal(err)
	}
	want("only viewed", "more:b1/see")
	f.finish("a1", "see")
	want("jumped ahead", "zero:a1/learn-1")
	f.at = f.at.Add(time.Minute)
	f.finish("a2", "see")
	want("newest started unit", "zero:a2/learn-1")
	f.at = f.at.Add(time.Minute)
	f.finish("a1", "learn-1")
	want("back to the first one", "zero:a1/quiz")
	f.finish("a1", "quiz", "0", "0")
	want("other started unit", "zero:a2/learn-1")
	f.finish("a2", "learn-1")
	f.finish("a2", "quiz", "0", "0")
	want("back to the start of the path", "more:b1/see")

	// A unit finished before lessons had parts (migration 0003 writes this row).
	if _, err := f.st.MarkPart(ctx, &store.PartDone{UserID: f.uid, LessonID: "b1", PartID: store.UnitPart}); err != nil {
		t.Fatal(err)
	}
	want("path finished", "-")
	s := f.summary()
	if !s.UnitsDone["b1"] || !s.PartsDone["b1"]["learn-1"] || s.PartsDone["b1"]["do"] {
		t.Fatalf("old unit: %+v", s.PartsDone["b1"])
	}

	if err := f.SavePrefs(ctx, f.uid, Prefs{PathID: "devops", DailyXP: 20}); err != nil {
		t.Fatal(err)
	}
	want("other path", "ops:c1/see")
}

func TestStreakOverDays(t *testing.T) {
	t.Parallel()
	f := newFix(t, mem.New())
	f.finish("b1", "see")
	f.at = f.at.Add(24 * time.Hour)
	if s := f.summary(); s.Streak != 1 || s.XPToday != 0 {
		t.Fatalf("next morning: streak %d, XP today %d", s.Streak, s.XPToday)
	}
	f.at = f.at.Add(24 * time.Hour) // skipped Tuesday
	r := f.finish("b1", "learn-1")
	if !r.StreakUp || r.Streak != 2 {
		t.Fatalf("after a rest day: %+v", r)
	}
	if w := f.summary().Week; w[1].State != DayRest || w[2].State != DayDone {
		t.Fatalf("week: %+v", w)
	}
	// Moving to New York at 10:00 in India: there it is still Tuesday night.
	if err := f.SavePrefs(ctx, f.uid, Prefs{Timezone: "America/New_York"}); err != nil {
		t.Fatal(err)
	}
	if s := f.summary(); s.Streak != 2 {
		t.Fatalf("streak after moving west = %d, want 2", s.Streak)
	}
}

func TestReview(t *testing.T) {
	t.Parallel()
	f := newFix(t, mem.New())
	const x = "b1/q-0"
	answer := func(raw string, want bool) {
		t.Helper()
		ok, right, explain, err := f.AnswerExercise(ctx, f.uid, x, raw)
		if err != nil || ok != want || right != "a" || explain != "because" {
			t.Fatalf("answer %s = %v %q %q %v", raw, ok, right, explain, err)
		}
	}
	due := func() int {
		t.Helper()
		ids, err := f.DueReviews(ctx, f.uid, 10)
		if err != nil {
			t.Fatal(err)
		}
		return len(ids)
	}
	answer("0", true) // never wrong: not on the list
	if _, err := f.st.GetReview(ctx, f.uid, x); !errors.Is(err, store.ErrNotFound) {
		t.Fatal("a right answer was put on the list")
	}
	f.at = time.Date(2026, 12, 21, 16, 0, 0, 0, time.UTC) // 21:30 in India
	answer("1", false)
	answer("0", true) // right in the same sitting: still comes back tomorrow
	if due() != 0 {
		t.Fatal("due on the same day")
	}
	f.at = time.Date(2026, 12, 21, 18, 30, 0, 0, time.UTC) // midnight in India
	for _, days := range []int{3, 7, 16} {
		if due() != 1 {
			t.Fatalf("not due before the %d day step", days)
		}
		answer("0", true)
		f.at = f.at.Add(time.Duration(days)*24*time.Hour - time.Second)
		if due() != 0 {
			t.Fatalf("due before %d days", days)
		}
		f.at = f.at.Add(time.Second)
	}
	answer("1", false) // wrong at the last step: back to tomorrow
	f.at = f.at.Add(24 * time.Hour)
	if due() != 1 {
		t.Fatal("not due the day after a wrong review")
	}
	for _, days := range []int{3, 7, 16, 0} {
		answer("0", true)
		f.at = f.at.Add(time.Duration(days) * 24 * time.Hour)
	}
	if _, err := f.st.GetReview(ctx, f.uid, x); !errors.Is(err, store.ErrNotFound) {
		t.Fatal("learned exercise still on the list")
	}
	if _, _, _, err := f.AnswerExercise(ctx, f.uid, "gone/x-1", "0"); !errors.Is(err, ErrUnknownExercise) {
		t.Fatalf("unknown exercise: %v", err)
	}
	// Exercises that left the library do not come back.
	if err := f.st.PutReview(ctx, &store.ReviewItem{UserID: f.uid, ExerciseID: "gone/x-1", DueAt: f.at}); err != nil {
		t.Fatal(err)
	}
	if due() != 0 {
		t.Fatal("removed exercise is due")
	}

	r, err := f.FinishReview(ctx, f.uid)
	if err != nil || r.XP != XPReview || !r.StreakUp {
		t.Fatalf("review session: %+v %v", r, err)
	}
	if r, err = f.FinishReview(ctx, f.uid); err != nil || r.XP != 0 || r.XPToday != XPReview {
		t.Fatalf("second session on one day: %+v %v", r, err)
	}
	f.at = f.at.Add(24 * time.Hour)
	if r, err = f.FinishReview(ctx, f.uid); err != nil || r.XP != XPReview {
		t.Fatalf("next day: %+v %v", r, err)
	}
}

func TestPrefs(t *testing.T) {
	t.Parallel()
	f := newFix(t, mem.New())
	p, err := f.Prefs(ctx, f.uid)
	if err != nil || p != (Prefs{PathID: "placement", DailyXP: 20, Timezone: "Asia/Kolkata"}) {
		t.Fatalf("defaults: %+v %v", p, err)
	}
	want := Prefs{PathID: "devops", Experience: "some", DailyXP: 50, Timezone: "Europe/Berlin", RemindAt: "19:30", Onboarded: true}
	if err := f.SavePrefs(ctx, f.uid, want); err != nil {
		t.Fatal(err)
	}
	if p, _ := f.Prefs(ctx, f.uid); p != want {
		t.Fatalf("saved: %+v", p)
	}
	bad := want
	bad.Timezone = "Mars/Base"
	if err := f.SavePrefs(ctx, f.uid, bad); err != nil {
		t.Fatal(err)
	}
	if p, _ := f.Prefs(ctx, f.uid); p.Timezone != DefaultTimezone {
		t.Fatalf("invalid timezone stored as %q", p.Timezone)
	}
	for _, change := range []func(*Prefs){
		func(p *Prefs) { p.PathID = "cooking" },
		func(p *Prefs) { p.DailyXP = 11 },
		func(p *Prefs) { p.DailyXP = -10 },
		func(p *Prefs) { p.Experience = "guru" },
		func(p *Prefs) { p.RemindAt = "24:00" },
		func(p *Prefs) { p.RemindAt = "7pm" },
	} {
		p := want
		change(&p)
		var inv *InvalidError
		if err := f.SavePrefs(ctx, f.uid, p); !errors.As(err, &inv) {
			t.Errorf("%+v: %v", p, err)
		}
	}
}

func TestTutorMessages(t *testing.T) {
	t.Parallel()
	f := newFix(t, mem.New())
	leave := func(text, lesson string) error { return f.LeaveMessage(ctx, f.uid, text, lesson) }
	if err := leave("Nice\u202e work\x00\x1b[31m,\n\n  <b>Asha</b>\u200b", "b1"); err != nil {
		t.Fatal(err)
	}
	m := f.summary().Messages[0]
	if m.Text != "Nice work[31m, <b>Asha</b>" || m.From != FromTutor || m.LessonID != "b1" || m.ID == 0 {
		t.Fatalf("message = %+v", m)
	}
	var inv *InvalidError
	for _, tc := range [][2]string{{"", ""}, {" \n\x00\u200b ", ""}, {strings.Repeat("அ", 281), ""}, {"hi", "nope"}} {
		if err := leave(tc[0], tc[1]); !errors.As(err, &inv) {
			t.Errorf("LeaveMessage(%.20q, %q) = %v", tc[0], tc[1], err)
		}
	}
	for i := range 4 {
		if err := leave(strings.Repeat("அ", 280), ""); err != nil {
			t.Fatalf("message %d: %v", i+2, err)
		}
	}
	if err := leave("one more", ""); !errors.Is(err, ErrMessageLimit) {
		t.Fatalf("sixth message: %v", err)
	}
	other := f.user("bala@example.com")
	if err := f.LeaveMessage(ctx, other, "own limit", ""); err != nil {
		t.Fatalf("another learner: %v", err)
	}

	// Learner B neither sees nor dismisses A's messages.
	b, err := f.Summary(ctx, other)
	if err != nil || len(b.Messages) != 2 || b.Messages[0].Text != "own limit" {
		t.Fatalf("b's messages: %+v %v", b, err)
	}
	if err := f.DismissMessage(ctx, other, m.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("b dismissed a's message: %v", err)
	}
	if n := len(f.summary().Messages); n != 6 {
		t.Fatalf("a has %d messages, want 5 and one from the system", n)
	}
	if err := f.DismissMessage(ctx, f.uid, m.ID); err != nil {
		t.Fatal(err)
	}
	if n := len(f.summary().Messages); n != 5 {
		t.Fatalf("after dismiss: %d", n)
	}
	if err := f.DismissMessage(ctx, f.uid, 0); err != nil {
		t.Fatalf("system message: %v", err)
	}
	f.at = f.at.Add(24 * time.Hour)
	if err := leave("next day", ""); err != nil {
		t.Fatalf("next day: %v", err)
	}
}

func TestLearnersAreSeparate(t *testing.T) {
	t.Parallel()
	f := newFix(t, mem.New())
	f.finish("b1", "see")
	if _, _, _, err := f.AnswerExercise(ctx, f.uid, "b1/q-0", "1"); err != nil {
		t.Fatal(err)
	}
	other := f.user("bala@example.com")
	f.at = f.at.Add(24 * time.Hour)
	s, err := f.Summary(ctx, other)
	if err != nil || s.XPTotal != 0 || s.Streak != 0 || s.DueReviews != 0 || len(s.PartsDone) != 0 || nextOf(s.Next) != "more:b1/see" {
		t.Fatalf("b sees a's progress: %+v %v", s, err)
	}
	if a := f.summary(); a.DueReviews != 1 {
		t.Fatalf("a's reviews: %d", a.DueReviews)
	}
}

func TestWeakAndSnapshot(t *testing.T) {
	t.Parallel()
	f := newFix(t, mem.New())
	lib := f.lib()
	quiz := func(id string, answers ...string) {
		t.Helper()
		f.at = f.at.Add(time.Minute)
		if _, _, err := f.FinishPart(ctx, f.uid, lib.Lessons[id], "quiz", answers); err != nil {
			t.Fatal(err)
		}
	}
	record := func(id, kind string, score int) {
		t.Helper()
		f.at = f.at.Add(time.Minute)
		if _, err := f.Learn.Record(ctx, f.uid, lib, learn.Result{Target: id, Kind: kind, Score: score}); err != nil {
			t.Fatal(err)
		}
	}
	quiz("b1", "0", "1")
	quiz("a1", "1", "1")
	record("a1", "quiz", 90) // passed with the tutor since then
	record("a2", "teach-check", 40)
	record("c1", "mock", 10) // a mock is not a check of one lesson
	sn, err := f.Snapshot(ctx, f.uid)
	if err != nil {
		t.Fatal(err)
	}
	if len(sn.WeakSkills) != 2 || sn.WeakSkills[0].LessonID != "a2" || sn.WeakSkills[0].Score != 40 || sn.WeakSkills[1].LessonID != "b1" || sn.WeakSkills[1].Skills[0] != "b1-skill" {
		t.Fatalf("weak: %+v", sn.WeakSkills)
	}
	if sn.Path != "placement" || sn.DailyGoal != 20 || sn.NextPart == nil || *sn.NextPart != (NextPart{LessonID: "b1", LessonTitle: "Title of b1", Track: "more", Part: "see", PartTitle: "See b1", Minutes: 4}) {
		t.Fatalf("snapshot: %+v %+v", sn, sn.NextPart)
	}
}

// Racing calls for the last part of a unit (a double click, two tabs) pay once
// and announce the unit once. Runs on both stores.
func TestConcurrentFinish(t *testing.T) {
	for name, open := range map[string]func(t *testing.T) store.Store{
		"mem": func(t *testing.T) store.Store { return mem.New() },
		"pg":  func(t *testing.T) store.Store { return pgtest.Store(t) },
	} {
		t.Run(name, func(t *testing.T) {
			f := newFix(t, open(t))
			f.finish("b1", "learn-1")
			f.finish("b1", "quiz", "0", "0")
			f.at = f.at.Add(24 * time.Hour)
			rs := make([]Reward, 8)
			var wg sync.WaitGroup
			for i := range rs {
				wg.Add(1)
				go func() {
					defer wg.Done()
					var err error
					if rs[i], _, err = f.FinishPart(ctx, f.uid, f.lib().Lessons["b1"], "see", nil); err != nil {
						t.Error(err)
					}
				}()
			}
			wg.Wait()
			xp, units, ups := 0, 0, 0
			for _, r := range rs {
				xp += r.XP
				if r.UnitDone {
					units++
				}
				if r.StreakUp {
					ups++
				}
			}
			if xp != XPPart || units != 1 || ups != 1 {
				t.Fatalf("XP %d, unit done %d times, streak up %d times", xp, units, ups)
			}
			if s := f.summary(); s.XPTotal != 40 || s.Streak != 2 || !s.UnitsDone["b1"] || nextOf(s.Next) != "zero:a1/see" {
				t.Fatalf("summary: %+v", s)
			}
		})
	}
}

// Before the library has parts, or without a library, nothing breaks and no
// message claims a finished path.
func TestEmptyLibrary(t *testing.T) {
	t.Parallel()
	f := newFix(t, mem.New())
	bare := &content.Library{Tracks: []*content.Track{{ID: "t", Lessons: []*content.Lesson{{ID: "l"}}}}, Lessons: map[string]*content.Lesson{"l": {ID: "l"}}}
	for _, lib := range []*content.Library{nil, {}, bare} {
		f.Lib = func() *content.Library { return lib }
		s := f.summary()
		if s.Next != nil || len(s.Messages) != 0 {
			t.Fatalf("summary: %+v", s)
		}
	}
}
