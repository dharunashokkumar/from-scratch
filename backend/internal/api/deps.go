// Package api serves the JSON API under /api/ and /healthz.
//
// SKELETON (owned by platform core).
package api

import (
	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/game"
	"github.com/dharunashokkumar/from-scratch/backend/internal/jobs"
	"github.com/dharunashokkumar/from-scratch/backend/internal/learn"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

type Deps struct {
	Store   store.Store
	Lib     func() *content.Library
	Auth    auth.Authenticator
	Jobs    jobs.Hub
	Learn   *learn.Service
	Game    *game.Service // pays lab XP; New builds one when nil
	BaseURL string
	Version string
}
