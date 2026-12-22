// Package notes is a tiny notes store with three layers:
// Store (data) -> Service (rules) -> HandleTitle (the "HTTP" edge).
package notes

import (
	"errors"
	"fmt"
)

// ErrNotFound is the sentinel error for "no note with that id".
var ErrNotFound = errors.New("note not found")

// Note is one note.
type Note struct {
	Title string
	Body  string
}

// Store keeps notes in memory by id. Ids start at 1.
type Store struct {
	notes  map[int]Note
	nextID int
}

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{notes: map[int]Note{}, nextID: 1}
}

// Add saves n and returns its new id.
func (s *Store) Add(n Note) int {
	id := s.nextID
	s.notes[id] = n
	s.nextID++
	return id
}

// Get returns the note with this id or an error wrapping ErrNotFound.
func (s *Store) Get(id int) (Note, error) {
	n, ok := s.notes[id]
	if !ok {
		return Note{}, fmt.Errorf("get note %d: %w", id, ErrNotFound)
	}
	return n, nil
}

// ValidationError says which field of a note is bad and why.
type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return "invalid " + e.Field + ": " + e.Reason
}

// Validate checks a note before it is saved.
func Validate(n Note) error {
	var errs []error
	if n.Title == "" {
		errs = append(errs, &ValidationError{Field: "title", Reason: "is empty"})
	}
	if len(n.Body) > 200 {
		errs = append(errs, &ValidationError{Field: "body", Reason: "is longer than 200 bytes"})
	}
	return errors.Join(errs...)
}

// Service holds the business rules and sits on top of a Store.
type Service struct {
	store *Store
}

// NewService returns a Service that uses st.
func NewService(st *Store) *Service {
	return &Service{store: st}
}

// Create validates n, saves it and returns the new id.
func (sv *Service) Create(n Note) (int, error) {
	if err := Validate(n); err != nil {
		return 0, fmt.Errorf("create note: %w", err)
	}
	return sv.store.Add(n), nil
}

// Title returns the title of note id.
func (sv *Service) Title(id int) (string, error) {
	n, err := sv.store.Get(id)
	if err != nil {
		return "", fmt.Errorf("load title: %w", err)
	}
	return n.Title, nil
}

// StatusFor maps an error to an HTTP status code.
func StatusFor(err error) int {
	if err == nil {
		return 200
	}
	if errors.Is(err, ErrNotFound) {
		return 404
	}
	var ve *ValidationError
	if errors.As(err, &ve) {
		return 400
	}
	return 500
}

// HandleTitle returns the status code and body for GET /notes/{id}/title.
func HandleTitle(sv *Service, id int) (int, string) {
	title, err := sv.Title(id)
	switch code := StatusFor(err); code {
	case 200:
		return 200, title
	case 404:
		return 404, "note not found"
	case 400:
		var ve *ValidationError
		errors.As(err, &ve)
		return 400, ve.Error()
	default:
		return 500, "internal error"
	}
}

// Safe calls f and turns a panic inside f into an error.
func Safe(f func() int) (n int, err error) {
	defer func() {
		if r := recover(); r != nil {
			n = 0
			if e, ok := r.(error); ok {
				err = fmt.Errorf("recovered: %w", e)
			} else {
				err = fmt.Errorf("recovered: %v", r)
			}
		}
	}()
	return f(), nil
}
