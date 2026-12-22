package pg

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// dateOf keeps only the calendar date of t, as midnight UTC (how pgx reads a date).
func dateOf(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// withUser runs fn in a transaction that holds the user's row, so
// read-then-write rules of one learner (day totals, message limit) are exact.
func (s *Store) withUser(ctx context.Context, userID int64, fn func(tx pgx.Tx) error) error {
	return mapErr(pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var id int64
		if err := tx.QueryRow(ctx, "SELECT id FROM users WHERE id = $1 FOR NO KEY UPDATE", userID).Scan(&id); err != nil {
			return err
		}
		return fn(tx)
	}))
}

// ---------- preferences ----------

func (s *Store) GetPrefs(ctx context.Context, userID int64) (*store.Prefs, error) {
	var p store.Prefs
	err := s.pool.QueryRow(ctx,
		`SELECT user_id, path_id, experience, daily_xp, timezone, remind_at, onboarded, updated_at
		   FROM learner_prefs WHERE user_id = $1`, userID).
		Scan(&p.UserID, &p.PathID, &p.Experience, &p.DailyXP, &p.Timezone, &p.RemindAt, &p.Onboarded, &p.UpdatedAt)
	if err != nil {
		return nil, mapErr(err)
	}
	return &p, nil
}

func (s *Store) SavePrefs(ctx context.Context, p *store.Prefs) error {
	updated := norm(p.UpdatedAt)
	_, err := s.pool.Exec(ctx,
		`INSERT INTO learner_prefs (user_id, path_id, experience, daily_xp, timezone, remind_at, onboarded, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		 ON CONFLICT (user_id) DO UPDATE
		    SET path_id = EXCLUDED.path_id, experience = EXCLUDED.experience, daily_xp = EXCLUDED.daily_xp,
		        timezone = EXCLUDED.timezone, remind_at = EXCLUDED.remind_at, onboarded = EXCLUDED.onboarded,
		        updated_at = EXCLUDED.updated_at`,
		p.UserID, p.PathID, p.Experience, p.DailyXP, p.Timezone, p.RemindAt, p.Onboarded, updated)
	if err != nil {
		return mapErr(err)
	}
	p.UpdatedAt = updated
	return nil
}

// ---------- XP ----------

func (s *Store) AddXP(ctx context.Context, e *store.XPEvent) (inserted bool, dayXP int, err error) {
	day, created := dateOf(e.Day), norm(e.CreatedAt)
	err = s.withUser(ctx, e.UserID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`INSERT INTO xp_events (user_id, kind, ref, xp, day, created_at) VALUES ($1, $2, $3, $4, $5, $6)
			 ON CONFLICT (user_id, kind, ref) DO NOTHING`,
			e.UserID, e.Kind, e.Ref, e.XP, day, created)
		if err != nil {
			return err
		}
		inserted = tag.RowsAffected() == 1
		return tx.QueryRow(ctx,
			`SELECT coalesce(sum(xp), 0) FROM xp_events WHERE user_id = $1 AND day = $2`, e.UserID, day).Scan(&dayXP)
	})
	if err != nil {
		return false, 0, err
	}
	if inserted {
		e.Day, e.CreatedAt = day, created
	}
	return inserted, dayXP, nil
}

