package notesapi

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Note is one of Anu's notes.
type Note struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body,omitempty"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
	EditKey   string    `json:"-"`
}

// Routes wires the API.
func (s *Store) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /notes", s.createNote)
	mux.HandleFunc("GET /notes", s.listNotes)
	mux.HandleFunc("GET /notes/{id}", s.getNote)
	mux.HandleFunc("PATCH /notes/{id}", s.updateNote)
	return mux
}

func validTitle(title string) string {
	switch {
	case title == "":
		return "title is required"
	case len(title) > 100:
		return "title must be at most 100 characters"
	}
	return ""
}

func (s *Store) createNote(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}
	if err := readJSON(w, r, &in); err != nil {
		errorJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	title := strings.TrimSpace(in.Title)
	if msg := validTitle(title); msg != "" {
		errorJSON(w, http.StatusUnprocessableEntity, msg)
		return
	}
	n, err := s.Create(title, in.Body)
	if errors.Is(err, ErrDuplicateTitle) {
		errorJSON(w, http.StatusConflict, err.Error())
		return
	} else if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal server error")
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/notes/%d", n.ID))
	writeJSON(w, http.StatusCreated, n)
}

func (s *Store) listNotes(w http.ResponseWriter, r *http.Request) {
	notes := s.List()
	if notes == nil {
		notes = []Note{}
	}
	writeJSON(w, http.StatusOK, notes)
}

func (s *Store) getNote(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid id")
		return
	}
	n, err := s.Get(id)
	if errors.Is(err, ErrNotFound) {
		errorJSON(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, n)
}

func (s *Store) updateNote(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid id")
		return
	}
	var in struct {
		Title *string `json:"title"`
		Body  *string `json:"body"`
		Done  *bool   `json:"done"`
	}
	if err := readJSON(w, r, &in); err != nil {
		errorJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	if in.Title != nil {
		t := strings.TrimSpace(*in.Title)
		if msg := validTitle(t); msg != "" {
			errorJSON(w, http.StatusUnprocessableEntity, msg)
			return
		}
		in.Title = &t
	}
	n, err := s.Update(id, in.Title, in.Body, in.Done)
	switch {
	case errors.Is(err, ErrNotFound):
		errorJSON(w, http.StatusNotFound, err.Error())
		return
	case errors.Is(err, ErrDuplicateTitle):
		errorJSON(w, http.StatusConflict, err.Error())
		return
	case err != nil:
		errorJSON(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, n)
}
