// Package learn holds the learning rules shared by the web UI, the API and the
// MCP server: how views, quizzes, labs, teach-backs, mocks and drills move the
// skills map. The rules are docs/harness/DESIGN.md section 2.2 (see rules.go):
//
//	view lesson                  -> skills >= 1 (seen), progress started
//	quiz / teach-check >= 70     -> 1 -> 2 (can explain)
//	lab passed (<= 1 hint)       -> 2 -> 3 (can implement), progress completed
//	No-AI mock / drill >= 67     -> 3 -> 4 (interview-ready), >= 7 days after 3
//	failed recheck / mock < 33   -> down 1 (floor 1)
//	max one raise above 1 per skill per session (SessionWindow)
//
// Levels are recomputed from evidence markers (EffectiveLevel), because the
// store can only raise a stored level.
package learn

import (
	"context"
	"fmt"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

type Service struct {
	Store store.Store
	Now   func() time.Time
}

func New(s store.Store) *Service { return &Service{Store: s, Now: time.Now} }

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// SkillChange is what one result did to one skill.
type SkillChange struct {
	Skill  string `json:"skill"`
	From   int    `json:"from"`
	To     int    `json:"to"`
	Reason string `json:"reason,omitempty" jsonschema:"why the level moved, or why it did not"`
}

// apply runs the level rules for check c on every skill and stores evidence.
// Evidence is written for every level change and for every check on a skill
// already at level >= 1 (a failed check on an unseen skill leaves no row).
func (s *Service) apply(ctx context.Context, userID int64, skills []string, c check, source, ref, notes string) ([]SkillChange, error) {
	if len(skills) == 0 {
		return nil, nil
	}
	have, err := s.skillMap(ctx, userID)
	if err != nil {
		return nil, err
	}
	now := s.now()
	out := make([]SkillChange, 0, len(skills))
	seen := map[string]bool{}
	for _, id := range skills {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		var h history
		if sk, ok := have[id]; ok {
			h = historyOf(&sk)
		}
		to, why := decide(h, c, now)
		out = append(out, SkillChange{Skill: id, From: h.level, To: to, Reason: why})
		write := to != h.level || (c.kind != kindView && h.level >= 1)
		if !write {
			continue
		}
		ev := store.Evidence{At: now, Source: source, Ref: ref,
			Note: markerNote(h.level, to, c.passed(), c.score, c.kind != kindView, notes)}
		if err := s.Store.RaiseSkill(ctx, userID, id, to, ev); err != nil {
			return out, err
		}
	}
	return out, nil
}

func (s *Service) skillMap(ctx context.Context, userID int64) (map[string]store.Skill, error) {
	sk, err := s.Store.ListSkills(ctx, userID)
	if err != nil {
		return nil, err
	}
	m := make(map[string]store.Skill, len(sk))
	for _, x := range sk {
		m[x.SkillID] = x
	}
	return m, nil
}

// Levels returns the learner's effective level per skill id (skills never
// touched are absent, i.e. 0).
func (s *Service) Levels(ctx context.Context, userID int64) (map[string]int, error) {
	sk, err := s.Store.ListSkills(ctx, userID)
	if err != nil {
		return nil, err
	}
	m := make(map[string]int, len(sk))
	for _, x := range sk {
		m[x.SkillID] = EffectiveLevel(x)
	}
	return m, nil
}

func (s *Service) progress(ctx context.Context, userID int64, lessonID string, st store.ProgressStatus) error {
	// Never downgrade completed -> started.
	if st == store.ProgressStarted {
		ps, err := s.Store.ListProgress(ctx, userID)
		if err != nil {
			return err
		}
		for _, p := range ps {
			if p.LessonID == lessonID && p.Status == store.ProgressCompleted {
				return nil
			}
		}
	}
	return s.Store.SetProgress(ctx, &store.Progress{UserID: userID, LessonID: lessonID, Status: st, UpdatedAt: s.now()})
}

// Viewed records that the learner opened a lesson: progress started, skills
// 0 -> 1. Views of skills already seen add no evidence.
func (s *Service) Viewed(ctx context.Context, userID int64, l *content.Lesson) error {
	if err := s.progress(ctx, userID, l.ID, store.ProgressStarted); err != nil {
		return err
	}
	_, err := s.apply(ctx, userID, l.Skills, check{kind: kindView}, "view", l.ID, "")
	return err
}

// SubmitQuiz scores a website quiz, stores the attempt and applies the quiz
// rule (score >= 70 -> can explain).
func (s *Service) SubmitQuiz(ctx context.Context, userID int64, l *content.Lesson, answers []string) (content.QuizResult, error) {
	if l.Quiz == nil {
		return content.QuizResult{}, fmt.Errorf("lesson %s has no quiz", l.ID)
	}
	res := content.ScoreQuiz(l.Quiz, answers)
	a := &store.QuizAttempt{UserID: userID, LessonID: l.ID, Score: res.Score, Correct: res.Correct, Total: res.Total, Answers: answers, CreatedAt: s.now()}
	if err := s.Store.AddQuizAttempt(ctx, a); err != nil {
		return res, err
	}
	pct := int(res.Score*100 + 0.5)
	_, err := s.apply(ctx, userID, l.Skills, check{kind: KindQuiz, score: pct}, "quiz",
		fmt.Sprintf("%s#%d", l.ID, a.ID), fmt.Sprintf("website quiz %d/%d", res.Correct, res.Total))
	return res, err
}

// LabResult stores a website/CLI lab run (its checker decides Passed) and
// applies the lab rule (2 -> 3); a pass also completes the lesson.
func (s *Service) LabResult(ctx context.Context, userID int64, l *content.Lesson, r *store.LabResult) error {
	r.UserID, r.LessonID, r.CreatedAt = userID, l.ID, s.now()
	if err := s.Store.AddLabResult(ctx, r); err != nil {
		return err
	}
	score := 0
	if r.Passed {
		score = 100
	} else if r.StepsTotal > 0 {
		score = 100 * r.StepsPassed / r.StepsTotal
	}
	if r.Passed {
		if err := s.progress(ctx, userID, l.ID, store.ProgressCompleted); err != nil {
			return err
		}
	}
	_, err := s.apply(ctx, userID, l.Skills, check{kind: KindLab, score: score, labPass: r.Passed}, "lab",
		fmt.Sprintf("%s#%d", l.ID, r.ID), fmt.Sprintf("lab %s passed=%d/%d", r.LabID, r.StepsPassed, r.StepsTotal))
	return err
}

// RecordResult is the old single-lesson entry point, kept for the web UI's
// interview self-grade. kind is any kind NormalizeKind accepts (interview ->
// mock, explain -> teach-check); score keeps its old meaning: 0..1, values
// above 1 are percentages. New code calls Record.
func (s *Service) RecordResult(ctx context.Context, userID int64, l *content.Lesson, kind string, score float64, notes string) error {
	if score > 1 {
		score /= 100
	}
	if score < 0 {
		score = 0
	}
	if score > 1 {
		score = 1
	}
	k, ok := NormalizeKind(kind)
	if !ok {
		return fmt.Errorf("unknown result kind %q", kind)
	}
	_, err := s.record(ctx, userID, Target{Raw: l.ID, Kind: TargetLesson, Lesson: l, Skills: l.Skills},
		Result{Target: l.ID, Kind: k, Score: int(score*100 + 0.5), Notes: notes})
	return err
}
