package game

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
)

// facts is everything a message may say. Only real values go in.
type facts struct {
	seed       int // changes every day and differs between learners
	name       string
	started    bool // any XP ever
	streak     int
	restUsed   bool // yesterday was the forgiven day
	daysAway   int  // whole days without XP before today
	xpToday    int
	goal       int
	dueReviews int
	weak       *Weak
	next       *Next
	pathDone   bool // the path has units and all of them are finished
	partsLeft  int  // required parts left in next's unit
	partsDone  int  // required parts done in next's unit
}

func (s *Service) nudgeFor(ctx context.Context, userID int64, st *state, due int) (m Message, ok bool, err error) {
	u, err := s.Store.UserByID(ctx, userID)
	if err != nil {
		return m, false, fmt.Errorf("load learner: %w", err)
	}
	weak, err := s.weak(ctx, userID, st.lib)
	if err != nil {
		return m, false, err
	}
	f := facts{
		seed: int(st.today) + int(userID), name: firstName(u.Name),
		started: st.run.started || len(st.units) > 0, streak: st.run.Streak, restUsed: st.run.rest[st.today-1],
		xpToday: st.run.xp[st.today], goal: st.prefs.DailyXP, dueReviews: due, next: st.next(),
	}
	if st.run.started && st.today > st.run.last {
		f.daysAway = int(st.today - st.run.last - 1)
	}
	if len(weak) > 0 {
		f.weak = &weak[0]
	}
	if f.next != nil {
		for _, p := range f.next.Lesson.Parts {
			switch {
			case p.Optional:
			case st.done[f.next.Lesson.ID][p.ID]:
				f.partsDone++
			default:
				f.partsLeft++
			}
		}
	}
	f.pathDone = f.next == nil && st.pathDone()
	m, ok = nudge(f)
	m.At = st.now
	return m, ok, nil
}

// firstName is a short, clean first word of the learner's name, or "".
func firstName(s string) string {
	w, _, _ := strings.Cut(cleanText(s), " ")
	if strings.ContainsAny(w, "@{}") || utf8.RuneCountInString(w) > 24 {
		return ""
	}
	return w
}

// situations lists what fits f, by priority: a single one for special days,
// otherwise several that take turns. Empty when there is nothing true to say.
func situations(f facts) []situation {
	switch {
	case f.pathDone && f.dueReviews == 0:
		return []situation{sitPathDone}
	case !f.started && f.next != nil:
		return []situation{sitFirstDay}
	case f.xpToday >= f.goal:
		return []situation{sitGoalMet}
	case f.xpToday == 0 && f.daysAway >= 2 && f.next != nil:
		return []situation{sitBack}
	case f.xpToday == 0 && f.restUsed && f.streak > 0 && f.next != nil:
		return []situation{sitRest}
	}
	var out []situation
	if f.dueReviews > 0 {
		out = append(out, sitReviews)
	}
	if f.weak != nil {
		out = append(out, sitWeak)
	}
	if f.next != nil {
		if f.partsDone > 0 && f.partsLeft == 1 {
			out = append(out, sitUnitNearly)
		}
		if f.xpToday > 0 && f.goal-f.xpToday <= partXP(f.next.Part) {
			out = append(out, sitNearGoal)
		}
		if f.streak >= 2 {
			out = append(out, sitStreak)
		}
		if len(out) == 0 {
			out = append(out, sitNext)
		}
	}
	return out
}

func partXP(p *content.Part) int {
	if p.Kind == content.PartQuiz {
		return XPQuiz
	}
	return XPPart
}

// nudge picks one message: the same all day while nothing changes, another one
// tomorrow. ok is false when no message fits (a library without parts).
func nudge(f facts) (m Message, ok bool) {
	sits := situations(f)
	if len(sits) == 0 {
		return m, false
	}
	sit := sits[f.seed%len(sits)]
	list := texts[sit]
	// Divide first, so that the text also changes when the situations take turns.
	text := list[(f.seed/len(sits))%len(list)]

	m.From = FromSystem
	var kv []string
	set := func(k, v string) { kv = append(kv, "{"+k+"}", v) }
	name := ""
	if f.name != "" {
		name = ", " + f.name
	}
	set("name", name)
	set("streak", count(f.streak, "day"))
	set("away", count(f.daysAway, "day"))
	set("today", fmt.Sprint(f.xpToday))
	set("goal", fmt.Sprint(f.goal))
	set("left", fmt.Sprint(f.goal-f.xpToday))
	set("reviews", count(f.dueReviews, "question"))
	if f.next != nil {
		m.LessonID = f.next.Lesson.ID
		set("unit", plain(f.next.Lesson.Title))
		set("part", plain(f.next.Part.Title))
		set("worth", fmt.Sprint(partXP(f.next.Part)))
		time := ""
		if n := f.next.Part.Minutes; n > 0 {
			time = " It takes about " + count(n, "minute") + "."
		}
		set("time", time)
	}
	if sit == sitWeak {
		m.LessonID = f.weak.LessonID
		set("weak", plain(f.weak.Title))
		set("score", fmt.Sprint(f.weak.Score))
	}
	if sit == sitReviews || sit == sitPathDone {
		m.LessonID = ""
	}
	m.Text = strings.NewReplacer(kv...).Replace(text)
	return m, true
}

// plain drops markdown code marks from a title.
func plain(s string) string { return strings.ReplaceAll(cleanText(s), "`", "") }

func count(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}
