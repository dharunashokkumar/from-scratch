package coach

import (
	"context"
	"slices"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// The general interview: fixed questions and fixed rules, for everybody who
// does not use Claude Code.

// When the first interview is.
const (
	SoonMonth   = "month"
	SoonQuarter = "quarter"
	SoonLater   = "later"
)

// General is what the learner answered.
type General struct {
	When  string   // SoonMonth, SoonQuarter, SoonLater
	Known []string // track ids they say they know
	Worry string   // track id that worries them most, "" = none
}

// maxChecks is how many known tracks get two questions.
const maxChecks = 4

// Check is one question that tests a claim to know a track.
type Check struct {
	Track *content.Track
	E     *content.Exercise
}

// tracksOf lists the tracks of a path in order.
func tracksOf(lib *content.Library, pathID string) []*content.Track {
	p := lib.Path(pathID)
	if p == nil {
		if len(lib.Paths) == 0 {
			return lib.Tracks
		}
		p = lib.Paths[0] // as the map does
	}
	var out []*content.Track
	for _, sec := range p.Sections {
		out = append(out, sec.Tracks...)
	}
	return out
}

// Tracks lists what the questions of the general interview offer.
func (s *Service) Tracks(ctx context.Context, userID int64) ([]*content.Track, error) {
	p, err := s.Game.Prefs(ctx, userID)
	if err != nil {
		return nil, err
	}
	return tracksOf(s.Lib(), p.PathID), nil
}

// Checks picks two questions per known track: one from its first third and
// one from its middle. The same answers always give the same questions.
func (s *Service) Checks(known []string) []Check {
	var out []Check
	n := 0
	for _, t := range s.Lib().Tracks {
		if !slices.Contains(known, t.ID) || n == maxChecks || len(t.Lessons) == 0 {
			continue
		}
		var got []Check
		for _, from := range []int{len(t.Lessons) / 4, len(t.Lessons) / 2} {
			for i := from; i < len(t.Lessons); i++ {
				e := checkFrom(t.Lessons[i])
				if e != nil && (len(got) == 0 || got[0].E.ID != e.ID) {
					got = append(got, Check{t, e})
					break
				}
			}
		}
		if len(got) == 2 {
			out = append(out, got...)
			n++
		}
	}
	return out
}

func checkFrom(l *content.Lesson) *content.Exercise {
	for i := range l.Parts {
		for _, c := range l.Parts[i].Cards {
			if c.Kind == content.CardQuiz && c.Exercise != nil && c.Exercise.Type == content.QuizMCQ {
				return c.Exercise
			}
		}
	}
	return nil
}

// SaveGeneral makes the plan from the answers. right[i] tells whether the
// answer to Checks(g.Known)[i] was right; a track is known when both were.
func (s *Service) SaveGeneral(ctx context.Context, userID int64, g General, right []bool) error {
	p, err := s.free(ctx, userID)
	if err != nil {
		return err
	}
	sum, err := s.Game.Summary(ctx, userID)
	if err != nil {
		return err
	}
	lib := s.Lib()
	known, claimed := map[string]bool{}, map[string]bool{}
	for _, id := range g.Known {
		claimed[id] = true
	}
	for i, c := range s.Checks(g.Known) {
		if i%2 == 0 {
			known[c.Track.ID] = i+1 < len(right) && right[i] && right[i+1]
		}
	}
	path := tracksOf(lib, sum.Prefs.PathID)
	p.Items = generalItems(lib, path, known, sum.UnitsDone, g)
	p.Status, p.MadeBy, p.JobID, p.Problem, p.Talk = store.PlanReady, store.PlanByGeneral, 0, "", nil
	p.Summary = generalSummary(path, known, claimed, g)
	return s.save(ctx, p)
}

const (
	perTrack = 6
	maxPlan  = 16
)

func generalItems(lib *content.Library, path []*content.Track, known, done map[string]bool, g General) []store.PlanItem {
	type pick struct {
		t   *content.Track
		why string
	}
	var picks []pick
	seen := map[string]bool{}
	var add func(id, why string)
	add = func(id, why string) {
		t := lib.Track(id)
		if t == nil || seen[id] || known[id] {
			return
		}
		seen[id] = true
		for _, pre := range t.Prerequisites { // what it builds on comes first
			add(pre, "Comes first: "+t.Title+" builds on it")
		}
		picks = append(picks, pick{t, why})
	}
	started := false // the first open track of the path teaches the basics
	first := func() {
		for _, t := range path {
			if !started && !known[t.ID] {
				started = true
				add(t.ID, "The next step on your path")
			}
		}
	}
	if g.When == SoonMonth {
		add(g.Worry, "You said this worries you most")
		add("interview-rounds", "Your interview is close: know the rounds")
		add("aptitude", "Most first rounds test this")
		first()
	} else {
		first()
		if g.When == SoonLater { // time enough for one more step of the path
			for _, t := range path {
				if n := len(picks); !seen[t.ID] && !known[t.ID] {
					if add(t.ID, "The next step on your path"); len(picks) > n {
						break
					}
				}
			}
		}
		add(g.Worry, "You said this worries you most")
	}
	for _, t := range path {
		add(t.ID, "The next step on your path")
	}
	var out []store.PlanItem
	for _, x := range picks {
		n := 0
		for _, l := range x.t.Lessons {
			if done[l.ID] || n == perTrack || len(out) == maxPlan {
				continue
			}
			it := store.PlanItem{LessonID: l.ID}
			if n == 0 {
				it.Why = x.why
			}
			out = append(out, it)
			n++
		}
	}
	return out
}

func generalSummary(path []*content.Track, known, claimed map[string]bool, g General) string {
	s := "This plan starts with the basics of your path, step by step."
	if g.When == SoonMonth {
		s = "Your interview is close, so this plan starts with what brings the most in a short time."
	}
	var skip, check string
	for _, t := range path {
		switch {
		case known[t.ID]:
			skip += ", " + t.Title
		case claimed[t.ID]:
			check += ", " + t.Title
		}
	}
	if skip != "" {
		s += " You showed that you know: " + skip[2:] + ". It comes later, as revision."
	}
	if check != "" {
		s += " Worth a second look: " + check[2:] + "."
	}
	return s
}
