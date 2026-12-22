// Package pg is the Postgres implementation of store.Store (pgx/v5).
//
// Open connects; Migrate applies the embedded migrations (migrations/*.sql).
// Semantics match store/mem exactly; both run the storetest suite.
package pg

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// DefaultLimit is used when a List* call passes limit <= 0.
const DefaultLimit = 100

// MaxLimit caps every List* call.
const MaxLimit = 1000

// Store implements store.Store on a pgx connection pool.
type Store struct {
	pool *pgxpool.Pool
}

var _ store.Store = (*Store)(nil)

// Open connects to databaseURL and pings it. It does not migrate.
func Open(ctx context.Context, databaseURL string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("pg: parse url: %w", err)
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("pg: connect: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("pg: ping: %w", err)
	}
	return &Store{pool: pool}, nil
}

// Pool exposes the underlying pool (health checks, admin tooling).
func (s *Store) Pool() *pgxpool.Pool { return s.pool }

func (s *Store) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }

func (s *Store) Close() { s.pool.Close() }

// ---------- helpers ----------

func now() time.Time { return time.Now().UTC().Truncate(time.Microsecond) }

func norm(t time.Time) time.Time {
	if t.IsZero() {
		return now()
	}
	return t.UTC().Truncate(time.Microsecond)
}

func limitOf(n int) int {
	if n <= 0 {
		return DefaultLimit
	}
	if n > MaxLimit {
		return MaxLimit
	}
	return n
}

// mapErr turns driver errors into store sentinels.
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return store.ErrNotFound
	}
	var pe *pgconn.PgError
	if errors.As(err, &pe) {
		switch pe.Code {
		case "23505": // unique_violation
			return store.ErrConflict
		case "23503": // foreign_key_violation: referenced user etc. does not exist
			return store.ErrNotFound
		}
	}
	return err
}

func jsonText(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// ---------- users ----------

const userCols = "id, email, name, password_hash, role, created_at"

func scanUser(row pgx.Row) (*store.User, error) {
	var u store.User
	var role string
	if err := row.Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &role, &u.CreatedAt); err != nil {
		return nil, mapErr(err)
	}
	u.Role = store.Role(role)
	return &u, nil
}

