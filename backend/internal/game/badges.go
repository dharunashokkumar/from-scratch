package game

import (
	"fmt"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// badges counts every badge from stored events; nothing is saved, so a badge
// can never disagree with what the learner did.
func (st *state) badges() []Badge {
	var parts, all, units, labs, quizzes, interviews []time.Time // oldest first
	for _, p := range st.parts {
		if p.PartID != store.UnitPart {
			all = append(all, p.DoneAt)
		}
		switch p.PartID {
		case store.UnitPart:
			units = append(units, p.DoneAt)
		case content.PartDo:
			labs = append(labs, p.DoneAt)
		case content.PartQuiz:
			quizzes = append(quizzes, p.DoneAt)
		case content.PartInterview:
			interviews = append(interviews, p.DoneAt)
		default:
			parts = append(parts, p.DoneAt)
		}
	}
	var reviews []time.Time
	for _, d := range st.days {
		if d.Reviews > 0 {
			reviews = append(reviews, civilOf(d.Day).in(st.loc))
		}
	}

	var out []Badge
	add := func(id, title, how string, have, need int, at time.Time) {
		b := Badge{ID: id, Title: title, How: how, Have: min(have, need), Need: need, Earned: have >= need}
		if b.Earned {
			b.At = &at
		}
		out = append(out, b)
	}
	count := func(id, title, how string, times []time.Time, need int) {
		var at time.Time
		if len(times) >= need {
			at = times[need-1]
		}
		add(id, title, how, len(times), need, at)
	}

	count("first-step", "First step", "Finish your first part", all, 1)
	count("unit-1", "First unit", "Finish 1 unit", units, 1)
	count("unit-10", "Ten units", "Finish 10 units", units, 10)
	count("unit-50", "Fifty units", "Finish 50 units", units, 50)
	count("unit-100", "Hundred units", "Finish 100 units", units, 100)
	for _, n := range []int{3, 7, 30, 100} {
		var at time.Time
		if d, ok := st.run.reached[n]; ok {
			at = d.in(st.loc)
		}
		add(fmt.Sprintf("streak-%d", n), fmt.Sprintf("%d-day streak", n), fmt.Sprintf("Learn %d days in a row", n), st.run.Best, n, at)
	}
	count("quiz-10", "Quiz regular", "Pass 10 unit quizzes", quizzes, 10)
	count("lab-1", "First crown", "Pass 1 lab", labs, 1)
	count("lab-10", "Ten crowns", "Pass 10 labs", labs, 10)
	count("review-5", "Good memory", "Finish a review on 5 days", reviews, 5)
	count("interview-10", "Interview ready", "Go through the interview questions of 10 units", interviews, 10)

	const bigXP = 1000
	var at time.Time
	total := 0
	for _, d := range st.days {
		if total += d.XP; total >= bigXP {
			at = civilOf(d.Day).in(st.loc)
			break
		}
	}
	add("xp-1000", "1000 XP", "Earn 1000 XP", total, bigXP, at)
	return out
}
