package web

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/coach"
	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/game"
	"github.com/dharunashokkumar/from-scratch/backend/internal/learn"
	"github.com/dharunashokkumar/from-scratch/backend/internal/practice"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
	"github.com/dharunashokkumar/from-scratch/ui"
)

// Server renders the HTML pages, htmx fragments and SSE streams.
type Server struct {
	d   Deps
	log *slog.Logger
	now func() time.Time

	mu   sync.Mutex
	tmpl *tmplSet // parsed once (nil in dev mode: parsed per request)

	practice *practice.Store // browser practice sets (attempts live in d.Store)
}

// baseFiles hold the layout and the shared fragments; every page can use them.
var baseFiles = []string{
	"templates/layout.html", "templates/partials.html", "templates/icons.html",
	"templates/mascot.html", "templates/exercise.html",
}

// tmplSet is one parse of ui/templates plus the static asset hashes.
type tmplSet struct {
	base   *template.Template            // layout + partials (fragments)
	pages  map[string]*template.Template // page name -> base + page file
	assets map[string]string             // static file name -> short content hash
	static fs.FS                         // ui/static
}

// New parses the templates from ui.FS, or from d.UIDir on disk when
// d.DevMode is set (re-parsed on every request).
func New(d Deps) (*Server, error) {
	if d.Store == nil || d.Auth == nil || d.Jobs == nil || d.Lib == nil {
		return nil, errors.New("web: Deps.Store, Auth, Jobs and Lib are required")
	}
	if d.Learn == nil {
		d.Learn = learn.New(d.Store)
	}
	if d.Game == nil {
		d.Game = game.New(d.Store, d.Learn, d.Lib)
	}
	if d.Coach == nil {
		d.Coach = coach.New(d.Store, d.Jobs, d.Game, d.Lib, nil)
	}
	d.BaseURL = strings.TrimRight(d.BaseURL, "/")
	s := &Server{d: d, log: slog.Default().With("pkg", "web"), now: time.Now}
	s.practice = practice.NewStore(d.Store, func() time.Time { return s.now() })
	if d.DevMode && d.UIDir == "" {
		return nil, errors.New("web: DevMode needs UIDir")
	}
	t, err := s.parse()
	if err != nil {
		return nil, err
	}
	if !d.DevMode {
		s.tmpl = t
	}
	return s, nil
}

func (s *Server) uiFS() fs.FS {
	if s.d.DevMode {
		return os.DirFS(s.d.UIDir)
	}
	return ui.FS
}

// templates returns the parsed set (re-parsing from disk in dev mode).
func (s *Server) templates() (*tmplSet, error) {
	if !s.d.DevMode {
		return s.tmpl, nil
	}
	return s.parse()
}

