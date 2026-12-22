package api

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/game"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
	"github.com/dharunashokkumar/from-scratch/backend/protocol"
)

// Limits.
const (
	MaxLabFile   = 1 << 20  // GET /api/lessons/{id}/files/{name}
	MaxLabOutput = 16 << 10 // stored lab output
	maxJSONBody  = 256 << 10
	PathTokens   = "/api/tokens"
	PathToken    = "/api/tokens/{id}"
	PathJob      = "/api/jobs/{id}"
)

// deviceIssuer is the device-flow part of *auth.Service that the API needs
// (not part of auth.Authenticator, which is the browser-side contract).
type deviceIssuer interface {
	StartDevice(ctx context.Context, clientName string) (string, *store.DeviceCode, error)
	PollDeviceErr(ctx context.Context, deviceCode string) (string, *store.User, string, error)
	DeviceTiming() (ttl, interval time.Duration)
}

// agentServer is the WebSocket side of *jobs.MemHub.
type agentServer interface {
	AgentHandler() http.Handler
}

// API serves /api/* and /healthz.
type API struct {
	d   Deps
	log *slog.Logger
}

// New builds the API.
func New(d Deps) *API {
	d.BaseURL = strings.TrimRight(d.BaseURL, "/")
	if d.Game == nil {
		d.Game = game.New(d.Store, d.Learn, d.Lib)
	}
	return &API{d: d, log: slog.Default()}
}

// Routes registers the API routes on mux.
func (a *API) Routes(mux *http.ServeMux) {
	user := func(h http.HandlerFunc) http.Handler { return a.d.Auth.LoadUser(a.d.Auth.RequireUser(h)) }
	owner := func(h http.HandlerFunc) http.Handler { return a.d.Auth.LoadUser(a.d.Auth.RequireOwner(h)) }

	mux.HandleFunc("GET "+protocol.PathHealth, a.health)
	mux.HandleFunc("POST "+protocol.PathDeviceCode, a.deviceCode)
	mux.HandleFunc("POST "+protocol.PathDeviceToken, a.deviceToken)

	mux.Handle("GET "+protocol.PathMe, user(a.me))
	mux.Handle("GET "+protocol.PathAgentWS, user(a.agentWS))
	mux.Handle("GET "+protocol.PathLessonLab, user(a.labSpec))
	mux.Handle("GET "+protocol.PathLessonLabFile, user(a.labFile))
	mux.Handle("POST "+protocol.PathLabResult, user(a.labResult))
	mux.Handle("GET "+PathJob, user(a.job))
	mux.Handle("POST "+PathTokens, user(a.csrf(a.createToken)))
	mux.Handle("GET "+PathTokens, user(a.listTokens))
	mux.Handle("DELETE "+PathToken, user(a.csrf(a.revokeToken)))
	mux.Handle("GET "+protocol.PathState, user(a.state))

	// Owner only: proposal review queue.
	mux.Handle("GET "+protocol.PathAdminProposals, owner(a.adminProposals))
	mux.Handle("GET "+protocol.PathAdminProposal, owner(a.adminProposal))
	mux.Handle("POST "+protocol.PathAdminProposalDecision, owner(a.csrf(a.adminDecide)))

	// Unknown /api/ paths: JSON 404 instead of the web UI's HTML page.
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeErr(w, http.StatusNotFound, "not_found", "no such API endpoint")
	})
}

// ---- helpers ----

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, code, desc string) {
	writeJSON(w, status, protocol.ErrorResponse{Error: code, Description: desc})
}

func (a *API) internal(w http.ResponseWriter, r *http.Request, err error) {
	a.log.Error("api error", "path", r.URL.Path, "err", err)
	writeErr(w, http.StatusInternalServerError, "server_error", "internal error")
}

// decode reads a JSON body (or, for HTML-ish clients, an urlencoded form
// handled by the caller). Unknown fields are ignored.
func decode(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBody)
	err := json.NewDecoder(r.Body).Decode(v)
	if errors.Is(err, io.EOF) {
		return nil // empty body = zero value
	}
	return err
}

func isJSON(r *http.Request) bool {
	ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	return ct == "" || ct == "application/json"
}

