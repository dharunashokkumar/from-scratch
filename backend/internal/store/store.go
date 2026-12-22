// Package store defines the learner-data model and the persistence interface.
//
// SKELETON (owned by platform core). Implementations:
//   - store/pg:  Postgres via pgx/v5, migrations embedded (backend/internal/store/pg/migrations/*.sql)
//   - store/mem: in-memory fake for unit tests (same semantics, goroutine-safe)
//
// All tokens/secrets are stored as SHA-256 hex hashes; raw values never touch
// the database. Every method is scoped by user where it makes sense: callers
// pass the user id, implementations never leak other users' rows.
package store

import (
	"context"
	"errors"
	"time"
)

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict") // e.g. duplicate email
)

type Role string

const (
	RoleOwner   Role = "owner"
	RoleLearner Role = "learner"
)

type User struct {
	ID           int64
	Email        string // lower-cased
	Name         string
	PasswordHash string // argon2id PHC string
	Role         Role
	CreatedAt    time.Time
}

// Session is a browser login (cookie holds the raw token).
type Session struct {
	TokenHash string
	UserID    int64
	ExpiresAt time.Time
	CreatedAt time.Time
}

// APIToken is a bearer token for the CLI, MCP and the agent WebSocket.
type APIToken struct {
	ID         int64
	UserID     int64
	Name       string // e.g. "cli on laptop"
	TokenHash  string
	CreatedAt  time.Time
	LastUsedAt *time.Time
	RevokedAt  *time.Time
}

type DeviceStatus string

const (
	DevicePending  DeviceStatus = "pending"
	DeviceApproved DeviceStatus = "approved"
	DeviceDenied   DeviceStatus = "denied"
	DeviceConsumed DeviceStatus = "consumed" // token already handed out
)

// DeviceCode backs the CLI device-code login (RFC 8628 style).
type DeviceCode struct {
	DeviceCodeHash string // hash of the secret the CLI polls with
	UserCode       string // short code shown to the human, e.g. "WDJB-MJHT"
	UserID         *int64 // set on approve
	Status         DeviceStatus
	ClientName     string
	ExpiresAt      time.Time
	CreatedAt      time.Time
}

type ProgressStatus string

const (
	ProgressStarted   ProgressStatus = "started"
	ProgressCompleted ProgressStatus = "completed"
)

type Progress struct {
	UserID    int64
	LessonID  string
	Status    ProgressStatus
	UpdatedAt time.Time
}

// Skill levels 0-4: unseen, seen, can explain, can implement, interview-ready.
const (
	SkillUnseen = iota
	SkillSeen
	SkillCanExplain
	SkillCanImplement
	SkillInterviewReady
)

var SkillLevelNames = []string{"unseen", "seen", "can explain", "can implement", "interview-ready"}

type Evidence struct {
	At     time.Time `json:"at"`
	Source string    `json:"source"` // "quiz", "lab", "interview", "agent", "manual"
	Ref    string    `json:"ref"`    // lesson id, attempt id, ...
	Note   string    `json:"note"`
}

type Skill struct {
	UserID    int64
	SkillID   string
	Level     int
	Evidence  []Evidence // newest last
	UpdatedAt time.Time
}

type QuizAttempt struct {
	ID        int64
	UserID    int64
	LessonID  string
	Score     float64 // 0..1
	Correct   int
	Total     int
	Answers   []string
	CreatedAt time.Time
}

type LabResult struct {
	ID          int64
	UserID      int64
	LessonID    string
	LabID       string
	Passed      bool
	StepsPassed int
	StepsTotal  int
	Output      string // trimmed log
	CreatedAt   time.Time
}

// PracticeAttempt is one timed run of a browser practice set. State is the
// JSON owned by package practice; the store never looks inside it.
type PracticeAttempt struct {
	ID          int64
	UserID      int64
	LessonID    string
	LabID       string
	StartedAt   time.Time
	Deadline    time.Time
	SubmittedAt *time.Time // nil while the attempt is open
	Version     int        // set by the store; an update must carry the version it read
	State       []byte
}

// Learner event kinds.
const (
	EventQuestion = "question"
	EventStuck    = "stuck"
	EventExplain  = "explain"
	EventNote     = "note"
	EventResult   = "result" // record_result via MCP
)

type LearnerEvent struct {
	ID        int64
	UserID    int64
	Kind      string
	LessonID  string
	Body      string
	Score     *float64
	CreatedAt time.Time
}

type ProposalStatus string

const (
	ProposalOpen     ProposalStatus = "open"
	ProposalApproved ProposalStatus = "approved"
	ProposalRejected ProposalStatus = "rejected"
)

// Proposal is a change suggested by a learner's Claude via propose_change; the
// owner reviews it in the UI. Approval records a decision only; applying the
// change to the repo is done by the builder (branch -> review -> deploy).
type Proposal struct {
	ID         int64
	UserID     int64
	Kind       string // "lesson" | "lab" | "quiz" | "interview" | "ui" | "feature" | "fix"
	Target     string // lesson id or path
	Content    string // diff or full content
	Reason     string
	Status     ProposalStatus
	ReviewerID *int64
	ReviewNote string
	CreatedAt  time.Time
	DecidedAt  *time.Time
}

type JobStatus string

const (
	JobQueued    JobStatus = "queued"
	JobRunning   JobStatus = "running"
	JobDone      JobStatus = "done"
	JobFailed    JobStatus = "failed"
	JobCancelled JobStatus = "cancelled"
)

