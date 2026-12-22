// Package mcpserver is the remote MCP server (streamable HTTP, bearer token)
// mounted at /mcp. Tools (names fixed by docs/CONTRACT.md), all scoped to the
// calling user (auth.UserFrom(ctx)):
//
//	my_state, my_history(query), record_result(lesson_id, kind, score, notes),
//	get_lesson(id), search_lessons(q), propose_change(kind, target, diff_or_content, reason),
//	leave_message(message, lesson_id?), set_goal(daily_xp?, path?)
//
// SKELETON (owned by platform core).
package mcpserver

import (
	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/game"
	"github.com/dharunashokkumar/from-scratch/backend/internal/learn"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

type Deps struct {
	Store store.Store
	Lib   func() *content.Library
	Learn *learn.Service
	Game  *game.Service // XP, parts, notes; Handler builds one when nil

	Challenge string // WWW-Authenticate of a 401; "" = plain Bearer
}

// func Handler(d Deps) http.Handler
//   Returns the MCP handler. The caller wraps it with auth LoadUser+RequireUser,
//   so handlers read the user from the request context.
