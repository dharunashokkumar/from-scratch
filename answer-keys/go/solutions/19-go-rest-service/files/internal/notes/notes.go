// Package notes is the domain layer of Anu's notes API: the Note model, the
// Store interface every storage must satisfy, and an in-memory Store.
package notes

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// ErrNotFound means the note does not exist.
var ErrNotFound = errors.New("note not found")

// ErrInvalid is wrapped by every validation error.
var ErrInvalid = errors.New("invalid note")

// Note is what the API stores and returns.
type Note struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

// Input is what a client may send to create or replace a note.
type Input struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

// Validate checks an Input.
func Validate(in Input) error {
	if strings.TrimSpace(in.Title) == "" {
		return fmt.Errorf("%w: title is required", ErrInvalid)
	}
	if utf8.RuneCountInString(in.Title) > 100 {
		return fmt.Errorf("%w: title is longer than 100 characters", ErrInvalid)
	}
	if utf8.RuneCountInString(in.Body) > 10000 {
		return fmt.Errorf("%w: body is longer than 10000 characters", ErrInvalid)
	}
	return nil
}

// Store is the contract the HTTP layer depends on.
type Store interface {
	Create(ctx context.Context, in Input) (Note, error)
	Get(ctx context.Context, id int64) (Note, error)
	List(ctx context.Context) ([]Note, error)
	Update(ctx context.Context, id int64, in Input) (Note, error)
	Delete(ctx context.Context, id int64) error
}

// MemoryStore keeps notes in a map guarded by mu.
type MemoryStore struct {
	mu    sync.Mutex
	next  int64
	notes map[int64]Note
}

var _ Store = (*MemoryStore)(nil)

// NewMemoryStore returns an empty store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{next: 1, notes: make(map[int64]Note)}
}

// Create stores a new note.
func (s *MemoryStore) Create(ctx context.Context, in Input) (Note, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := Note{ID: s.next, Title: in.Title, Body: in.Body, CreatedAt: time.Now().UTC()}
	s.notes[n.ID] = n
	s.next++
	return n, nil
}

// Get returns a note or ErrNotFound.
func (s *MemoryStore) Get(ctx context.Context, id int64) (Note, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n, ok := s.notes[id]
	if !ok {
		return Note{}, ErrNotFound
	}
	return n, nil
}

// List returns all notes sorted by ID.
func (s *MemoryStore) List(ctx context.Context) ([]Note, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Note, 0, len(s.notes))
	for _, n := range s.notes {
		out = append(out, n)
	}
	slices.SortFunc(out, func(a, b Note) int { return int(a.ID - b.ID) })
	return out, nil
}

// Update replaces title and body.
func (s *MemoryStore) Update(ctx context.Context, id int64, in Input) (Note, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n, ok := s.notes[id]
	if !ok {
		return Note{}, ErrNotFound
	}
	n.Title, n.Body = in.Title, in.Body
	s.notes[id] = n
	return n, nil
}

// Delete removes a note.
func (s *MemoryStore) Delete(ctx context.Context, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.notes[id]; !ok {
		return ErrNotFound
	}
	delete(s.notes, id)
	return nil
}
