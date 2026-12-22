package store

import (
	"context"
	"time"
)

// Job kinds of the coach: the learner's own Claude Code works on their path.
const (
	JobPathInterview = "path-interview" // one turn of the first talk
	JobCoach         = "coach"          // look at the results, adjust the plan
	JobWriteLesson   = "write-lesson"   // a lesson for this learner only
)

// Plan states.
const (
	PlanNone   = ""
	PlanAsking = "asking" // the interview is running
	PlanReady  = "ready"
)

// Who made a plan.
const (
	PlanByClaude  = "claude"
	PlanByGeneral = "general" // the fixed questions, for learners without Claude Code
)

// Turn is one line of the interview. Text is untrusted plain text.
type Turn struct {
	Who     string   `json:"who"` // coach | learner
	Text    string   `json:"text"`
	Choices []string `json:"choices,omitempty"`
}

// PlanItem is one lesson of a plan, in order. Why is untrusted plain text.
type PlanItem struct {
	LessonID string `json:"lesson"`
	Why      string `json:"why,omitempty"`
}

// Plan is the personal part of a learner's path. It comes before the path
// they chose.
type Plan struct {
	UserID    int64
	Status    string
	MadeBy    string
	Talk      []Turn
	Summary   string
	Items     []PlanItem
	JobID     int64  // the job this plan waits for, 0 = none
	Problem   string // why the last job gave nothing, "" = fine
	Auto      bool   // the learner allowed a daily look in the background
	CoachedAt *time.Time
	Version   int64
	UpdatedAt time.Time
}

// Own lesson states.
const (
	OwnWriting = "writing"
	OwnReady   = "ready"
	OwnFailed  = "failed"
)

// OwnLesson is a lesson written for one learner. All text is untrusted.
type OwnLesson struct {
	ID        int64
	UserID    int64
	Topic     string
	Why       string
	Title     string
	Body      string // markdown
	Practice  string // practice.yaml
	Status    string
	Problem   string
	JobID     int64
	Tries     int
	CreatedAt time.Time
}

// CoachStore is the part of Store used by package coach. Every method is
// scoped to one user.
type CoachStore interface {
	GetPlan(ctx context.Context, userID int64) (*Plan, error) // ErrNotFound when there is none
	// SavePlan inserts p (Version 0) or replaces the stored plan if p.Version
	// is still current; else ErrConflict (read again). It sets the new Version.
	SavePlan(ctx context.Context, p *Plan) error

	// AddOwnLesson stores l and sets its ID, unless the user already has max
	// lessons created at or after since. false means the limit was reached.
	AddOwnLesson(ctx context.Context, l *OwnLesson, since time.Time, max int) (added bool, err error)
	// UpdateOwnLesson writes everything but Topic, Why and CreatedAt if the
	// lesson is still "writing" and waits for job fromJob; else ErrConflict.
	UpdateOwnLesson(ctx context.Context, l *OwnLesson, fromJob int64) error
	// ListOwnLessons returns all of them, oldest first.
	ListOwnLessons(ctx context.Context, userID int64) ([]OwnLesson, error)
	DeleteOwnLesson(ctx context.Context, userID, id int64) error // ErrNotFound when not theirs
}