// csrf: cookie-authenticated unsafe requests must carry the session's CSRF
// token (X-CSRF-Token header or "csrf" form field). Bearer requests pass,
// because Auth.CSRFToken returns "" for them.
func (a *API) csrf(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		want := a.d.Auth.CSRFToken(r)
		if want == "" {
			next(w, r)
			return
		}
		got := r.Header.Get("X-CSRF-Token")
		if got == "" && !isJSON(r) {
			r.Body = http.MaxBytesReader(w, r.Body, maxJSONBody)
			got = r.PostFormValue("csrf")
		}
		if subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
			writeErr(w, http.StatusForbidden, "csrf", "invalid or missing CSRF token")
			return
		}
		next(w, r)
	}
}

func (a *API) lib() *content.Library {
	if a.d.Lib == nil {
		return nil
	}
	return a.d.Lib()
}

func (a *API) lesson(w http.ResponseWriter, r *http.Request) *content.Lesson {
	lib := a.lib()
	id := r.PathValue("id")
	if lib == nil || lib.Lessons[id] == nil {
		writeErr(w, http.StatusNotFound, "not_found", "no such lesson")
		return nil
	}
	return lib.Lessons[id]
}

func meOf(u *store.User) protocol.Me {
	return protocol.Me{ID: u.ID, Email: u.Email, Name: u.Name, Role: string(u.Role)}
}

// ---- handlers ----

type healthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
	Lessons int    `json:"lessons"`
	Error   string `json:"error,omitempty"`
}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	res := healthResponse{Status: "ok", Version: a.d.Version}
	if lib := a.lib(); lib != nil {
		res.Lessons = len(lib.Lessons)
	}
	if err := a.d.Store.Ping(ctx); err != nil {
		a.log.Warn("health: store ping failed", "err", err)
		res.Status, res.Error = "unavailable", "database unreachable"
		writeJSON(w, http.StatusServiceUnavailable, res)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) deviceCode(w http.ResponseWriter, r *http.Request) {
	dev, ok := a.d.Auth.(deviceIssuer)
	if !ok {
		writeErr(w, http.StatusNotImplemented, "unsupported", "device login is not available")
		return
	}
	var req protocol.DeviceCodeRequest
	if err := decode(w, r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_request", "body must be JSON")
		return
	}
	raw, d, err := dev.StartDevice(r.Context(), req.ClientName)
	if err != nil {
		a.internal(w, r, err)
		return
	}
	ttl, interval := dev.DeviceTiming()
	verify := a.d.BaseURL + protocol.PathDeviceVerify
	writeJSON(w, http.StatusOK, protocol.DeviceCodeResponse{
		DeviceCode: raw, UserCode: d.UserCode,
		VerificationURI: verify, VerificationURIComplete: verify + "?code=" + d.UserCode,
		ExpiresIn: int(ttl / time.Second), Interval: int(interval / time.Second),
	})
}

func (a *API) deviceToken(w http.ResponseWriter, r *http.Request) {
	dev, ok := a.d.Auth.(deviceIssuer)
	if !ok {
		writeErr(w, http.StatusNotImplemented, "unsupported", "device login is not available")
		return
	}
	var req protocol.DeviceTokenRequest
	if err := decode(w, r, &req); err != nil || req.DeviceCode == "" {
		writeErr(w, http.StatusBadRequest, "invalid_request", "device_code is required")
		return
	}
	raw, u, code, err := dev.PollDeviceErr(r.Context(), req.DeviceCode)
	if err != nil {
		a.internal(w, r, err)
		return
	}
	if code != "" {
		desc := map[string]string{
			protocol.ErrAuthorizationPending: "waiting for the user to approve in the browser",
			protocol.ErrSlowDown:             "polling too fast; add 5 seconds to the interval",
			protocol.ErrAccessDenied:         "the user denied the request",
			protocol.ErrExpiredToken:         "the code expired or was already used; start again",
			auth.DeviceErrInvalidGrant:       "unknown device code",
		}[code]
		writeErr(w, http.StatusBadRequest, code, desc)
		return
	}
	writeJSON(w, http.StatusOK, protocol.TokenResponse{AccessToken: raw, TokenType: "Bearer", User: meOf(u)})
}

func (a *API) me(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, meOf(auth.UserFrom(r.Context())))
}