func (s *Store) ListXPDays(ctx context.Context, userID int64) ([]store.XPDay, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT day, sum(xp), count(*) FILTER (WHERE kind = 'review')
		   FROM xp_events WHERE user_id = $1 GROUP BY day ORDER BY day`, userID)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []store.XPDay{}
	for rows.Next() {
		var d store.XPDay
		if err := rows.Scan(&d.Day, &d.XP, &d.Reviews); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, mapErr(rows.Err())
}

// ---------- parts ----------

func (s *Store) MarkPart(ctx context.Context, p *store.PartDone) (bool, error) {
	done := norm(p.DoneAt)
	tag, err := s.pool.Exec(ctx,
		`INSERT INTO part_progress (user_id, lesson_id, part_id, done_at) VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id, lesson_id, part_id) DO NOTHING`, p.UserID, p.LessonID, p.PartID, done)
	if err != nil {
		return false, mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}
	p.DoneAt = done
	return true, nil
}

func (s *Store) ListParts(ctx context.Context, userID int64) ([]store.PartDone, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT user_id, lesson_id, part_id, done_at FROM part_progress
		  WHERE user_id = $1 ORDER BY done_at, lesson_id COLLATE "C", part_id COLLATE "C"`, userID)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []store.PartDone{}
	for rows.Next() {
		var p store.PartDone
		if err := rows.Scan(&p.UserID, &p.LessonID, &p.PartID, &p.DoneAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, mapErr(rows.Err())
}

// ---------- reviews ----------

func (s *Store) PutReview(ctx context.Context, r *store.ReviewItem) error {
	due, updated := norm(r.DueAt), norm(r.UpdatedAt)
	_, err := s.pool.Exec(ctx,
		`INSERT INTO review_items (user_id, exercise_id, stage, due_at, updated_at) VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (user_id, exercise_id) DO UPDATE
		    SET stage = EXCLUDED.stage, due_at = EXCLUDED.due_at, updated_at = EXCLUDED.updated_at`,
		r.UserID, r.ExerciseID, r.Stage, due, updated)
	if err != nil {
		return mapErr(err)
	}
	r.DueAt, r.UpdatedAt = due, updated
	return nil
}

func (s *Store) GetReview(ctx context.Context, userID int64, exerciseID string) (*store.ReviewItem, error) {
	var r store.ReviewItem
	err := s.pool.QueryRow(ctx,
		`SELECT user_id, exercise_id, stage, due_at, updated_at FROM review_items
		  WHERE user_id = $1 AND exercise_id = $2`, userID, exerciseID).
		Scan(&r.UserID, &r.ExerciseID, &r.Stage, &r.DueAt, &r.UpdatedAt)
	if err != nil {
		return nil, mapErr(err)
	}
	return &r, nil
}

func (s *Store) MoveReview(ctx context.Context, userID int64, exerciseID string, from, to int, at, due time.Time) (bool, error) {
	tag, err := s.pool.Exec(ctx,
		`UPDATE review_items SET stage = $4, due_at = $6, updated_at = $5
		  WHERE user_id = $1 AND exercise_id = $2 AND stage = $3 AND due_at <= $5`,
		userID, exerciseID, from, to, norm(at), norm(due))
	if err != nil {
		return false, mapErr(err)
	}
	return tag.RowsAffected() == 1, nil
}

func (s *Store) DropReview(ctx context.Context, userID int64, exerciseID string, from int, at time.Time) (bool, error) {
	tag, err := s.pool.Exec(ctx,
		`DELETE FROM review_items WHERE user_id = $1 AND exercise_id = $2 AND stage = $3 AND due_at <= $4`,
		userID, exerciseID, from, norm(at))
	if err != nil {
		return false, mapErr(err)
	}
	return tag.RowsAffected() == 1, nil
}

func (s *Store) ListDueReviews(ctx context.Context, userID int64, at time.Time, limit int) ([]store.ReviewItem, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT user_id, exercise_id, stage, due_at, updated_at FROM review_items
		  WHERE user_id = $1 AND due_at <= $2
		  ORDER BY due_at, exercise_id COLLATE "C" LIMIT $3`, userID, at, limitOf(limit))
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []store.ReviewItem{}
	for rows.Next() {
		var r store.ReviewItem
		if err := rows.Scan(&r.UserID, &r.ExerciseID, &r.Stage, &r.DueAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, mapErr(rows.Err())
}

// ---------- messages ----------

func (s *Store) AddMessage(ctx context.Context, m *store.LearnerMessage, since time.Time, max int) (added bool, err error) {
	created := norm(m.CreatedAt)
	var id int64
	err = s.withUser(ctx, m.UserID, func(tx pgx.Tx) error {
		var n int
		if err := tx.QueryRow(ctx,
			`SELECT count(*) FROM learner_messages WHERE user_id = $1 AND created_at >= $2`, m.UserID, since).Scan(&n); err != nil {
			return err
		}
		if n >= max {
			return nil
		}
		added = true
		return tx.QueryRow(ctx,
			`INSERT INTO learner_messages (user_id, body, lesson_id, created_at) VALUES ($1, $2, $3, $4) RETURNING id`,
			m.UserID, m.Body, m.LessonID, created).Scan(&id)
	})
	if err != nil || !added {
		return false, err
	}
	m.ID, m.CreatedAt, m.DismissedAt = id, created, nil
	return true, nil
}

func (s *Store) ListMessages(ctx context.Context, userID int64, limit int) ([]store.LearnerMessage, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, user_id, body, lesson_id, created_at FROM learner_messages
		  WHERE user_id = $1 AND dismissed_at IS NULL
		  ORDER BY created_at DESC, id DESC LIMIT $2`, userID, limitOf(limit))
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []store.LearnerMessage{}
	for rows.Next() {
		var m store.LearnerMessage
		if err := rows.Scan(&m.ID, &m.UserID, &m.Body, &m.LessonID, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, mapErr(rows.Err())
}

func (s *Store) DismissMessage(ctx context.Context, userID, id int64) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE learner_messages SET dismissed_at = COALESCE(dismissed_at, $3) WHERE id = $1 AND user_id = $2`,
		id, userID, now())
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return store.ErrNotFound
	}
	return nil
}
