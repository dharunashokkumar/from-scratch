package notesapi

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
)

// NewRouter returns the notes routes.
func NewRouter(s *Store) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "notes api")
	})
	mux.HandleFunc("GET /notes/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		text, ok := s.Get(id)
		if !ok {
			http.Error(w, fmt.Sprintf("note %d not found", id), http.StatusNotFound)
			return
		}
		fmt.Fprintf(w, "note %d: %s\n", id, text)
	})
	mux.HandleFunc("GET /notes/latest", func(w http.ResponseWriter, r *http.Request) {
		_, text, ok := s.Latest()
		if !ok {
			http.Error(w, "no notes yet", http.StatusNotFound)
			return
		}
		fmt.Fprintf(w, "latest: %s\n", text)
	})
	mux.HandleFunc("POST /notes", func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "cannot read body", http.StatusBadRequest)
			return
		}
		id := s.Add(string(b))
		w.Header().Set("Location", fmt.Sprintf("/notes/%d", id))
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, "created note %d\n", id)
	})
	return mux
}