func (a *API) agentWS(w http.ResponseWriter, r *http.Request) {
	ag, ok := a.d.Jobs.(agentServer)
	if !ok {
		writeErr(w, http.StatusNotImplemented, "unsupported", "agent connections are not available")
		return
	}
	ag.AgentHandler().ServeHTTP(w, r)
}

func (a *API) labSpec(w http.ResponseWriter, r *http.Request) {
	l := a.lesson(w, r)
	if l == nil {
		return
	}
	if l.Lab == nil {
		writeErr(w, http.StatusNotFound, "not_found", "this lesson has no lab")
		return
	}
	writeJSON(w, http.StatusOK, LabSpec(l))
}

// LabSpec converts a lesson's lab.yaml into the wire type.
func LabSpec(l *content.Lesson) protocol.LabSpec {
	lab := l.Lab
	spec := protocol.LabSpec{
		LessonID: l.ID, ID: lab.ID, Kind: lab.Kind, Env: lab.Env,
		Steps:   []protocol.LabStep{},
		Starter: lab.Starter, StarterSource: lab.StarterSource,
		Setup: lab.Setup, Goal: lab.Goal, Check: lab.Check,
		Title: lab.Title, Compile: lab.Compile, IO: lab.IO, Bugs: lab.Bugs,
		Hints: lab.Hints, Rubric: lab.Rubric, Solution: lab.Solution, TimeLimitMinutes: lab.TimeLimitMinutes, Needs: lab.Needs, MayPassEarly: lab.MayPassEarly, Tools: lab.Tools, GoalAfterSteps: lab.GoalAfterSteps,
	}
	for _, s := range lab.Steps {
		spec.Steps = append(spec.Steps, protocol.LabStep{Prompt: s.Prompt, Hint: s.Hint, Check: s.Check, Solution: s.Solution, Internet: s.Internet, Rubric: s.Rubric})
	}
	for _, t := range lab.Tests {
		spec.Tests = append(spec.Tests, protocol.LabTest{Name: t.Name, Input: t.Input, Expected: t.Expected})
	}
	return spec
}

// validFileName accepts one plain path element.
func validFileName(n string) bool {
	if n == "" || n == "." || n == ".." || len(n) > 255 || strings.HasPrefix(n, ".") {
		return false
	}
	return !strings.ContainsAny(n, "/\\\x00") && filepath.Base(n) == n
}

