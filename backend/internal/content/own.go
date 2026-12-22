package content

import (
	"fmt"
	"maps"
	"strings"
)

// Lessons written for one learner by their own AI. The text is untrusted: raw
// HTML is off in the renderer, no D2 is run and nothing is read from disk.

// OwnTrack is the id of the track that holds a learner's plan.
const OwnTrack = "mine"

const (
	ownMaxBytes     = 40 << 10
	ownMinWords     = 350
	ownMaxWords     = 2600
	ownMinExercises = 4
	ownMaxExercises = 14
)

// BuildOwn makes a lesson from markdown (sections "Why it matters",
// "Understand it simply" and "Learn", ideas as ### headings) and a
// practice.yaml text. problems is empty when the lesson is good.
func BuildOwn(id, title, body, practice string) (l *Lesson, problems []string) {
	bad := func(f string, a ...any) { problems = append(problems, fmt.Sprintf(f, a...)) }
	if len(body) > ownMaxBytes || len(practice) > ownMaxBytes {
		return nil, []string{"the lesson is too long"}
	}
	title = strings.Join(strings.Fields(title), " ")
	if n := len([]rune(title)); n < 3 || n > 90 {
		bad("the title needs 3 to 90 characters")
	}
	l = &Lesson{ID: id, Title: title, Track: OwnTrack, Level: 1, Body: body, source: sectionSources(body)}
	for _, k := range []string{"why", "simply", "learn"} {
		if strings.TrimSpace(l.source[k]) == "" {
			bad("the section %q is missing", "## "+SectionTitles[k])
		}
	}
	if len(problems) > 0 {
		return nil, problems
	}
	n := 0
	for _, c := range parseSection(l.source["learn"], nil, newLessonIDs()).learnChunks() {
		if c.head != "" { // text before the first heading is no idea
			n++
		}
	}
	if n < 3 {
		bad("Learn has %d ### headings, it needs 3 or more", n)
	}
	xs, ps := parsePractice([]byte(practice), "exercises", l)
	for _, p := range ps {
		if p.Severity == SevError {
			bad("exercises: %s", p.Msg)
		}
	}
	types := map[string]bool{}
	for _, x := range xs {
		types[x.Type] = true
	}
	if !hasError(ps) && (len(xs) < ownMinExercises || len(xs) > ownMaxExercises || len(types) < 2) {
		bad("it needs %d to %d exercises of at least 2 types, it has %d of %d", ownMinExercises, ownMaxExercises, len(xs), len(types))
	}
	if len(problems) > 0 {
		return nil, problems
	}
	l.practice = xs
	renderLesson(l)
	words := 0
	for i := range l.Parts {
		words += wordsOf(l.Parts[i].Cards)
		l.Minutes += l.Parts[i].Minutes
	}
	if words < ownMinWords || words > ownMaxWords {
		return nil, []string{fmt.Sprintf("the lesson has %d words, it needs %d to %d", words, ownMinWords, ownMaxWords)}
	}
	return l, nil
}

// WithOwn is lib plus a first track with the learner's plan. lib and its
// lessons are not changed. An empty plan gives lib back.
func (lib *Library) WithOwn(title, summary string, plan []*Lesson) *Library {
	if len(plan) == 0 {
		return lib
	}
	t := &Track{ID: OwnTrack, Title: title, Summary: summary, Lessons: plan}
	out := &Library{Root: lib.Root, Lessons: maps.Clone(lib.Lessons)}
	if out.Lessons == nil {
		out.Lessons = map[string]*Lesson{}
	}
	for _, l := range plan {
		t.Order = append(t.Order, l.ID)
		out.Lessons[l.ID] = l
	}
	out.Tracks = append([]*Track{t}, lib.Tracks...)
	for _, p := range lib.Paths {
		c := *p
		c.Sections = append([]PathSection{{Title: "Your plan", TrackIDs: []string{OwnTrack}, Tracks: []*Track{t}}}, p.Sections...)
		out.Paths = append(out.Paths, &c)
	}
	return out
}
