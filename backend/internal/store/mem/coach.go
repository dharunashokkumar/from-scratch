package mem

import (
	"context"
	"slices"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

type coachData struct {
	plans  map[int64]*store.Plan
	own    []*store.OwnLesson
	lastID int64
}

func clonePlan(p *store.Plan) *store.Plan {
	c := *p
	c.Talk, c.Items = slices.Clone(p.Talk), slices.Clone(p.Items)
	for i := range c.Talk {
		c.Talk[i].Choices = slices.Clone(c.Talk[i].Choices)
	}
	if p.CoachedAt != nil {
		t := *p.CoachedAt
		c.CoachedAt = &t
	}
	return &c
}

func (s *Store) GetPlan(ctx context.Context, userID int64) (*store.Plan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.coach.plans[userID]
	if p == nil {
		return nil, store.ErrNotFound
	}
	return clonePlan(p), nil
}

func (s *Store) SavePlan(ctx context.Context, p *store.Plan) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[p.UserID]; !ok {
		return store.ErrNotFound
	}
	have := int64(0)
	if old := s.coach.plans[p.UserID]; old != nil {
		have = old.Version
	}
	if p.Version != have {
		return store.ErrConflict
	}
	p.Version, p.UpdatedAt = have+1, norm(p.UpdatedAt)
	if s.coach.plans == nil {
		s.coach.plans = map[int64]*store.Plan{}
	}
	s.coach.plans[p.UserID] = clonePlan(p)
	return nil
}

func (s *Store) AddOwnLesson(ctx context.Context, l *store.OwnLesson, since time.Time, max int) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[l.UserID]; !ok {
		return false, store.ErrNotFound
	}
	n := 0
	for _, x := range s.coach.own {
		if x.UserID == l.UserID && !x.CreatedAt.Before(since) {
			n++
		}
	}
	if n >= max {
		return false, nil
	}
	s.coach.lastID++
	l.ID, l.CreatedAt = s.coach.lastID, norm(l.CreatedAt)
	c := *l
	s.coach.own = append(s.coach.own, &c)
	return true, nil
}

func (s *Store) UpdateOwnLesson(ctx context.Context, l *store.OwnLesson, fromJob int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, x := range s.coach.own {
		if x.ID == l.ID && x.UserID == l.UserID && x.Status == store.OwnWriting && x.JobID == fromJob {
			x.Title, x.Body, x.Practice, x.Status, x.Problem, x.JobID, x.Tries = l.Title, l.Body, l.Practice, l.Status, l.Problem, l.JobID, l.Tries
			return nil
		}
	}
	return store.ErrConflict
}

func (s *Store) ListOwnLessons(ctx context.Context, userID int64) ([]store.OwnLesson, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []store.OwnLesson
	for _, x := range s.coach.own {
		if x.UserID == userID {
			out = append(out, *x)
		}
	}
	return out, nil
}

func (s *Store) DeleteOwnLesson(ctx context.Context, userID, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, x := range s.coach.own {
		if x.ID == id && x.UserID == userID {
			s.coach.own = slices.Delete(s.coach.own, i, i+1)
			return nil
		}
	}
	return store.ErrNotFound
}