func (s *Server) parse() (*tmplSet, error) {
	root := s.uiFS()
	static, err := fs.Sub(root, "static")
	if err != nil {
		return nil, err
	}
	assets := map[string]string{}
	err = fs.WalkDir(static, ".", func(p string, de fs.DirEntry, err error) error {
		if err != nil || de.IsDir() {
			return err
		}
		b, err := fs.ReadFile(static, p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(b)
		assets[p] = hex.EncodeToString(sum[:])[:10]
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("web: static: %w", err)
	}
	ts := &tmplSet{pages: map[string]*template.Template{}, assets: assets, static: static}
	base, err := template.New("").Funcs(s.funcs(ts)).ParseFS(root, baseFiles...)
	if err != nil {
		return nil, fmt.Errorf("web: templates: %w", err)
	}
	ts.base = base
	files, err := fs.Glob(root, "templates/*.html")
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	for _, f := range files {
		name := strings.TrimSuffix(path.Base(f), ".html")
		if slices.Contains(baseFiles, f) {
			continue
		}
		c, err := base.Clone()
		if err != nil {
			return nil, err
		}
		if _, err := c.ParseFS(root, f); err != nil {
			return nil, fmt.Errorf("web: template %s: %w", f, err)
		}
		ts.pages[name] = c
	}
	return ts, nil
}

// view is the data every full page gets.
type view struct {
	Title   string
	User    *store.User
	IsOwner bool
	CSRF    string
	Path    string
	Wide    bool // lesson pages use the wide grid
	Shell   string
	Nav     string // which main menu entry is current
	First   string // first name of the learner
	D       any
}

// Page shells: the app with its menu (signed in), a plain header (signed
// out), or a full screen without a menu (player, welcome).
const (
	shellApp   = "app"
	shellPlain = "plain"
	shellFocus = "focus"
)

// navOf maps a path to its main menu entry.
func navOf(p string) string {
	first, _, _ := strings.Cut(strings.TrimPrefix(p, "/"), "/")
	if first == "lessons" && strings.HasSuffix(p, "/interview") {
		return "interview"
	}
	switch first {
	case "", "lessons":
		return "learn"
	case "tracks", "review", "interview", "me", "connect", "settings", "plan":
		return first
	case "review-queue":
		return "queue"
	case "changelog", "jobs", "device":
		return "settings"
	}
	return ""
}

func (s *Server) newView(r *http.Request, title string, d any) *view {
	u := auth.UserFrom(r.Context())
	shell := shellPlain
	if u != nil {
		shell = shellApp
	}
	return &view{
		Shell:   shell,
		Nav:     navOf(r.URL.Path),
		Title:   title,
		User:    u,
		IsOwner: u != nil && u.Role == store.RoleOwner,
		First:   firstName(u),
		CSRF:    s.d.Auth.CSRFToken(r),
		Path:    r.URL.Path,
		D:       d,
	}
}

// render executes a full page into a buffer, then writes it.
func (s *Server) render(w http.ResponseWriter, r *http.Request, status int, page string, v *view) {
	t, err := s.templates()
	if err != nil {
		s.fail(w, r, err)
		return
	}
	pt, ok := t.pages[page]
	if !ok {
		s.fail(w, r, fmt.Errorf("web: no page template %q", page))
		return
	}
	var buf bytes.Buffer
	if err := pt.ExecuteTemplate(&buf, "layout", v); err != nil {
		s.fail(w, r, fmt.Errorf("web: render %s: %w", page, err))
		return
	}
	writeHTML(w, status, buf.Bytes())
}

// fragment executes a named partial (htmx swap target).
func (s *Server) fragment(w http.ResponseWriter, r *http.Request, status int, name string, data any) {
	b, err := s.fragmentBytes(name, data)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeHTML(w, status, b)
}

func (s *Server) fragmentBytes(name string, data any) ([]byte, error) {
	t, err := s.templates()
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := t.base.ExecuteTemplate(&buf, name, data); err != nil {
		return nil, fmt.Errorf("web: fragment %s: %w", name, err)
	}
	return bytes.TrimSpace(buf.Bytes()), nil
}

func writeHTML(w http.ResponseWriter, status int, b []byte) {
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	if h.Get("Cache-Control") == "" {
		h.Set("Cache-Control", "no-store")
	}
	w.WriteHeader(status)
	_, _ = w.Write(b)
}

type errorData struct {
	Code    int
	Heading string
	Message string
}

// errorPage renders the error template; falls back to plain text if the
// templates themselves are broken.
func (s *Server) errorPage(w http.ResponseWriter, r *http.Request, code int, heading, msg string) {
	t, err := s.templates()
	if err == nil {
		if pt, ok := t.pages["error"]; ok {
			var buf bytes.Buffer
			v := s.newView(r, heading, errorData{Code: code, Heading: heading, Message: msg})
			if err := pt.ExecuteTemplate(&buf, "layout", v); err == nil {
				writeHTML(w, code, buf.Bytes())
				return
			}
		}
	}
	http.Error(w, heading, code)
}

func (s *Server) notFound(w http.ResponseWriter, r *http.Request) {
	s.errorPage(w, r, http.StatusNotFound, "Page not found", "There is nothing at this address. It may have moved, or the link is wrong.")
}

func (s *Server) forbidden(w http.ResponseWriter, r *http.Request, msg string) {
	s.errorPage(w, r, http.StatusForbidden, "Not allowed", msg)
}

func (s *Server) badRequest(w http.ResponseWriter, r *http.Request, msg string) {
	s.errorPage(w, r, http.StatusBadRequest, "Bad request", msg)
}

// fail logs err and renders the 500 page (never the error text itself).
func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	s.log.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
	t, terr := s.templates()
	if terr == nil {
		if pt, ok := t.pages["error"]; ok {
			var buf bytes.Buffer
			v := s.newView(r, "Something broke", errorData{Code: 500, Heading: "Something broke", Message: "The server hit an error while building this page. It has been logged. Try again in a moment."})
			if err := pt.ExecuteTemplate(&buf, "layout", v); err == nil {
				writeHTML(w, http.StatusInternalServerError, buf.Bytes())
				return
			}
		}
	}
	http.Error(w, "internal server error", http.StatusInternalServerError)
}

// lib returns the current library (never nil).
func (s *Server) lib() *content.Library {
	if l := s.d.Lib(); l != nil {
		return l
	}
	return &content.Library{Lessons: map[string]*content.Lesson{}}
}

type libKey struct{}

// libFor is the library as the signed-in learner sees it: with their own
// lessons and plan. It is read once per request (see chain).
func (s *Server) libFor(r *http.Request) *content.Library {
	u := auth.UserFrom(r.Context())
	if u == nil {
		return s.lib()
	}
	memo, _ := r.Context().Value(libKey{}).(*libMemo)
	if memo != nil && memo.lib != nil {
		return memo.lib
	}
	lib, err := s.d.Game.LibFor(r.Context(), u.ID)
	if err != nil {
		s.log.Error("personal library", "err", err)
		return s.lib()
	}
	if memo != nil {
		memo.lib = lib
	}
	return lib
}

type libMemo struct{ lib *content.Library }

func (s *Server) lesson(r *http.Request, id string) *content.Lesson {
	return s.libFor(r).Lessons[id]
}

func (s *Server) track(r *http.Request, id string) *content.Track {
	for _, t := range s.libFor(r).Tracks {
		if t.ID == id {
			return t
		}
	}
	return nil
}

// isHX reports whether the request came from htmx.
func isHX(r *http.Request) bool { return r.Header.Get("HX-Request") == "true" }

// seeOther redirects after a POST.
func seeOther(w http.ResponseWriter, r *http.Request, to string) {
	http.Redirect(w, r, to, http.StatusSeeOther)
}