func (s *Store) CreateUser(ctx context.Context, u *store.User) error {
	email := strings.ToLower(strings.TrimSpace(u.Email))
	if u.Role == "" {
		u.Role = store.RoleLearner
	}
	if u.Role != store.RoleOwner && u.Role != store.RoleLearner {
		return fmt.Errorf("store: invalid role %q", u.Role)
	}
	created := norm(u.CreatedAt)
	err := s.pool.QueryRow(ctx,
		`INSERT INTO users (email, name, password_hash, role, created_at)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		email, u.Name, u.PasswordHash, string(u.Role), created).Scan(&u.ID)
	if err != nil {
		return mapErr(err)
	}
	u.Email = email
	u.CreatedAt = created
	return nil
}

func (s *Store) UserByID(ctx context.Context, id int64) (*store.User, error) {
	return scanUser(s.pool.QueryRow(ctx, "SELECT "+userCols+" FROM users WHERE id = $1", id))
}

func (s *Store) UserByEmail(ctx context.Context, email string) (*store.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	return scanUser(s.pool.QueryRow(ctx, "SELECT "+userCols+" FROM users WHERE lower(email) = $1", email))
}

func (s *Store) CountUsers(ctx context.Context) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&n)
	return n, mapErr(err)
}

// ---------- sessions ----------

func (s *Store) CreateSession(ctx context.Context, sess *store.Session) error {
	created := norm(sess.CreatedAt)
	_, err := s.pool.Exec(ctx,
		`INSERT INTO sessions (token_hash, user_id, expires_at, created_at) VALUES ($1, $2, $3, $4)`,
		sess.TokenHash, sess.UserID, sess.ExpiresAt, created)
	if err != nil {
		return mapErr(err)
	}
	sess.CreatedAt = created
	sess.ExpiresAt = sess.ExpiresAt.UTC().Truncate(time.Microsecond)
	return nil
}

func (s *Store) SessionUser(ctx context.Context, tokenHash string, at time.Time) (*store.User, error) {
	return scanUser(s.pool.QueryRow(ctx,
		`SELECT u.id, u.email, u.name, u.password_hash, u.role, u.created_at
		   FROM sessions s JOIN users u ON u.id = s.user_id
		  WHERE s.token_hash = $1 AND s.expires_at > $2`, tokenHash, at))
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := s.pool.Exec(ctx, "DELETE FROM sessions WHERE token_hash = $1", tokenHash)
	return mapErr(err)
}

// ---------- API tokens ----------

const tokenCols = "id, user_id, name, token_hash, created_at, last_used_at, revoked_at"

func scanToken(row pgx.Row, t *store.APIToken) error {
	return row.Scan(&t.ID, &t.UserID, &t.Name, &t.TokenHash, &t.CreatedAt, &t.LastUsedAt, &t.RevokedAt)
}

func (s *Store) CreateAPIToken(ctx context.Context, t *store.APIToken) error {
	created := norm(t.CreatedAt)
	err := s.pool.QueryRow(ctx,
		`INSERT INTO api_tokens (user_id, name, token_hash, created_at) VALUES ($1, $2, $3, $4) RETURNING id`,
		t.UserID, t.Name, t.TokenHash, created).Scan(&t.ID)
	if err != nil {
		return mapErr(err)
	}
	t.CreatedAt = created
	t.LastUsedAt = nil
	t.RevokedAt = nil
	return nil
}

func (s *Store) TokenUser(ctx context.Context, tokenHash string) (*store.User, *store.APIToken, error) {
	var u store.User
	var role string
	var t store.APIToken
	err := s.pool.QueryRow(ctx,
		`WITH t AS (
		     UPDATE api_tokens SET last_used_at = $2
		      WHERE token_hash = $1 AND revoked_at IS NULL
		  RETURNING `+tokenCols+`)
		 SELECT u.id, u.email, u.name, u.password_hash, u.role, u.created_at,
		        t.id, t.user_id, t.name, t.token_hash, t.created_at, t.last_used_at, t.revoked_at
		   FROM t JOIN users u ON u.id = t.user_id`, tokenHash, now()).
		Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &role, &u.CreatedAt,
			&t.ID, &t.UserID, &t.Name, &t.TokenHash, &t.CreatedAt, &t.LastUsedAt, &t.RevokedAt)
	if err != nil {
		return nil, nil, mapErr(err)
	}
	u.Role = store.Role(role)
	return &u, &t, nil
}

func (s *Store) ListAPITokens(ctx context.Context, userID int64) ([]store.APIToken, error) {
	rows, err := s.pool.Query(ctx,
		"SELECT "+tokenCols+" FROM api_tokens WHERE user_id = $1 ORDER BY created_at DESC, id DESC", userID)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []store.APIToken{}
	for rows.Next() {
		var t store.APIToken
		if err := scanToken(rows, &t); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, mapErr(rows.Err())
}

func (s *Store) RevokeAPIToken(ctx context.Context, userID, tokenID int64) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE api_tokens SET revoked_at = COALESCE(revoked_at, $3) WHERE id = $1 AND user_id = $2`,
		tokenID, userID, now())
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return store.ErrNotFound
	}
	return nil
}

// ---------- device codes ----------

const deviceCols = "device_code_hash, user_code, user_id, status, client_name, expires_at, created_at"

func scanDevice(row pgx.Row) (*store.DeviceCode, error) {
	var d store.DeviceCode
	var status string
	if err := row.Scan(&d.DeviceCodeHash, &d.UserCode, &d.UserID, &status, &d.ClientName, &d.ExpiresAt, &d.CreatedAt); err != nil {
		return nil, mapErr(err)
	}
	d.Status = store.DeviceStatus(status)
	return &d, nil
}