// Job kinds created by website buttons.
const (
	JobExplainDeeper = "explain-deeper"
	JobStuck         = "stuck"
	JobMakeLab       = "make-lab"
	JobInterview     = "interview" // AI-pair interview turn
	JobAsk           = "ask"       // free-form question
)

// Job is work for the learner's local agent (`fromscratch agent` runs claude -p).
type Job struct {
	ID         int64
	UserID     int64
	Kind       string
	LessonID   string
	Prompt     string // full prompt sent to claude -p
	Status     JobStatus
	Output     string // accumulated stdout
	Error      string
	CreatedAt  time.Time
	StartedAt  *time.Time
	FinishedAt *time.Time
}

type ChangelogEntry struct {
	ID        int64
	UserID    *int64
	Kind      string // "proposal", "deploy", "content", "system"
	Summary   string
	Ref       string
	CreatedAt time.Time
}

// Store is the persistence interface. Implementations must be goroutine-safe.
type Store interface {
	// Users
	CreateUser(ctx context.Context, u *User) error // sets ID, CreatedAt; ErrConflict on dup email
	UserByID(ctx context.Context, id int64) (*User, error)
	UserByEmail(ctx context.Context, email string) (*User, error)
	CountUsers(ctx context.Context) (int, error) // first user becomes owner

	// Browser sessions
	CreateSession(ctx context.Context, s *Session) error
	SessionUser(ctx context.Context, tokenHash string, now time.Time) (*User, error) // ErrNotFound if missing/expired
	DeleteSession(ctx context.Context, tokenHash string) error

	// API tokens
	CreateAPIToken(ctx context.Context, t *APIToken) error
	TokenUser(ctx context.Context, tokenHash string) (*User, *APIToken, error) // ErrNotFound if missing/revoked; touches LastUsedAt
	ListAPITokens(ctx context.Context, userID int64) ([]APIToken, error)
	RevokeAPIToken(ctx context.Context, userID, tokenID int64) error

	// Device-code login
	CreateDeviceCode(ctx context.Context, d *DeviceCode) error
	DeviceByUserCode(ctx context.Context, userCode string) (*DeviceCode, error)
	DeviceByHash(ctx context.Context, deviceCodeHash string) (*DeviceCode, error)
	SetDeviceStatus(ctx context.Context, deviceCodeHash string, status DeviceStatus, userID *int64) error

	// Progress + skills
	SetProgress(ctx context.Context, p *Progress) error // upsert
	ListProgress(ctx context.Context, userID int64) ([]Progress, error)
	// RaiseSkill sets level = max(current, level) and appends evidence.
	RaiseSkill(ctx context.Context, userID int64, skillID string, level int, ev Evidence) error
	ListSkills(ctx context.Context, userID int64) ([]Skill, error)

	// Attempts + results
	AddQuizAttempt(ctx context.Context, a *QuizAttempt) error
	ListQuizAttempts(ctx context.Context, userID int64, lessonID string, limit int) ([]QuizAttempt, error) // lessonID "" = all
	AddLabResult(ctx context.Context, r *LabResult) error
	ListLabResults(ctx context.Context, userID int64, lessonID string, limit int) ([]LabResult, error)

	// Practice attempts
	// CreatePracticeAttempt sets ID and Version; ErrConflict when the learner
	// already has an open attempt on that lab.
	CreatePracticeAttempt(ctx context.Context, a *PracticeAttempt) error
	// LatestPracticeAttempt: the newest attempt of the learner on labID, or ErrNotFound.
	LatestPracticeAttempt(ctx context.Context, userID int64, labID string) (*PracticeAttempt, error)
	// UpdatePracticeAttempt writes SubmittedAt and State if a.Version is still
	// current and bumps it; else ErrConflict (read again and retry).
	UpdatePracticeAttempt(ctx context.Context, a *PracticeAttempt) error

	// Learner events
	AddEvent(ctx context.Context, e *LearnerEvent) error
	// ListEvents: newest first; query "" = all, else case-insensitive substring on body/lesson.
	ListEvents(ctx context.Context, userID int64, query string, limit int) ([]LearnerEvent, error)

	// Proposals (review queue)
	AddProposal(ctx context.Context, p *Proposal) error
	ListProposals(ctx context.Context, status ProposalStatus, limit int) ([]Proposal, error) // status "" = all
	GetProposal(ctx context.Context, id int64) (*Proposal, error)
	DecideProposal(ctx context.Context, id, reviewerID int64, status ProposalStatus, note string) error

	// Jobs
	CreateJob(ctx context.Context, j *Job) error
	GetJob(ctx context.Context, userID, id int64) (*Job, error)
	ListJobs(ctx context.Context, userID int64, limit int) ([]Job, error)
	// ClaimNextJob atomically moves the oldest queued job of the user to running.
	ClaimNextJob(ctx context.Context, userID int64) (*Job, error) // ErrNotFound if none
	AppendJobOutput(ctx context.Context, id int64, chunk string) error
	FinishJob(ctx context.Context, id int64, status JobStatus, errMsg string) error
	// RequeueStale puts running jobs started before cutoff back to queued (agent died).
	RequeueStale(ctx context.Context, cutoff time.Time) (int, error)

	// Changelog
	AddChangelog(ctx context.Context, c *ChangelogEntry) error
	ListChangelog(ctx context.Context, limit int) ([]ChangelogEntry, error)

	// Preferences, XP, finished parts, reviews and tutor messages (game.go).
	GameStore

	// Personal plans and lessons for one learner (coach.go).
	CoachStore

	Ping(ctx context.Context) error
	Close()
}
