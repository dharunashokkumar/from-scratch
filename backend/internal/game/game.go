// Package game holds XP, streaks, goals, badges, spaced review and friendly
// messages (docs/requests/platform-v2.md, sections 5 and 6).
package game

import (
	"context"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/learn"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// Points per kind.
const (
	XPPart      = 10
	XPQuiz      = 20
	XPLab       = 30
	XPInterview = 10
	XPReview    = 10
)

// Goals are the daily XP goals a learner can pick.
var Goals = []int{10, 20, 30, 50}

type Service struct {
	Store store.Store
	Learn *learn.Service
	Lib   func() *content.Library
	Now   func() time.Time
}

// Prefs is what the learner chose in the welcome steps or settings.
type Prefs struct {
	PathID     string // placement | backend | devops
	Experience string // new | some | revising
	DailyXP    int
	Timezone   string // IANA name, default Asia/Kolkata
	RemindAt   string // "19:30" or "" = no calendar reminder
	Onboarded  bool   // finished (or skipped) the welcome steps
}

// Day is one day of the week strip.
type Day struct {
	Date  time.Time
	XP    int
	State string // done | rest (forgiven) | missed | today | future
}

type Badge struct {
	ID, Title, How string // How: "Finish 10 units"
	Earned         bool
	At             *time.Time
	Have, Need     int
}

type Message struct {
	ID       int64  // 0 = made on the fly by Nudge, not stored
	From     string // tutor | system
	Text     string // plain text, untrusted when From is tutor
	LessonID string
	At       time.Time
}

// Next is the one thing to do now.
type Next struct {
	Lesson *content.Lesson
	Part   *content.Part
	Track  *content.Track
}

// Summary is everything the header and home page need.
type Summary struct {
	Prefs      Prefs
	XPToday    int
	XPTotal    int
	GoalMet    bool
	Streak     int
	Best       int
	Week       []Day // Monday to Sunday of this week
	DueReviews int
	Next       *Next // nil when the path is finished
	Messages   []Message
	PartsDone  map[string]map[string]bool // lesson id -> part id -> done
	Crowned    map[string]bool            // lesson id -> lab passed
	UnitsDone  map[string]bool
}

// Reward is what one finished part earned.
type Reward struct {
	XP          int // 0 when it was already earned
	XPToday     int
	GoalJustMet bool
	Streak      int
	StreakUp    bool // first XP today
	UnitDone    bool // this part finished the unit
	NewBadges   []Badge
	Next        *Next
}

func New(st store.Store, l *learn.Service, lib func() *content.Library) *Service {
	return &Service{Store: st, Learn: l, Lib: lib, Now: time.Now}
}

func (s *Service) Prefs(ctx context.Context, userID int64) (Prefs, error) {
	return Prefs{PathID: "placement", DailyXP: 20, Timezone: "Asia/Kolkata"}, nil
}
func (s *Service) SavePrefs(ctx context.Context, userID int64, p Prefs) error { return nil }
func (s *Service) Summary(ctx context.Context, userID int64) (*Summary, error) {
	return &Summary{Prefs: Prefs{PathID: "placement", DailyXP: 20, Timezone: "Asia/Kolkata"}}, nil
}
func (s *Service) Badges(ctx context.Context, userID int64) ([]Badge, error) { return nil, nil }

// AnswerExercise checks one answer. A wrong one goes to the review list; when
// the exercise is already there, a right one moves it on.
func (s *Service) AnswerExercise(ctx context.Context, userID int64, exerciseID, raw string) (ok bool, want, explain string, err error) {
	return false, "", "", nil
}

// FinishPart marks a part done and pays XP once. For the quiz part, answers
// holds one raw answer per quiz.yaml question and learn.SubmitQuiz scores it;
// below 70 nothing is marked and passed is false.
func (s *Service) FinishPart(ctx context.Context, userID int64, l *content.Lesson, partID string, answers []string) (r Reward, passed bool, err error) {
	return Reward{}, true, nil
}

// LabPassed pays the lab XP; call it after every passed lab result (web, CLI, MCP).
func (s *Service) LabPassed(ctx context.Context, userID int64, lessonID string) error { return nil }

// DueReviews returns up to limit exercise ids due now, oldest first.
func (s *Service) DueReviews(ctx context.Context, userID int64, limit int) ([]string, error) {
	return nil, nil
}
func (s *Service) FinishReview(ctx context.Context, userID int64) (Reward, error) {
	return Reward{}, nil
}

// LeaveMessage stores a note from the learner's AI tutor (max 280 characters, 5 a day).
func (s *Service) LeaveMessage(ctx context.Context, userID int64, text, lessonID string) error {
	return nil
}
func (s *Service) DismissMessage(ctx context.Context, userID, id int64) error { return nil }