func validDeviceStatus(st store.DeviceStatus) bool {
	switch st {
	case store.DevicePending, store.DeviceApproved, store.DeviceDenied, store.DeviceConsumed:
		return true
	}
	return false
}

func (s *Store) CreateDeviceCode(ctx context.Context, d *store.DeviceCode) error {
	userCode := strings.ToUpper(strings.TrimSpace(d.UserCode))
	if d.Status == "" {
		d.Status = store.DevicePending
	}
	if !validDeviceStatus(d.Status) {
		return fmt.Errorf("store: invalid device status %q", d.Status)
	}
	created := norm(d.CreatedAt)
	_, err := s.pool.Exec(ctx,
		`INSERT INTO device_codes (device_code_hash, user_code, user_id, status, client_name, expires_at, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		d.DeviceCodeHash, userCode, d.UserID, string(d.Status), d.ClientName, d.ExpiresAt, created)
	if err != nil {
		return mapErr(err)
	}
	d.UserCode = userCode
	d.CreatedAt = created
	d.ExpiresAt = d.ExpiresAt.UTC().Truncate(time.Microsecond)
	return nil
}

func (s *Store) DeviceByUserCode(ctx context.Context, userCode string) (*store.DeviceCode, error) {
	userCode = strings.ToUpper(strings.TrimSpace(userCode))
	return scanDevice(s.pool.QueryRow(ctx, "SELECT "+deviceCols+" FROM device_codes WHERE user_code = $1", userCode))
}

func (s *Store) DeviceByHash(ctx context.Context, hash string) (*store.DeviceCode, error) {
	return scanDevice(s.pool.QueryRow(ctx, "SELECT "+deviceCols+" FROM device_codes WHERE device_code_hash = $1", hash))
}

// SetDeviceStatus enforces the transitions pending -> approved|denied and
// approved -> consumed atomically; anything else is store.ErrConflict.
func (s *Store) SetDeviceStatus(ctx context.Context, hash string, status store.DeviceStatus, userID *int64) error {
	if !validDeviceStatus(status) {
		return fmt.Errorf("store: invalid device status %q", status)
	}
	tag, err := s.pool.Exec(ctx,
		`UPDATE device_codes
		    SET status = $2, user_id = COALESCE($3, user_id)
		  WHERE device_code_hash = $1
		    AND ((status = 'pending'  AND $2 IN ('approved', 'denied'))
		      OR (status = 'approved' AND $2 = 'consumed'))`,
		hash, string(status), userID)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 1 {
		return nil
	}
	if _, err := s.DeviceByHash(ctx, hash); err != nil {
		return err
	}
	return store.ErrConflict
}

// ---------- progress + skills ----------

func (s *Store) SetProgress(ctx context.Context, p *store.Progress) error {
	updated := norm(p.UpdatedAt)
	_, err := s.pool.Exec(ctx,
		`INSERT INTO progress (user_id, lesson_id, status, updated_at) VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id, lesson_id) DO UPDATE SET status = EXCLUDED.status, updated_at = EXCLUDED.updated_at`,
		p.UserID, p.LessonID, string(p.Status), updated)
	if err != nil {
		return mapErr(err)
	}
	p.UpdatedAt = updated
	return nil
}

func (s *Store) ListProgress(ctx context.Context, userID int64) ([]store.Progress, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT user_id, lesson_id, status, updated_at FROM progress WHERE user_id = $1 ORDER BY lesson_id`, userID)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []store.Progress{}
	for rows.Next() {
		var p store.Progress
		var st string
		if err := rows.Scan(&p.UserID, &p.LessonID, &st, &p.UpdatedAt); err != nil {
			return nil, err
		}
		p.Status = store.ProgressStatus(st)
		out = append(out, p)
	}
	return out, mapErr(rows.Err())
}

