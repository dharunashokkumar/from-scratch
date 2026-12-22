package game

import (
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/learn"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/mem"
)

// A learner who follows Next through the loader's own parts finishes every
// unit; wrong quiz answers come back as exercises the library knows.
func TestLoadedLibrary(t *testing.T) {
	t.Parallel()
	lib, _, err := content.Load(filepath.Join("..", "content", "testdata"), content.Options{NoD2: true})
	if err != nil {
		t.Fatal(err)
	}
	st := mem.New()
	u := &store.User{Email: "asha@example.com"}
	if err := st.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 21, 4, 30, 0, 0, time.UTC)
	s := New(st, learn.New(st), func() *content.Library { return lib })
	s.Now = func() time.Time { return at }
	s.Learn.Now = s.Now

	units := map[string]bool{}
	for steps := 0; ; steps++ {
		sum, err := s.Summary(ctx, u.ID)
		if err != nil {
			t.Fatal(err)
		}
		n := sum.Next
		if n == nil {
			break
		}
		if steps > 200 {
			t.Fatalf("no end: still at %s/%s", n.Lesson.ID, n.Part.ID)
		}
		var answers []string
		if n.Part.Kind == content.PartQuiz {
			if _, passed, err := s.FinishPart(ctx, u.ID, n.Lesson, n.Part.ID, nil); err != nil || passed {
				t.Fatalf("empty quiz answers: passed %v err %v", passed, err)
			}
			for _, q := range n.Lesson.Quiz.Questions {
				answers = append(answers, rightAnswer(t, q))
			}
		}
		r, passed, err := s.FinishPart(ctx, u.ID, n.Lesson, n.Part.ID, answers)
		if err != nil || !passed || r.XP == 0 {
			t.Fatalf("%s/%s: %+v passed %v err %v", n.Lesson.ID, n.Part.ID, r, passed, err)
		}
		if r.UnitDone {
			units[n.Lesson.ID] = true
		}
	}
	if len(units) == 0 || len(units) != len(pathUnits(lib, DefaultPath)) {
		t.Fatalf("finished units: %v", units)
	}
	at = at.Add(24 * time.Hour)
	if ids, err := s.DueReviews(ctx, u.ID, 0); err != nil || len(ids) == 0 {
		t.Fatalf("wrong quiz answers are not due the next day: %v %v", ids, err)
	}
}

func rightAnswer(t *testing.T, q content.Question) string {
	t.Helper()
	switch a := q.Answer.(type) {
	case int:
		return strconv.Itoa(a)
	case []string:
		return a[0]
	case []int:
		s := ""
		for i, x := range a {
			if i > 0 {
				s += ","
			}
			s += strconv.Itoa(x)
		}
		return s
	}
	t.Fatalf("answer %T", q.Answer)
	return ""
}
