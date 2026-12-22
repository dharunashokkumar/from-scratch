// Package notesapi is the first piece of Anu's notes API.
package notesapi

import (
	"fmt"
	"net/http"
)

// Health answers GET /healthz.
func Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, "ok")
}

// Hello answers GET /hello?name=Anu.
func Hello(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "stranger"
	}
	fmt.Fprintf(w, "hello, %s\n", name)
}

// OnlyMethod lets only one method reach h.
func OnlyMethod(method string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			w.Header().Set("Allow", method)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h(w, r)
	}
}

// NotFound is the catch-all.
func NotFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Hint", "try /healthz or /hello")
	w.WriteHeader(http.StatusNotFound)
	fmt.Fprintf(w, "no route for %s\n", r.URL.Path)
}

// Greeter is an http.Handler built from a struct.
type Greeter struct {
	Greeting string
}

// ServeHTTP makes Greeter an http.Handler.
func (g Greeter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "stranger"
	}
	fmt.Fprintf(w, "%s, %s\n", g.Greeting, name)
}

// NewMux wires every route.
func NewMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", OnlyMethod(http.MethodGet, Health))
	mux.HandleFunc("/hello", OnlyMethod(http.MethodGet, Hello))
	mux.Handle("/greet", Greeter{Greeting: "welcome"})
	mux.HandleFunc("/", NotFound)
	return mux
}