func (s *Store) RaiseSkill(ctx context.Context, userID int64, skillID string, level int, ev store.Evidence) error {
	if level < store.SkillUnseen || level > store.SkillInterviewReady {
		return fmt.Errorf("store: skill level %d out of range 0..4", level)
	}
	ev.At = norm(ev.At)
	evJSON, err := jsonText([]store.Evidence{ev})
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx,
		`INSERT INTO skills (user_id, skill_id, level, evidence, updated_at)
		 VALUES ($1, $2, $3, $4::jsonb, $5)
		 ON CONFLICT (user_id, skill_id) DO UPDATE
		    SET level = GREATEST(skills.level, EXCLUDED.level),
		        evidence = skills.evidence || EXCLUDED.evidence,
		        updated_at = EXCLUDED.updated_at`,
		userID, skillID, level, evJSON, now())
	return mapErr(err)
}

func (s *Store) ListSkills(ctx context.Context, userID int64) ([]store.Skill, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT user_id, skill_id, level, evidence, updated_at FROM skills WHERE user_id = $1 ORDER BY skill_id`, userID)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []store.Skill{}
	for rows.Next() {
		var k store.Skill
		var lvl int16
		var raw []byte
		if err := rows.Scan(&k.UserID, &k.SkillID, &lvl, &raw, &k.UpdatedAt); err != nil {
			return nil, err
		}
		k.Level = int(lvl)
		k.Evidence = []store.Evidence{}
		if err := json.Unmarshal(raw, &k.Evidence); err != nil {
			return nil, fmt.Errorf("pg: skill evidence: %w", err)
		}
		if k.Evidence == nil {
			k.Evidence = []store.Evidence{}
		}
		out = append(out, k)
	}
	return out, mapErr(rows.Err())
}

// ---------- quiz attempts + lab results ----------

func (s *Store) AddQuizAttempt(ctx context.Context, a *store.QuizAttempt) error {
	if a.Answers == nil {
		a.Answers = []string{}
	}
	ans, err := jsonText(a.Answers)
	if err != nil {
		return err
	}
	created := norm(a.CreatedAt)
	err = s.pool.QueryRow(ctx,
		`INSERT INTO quiz_attempts (user_id, lesson_id, score, correct, total, answers, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7) RETURNING id`,
		a.UserID, a.LessonID, a.Score, a.Correct, a.Total, ans, created).Scan(&a.ID)
	if err != nil {
		return mapErr(err)
	}
	a.CreatedAt = created
	return nil
}

func (s *Store) ListQuizAttempts(ctx context.Context, userID int64, lessonID string, limit int) ([]store.QuizAttempt, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, user_id, lesson_id, score, correct, total, answers, created_at
		   FROM quiz_attempts
		  WHERE user_id = $1 AND ($2 = '' OR lesson_id = $2)
		  ORDER BY created_at DESC, id DESC LIMIT $3`, userID, lessonID, limitOf(limit))
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []store.QuizAttempt{}
	for rows.Next() {
		var a store.QuizAttempt
		var raw []byte
		if err := rows.Scan(&a.ID, &a.UserID, &a.LessonID, &a.Score, &a.Correct, &a.Total, &raw, &a.CreatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, &a.Answers); err != nil {
			return nil, fmt.Errorf("pg: quiz answers: %w", err)
		}
		if a.Answers == nil {
			a.Answers = []string{}
		}
		out = append(out, a)
	}
	return out, mapErr(rows.Err())
}

