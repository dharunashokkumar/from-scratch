package notify

import "errors"

// ErrNotFound is returned by Load for an unknown id.
var ErrNotFound = errors.New("note not found")

// ErrEmptyID is returned by Save for an empty id.
var ErrEmptyID = errors.New("empty id")

// Store is what a notes service needs from storage.
type Store interface {
	Save(id, note string) error
	Load(id string) (string, error)
}

// MemStore keeps notes in a map.
type MemStore struct {
	data map[string]string
}

// NewMemStore returns an empty *MemStore.
func NewMemStore() *MemStore {
	return &MemStore{data: map[string]string{}}
}

// Save stores note under id.
func (m *MemStore) Save(id, note string) error {
	if id == "" {
		return ErrEmptyID
	}
	m.data[id] = note
	return nil
}

// Load returns the note for id.
func (m *MemStore) Load(id string) (string, error) {
	note, ok := m.data[id]
	if !ok {
		return "", ErrNotFound
	}
	return note, nil
}
