package web

import (
	"context"
	"crypto/subtle"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"strings"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
)

type access int

const (
	public access = iota
	userOnly
	ownerOnly
)

// maxForm caps form bodies (answers, questions, proposal notes).
const maxForm = 1 << 20

// Routes registers every page route. Each handler is wrapped as:
//
//	recover -> security headers -> Auth.LoadUser -> RequireUser/RequireOwner -> CSRF -> handler
//
// It also registers "/" as the 404 catch-all; /api/*, /mcp and /healthz are
// more specific patterns registered by the api package and win over it.
func (s *Server) Routes(mux *http.ServeMux) {
	h := func(pattern string, a access, fn http.HandlerFunc) {
		mux.Handle(pattern, s.chain(fn, a))
	}

	mux.Handle("GET /static/", s.secure(http.HandlerFunc(s.static)))

	h("GET /{$}", public, s.home)
	h("GET /login", public, s.loginPage)
	h("POST /login", public, s.loginPost)
	h("GET /register", public, s.registerPage)
	h("POST /register", public, s.registerPost)
	h("POST /logout", public, s.logout)

	// Without an account: the first part of the first lesson.
	h("GET /try", public, s.tryPage)
	h("POST /try/exercise", public, s.tryExercise)

	h("GET /tracks", public, s.tracksPage)
	h("GET /tracks/{track}", public, s.trackPage)

	h("GET /welcome", userOnly, s.welcomePage)
	h("POST /welcome", userOnly, s.welcomePost)

	h("GET /lessons/{id}", userOnly, s.lessonPage)
	h("GET /lessons/{id}/full", userOnly, s.lessonFull)
	h("GET /lessons/{id}/p/{part}", userOnly, s.partPage)
	h("POST /lessons/{id}/p/{part}/finish", userOnly, s.partFinish)
	h("POST /exercise", userOnly, s.exercisePost)
	h("GET /review", userOnly, s.reviewSession)
	h("POST /review/finish", userOnly, s.reviewFinish)
	h("POST /messages/{id}/dismiss", userOnly, s.dismissMessage)

	h("GET /plan", userOnly, s.planPage)
	h("GET /plan/live", userOnly, s.planLive)
	h("POST /plan/interview", userOnly, s.planInterview)
	h("POST /plan/answer", userOnly, s.planAnswer)
	h("POST /plan/again", userOnly, s.planAgain)
	h("POST /plan/stop", userOnly, s.planStop)
	h("POST /plan/continue", userOnly, s.planContinue)
	h("POST /plan/look", userOnly, s.planLook)
	h("POST /plan/auto", userOnly, s.planAuto)
	h("POST /plan/lessons", userOnly, s.planLesson)
	h("POST /plan/lessons/{id}/delete", userOnly, s.planLessonDelete)
	h("GET /plan/questions", userOnly, s.planQuestions)
	h("POST /plan/questions", userOnly, s.planQuestionsPost)

	h("GET /me", userOnly, s.mePage)
	h("GET /settings", userOnly, s.settingsPage)
	h("POST /settings", userOnly, s.settingsPost)
	h("GET /reminder.ics", userOnly, s.reminderICS)
	h("GET /connect", userOnly, s.connectPage)
	h("POST /connect/token", userOnly, s.connectToken)
	h("GET /download/{file}", public, s.download)

	h("POST /lessons/{id}/ask", userOnly, s.askPost)
	h("GET /lessons/{id}/quiz", userOnly, s.quizPage)
	h("POST /lessons/{id}/quiz", userOnly, s.quizPost)
	h("GET /lessons/{id}/lab", userOnly, s.labPage)
	h("GET /lessons/{id}/practice", userOnly, s.practicePage)
	h("POST /lessons/{id}/practice/start", userOnly, s.practiceStart)
	h("POST /lessons/{id}/practice/answer", userOnly, s.practiceAnswer)
	h("POST /lessons/{id}/practice/section", userOnly, s.practiceSection)
	h("POST /lessons/{id}/practice/submit", userOnly, s.practiceSubmit)
	h("GET /lessons/{id}/interview", userOnly, s.lessonInterview)
	h("POST /lessons/{id}/interview/grade", userOnly, s.interviewGrade)
	h("GET /interview", userOnly, s.interviewHub)

	h("GET /jobs/{id}", userOnly, s.jobPage)
	h("GET /jobs/{id}/stream", userOnly, s.jobStream)
	h("POST /jobs/{id}/cancel", userOnly, s.jobCancel)

	// The owner's queue of proposed changes. POST /review/{id} is its old address.
	h("GET /review-queue", ownerOnly, s.reviewPage)
	h("POST /review-queue/{id}", ownerOnly, s.reviewPost)
	h("POST /review/{id}", ownerOnly, s.reviewPost)

	h("GET /settings/tokens", userOnly, s.tokensPage)
	h("POST /settings/tokens", userOnly, s.tokensCreate)
	h("POST /settings/tokens/{id}/revoke", userOnly, s.tokensRevoke)

	h("GET /settings/password", userOnly, s.passwordPage)
	h("POST /settings/password", userOnly, s.passwordPost)

	h("POST /settings/apps/{id}/disconnect", userOnly, s.appDisconnect)

	// Public: the handlers check the request first, then ask for a sign-in.
	h("GET /oauth/authorize", public, s.oauthConsentPage)
	h("POST /oauth/authorize", public, s.oauthConsentPost)

	h("GET /device", userOnly, s.devicePage)
	h("POST /device", userOnly, s.devicePost)

	h("GET /changelog", userOnly, s.changelogPage)

	h("/", public, s.notFound)
}

