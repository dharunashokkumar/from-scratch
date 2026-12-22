package web

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/learn"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

type ivQ struct {
	Idx       int
	Question  string
	Mode      string
	Answer    template.HTML
	FollowUps []string
	Fallback  bool // generated from the lesson, no model answer
}

// interviewQuestions returns the lesson's interview.md questions, or one
// generated question when the lesson has none.
func interviewQuestions(l *content.Lesson) []ivQ {
	var out []ivQ
	for i, q := range l.Interview {
		out = append(out, ivQ{Idx: i, Question: q.Question, Mode: q.Mode, Answer: q.Answer, FollowUps: q.FollowUps})
	}
	if len(out) == 0 {
		out = append(out, ivQ{Question: fmt.Sprintf("Explain \"%s\" to an interviewer, from zero, in under two minutes.", l.Title), Mode: "no-ai", Fallback: true, Answer: l.Sections["interview"]})
	}
	return out
}

func normMode(m string) string {
	if m == "ai-pair" {
		return "ai-pair"
	}
	return "no-ai"
}

type interviewData struct {
	L           *content.Lesson
	Mode        string
	Questions   []ivQ
	AgentOnline bool
	CSRF        string
}

func (s *Server) lessonInterview(w http.ResponseWriter, r *http.Request) {
	l := s.lesson(r, r.PathValue("id"))
	if l == nil {
		s.notFound(w, r)
		return
	}
	u := auth.UserFrom(r.Context())
	v := s.newView(r, "Interview: "+l.Title, nil)
	v.D = &interviewData{L: l, Mode: normMode(r.URL.Query().Get("mode")), Questions: interviewQuestions(l), AgentOnline: s.d.Jobs.AgentOnline(u.ID), CSRF: v.CSRF}
	s.render(w, r, http.StatusOK, "interview", v)
}

type hubItem struct {
	L         *content.Lesson
	Questions []ivQ
}

type hubGroup struct {
	Track *content.Track
	Items []hubItem
}

type hubData struct {
	Mode   string
	Groups []hubGroup
	Count  int
}

func (s *Server) interviewHub(w http.ResponseWriter, r *http.Request) {
	d := &hubData{Mode: normMode(r.URL.Query().Get("mode"))}
	for _, t := range s.lib().Tracks {
		g := hubGroup{Track: t}
		for _, l := range t.Lessons {
			qs := interviewQuestions(l)
			g.Items = append(g.Items, hubItem{L: l, Questions: qs})
			d.Count += len(qs)
		}
		if len(g.Items) > 0 {
			d.Groups = append(d.Groups, g)
		}
	}
	s.render(w, r, http.StatusOK, "interview_hub", s.newView(r, "Interview practice", d))
}

type gradeResult struct {
	Grade string
	Text  string
}

func (s *Server) interviewGrade(w http.ResponseWriter, r *http.Request) {
	l := s.lesson(r, r.PathValue("id"))
	if l == nil {
		s.notFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		s.badRequest(w, r, "Could not read the form.")
		return
	}
	u := auth.UserFrom(r.Context())
	qs := interviewQuestions(l)
	i, err := strconv.Atoi(r.PostFormValue("q"))
	if err != nil || i < 0 || i >= len(qs) {
		s.badRequest(w, r, "Unknown interview question.")
		return
	}
	grade := r.PostFormValue("grade")
	scores := map[string]float64{"nailed": 1, "partly": 0.5, "no": 0}
	sc, ok := scores[grade]
	if !ok {
		s.badRequest(w, r, "Pick how it went.")
		return
	}
	answer := strings.TrimSpace(r.PostFormValue("answer"))
	if len(answer) > maxQuestion {
		answer = answer[:maxQuestion]
	}
	body := fmt.Sprintf("interview self-grade (no-ai): %s | Q: %s", grade, qs[i].Question)
	if answer != "" {
		body += " | A: " + answer
	}
	if err := s.d.Store.AddEvent(r.Context(), &store.LearnerEvent{UserID: u.ID, Kind: store.EventNote, LessonID: l.ID, Body: body, Score: &sc, CreatedAt: s.now()}); err != nil {
		s.fail(w, r, err)
		return
	}
	res := gradeResult{Grade: grade}
	switch grade {
	case "nailed":
		out, err := s.d.Learn.Record(r.Context(), u.ID, s.d.Lib(), learn.Result{Target: l.ID, Kind: "mock", Score: 100, Notes: "no-ai self-graded nailed: " + qs[i].Question})
		if err != nil {
			s.fail(w, r, err)
			return
		}
		res.Text = "Recorded as a No-AI mock answer. " + describeChanges(out.Changes)
	case "partly":
		res.Text = "Recorded. Read the model answer once more, then try the follow-ups out loud."
	default:
		res.Text = "Recorded. Go back to the lesson's Picture and Learn sections, or press \"I'm stuck\" there."
	}
	if isHX(r) {
		s.fragment(w, r, http.StatusOK, "grade-result", res)
		return
	}
	seeOther(w, r, "/lessons/"+l.ID+"/interview?mode=no-ai")
}

// describeChanges says, in one or two sentences, what a result did to the
// skills map (interview-ready needs a passed lab first and a repeat a week later).
func describeChanges(cs []learn.SkillChange) string {
	var up, same []string
	for _, c := range cs {
		if c.To > c.From {
			up = append(up, fmt.Sprintf("%s is now %s", c.Skill, store.SkillLevelNames[c.To]))
		} else {
			same = append(same, c.Skill)
		}
	}
	var b strings.Builder
	if len(up) > 0 {
		b.WriteString(strings.Join(up, "; ") + ". ")
	}
	if len(same) > 0 {
		b.WriteString("No level change for " + strings.Join(same, ", ") + ". ")
	}
	notReady := false
	for _, c := range cs {
		if c.To < store.SkillInterviewReady {
			notReady = true
		}
	}
	if notReady {
		b.WriteString("Interview-ready needs the lab passed first, then a No-AI answer like this again at least a week later.")
	}
	return strings.TrimSpace(b.String())
}