func (s *Store) AddLabResult(ctx context.Context, r *store.LabResult) error {
	created := norm(r.CreatedAt)
	err := s.pool.QueryRow(ctx,
		`INSERT INTO lab_results (user_id, lesson_id, lab_id, passed, steps_passed, steps_total, output, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
		r.UserID, r.LessonID, r.LabID, r.Passed, r.StepsPassed, r.StepsTotal, r.Output, created).Scan(&r.ID)
	if err != nil {
		return mapErr(err)
	}
	r.CreatedAt = created
	return nil
}

func (s *Store) ListLabResults(ctx context.Context, userID int64, lessonID string, limit int) ([]store.LabResult, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, user_id, lesson_id, lab_id, passed, steps_passed, steps_total, output, created_at
		   FROM lab_results
		  WHERE user_id = $1 AND ($2 = '' OR lesson_id = $2)
		  ORDER BY created_at DESC, id DESC LIMIT $3`, userID, lessonID, limitOf(limit))
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []store.LabResult{}
	for rows.Next() {
		var r store.LabResult
		if err := rows.Scan(&r.ID, &r.UserID, &r.LessonID, &r.LabID, &r.Passed, &r.StepsPassed, &r.StepsTotal, &r.Output, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, mapErr(rows.Err())
}

// ---------- practice attempts ----------

func normPtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	v := norm(*t)
	return &v
}

func (s *Store) CreatePracticeAttempt(ctx context.Context, a *store.PracticeAttempt) error {
	started, deadline, submitted := norm(a.StartedAt), norm(a.Deadline), normPtr(a.SubmittedAt)
	err := s.pool.QueryRow(ctx,
		`INSERT INTO practice_attempts (user_id, lesson_id, lab_id, started_at, deadline, submitted_at, state)
		 VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb) RETURNING id, version`,
		a.UserID, a.LessonID, a.LabID, started, deadline, submitted, string(a.State)).Scan(&a.ID, &a.Version)
	if err != nil {
		return mapErr(err)
	}
	a.StartedAt, a.Deadline, a.SubmittedAt = started, deadline, submitted
	return nil
}

func (s *Store) LatestPracticeAttempt(ctx context.Context, userID int64, labID string) (*store.PracticeAttempt, error) {
	var a store.PracticeAttempt
	var state string
	err := s.pool.QueryRow(ctx,
		`SELECT id, user_id, lesson_id, lab_id, started_at, deadline, submitted_at, version, state::text
		   FROM practice_attempts
		  WHERE user_id = $1 AND lab_id = $2
		  ORDER BY id DESC LIMIT 1`, userID, labID).
		Scan(&a.ID, &a.UserID, &a.LessonID, &a.LabID, &a.StartedAt, &a.Deadline, &a.SubmittedAt, &a.Version, &state)
	if err != nil {
		return nil, mapErr(err)
	}
	a.State = []byte(state)
	return &a, nil
}

func (s *Store) UpdatePracticeAttempt(ctx context.Context, a *store.PracticeAttempt) error {
	submitted := normPtr(a.SubmittedAt)
	err := s.pool.QueryRow(ctx,
		`UPDATE practice_attempts
		    SET submitted_at = $4, state = $5::jsonb, version = version + 1
		  WHERE id = $1 AND user_id = $2 AND version = $3
		  RETURNING version`,
		a.ID, a.UserID, a.Version, submitted, string(a.State)).Scan(&a.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.ErrConflict
	}
	if err != nil {
		return mapErr(err)
	}
	a.SubmittedAt = submitted
	return nil
}

// ---------- learner events ----------

func (s *Store) AddEvent(ctx context.Context, e *store.LearnerEvent) error {
	created := norm(e.CreatedAt)
	err := s.pool.QueryRow(ctx,
		`INSERT INTO learner_events (user_id, kind, lesson_id, body, score, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		e.UserID, e.Kind, e.LessonID, e.Body, e.Score, created).Scan(&e.ID)
	if err != nil {
		return mapErr(err)
	}
	e.CreatedAt = created
	return nil
}

// ListEvents uses strpos(lower(..)) rather than ILIKE so %, _ and \ in the
// query are matched literally.
func (s *Store) ListEvents(ctx context.Context, userID int64, query string, limit int) ([]store.LearnerEvent, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, user_id, kind, lesson_id, body, score, created_at
		   FROM learner_events
		  WHERE user_id = $1
		    AND ($2 = '' OR strpos(lower(body), lower($2)) > 0 OR strpos(lower(lesson_id), lower($2)) > 0)
		  ORDER BY created_at DESC, id DESC LIMIT $3`, userID, query, limitOf(limit))
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []store.LearnerEvent{}
	for rows.Next() {
		var e store.LearnerEvent
		if err := rows.Scan(&e.ID, &e.UserID, &e.Kind, &e.LessonID, &e.Body, &e.Score, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, mapErr(rows.Err())
}

// ---------- proposals ----------

const proposalCols = "id, user_id, kind, target, content, reason, status, reviewer_id, review_note, created_at, decided_at"

func scanProposal(row pgx.Row) (*store.Proposal, error) {
	var p store.Proposal
	var st string
	if err := row.Scan(&p.ID, &p.UserID, &p.Kind, &p.Target, &p.Content, &p.Reason, &st, &p.ReviewerID, &p.ReviewNote, &p.CreatedAt, &p.DecidedAt); err != nil {
		return nil, mapErr(err)
	}
	p.Status = store.ProposalStatus(st)
	return &p, nil
}

func (s *Store) AddProposal(ctx context.Context, p *store.Proposal) error {
	created := norm(p.CreatedAt)
	err := s.pool.QueryRow(ctx,
		`INSERT INTO proposals (user_id, kind, target, content, reason, status, created_at)
		 VALUES ($1, $2, $3, $4, $5, 'open', $6) RETURNING id`,
		p.UserID, p.Kind, p.Target, p.Content, p.Reason, created).Scan(&p.ID)
	if err != nil {
		return mapErr(err)
	}
	p.CreatedAt = created
	p.Status = store.ProposalOpen
	p.ReviewerID = nil
	p.ReviewNote = ""
	p.DecidedAt = nil
	return nil
}

func (s *Store) ListProposals(ctx context.Context, status store.ProposalStatus, limit int) ([]store.Proposal, error) {
	rows, err := s.pool.Query(ctx,
		"SELECT "+proposalCols+` FROM proposals WHERE ($1 = '' OR status = $1)
		  ORDER BY created_at DESC, id DESC LIMIT $2`, string(status), limitOf(limit))
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []store.Proposal{}
	for rows.Next() {
		p, err := scanProposal(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, mapErr(rows.Err())
}

func (s *Store) GetProposal(ctx context.Context, id int64) (*store.Proposal, error) {
	return scanProposal(s.pool.QueryRow(ctx, "SELECT "+proposalCols+" FROM proposals WHERE id = $1", id))
}

func (s *Store) DecideProposal(ctx context.Context, id, reviewerID int64, status store.ProposalStatus, note string) error {
	if status != store.ProposalApproved && status != store.ProposalRejected {
		return fmt.Errorf("store: invalid decision %q", status)
	}
	tag, err := s.pool.Exec(ctx,
		`UPDATE proposals SET status = $2, reviewer_id = $3, review_note = $4, decided_at = $5
		  WHERE id = $1 AND status = 'open'`,
		id, string(status), reviewerID, note, now())
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 1 {
		return nil
	}
	if _, err := s.GetProposal(ctx, id); err != nil {
		return err
	}
	return store.ErrConflict
}

// ---------- jobs ----------

const jobCols = "id, user_id, kind, lesson_id, prompt, status, output, error, created_at, started_at, finished_at"

func scanJob(row pgx.Row) (*store.Job, error) {
	var j store.Job
	var st string
	if err := row.Scan(&j.ID, &j.UserID, &j.Kind, &j.LessonID, &j.Prompt, &st, &j.Output, &j.Error, &j.CreatedAt, &j.StartedAt, &j.FinishedAt); err != nil {
		return nil, mapErr(err)
	}
	j.Status = store.JobStatus(st)
	return &j, nil
}

func (s *Store) CreateJob(ctx context.Context, j *store.Job) error {
	created := norm(j.CreatedAt)
	err := s.pool.QueryRow(ctx,
		`INSERT INTO jobs (user_id, kind, lesson_id, prompt, status, created_at)
		 VALUES ($1, $2, $3, $4, 'queued', $5) RETURNING id`,
		j.UserID, j.Kind, j.LessonID, j.Prompt, created).Scan(&j.ID)
	if err != nil {
		return mapErr(err)
	}
	j.CreatedAt = created
	j.Status = store.JobQueued
	j.Output = ""
	j.Error = ""
	j.StartedAt = nil
	j.FinishedAt = nil
	return nil
}

func (s *Store) GetJob(ctx context.Context, userID, id int64) (*store.Job, error) {
	return scanJob(s.pool.QueryRow(ctx, "SELECT "+jobCols+" FROM jobs WHERE id = $1 AND user_id = $2", id, userID))
}

func (s *Store) ListJobs(ctx context.Context, userID int64, limit int) ([]store.Job, error) {
	rows, err := s.pool.Query(ctx,
		"SELECT "+jobCols+" FROM jobs WHERE user_id = $1 ORDER BY created_at DESC, id DESC LIMIT $2",
		userID, limitOf(limit))
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []store.Job{}
	for rows.Next() {
		j, err := scanJob(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *j)
	}
	return out, mapErr(rows.Err())
}

func (s *Store) ClaimNextJob(ctx context.Context, userID int64) (*store.Job, error) {
	return scanJob(s.pool.QueryRow(ctx,
		`UPDATE jobs SET status = 'running', started_at = $2
		  WHERE id = (SELECT id FROM jobs
		               WHERE user_id = $1 AND status = 'queued'
		               ORDER BY created_at, id
		               FOR UPDATE SKIP LOCKED LIMIT 1)
		RETURNING `+jobCols, userID, now()))
}

func (s *Store) AppendJobOutput(ctx context.Context, id int64, chunk string) error {
	tag, err := s.pool.Exec(ctx, "UPDATE jobs SET output = output || $2::text WHERE id = $1", id, chunk)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return store.ErrNotFound
	}
	return nil
}

func (s *Store) FinishJob(ctx context.Context, id int64, status store.JobStatus, errMsg string) error {
	if status != store.JobDone && status != store.JobFailed && status != store.JobCancelled {
		return fmt.Errorf("store: invalid final job status %q", status)
	}
	tag, err := s.pool.Exec(ctx,
		`UPDATE jobs SET status = $2, error = $3, finished_at = $4
		  WHERE id = $1 AND status IN ('queued', 'running')`,
		id, string(status), errMsg, now())
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 1 {
		return nil
	}
	var exists bool
	if err := s.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM jobs WHERE id = $1)", id).Scan(&exists); err != nil {
		return mapErr(err)
	}
	if !exists {
		return store.ErrNotFound
	}
	return store.ErrConflict
}

func (s *Store) RequeueStale(ctx context.Context, cutoff time.Time) (int, error) {
	tag, err := s.pool.Exec(ctx,
		`UPDATE jobs SET status = 'queued', started_at = NULL, output = ''
		  WHERE status = 'running' AND started_at < $1`, cutoff)
	if err != nil {
		return 0, mapErr(err)
	}
	return int(tag.RowsAffected()), nil
}

// ---------- changelog ----------

func (s *Store) AddChangelog(ctx context.Context, c *store.ChangelogEntry) error {
	created := norm(c.CreatedAt)
	err := s.pool.QueryRow(ctx,
		`INSERT INTO changelog (user_id, kind, summary, ref, created_at) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		c.UserID, c.Kind, c.Summary, c.Ref, created).Scan(&c.ID)
	if err != nil {
		return mapErr(err)
	}
	c.CreatedAt = created
	return nil
}

func (s *Store) ListChangelog(ctx context.Context, limit int) ([]store.ChangelogEntry, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, user_id, kind, summary, ref, created_at FROM changelog
		  ORDER BY created_at DESC, id DESC LIMIT $1`, limitOf(limit))
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []store.ChangelogEntry{}
	for rows.Next() {
		var c store.ChangelogEntry
		if err := rows.Scan(&c.ID, &c.UserID, &c.Kind, &c.Summary, &c.Ref, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, mapErr(rows.Err())
}