func (a *API) labFile(w http.ResponseWriter, r *http.Request) {
	l := a.lesson(w, r)
	if l == nil {
		return
	}
	name := r.PathValue("name")
	notFound := func() { writeErr(w, http.StatusNotFound, "not_found", "no such file") }
	if !validFileName(name) || l.Dir == "" {
		notFound()
		return
	}
	dir, err := filepath.Abs(l.Dir)
	if err != nil {
		notFound()
		return
	}
	// os.Root confines the open to the lesson dir (no "..", no symlink escape).
	root, err := os.OpenRoot(dir)
	if err != nil {
		notFound()
		return
	}
	defer root.Close()
	fi, err := root.Lstat(name)
	if err != nil || !fi.Mode().IsRegular() {
		notFound()
		return
	}
	if fi.Size() > MaxLabFile {
		writeErr(w, http.StatusRequestEntityTooLarge, "too_large", "file is larger than 1 MiB")
		return
	}
	f, err := root.Open(name)
	if err != nil {
		notFound()
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("Content-Length", strconv.FormatInt(fi.Size(), 10))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.CopyN(w, f, MaxLabFile)
}

func (a *API) labResult(w http.ResponseWriter, r *http.Request) {
	l := a.lesson(w, r)
	if l == nil {
		return
	}
	if l.Lab == nil {
		writeErr(w, http.StatusBadRequest, "invalid_request", "this lesson has no lab")
		return
	}
	var req protocol.LabResultRequest
	if err := decode(w, r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_request", "body must be a JSON lab result")
		return
	}
	if req.LabID != "" && req.LabID != l.Lab.ID {
		writeErr(w, http.StatusBadRequest, "invalid_request", "lab_id does not match this lesson's lab")
		return
	}
	if req.StepsTotal < 0 || req.StepsPassed < 0 || req.StepsPassed > req.StepsTotal && req.StepsTotal > 0 {
		writeErr(w, http.StatusBadRequest, "invalid_request", "bad step counts")
		return
	}
	out := req.Output
	if len(out) > MaxLabOutput {
		out = out[len(out)-MaxLabOutput:] // keep the tail: that is where failures are
	}
	if a.d.Learn == nil {
		writeErr(w, http.StatusNotImplemented, "unsupported", "learning service missing")
		return
	}
	u := auth.UserFrom(r.Context())
	res := &store.LabResult{LabID: l.Lab.ID, Passed: req.Passed, StepsPassed: req.StepsPassed, StepsTotal: req.StepsTotal, Output: out}
	// The credit is paid once however often it is asked for, so it goes first: after an error the
	// CLI sends the result again and nothing is lost or paid twice.
	if res.Passed {
		if err := a.d.Game.LabPassed(r.Context(), u.ID, l.ID); err != nil {
			a.internal(w, r, err)
			return
		}
	}
	if err := a.d.Learn.LabResult(r.Context(), u.ID, l, res); err != nil {
		a.internal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// JobJSON is the GET /api/jobs/{id} response.
type JobJSON struct {
	ID         int64      `json:"id"`
	Kind       string     `json:"kind"`
	LessonID   string     `json:"lesson_id,omitempty"`
	Status     string     `json:"status"`
	Output     string     `json:"output"`
	Error      string     `json:"error,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	StartedAt  *time.Time `json:"started_at,omitempty"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
}

func (a *API) job(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusNotFound, "not_found", "no such job")
		return
	}
	j, err := a.d.Store.GetJob(r.Context(), auth.UserFrom(r.Context()).ID, id)
	if errors.Is(err, store.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "not_found", "no such job")
		return
	}
	if err != nil {
		a.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, JobJSON{ID: j.ID, Kind: j.Kind, LessonID: j.LessonID, Status: string(j.Status),
		Output: j.Output, Error: j.Error, CreatedAt: j.CreatedAt, StartedAt: j.StartedAt, FinishedAt: j.FinishedAt})
}

// TokenJSON describes an API token (never its hash).
type TokenJSON struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Token      string     `json:"token,omitempty"` // only in the create response
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
}

func tokenJSON(t *store.APIToken) TokenJSON {
	return TokenJSON{ID: t.ID, Name: t.Name, CreatedAt: t.CreatedAt, LastUsedAt: t.LastUsedAt, RevokedAt: t.RevokedAt}
}

func (a *API) createToken(w http.ResponseWriter, r *http.Request) {
	// A key must not be able to make another key: ending it would then not end the access.
	if auth.IsBearer(r) {
		writeErr(w, http.StatusForbidden, "forbidden", "make access keys on the website, signed in with your browser")
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if isJSON(r) {
		if err := decode(w, r, &req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid_request", "body must be JSON")
			return
		}
	} else {
		r.Body = http.MaxBytesReader(w, r.Body, maxJSONBody)
		req.Name = r.PostFormValue("name")
	}
	if strings.TrimSpace(req.Name) == "" {
		writeErr(w, http.StatusBadRequest, "invalid_request", "name is required")
		return
	}
	raw, t, err := a.d.Auth.CreateAPIToken(r.Context(), auth.UserFrom(r.Context()), req.Name)
	if err != nil {
		a.internal(w, r, err)
		return
	}
	out := tokenJSON(t)
	out.Token = raw
	writeJSON(w, http.StatusCreated, out)
}

func (a *API) listTokens(w http.ResponseWriter, r *http.Request) {
	ts, err := a.d.Store.ListAPITokens(r.Context(), auth.UserFrom(r.Context()).ID)
	if err != nil {
		a.internal(w, r, err)
		return
	}
	out := make([]TokenJSON, 0, len(ts))
	for i := range ts {
		out = append(out, tokenJSON(&ts[i]))
	}
	writeJSON(w, http.StatusOK, map[string]any{"tokens": out})
}

func (a *API) revokeToken(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusNotFound, "not_found", "no such token")
		return
	}
	err = a.d.Store.RevokeAPIToken(r.Context(), auth.UserFrom(r.Context()).ID, id)
	if errors.Is(err, store.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "not_found", "no such token")
		return
	}
	if err != nil {
		a.internal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