func (s *Server) chain(fn http.HandlerFunc, a access) http.Handler {
	var next http.Handler = s.csrf(fn)
	switch a {
	case userOnly:
		next = s.d.Auth.RequireUser(next)
	case ownerOnly:
		next = s.d.Auth.RequireOwner(next)
	}
	memo := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), libKey{}, &libMemo{})))
	})
	return s.secure(s.d.Auth.LoadUser(memo))
}

// secure recovers panics and sets security headers (unless the outer server
// already set them).
func (s *Server) secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				s.fail(w, r, fmt.Errorf("panic: %v", v))
			}
		}()
		hd := w.Header()
		setDefault := func(k, v string) {
			if hd.Get(k) == "" {
				hd.Set(k, v)
			}
		}
		setDefault("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
		setDefault("X-Content-Type-Options", "nosniff")
		setDefault("Referrer-Policy", "same-origin")
		setDefault("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}

// csrf rejects unsafe-method requests made with a cookie session unless they
// carry the session's CSRF token (form field "csrf" or X-CSRF-Token header).
// Bearer-authenticated requests are exempt (browsers cannot attach that
// header cross-site without a CORS preflight).
func (s *Server) csrf(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxForm)
		if strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			next.ServeHTTP(w, r)
			return
		}
		if !s.sameOrigin(r) {
			s.forbidden(w, r, "This form was sent from another site, so it was refused.")
			return
		}
		want := s.d.Auth.CSRFToken(r)
		if want == "" {
			if auth.UserFrom(r.Context()) == nil {
				// Signed-out forms (login, register): nothing to protect
				// beyond the same-origin check above.
				next.ServeHTTP(w, r)
				return
			}
			s.forbidden(w, r, "Your session has no form token. Sign in again.")
			return
		}
		got := r.Header.Get("X-CSRF-Token")
		if got == "" {
			got = r.PostFormValue("csrf")
		}
		if subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
			s.forbidden(w, r, "This form has expired. Reload the page and try again.")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// sameOrigin checks Origin (or Sec-Fetch-Site when Origin is absent).
func (s *Server) sameOrigin(r *http.Request) bool {
	o := r.Header.Get("Origin")
	if o == "" {
		return r.Header.Get("Sec-Fetch-Site") != "cross-site"
	}
	if o == "null" {
		return false
	}
	u, err := url.Parse(o)
	if err != nil || u.Host == "" {
		return false
	}
	if strings.EqualFold(u.Host, r.Host) {
		return true
	}
	if s.d.BaseURL != "" {
		if b, err := url.Parse(s.d.BaseURL); err == nil && strings.EqualFold(b.Host, u.Host) {
			return true
		}
	}
	return false
}

// static serves ui/static. Requests with ?v=<hash> (from {{asset}}) are
// cached for a year; others briefly. Dev mode disables caching.
func (s *Server) static(w http.ResponseWriter, r *http.Request) {
	t, err := s.templates()
	if err != nil {
		s.fail(w, r, err)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/static/")
	if name == "" || strings.HasSuffix(name, "/") || !fs.ValidPath(name) {
		s.notFound(w, r)
		return
	}
	if _, ok := t.assets[name]; !ok {
		s.notFound(w, r)
		return
	}
	switch {
	case s.d.DevMode:
		w.Header().Set("Cache-Control", "no-cache")
	case r.URL.Query().Get("v") != "":
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	default:
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}
	http.ServeFileFS(w, r, t.static, name)
}

// safeNext allows only local paths ("/x", never "//x" or "/\x").
func safeNext(next string) string {
	if next == "" || !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.HasPrefix(next, "/\\") {
		return "/"
	}
	if strings.ContainsAny(next, "\r\n\t") {
		return "/"
	}
	u, err := url.Parse(next)
	if err != nil || u.Scheme != "" || u.Host != "" {
		return "/"
	}
	return next
}
