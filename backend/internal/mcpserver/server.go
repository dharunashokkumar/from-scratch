package mcpserver

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/learn"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// ServerName is the MCP implementation name reported to clients.
const ServerName = "from-scratch"

// Version is the MCP implementation version reported to clients.
const Version = "0.1.0"

// maxRequestBytes caps one MCP HTTP request body (propose_change allows 200 KiB
// of content; JSON escaping can roughly double that).
const maxRequestBytes = 1 << 20

const instructions = `from-scratch learning platform. Every tool here is scoped to the learner who owns the bearer token: you only ever see and change that one learner's data. No tool deletes anything.
- my_state: {now:{track,lesson,goal,deadline}, skills:{<id>:{level,updated,evidence_count}}, pending_proposals} plus next lessons, recent results and open jobs. Levels 0-4 (unseen, seen, can explain, can implement, interview-ready) are recomputed by the server from recorded results. Call it once at the start of real work; when it disagrees with the local skills map, the lower level wins until a new check.
- my_history(query): the learner's timeline (questions, notes, results, quiz attempts, lab runs), newest first.
- get_lesson(id) / search_lessons(q): read the lesson library. Quiz answers are never returned; interview model answers only once the learner can explain every skill of the lesson.
- record_result(lesson_id, kind, score, notes, client_key?): after a teach-back, quiz, lab, mock or drill. kind: teach-check | quiz | lab | mock | drill. score: 0-100. lesson_id: a lesson id, round:<round>, topic:<slug> or lab:<lab-id>. Retries are safe: same client_key, or an identical result within 10 minutes, is stored once.
- propose_change(kind, target, diff_or_content, reason): kind lesson | fix | lab | quiz | diagram | ui | feature. Only queued for the owner to review on the website (/review); nothing is applied.`

// Handler returns the MCP streamable-HTTP handler mounted at /mcp.
//
// The caller wraps it with auth middleware that puts the *store.User in the
// request context. The handler runs in stateless mode (no Mcp-Session-Id), so
// server restarts never break connected clients. A fresh mcp.Server is built
// per HTTP request with tools closed over that request's user; JSON schemas
// are cached, so this is cheap.
func Handler(d Deps) http.Handler {
	cache := mcp.NewSchemaCache()
	sh := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		u := auth.UserFrom(r.Context())
		if u == nil {
			return nil // unreachable: guarded below
		}
		return newServer(d, u, cache)
	}, &mcp.StreamableHTTPOptions{
		Stateless:    true,
		JSONResponse: true,
		// The bearer token (or session cookie) is the protection; the server
		// usually sits behind a local reverse proxy / tunnel whose Host header
		// is the public name, which the SDK's localhost check would reject.
		DisableLocalhostProtection: true,
		MaxRequestBodyBytes:        maxRequestBytes,
	})
	protect := http.NewCrossOriginProtection()
	return protect.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if auth.UserFrom(r.Context()) == nil {
			w.Header().Set("Content-Type", "application/json")
			challenge := d.Challenge
			if challenge == "" {
				challenge = `Bearer realm="from-scratch"`
			}
			w.Header().Set("WWW-Authenticate", challenge)
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
			return
		}
		sh.ServeHTTP(w, r)
	}))
}

// newServer builds the per-request MCP server for user u.
func newServer(d Deps, u *store.User, cache *mcp.SchemaCache) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: ServerName, Title: "from-scratch learner tools", Version: Version}, &mcp.ServerOptions{
		Instructions: instructions,
		SchemaCache:  cache,
		Capabilities: &mcp.ServerCapabilities{}, // tools capability is inferred
	})
	t := &tools{d: d, user: u}
	ro := &mcp.ToolAnnotations{ReadOnlyHint: true}
	f := false
	mcp.AddTool(s, &mcp.Tool{
		Name:        "my_state",
		Title:       "My learning state",
		Description: "The calling learner's state: now {track, lesson, goal, deadline}, skills {<id>: {level 0-4, updated, evidence_count}}, pending_proposals, plus user, track progress, next lessons, last 5 results and open job count. Levels follow the harness level rules (DESIGN.md 2.2), recomputed from recorded results.",
		Annotations: ro,
	}, t.myState)
	mcp.AddTool(s, &mcp.Tool{
		Name:        "my_history",
		Title:       "My learning history",
		Description: "The calling learner's timeline (events, quiz attempts, lab runs), newest first. query filters by case-insensitive substring on lesson id or text; empty = everything.",
		Annotations: ro,
	}, t.myHistory)
	mcp.AddTool(s, &mcp.Tool{
		Name:        "record_result",
		Title:       "Record a result",
		Description: "Record how the learner did in a teach-back, quiz, lab, mock or drill. kind: teach-check|quiz|lab|mock|drill. score: 0-100. lesson_id: lesson id, round:<round>, topic:<slug> or lab:<lab-id> (round: only records; topic: raises that skill if the library knows it; lab: counts for the lesson owning the lab). Levels: teach-check/quiz >= 70 -> 2; lab passed with <= 1 hint (notes passed=p/t; hints=h) -> 3; No-AI mock/drill >= 67 at least 7 days after reaching 3 -> 4; failed recheck or mock < 33 -> down 1; max one raise per session. Optional client_key makes retries safe; an identical result within 10 minutes is also stored once. Returns the level changes.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &f, IdempotentHint: true},
	}, t.recordResult)
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_lesson",
		Title:       "Get a lesson",
		Description: "One lesson by id: metadata, raw markdown body, sections as markdown, diagram sources, lab, quiz questions (without answers) and interview questions (model answers only when the learner is at level >= 2 on every skill of the lesson).",
		Annotations: ro,
	}, t.getLesson)
	mcp.AddTool(s, &mcp.Tool{
		Name:        "search_lessons",
		Title:       "Search lessons",
		Description: "Case-insensitive search over lesson id, title, skills and body. Every word must match somewhere; title/id/skill matches rank above body matches. Optional track filter.",
		Annotations: ro,
	}, t.searchLessons)
	mcp.AddTool(s, &mcp.Tool{
		Name:        "propose_change",
		Title:       "Propose a change",
		Description: "Suggest a change to the platform. kind: lesson|fix|lab|quiz|diagram|ui|feature. target: lesson id or path. diff_or_content: a unified diff or full new content (max 200 KiB); for ui and feature, plain text (problem / change / acceptance test). It is queued for the owner to review on the website (/review); nothing is applied.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &f},
	}, t.proposeChange)
	return s
}

// tools holds the per-request state: deps and the calling user.
type tools struct {
	d    Deps
	user *store.User
}

func (t *tools) now() time.Time {
	if t.d.Learn != nil && t.d.Learn.Now != nil {
		return t.d.Learn.Now()
	}
	return time.Now()
}

var (
	errNoLibrary = learn.ErrNoLibrary
	errNoLearn   = errors.New("learning service not configured on the server")
)

func (t *tools) lib() (*content.Library, error) {
	if t.d.Lib == nil {
		return nil, errNoLibrary
	}
	l := t.d.Lib()
	if l == nil {
		return nil, errNoLibrary
	}
	return l, nil
}

func textResult(s string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: s}}}
}

// internal wraps store failures so the client sees a short tool error.
func internal(what string, err error) error {
	if errors.Is(err, context.Canceled) {
		return err
	}
	return errors.New(what + " failed: " + err.Error())
}
