package pg

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

func (s *Store) GetPlan(ctx context.Context, userID int64) (*store.Plan, error) {
	var p store.Plan
	var talk, items []byte
	err := s.pool.QueryRow(ctx,
		`SELECT user_id, status, made_by, talk, summary, items, job_id, problem, auto, coached_at, version, updated_at
		   FROM learner_plans WHERE user_id = $1`, userID).
		Scan(&p.UserID, &p.Status, &p.MadeBy, &talk, &p.Summary, &items, &p.JobID, &p.Problem, &p.Auto, &p.CoachedAt, &p.Version, &p.UpdatedAt)
	if err != nil {
		return nil, mapErr(err)
	}
	if err := json.Unmarshal(talk, &p.Talk); err != nil {
		return nil, fmt.Errorf("read plan talk: %w", err)
	}
	if err := json.Unmarshal(items, &p.Items); err != nil {
		return nil, fmt.Errorf("read plan items: %w", err)
	}
	return &p, nil
}

func (s *Store) SavePlan(ctx context.Context, p *store.Plan) error {
	if p.Talk == nil {
		p.Talk = []store.Turn{}
	}
	if p.Items == nil {
		p.Items = []store.PlanItem{}
	}
	talk, err := json.Marshal(p.Talk)
	if err != nil {
		return fmt.Errorf("write plan talk: %w", err)
	}
	items, err := json.Marshal(p.Items)
	if err != nil {
		return fmt.Errorf("write plan items: %w", err)
	}
	updated := norm(p.UpdatedAt)
	const cols = `user_id, status, made_by, talk, summary, items, job_id, problem, auto, coached_at, updated_at`
	q := `INSERT INTO learner_plans (` + cols + `) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	      ON CONFLICT (user_id) DO NOTHING RETURNING version`
	args := []any{p.UserID, p.Status, p.MadeBy, talk, p.Summary, items, p.JobID, p.Problem, p.Auto, p.CoachedAt, updated}
	if p.Version > 0 {
		q = `UPDATE learner_plans SET status = $2, made_by = $3, talk = $4, summary = $5, items = $6, job_id = $7,
		            problem = $8, auto = $9, coached_at = $10, updated_at = $11, version = version + 1
		      WHERE user_id = $1 AND version = $12 RETURNING version`
		args = append(args, p.Version)
	}
	var v int64
	err = s.pool.QueryRow(ctx, q, args...).Scan(&v)
	if errors.Is(err, pgx.ErrNoRows) { // no row came back: somebody else was faster
		return store.ErrConflict
	}
	if err != nil {
		return mapErr(err)
	}
	p.Version, p.UpdatedAt = v, updated
	return nil
}

func (s *Store) AddOwnLesson(ctx context.Context, l *store.OwnLesson, since time.Time, max int) (added bool, err error) {
	created := norm(l.CreatedAt)
	err = s.withUser(ctx, l.UserID, func(tx pgx.Tx) error {
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM own_lessons WHERE user_id = $1 AND created_at >= $2`, l.UserID, since).Scan(&n); err != nil {
			return err
		}
		if n >= max {
			return nil
		}
		added = true
		return tx.QueryRow(ctx,
			`INSERT INTO own_lessons (user_id, topic, why, title, body, practice, status, problem, job_id, tries, created_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING id`,
			l.UserID, l.Topic, l.Why, l.Title, l.Body, l.Practice, l.Status, l.Problem, l.JobID, l.Tries, created).Scan(&l.ID)
	})
	if err != nil {
		return false, err
	}
	if added {
		l.CreatedAt = created
	}
	return added, nil
}

func (s *Store) UpdateOwnLesson(ctx context.Context, l *store.OwnLesson, fromJob int64) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE own_lessons SET title = $3, body = $4, practice = $5, status = $6, problem = $7, job_id = $8, tries = $9
		  WHERE id = $1 AND user_id = $2 AND status = 'writing' AND job_id = $10`,
		l.ID, l.UserID, l.Title, l.Body, l.Practice, l.Status, l.Problem, l.JobID, l.Tries, fromJob)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return store.ErrConflict
	}
	return nil
}

func (s *Store) ListOwnLessons(ctx context.Context, userID int64) ([]store.OwnLesson, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, user_id, topic, why, title, body, practice, status, problem, job_id, tries, created_at
		   FROM own_lessons WHERE user_id = $1 ORDER BY id`, userID)
	if err != nil {
		return nil, mapErr(err)
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (store.OwnLesson, error) {
		var l store.OwnLesson
		err := r.Scan(&l.ID, &l.UserID, &l.Topic, &l.Why, &l.Title, &l.Body, &l.Practice, &l.Status, &l.Problem, &l.JobID, &l.Tries, &l.CreatedAt)
		return l, err
	})
	return out, mapErr(err)
}

func (s *Store) DeleteOwnLesson(ctx context.Context, userID, id int64) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM own_lessons WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return store.ErrNotFound
	}
	return nil
}
