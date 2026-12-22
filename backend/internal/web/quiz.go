package web

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/learn"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

type quizQ struct {
	Idx     int
	Type    string
	Q       string
	Options []string
}

type quizForm struct {
	L         *content.Lesson
	CSRF      string
	Questions []quizQ
}

func newQuizForm(l *content.Lesson, csrf string) *quizForm {
	f := &quizForm{L: l, CSRF: csrf}
	for i, q := range l.Quiz.Questions {
		f.Questions = append(f.Questions, quizQ{Idx: i, Type: q.Type, Q: q.Q, Options: q.Options})
	}
	return f
}

type quizRow struct {
	N       int
	Q       string
	Correct bool
	Given   string
	Want    string
	Explain string
}

type quizResult struct {
	L         *content.Lesson
	Score     int // percent
	Correct   int
	Total     int
	Passed    bool
	Rows      []quizRow
	Changes   []string // "chmod: seen -> can explain"
	SkillNote string
}

type quizPageData struct {
	Form   *quizForm
	Result *quizResult
}

func (s *Server) quizPage(w http.ResponseWriter, r *http.Request) {
	l := s.lesson(r, r.PathValue("id"))
	if l == nil || l.Quiz == nil {
		s.notFound(w, r)
		return
	}
	v := s.newView(r, "Quiz: "+l.Title, nil)
	v.D = &quizPageData{Form: newQuizForm(l, v.CSRF)}
	s.render(w, r, http.StatusOK, "quiz", v)
}

// quizAnswers reads one raw answer per question: q<i> for mcq/short (and for
// order typed as "2,0,1"), or q<i>_p1..q<i>_pN selects for order.
func quizAnswers(r *http.Request, q *content.Quiz) []string {
	out := make([]string, len(q.Questions))
	for i, qq := range q.Questions {
		v := strings.TrimSpace(r.PostFormValue(fmt.Sprintf("q%d", i)))
		if qq.Type == "order" && v == "" {
			parts := make([]string, 0, len(qq.Options))
			for p := 1; p <= len(qq.Options); p++ {
				x := strings.TrimSpace(r.PostFormValue(fmt.Sprintf("q%d_p%d", i, p)))
				if x == "" {
					parts = nil
					break
				}
				parts = append(parts, x)
			}
			v = strings.Join(parts, ",")
		}
		if len(v) > 500 {
			v = v[:500]
		}
		out[i] = v
	}
	return out
}

// describeAnswer turns a raw answer into readable text for the result.
func describeAnswer(q content.Question, raw string) string {
	if raw == "" {
		return "(no answer)"
	}
	opt := func(s string) string {
		i, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil || i < 0 || i >= len(q.Options) {
			return s
		}
		return q.Options[i]
	}
	switch q.Type {
	case "mcq":
		return opt(raw)
	case "order":
		parts := strings.Split(raw, ",")
		for i := range parts {
			parts[i] = opt(parts[i])
		}
		return strings.Join(parts, " → ")
	}
	return raw
}

func (s *Server) quizPost(w http.ResponseWriter, r *http.Request) {
	l := s.lesson(r, r.PathValue("id"))
	if l == nil || l.Quiz == nil {
		s.notFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		s.badRequest(w, r, "Could not read the answers.")
		return
	}
	u := auth.UserFrom(r.Context())
	ctx := r.Context()
	before, err := s.skillLevels(r, u)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	answers := quizAnswers(r, l.Quiz)
	res, err := s.d.Learn.SubmitQuiz(ctx, u.ID, l, answers)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	after, err := s.skillLevels(r, u)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := &quizResult{L: l, Score: int(res.Score*100 + 0.5), Correct: res.Correct, Total: res.Total, Passed: res.Score >= learn.PassScore}
	for i, q := range l.Quiz.Questions {
		row := quizRow{N: i + 1, Q: q.Q, Given: describeAnswer(q, answers[i])}
		if i < len(res.PerQ) {
			row.Correct, row.Want, row.Explain = res.PerQ[i].Correct, res.PerQ[i].Want, res.PerQ[i].Explain
		}
		out.Rows = append(out.Rows, row)
	}
	for _, sk := range l.Skills {
		if after[sk] > before[sk] {
			out.Changes = append(out.Changes, fmt.Sprintf("%s: %s → %s", sk, levelName(before[sk]), levelName(after[sk])))
		}
	}
	switch {
	case len(out.Changes) > 0:
		out.SkillNote = "Your skills map moved up."
	case out.Passed:
		out.SkillNote = "Passed. Your skills for this lesson were already at \"can explain\" or higher."
	default:
		out.SkillNote = fmt.Sprintf("Score %d%% or more to move these skills to \"can explain\".", int(learn.PassScore*100))
	}
	if isHX(r) {
		s.fragment(w, r, http.StatusOK, "quiz-result", out)
		return
	}
	v := s.newView(r, "Quiz: "+l.Title, nil)
	v.D = &quizPageData{Form: newQuizForm(l, v.CSRF), Result: out}
	s.render(w, r, http.StatusOK, "quiz", v)
}

func (s *Server) skillLevels(r *http.Request, u *store.User) (map[string]int, error) {
	return s.d.Learn.Levels(r.Context(), u.ID)
}
