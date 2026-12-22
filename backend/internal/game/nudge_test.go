package game

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
)

func someNext(part string) *Next {
	l := lesson("b1", "more")
	l.Title = "The `kernel`"
	return &Next{Lesson: l, Part: l.Part(part), Track: &content.Track{ID: "more"}}
}

func TestSituations(t *testing.T) {
	t.Parallel()
	next, weak := someNext("see"), &Weak{LessonID: "a1", Title: "Pipes", Score: 50}
	for _, tc := range []struct {
		name string
		f    facts
		want []situation
	}{
		{"first day", facts{goal: 20, next: next}, []situation{sitFirstDay}},
		{"back after a break", facts{started: true, daysAway: 4, goal: 20, next: next, dueReviews: 3}, []situation{sitBack}},
		{"rest day used", facts{started: true, daysAway: 1, restUsed: true, streak: 4, goal: 20, next: next}, []situation{sitRest}},
		{"rest day, but already learned today", facts{started: true, restUsed: true, streak: 5, xpToday: 10, goal: 50, next: next}, []situation{sitStreak}},
		{"goal met", facts{started: true, xpToday: 20, goal: 20, next: next, dueReviews: 1}, []situation{sitGoalMet}},
		{"path finished", facts{started: true, pathDone: true, goal: 20}, []situation{sitPathDone}},
		{"path finished, reviews due", facts{started: true, pathDone: true, goal: 20, dueReviews: 2}, []situation{sitReviews}},
		{"everything at once", facts{started: true, streak: 3, xpToday: 10, goal: 20, next: next, dueReviews: 2, weak: weak, partsDone: 2, partsLeft: 1},
			[]situation{sitReviews, sitWeak, sitUnitNearly, sitNearGoal, sitStreak}},
		{"goal still far", facts{started: true, streak: 1, xpToday: 10, goal: 50, next: next}, []situation{sitNext}},
		{"nothing to say", facts{goal: 20}, nil},
	} {
		got := situations(tc.f)
		if len(got) != len(tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
			}
		}
	}
}

// Every text is reachable, complete, short and calm.
func TestTexts(t *testing.T) {
	t.Parallel()
	cases := map[situation]facts{
		sitFirstDay:   {goal: 20, next: someNext("see")},
		sitBack:       {started: true, daysAway: 4, goal: 20, next: someNext("see")},
		sitRest:       {started: true, daysAway: 1, restUsed: true, streak: 4, goal: 20, next: someNext("see")},
		sitGoalMet:    {started: true, xpToday: 30, goal: 20, next: someNext("see")},
		sitPathDone:   {started: true, pathDone: true, goal: 20},
		sitReviews:    {started: true, goal: 20, dueReviews: 1, next: someNext("see")},
		sitWeak:       {started: true, goal: 20, weak: &Weak{LessonID: "a1", Title: "Pipes", Score: 50}, next: someNext("see")},
		sitUnitNearly: {started: true, goal: 50, partsDone: 2, partsLeft: 1, next: someNext("quiz")},
		sitNearGoal:   {started: true, streak: 1, xpToday: 10, goal: 20, next: someNext("learn-1")},
		sitStreak:     {started: true, streak: 3, goal: 20, next: someNext("see")},
		sitNext:       {started: true, streak: 1, goal: 20, next: someNext("see")},
	}
	total := 0
	for sit, list := range texts {
		f, ok := cases[sit]
		if !ok {
			t.Errorf("situation %d has no case here", sit)
			continue
		}
		seen := map[string]bool{}
		for day := range len(list) {
			for _, name := range []string{"", "Asha"} {
				f.seed, f.name = 20000+day, name
				m, ok := nudge(f)
				if !ok || m.From != FromSystem || m.ID != 0 {
					t.Fatalf("situation %d: %+v", sit, m)
				}
				if name == "" {
					seen[m.Text] = true
				}
				if strings.ContainsAny(m.Text, "{}`!") || strings.Contains(m.Text, "  ") || strings.Contains(m.Text, " ,") || utf8.RuneCountInString(m.Text) > 200 {
					t.Errorf("bad text: %q", m.Text)
				}
				if strings.Contains(m.Text, "1 questions") || strings.Contains(m.Text, "1 days") {
					t.Errorf("plural: %q", m.Text)
				}
			}
		}
		if len(seen) != len(list) {
			t.Errorf("situation %d: %d different texts in %d days", sit, len(seen), len(list))
		}
		total += len(list)
	}
	if len(texts) != len(cases) || total < 25 {
		t.Errorf("%d situations, %d texts", len(texts), total)
	}
}

// With several situations open, a week shows several of them; one day is stable.
func TestNudgeVaries(t *testing.T) {
	t.Parallel()
	f := facts{started: true, streak: 3, goal: 50, next: someNext("see"), dueReviews: 2, weak: &Weak{LessonID: "a1", Title: "Pipes", Score: 50}}
	seen := map[string]bool{}
	for day := range 9 {
		f.seed = 20000 + day
		a, _ := nudge(f)
		b, _ := nudge(f)
		if a != b {
			t.Fatal("not stable within a day")
		}
		seen[a.Text] = true
	}
	if len(seen) != 9 {
		t.Errorf("%d different texts in 9 days", len(seen))
	}
}

func TestFirstName(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"Asha Rao": "Asha", "": "", "  Bala ": "Bala", "a@b.com": "", "{goal}": "", "x\u202ey": "xy", strings.Repeat("n", 30): "",
	} {
		if got := firstName(in); got != want {
			t.Errorf("firstName(%q) = %q, want %q", in, got, want)
		}
	}
}
