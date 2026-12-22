package store

import (
	"context"
	"time"
)

// Prefs is what a learner chose in the welcome steps or settings. The game
// package owns the defaults and the validation.
type Prefs struct {
	UserID     int64
	PathID     string
	Experience string
	DailyXP    int
	Timezone   string // IANA name
	RemindAt   string // "19:30" or ""
	Onboarded  bool
	UpdatedAt  time.Time
}

// XP event kinds. Each (user, kind, ref) is paid once.
const (
	XPKindPart      = "part"      // ref: <lesson id>/<part id>
	XPKindQuiz      = "quiz"      // ref: lesson id
	XPKindLab       = "lab"       // ref: lesson id
	XPKindInterview = "interview" // ref: lesson id
	XPKindReview    = "review"    // ref: the learner's date, 2026-12-22
)

// XPEvent is one payment. Day is the learner's calendar day when it was
// earned, as midnight UTC of that date: a later timezone change never moves
// a day that is already in the history.
type XPEvent struct {
	ID        int64
	UserID    int64
	Kind      string
	Ref       string
	XP        int
	Day       time.Time
	CreatedAt time.Time
}

// XPDay is the total of one day.
type XPDay struct {
	Day     time.Time // midnight UTC of the learner's date
	XP      int
	Reviews int // review sessions finished that day (0 or 1)
}

// UnitPart is the part id of the row that says "the whole unit is finished".
// It stays when a lesson is later cut into different parts.
const UnitPart = "*"

// PartDone is one finished part of a lesson.
type PartDone struct {
	UserID   int64
	LessonID string
	PartID   string // see, learn-1, do, quiz, interview or UnitPart
	DoneAt   time.Time
}

// ReviewItem is one exercise the learner got wrong, waiting to come back.
type ReviewItem struct {
	UserID     int64
	ExerciseID string
	Stage      int // 0.. index into the review intervals
	DueAt      time.Time
	UpdatedAt  time.Time
}

// LearnerMessage is a note on the learner's home page, written by their AI tutor.
// Body is untrusted plain text.
type LearnerMessage struct {
	ID          int64
	UserID      int64
	Body        string
	LessonID    string
	CreatedAt   time.Time
	DismissedAt *time.Time
}

// GameStore is the part of Store used by package game. Every method is scoped
// to one user.
type GameStore interface {
	GetPrefs(ctx context.Context, userID int64) (*Prefs, error) // ErrNotFound when never saved
	SavePrefs(ctx context.Context, p *Prefs) error              // upsert

	// AddXP writes e unless (user, kind, ref) exists. inserted tells which; it
	// is true exactly once however many callers race. dayXP is the total of
	// e.Day right after this call.
	AddXP(ctx context.Context, e *XPEvent) (inserted bool, dayXP int, err error)
	// ListXPDays returns the days with any XP, oldest first.
	ListXPDays(ctx context.Context, userID int64) ([]XPDay, error)

	// MarkPart stores a finished part; false when it was already there (the
	// first DoneAt is kept).
	MarkPart(ctx context.Context, p *PartDone) (inserted bool, err error)
	// ListParts returns every finished part, oldest first.
	ListParts(ctx context.Context, userID int64) ([]PartDone, error)

	PutReview(ctx context.Context, r *ReviewItem) error // upsert
	GetReview(ctx context.Context, userID int64, exerciseID string) (*ReviewItem, error)
	// MoveReview sets the stage and due time if the item is still at stage from
	// and due at now; false when another call moved it first.
	MoveReview(ctx context.Context, userID int64, exerciseID string, from, to int, now, due time.Time) (bool, error)
	// DropReview removes an item that is still at stage from and due at now.
	DropReview(ctx context.Context, userID int64, exerciseID string, from int, now time.Time) (bool, error)
	// ListDueReviews returns items due at now, oldest due first.
	ListDueReviews(ctx context.Context, userID int64, now time.Time, limit int) ([]ReviewItem, error)

	// AddMessage stores m unless the user already has max messages created at or
	// after since (dismissed ones count). false means the limit was reached.
	AddMessage(ctx context.Context, m *LearnerMessage, since time.Time, max int) (added bool, err error)
	// ListMessages returns messages that are not dismissed, newest first.
	ListMessages(ctx context.Context, userID int64, limit int) ([]LearnerMessage, error)
	// DismissMessage: ErrNotFound when the message is not this user's. Dismissing twice is fine.
	DismissMessage(ctx context.Context, userID, id int64) error
}
