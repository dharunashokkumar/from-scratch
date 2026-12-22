package content

import (
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func realLibrary(t *testing.T) *Library {
	t.Helper()
	lib, ps, err := Load(filepath.Join("..", "..", "..", "content"), Options{NoD2: true})
	if err != nil {
		t.Skip("no content tree here:", err)
	}
	for _, p := range ps {
		if p.Severity == SevError {
			t.Errorf("%s: %s", p.Path, p.Msg)
		}
	}
	return lib
}

// Every lesson of the real library is cut into parts of a sane size and
// nothing of the text gets lost on the way.
func TestPartsOfTheRealLibrary(t *testing.T) {
	t.Parallel()
	lib := realLibrary(t)
	var perLesson, perCard []int
	for _, l := range lib.AllLessons() {
		see, learn := 0, 0
		n := 0
		for _, p := range l.Parts {
			w := wordsOf(p.Cards)
			switch p.Kind {
			case PartSee:
				see++
			case PartLearn:
				learn++
			}
			n++
			if strings.TrimSpace(p.Title) == "" || strings.ContainsAny(p.Title, "`*#") && p.Kind != PartLearn {
				t.Errorf("%s %s: bad title %q", l.ID, p.ID, p.Title)
			}
			longest := 0 // a single trace may be this long: it is never cut
			for _, c := range p.Cards {
				longest = max(longest, c.words)
			}
			if w > 900 && w-longest > partMax {
				t.Errorf("%s %s: %d words in one part", l.ID, p.ID, w)
			}
			if p.Minutes < 1 {
				t.Errorf("%s %s: no minutes", l.ID, p.ID)
			}
			for _, c := range p.Cards {
				if c.Kind != CardRead {
					continue
				}
				perCard = append(perCard, c.words)
				if c.words > 400 && c.units > 1 {
					t.Errorf("%s %s: card %q has %d words in %d units", l.ID, p.ID, c.Title, c.words, c.units)
				}
			}
		}
		perLesson = append(perLesson, n)
		if see == 0 || learn == 0 {
			t.Errorf("%s: see=%d learn=%d", l.ID, see, learn)
		}
		for i := range l.Parts {
			if l.Part(l.Parts[i].ID) != &l.Parts[i] {
				t.Errorf("%s: part id %s twice", l.ID, l.Parts[i].ID)
			}
		}

		// Lost text: rendered words of the sections against those of the cards.
		dm := map[string]*Diagram{}
		for i := range l.Diagrams {
			dm[l.Diagrams[i].File] = &l.Diagrams[i]
		}
		doc := parseSection(l.source["learn"], dm, newLessonIDs()) // diagrams are no words
		sum := 0
		for _, p := range l.Parts {
			if p.Kind == PartLearn {
				for _, c := range p.Cards {
					sum += c.words + words(c.head)
				}
			}
		}
		if total := words(doc.plain(doc.blocks()...)); sum != total {
			t.Errorf("%s: learn has %d words, its cards %d", l.ID, total, sum)
		}
	}
	sort.Ints(perLesson)
	sort.Ints(perCard)
	q := func(a []int, f float64) int { return a[int(f*float64(len(a)-1))] }
	t.Logf("lessons %d: parts min %d median %d max %d", len(perLesson), perLesson[0], q(perLesson, .5), q(perLesson, 1))
	t.Logf("cards %d: words median %d p90 %d max %d", len(perCard), q(perCard, .5), q(perCard, .9), q(perCard, 1))
	if len(lib.Paths) == 0 || lib.Paths[0].Sections[0].Tracks[0] == nil {
		t.Error("no learning paths")
	}
}

func TestCheckExercise(t *testing.T) {
	t.Parallel()
	opts := []string{"a", "b", "c"}
	for _, c := range []struct {
		e    Exercise
		raw  string
		ok   bool
		want string
	}{
		{Exercise{Type: "mcq", Options: opts, Answer: 1}, "1", true, "b"},
		{Exercise{Type: "mcq", Options: opts, Answer: 1}, "", false, "b"},
		{Exercise{Type: "fill", Options: opts, Answer: 0}, "0", true, "a"},
		{Exercise{Type: "output", Options: opts, Answer: 2}, "1", false, "c"},
		{Exercise{Type: "truefalse", Answer: false}, "false", true, "False"},
		{Exercise{Type: "truefalse", Answer: false}, "", false, "False"},
		{Exercise{Type: "order", Options: opts, Answer: []int{2, 0, 1}}, "2,0,1", true, "c -> a -> b"},
		{Exercise{Type: "order", Options: opts, Answer: []int{2, 0, 1}}, "0,1,2", false, "c -> a -> b"},
		{Exercise{Type: "match", Pairs: [][2]string{{"k", "1"}, {"s", "2"}}}, "0,1", true, "k = 1; s = 2"},
		{Exercise{Type: "match", Pairs: [][2]string{{"k", "1"}, {"s", "2"}}}, "1,0", false, "k = 1; s = 2"},
		{Exercise{Type: "match", Pairs: [][2]string{{"k", "1"}, {"s", "2"}}}, "0", false, "k = 1; s = 2"},
		{Exercise{Type: "short", Answer: []string{"ls -l"}}, " LS  -l ", true, "ls -l"},
	} {
		if ok, want := CheckExercise(&c.e, c.raw); ok != c.ok || want != c.want {
			t.Errorf("%s %q: got %v %q, want %v %q", c.e.Type, c.raw, ok, want, c.ok, c.want)
		}
	}
}

func TestNormaliseExerciseRefusals(t *testing.T) {
	t.Parallel()
	two := []string{"a", "b"}
	for name, e := range map[string]Exercise{
		"index out of range": {Type: "mcq", Options: two, Answer: 2},
		"no blank":           {Type: "fill", Q: "x", Options: two, Answer: 0},
		"no code":            {Type: "output", Options: two, Answer: 0},
		"text for bool":      {Type: "truefalse", Answer: "yes"},
		"index twice":        {Type: "order", Options: two, Answer: []any{0, 0}},
		"negative index":     {Type: "order", Options: two, Answer: []any{0, -1}},
		"same right side":    {Type: "match", Pairs: [][2]string{{"a", "x"}, {"b", "x"}}},
		"unknown":            {Type: "essay"},
	} {
		if normaliseExercise(&e) == "" {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestExercisesFollowTheirChunk(t *testing.T) {
	t.Parallel()
	l := &Lesson{ID: "x", Title: "X", source: map[string]string{
		"why": "Because.", "picture": "Look.", "simply": "🏠 **Picture.** A box.\n\nWithout it, things break.",
		"learn": "### 1. One `a`\n\nFirst text.\n\n### 2. Two\n\nSecond text.\n",
	}}
	buildParts(l, []Exercise{{ID: "x/2", After: "Two", Type: "truefalse"}, {ID: "x/1", After: "one a", Type: "truefalse"}, {ID: "x/s", After: "see", Type: "truefalse"}})
	var got []string
	for _, p := range l.Parts {
		for _, c := range p.Cards {
			if c.Exercise != nil {
				got = append(got, p.ID+":"+c.Exercise.ID)
			} else if p.Kind == PartLearn {
				got = append(got, c.Title)
			}
		}
	}
	want := "see:x/s|One a|learn-1:x/1|Two|learn-1:x/2"
	if s := strings.Join(got, "|"); s != want {
		t.Errorf("got  %s\nwant %s", s, want)
	}
}
