// Package web serves the server-rendered UI (html/template + htmx).
// Templates and static files live in ui/ (package ui embeds them).
//
// SKELETON (owned by platform core). Constructor signature is fixed; the UI
// workstream implements the handlers.
package web

import (
	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/coach"
	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/game"
	"github.com/dharunashokkumar/from-scratch/backend/internal/jobs"
	"github.com/dharunashokkumar/from-scratch/backend/internal/learn"
	"github.com/dharunashokkumar/from-scratch/backend/internal/oauth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

type Deps struct {
	Store   store.Store
	Lib     func() *content.Library // current library (hot-reloadable)
	Auth    auth.Authenticator
	Jobs    jobs.Hub
	Learn   *learn.Service
	Game    *game.Service  // nil = built from Store, Learn and Lib
	Coach   *coach.Service // nil = built from the others
	BaseURL string         // e.g. https://prep.dharun.dev (no trailing slash)
	DevMode bool           // reload templates from disk on each request
	UIDir   string         // with DevMode: path to ui/ on disk

	DownloadDir string         // built command line tools, "" = none offered
	OAuth       *oauth.Service // connected apps and the consent page; nil = off
}

// func New(d Deps) (*Server, error)
// func (s *Server) Routes(mux *http.ServeMux)
//   Registers every page route, /static/, /device, /login, /register,
//   /logout, htmx fragments and SSE streams. Must NOT register /api/*,
//   /mcp or /healthz (owned by the api package).
