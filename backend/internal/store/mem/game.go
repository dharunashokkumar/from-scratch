package mem

import (
	"context"
	"sort"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

type gameData struct {
	prefs    map[int64]*store.Prefs
	xp       map[xpKey]*store.XPEvent
	parts    map[partKey]*store.PartDone
	reviews  map[progressKey]*store.ReviewItem
	messages []*store.LearnerMessage
}

type xpKey struct {
	userID    int64
	kind, ref string
}

type partKey struct {
	userID       int64
	lesson, part string
}

func newGameData() gameData {
	return gameData{
		prefs:   map[int64]*store.Prefs{},
		xp:      map[xpKey]*store.XPEvent{},
		parts:   map[partKey]*store.PartDone{},
		reviews: map[progressKey]*store.ReviewItem{},
	}
}

func dateOf(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func (s *Store) GetPrefs(ctx context.Context, userID int64) (*store.Prefs, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.game.prefs[userID]
	if !ok {
		return nil, store.ErrNotFound
	}
	c := *p
	return &c, nil
}

func (s *Store) SavePrefs(ctx context.Context, p *store.Prefs) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[p.UserID]; !ok {
		return store.ErrNotFound
	}
	p.UpdatedAt = norm(p.UpdatedAt)
	c := *p
	s.game.prefs[p.UserID] = &c
	return nil
}

func (s *Store) AddXP(ctx context.Context, e *store.XPEvent) (bool, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[e.UserID]; !ok {
		return false, 0, store.ErrNotFound
	}
	day := dateOf(e.Day)
	key := xpKey{e.UserID, e.Kind, e.Ref}
	_, exists := s.game.xp[key]
	if !exists {
		e.ID, e.Day, e.CreatedAt = s.id(), day, norm(e.CreatedAt)
		c := *e
		s.game.xp[key] = &c
	}
	total := 0
	for _, x := range s.game.xp {
		if x.UserID == e.UserID && x.Day.Equal(day) {
			total += x.XP
		}
	}
	return !exists, total, nil
}

func (s *Store) ListXPDays(ctx context.Context, userID int64) ([]store.XPDay, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	days := map[time.Time]store.XPDay{}
	for _, x := range s.game.xp {
		if x.UserID != userID {
			continue
		}
		d := days[x.Day]
		d.Day = x.Day
		d.XP += x.XP
		if x.Kind == store.XPKindReview {
			d.Reviews++
		}
		days[x.Day] = d
	}
	out := make([]store.XPDay, 0, len(days))
	for _, d := range days {
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Day.Before(out[j].Day) })
	return out, nil
}

func (s *Store) MarkPart(ctx context.Context, p *store.PartDone) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[p.UserID]; !ok {
		return false, store.ErrNotFound
	}
	key := partKey{p.UserID, p.LessonID, p.PartID}
	if _, ok := s.game.parts[key]; ok {
		return false, nil
	}
	p.DoneAt = norm(p.DoneAt)
	c := *p
	s.game.parts[key] = &c
	return true, nil
}

func (s *Store) ListParts(ctx context.Context, userID int64) ([]store.PartDone, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []store.PartDone{}
	for _, p := range s.game.parts {
		if p.UserID == userID {
			out = append(out, *p)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if !a.DoneAt.Equal(b.DoneAt) {
			return a.DoneAt.Before(b.DoneAt)
		}
		if a.LessonID != b.LessonID {
			return a.LessonID < b.LessonID
		}
		return a.PartID < b.PartID
	})
	return out, nil
}

func (s *Store) PutReview(ctx context.Context, r *store.ReviewItem) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[r.UserID]; !ok {
		return store.ErrNotFound
	}
	r.DueAt, r.UpdatedAt = norm(r.DueAt), norm(r.UpdatedAt)
	c := *r
	s.game.reviews[progressKey{r.UserID, r.ExerciseID}] = &c
	return nil
}

func (s *Store) GetReview(ctx context.Context, userID int64, exerciseID string) (*store.ReviewItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.game.reviews[progressKey{userID, exerciseID}]
	if !ok {
		return nil, store.ErrNotFound
	}
	c := *r
	return &c, nil
}

func (s *Store) MoveReview(ctx context.Context, userID int64, exerciseID string, from, to int, at, due time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.game.reviews[progressKey{userID, exerciseID}]
	if !ok || r.Stage != from || r.DueAt.After(at) {
		return false, nil
	}
	r.Stage, r.DueAt, r.UpdatedAt = to, norm(due), norm(at)
	return true, nil
}

func (s *Store) DropReview(ctx context.Context, userID int64, exerciseID string, from int, at time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := progressKey{userID, exerciseID}
	r, ok := s.game.reviews[key]
	if !ok || r.Stage != from || r.DueAt.After(at) {
		return false, nil
	}
	delete(s.game.reviews, key)
	return true, nil
}

func (s *Store) ListDueReviews(ctx context.Context, userID int64, at time.Time, limit int) ([]store.ReviewItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []store.ReviewItem{}
	for _, r := range s.game.reviews {
		if r.UserID == userID && !r.DueAt.After(at) {
			out = append(out, *r)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].DueAt.Equal(out[j].DueAt) {
			return out[i].DueAt.Before(out[j].DueAt)
		}
		return out[i].ExerciseID < out[j].ExerciseID
	})
	if l := limitOf(limit); len(out) > l {
		out = out[:l]
	}
	return out, nil
}

func (s *Store) AddMessage(ctx context.Context, m *store.LearnerMessage, since time.Time, max int) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[m.UserID]; !ok {
		return false, store.ErrNotFound
	}
	n := 0
	for _, x := range s.game.messages {
		if x.UserID == m.UserID && !x.CreatedAt.Before(since) {
			n++
		}
	}
	if n >= max {
		return false, nil
	}
	m.ID, m.CreatedAt, m.DismissedAt = s.id(), norm(m.CreatedAt), nil
	c := *m
	s.game.messages = append(s.game.messages, &c)
	return true, nil
}

func (s *Store) ListMessages(ctx context.Context, userID int64, limit int) ([]store.LearnerMessage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []store.LearnerMessage{}
	for _, m := range s.game.messages {
		if m.UserID == userID && m.DismissedAt == nil {
			out = append(out, *m)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return newer(out[i].CreatedAt, out[i].ID, out[j].CreatedAt, out[j].ID)
	})
	if l := limitOf(limit); len(out) > l {
		out = out[:l]
	}
	return out, nil
}

func (s *Store) DismissMessage(ctx context.Context, userID, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, m := range s.game.messages {
		if m.ID == id && m.UserID == userID {
			if m.DismissedAt == nil {
				n := now()
				m.DismissedAt = &n
			}
			return nil
		}
	}
	return store.ErrNotFound
}
