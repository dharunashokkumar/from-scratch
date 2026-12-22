package web

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/oauth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

type authForm struct {
	Next  string
	Email string
	Name  string
	Error string
}

func (s *Server) loginPage(w http.ResponseWriter, r *http.Request) {
	next := safeNext(r.URL.Query().Get("next"))
	if auth.UserFrom(r.Context()) != nil {
		seeOther(w, r, next)
		return
	}
	s.render(w, r, http.StatusOK, "login", s.newView(r, "Sign in", authForm{Next: next}))
}

func (s *Server) loginPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		s.badRequest(w, r, "Could not read the form.")
		return
	}
	f := authForm{Next: safeNext(r.PostFormValue("next")), Email: strings.TrimSpace(r.PostFormValue("email"))}
	tok, _, err := s.d.Auth.Login(r.Context(), f.Email, r.PostFormValue("password"))
	if err != nil {
		code := http.StatusUnauthorized
		if errors.Is(err, auth.ErrBadCredentials) {
			f.Error = "Wrong email or password."
		} else if c, msg, ok := waitError(w, err); ok {
			code, f.Error = c, msg
		} else {
			s.log.Warn("login failed", "err", err)
			f.Error = "Could not sign you in. Try again."
		}
		s.render(w, r, code, "login", s.newView(r, "Sign in", f))
		return
	}
	s.d.Auth.SetSessionCookie(w, tok)
	seeOther(w, r, f.Next)
}

// waitError maps "slow down" and "server busy" to a status, a Retry-After
// header and a message.
func waitError(w http.ResponseWriter, err error) (code int, msg string, ok bool) {
	switch {
	case errors.Is(err, auth.ErrTooManyAttempts):
		w.Header().Set("Retry-After", "600")
		return http.StatusTooManyRequests, "Too many tries. Wait 10 minutes, then try again.", true
	case errors.Is(err, auth.ErrBusy):
		w.Header().Set("Retry-After", "10")
		return http.StatusServiceUnavailable, "The site is busy right now. Wait a few seconds and try again.", true
	}
	return 0, "", false
}

func (s *Server) registerPage(w http.ResponseWriter, r *http.Request) {
	next := safeNext(r.URL.Query().Get("next"))
	if auth.UserFrom(r.Context()) != nil {
		seeOther(w, r, next)
		return
	}
	s.render(w, r, http.StatusOK, "register", s.newView(r, "Create account", authForm{Next: next}))
}

func (s *Server) registerPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		s.badRequest(w, r, "Could not read the form.")
		return
	}
	f := authForm{
		Next:  safeNext(r.PostFormValue("next")),
		Email: strings.TrimSpace(r.PostFormValue("email")),
		Name:  strings.TrimSpace(r.PostFormValue("name")),
	}
	tok, _, err := s.d.Auth.Register(r.Context(), f.Email, f.Name, r.PostFormValue("password"))
	if err != nil {
		code := http.StatusBadRequest
		switch {
		case errors.Is(err, auth.ErrTooManyAttempts):
			code = http.StatusTooManyRequests
			w.Header().Set("Retry-After", "3600")
			f.Error = "Too many tries from this network. Try again in an hour."
		case errors.Is(err, auth.ErrBusy):
			code, f.Error, _ = waitError(w, err)
		case errors.Is(err, auth.ErrInvalidEmail):
			f.Error = "That email address does not look right. Check it and try again."
		case errors.Is(err, auth.ErrPasswordTooLong):
			f.Error = "That password is too long. Use 1,000 characters or fewer."
		case errors.Is(err, auth.ErrEmailTaken):
			f.Error = "Could not make an account with that email. If you already have one, sign in instead."
		case errors.Is(err, auth.ErrWeakPassword):
			f.Error = "Use a password of at least 10 characters."
		case errors.Is(err, auth.ErrRegistrationClosed):
			f.Error = "Registration is invite-only right now."
		default:
			s.log.Warn("register failed", "err", err)
			f.Error = "Could not create the account. Check the fields and try again."
		}
		s.render(w, r, code, "register", s.newView(r, "Create account", f))
		return
	}
	s.d.Auth.SetSessionCookie(w, tok)
	seeOther(w, r, f.Next)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(auth.SessionCookie); err == nil && c.Value != "" {
		if err := s.d.Auth.Logout(r.Context(), c.Value); err != nil {
			s.log.Warn("logout", "err", err)
		}
	}
	s.d.Auth.ClearSessionCookie(w)
	seeOther(w, r, "/")
}

// ---- Password ----

type passwordData struct {
	Email string
	Done  bool
	Error string
}

// passwordChanger is the part of *auth.Service behind /settings/password.
type passwordChanger interface {
	ChangePassword(ctx context.Context, userID int64, sessionToken, current, next string) error
}

// cookieSession returns the raw session cookie when the request is signed in
// by it. API tokens must not be able to change the password or approve apps.
func (s *Server) cookieSession(r *http.Request) (string, bool) {
	c, err := r.Cookie(auth.SessionCookie)
	if err != nil || c.Value == "" || s.d.Auth.CSRFToken(r) == "" {
		return "", false
	}
	return c.Value, true
}

func (s *Server) passwordPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, "password", s.newView(r, "Change password", passwordData{Email: auth.UserFrom(r.Context()).Email}))
}

func (s *Server) passwordPost(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r.Context())
	pc, ok := s.d.Auth.(passwordChanger)
	if !ok {
		s.notFound(w, r)
		return
	}
	sess, ok := s.cookieSession(r)
	if !ok {
		s.forbidden(w, r, "Sign in with your browser to change the password.")
		return
	}
	d := passwordData{Email: u.Email}
	code := http.StatusBadRequest
	next := r.PostFormValue("new")
	if next != r.PostFormValue("again") {
		d.Error = "The two new passwords are not the same. Type them again."
	} else {
		err := pc.ChangePassword(r.Context(), u.ID, sess, r.PostFormValue("current"), next)
		switch {
		case err == nil:
			code, d.Done = http.StatusOK, true
		case errors.Is(err, auth.ErrBadCredentials):
			d.Error = "The current password is wrong."
		case errors.Is(err, auth.ErrWeakPassword):
			d.Error = "Use a new password of at least 10 characters."
		case errors.Is(err, auth.ErrPasswordTooLong):
			d.Error = "That new password is too long. Use 1,000 characters or fewer."
		case errors.Is(err, auth.ErrSamePassword):
			d.Error = "The new password is the same as the old one. Pick a different one."
		default:
			c, msg, ok := waitError(w, err)
			if !ok {
				s.fail(w, r, err)
				return
			}
			code, d.Error = c, msg
		}
	}
	s.render(w, r, code, "password", s.newView(r, "Change password", d))
}

// ---- API tokens ----

type tokensData struct {
	Tokens  []store.APIToken
	Apps    []oauth.App // connected apps; disconnect with POST /settings/apps/{ID}/disconnect
	Created string      // raw token, shown once
	Name    string
	Error   string
	BaseURL string
}

func (s *Server) tokensData(r *http.Request) (*tokensData, error) {
	u := auth.UserFrom(r.Context())
	ts, err := s.d.Store.ListAPITokens(r.Context(), u.ID)
	if err != nil {
		return nil, err
	}
	apps, err := s.connectedApps(r)
	if err != nil {
		return nil, err
	}
	return &tokensData{Tokens: ts, Apps: apps, BaseURL: s.d.BaseURL}, nil
}

func (s *Server) tokensPage(w http.ResponseWriter, r *http.Request) {
	d, err := s.tokensData(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "tokens", s.newView(r, "API tokens", d))
}

func (s *Server) tokensCreate(w http.ResponseWriter, r *http.Request) {
	// A key must not be able to make another key: ending it would then not end the access.
	if auth.IsBearer(r) {
		s.forbidden(w, r, "Sign in with your browser to make an access key.")
		return
	}
	u := auth.UserFrom(r.Context())
	name := strings.TrimSpace(r.PostFormValue("name"))
	if len(name) > 80 {
		name = name[:80]
	}
	if name == "" {
		name = "token"
	}
	raw, _, err := s.d.Auth.CreateAPIToken(r.Context(), u, name)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	d, err := s.tokensData(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	d.Created, d.Name = raw, name
	w.Header().Set("Cache-Control", "no-store")
	s.render(w, r, http.StatusOK, "tokens", s.newView(r, "API tokens", d))
}

func (s *Server) tokensRevoke(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		s.notFound(w, r)
		return
	}
	if err := s.d.Store.RevokeAPIToken(r.Context(), u.ID, id); err != nil && !errors.Is(err, store.ErrNotFound) {
		s.fail(w, r, err)
		return
	}
	seeOther(w, r, "/settings/tokens")
}

// ---- Device-code approval ----

type deviceData struct {
	Code   string
	Device *store.DeviceCode
	Result string // "approved" | "denied"
	Error  string
}

func normCode(c string) string {
	return strings.ToUpper(strings.TrimSpace(c))
}

func (s *Server) devicePage(w http.ResponseWriter, r *http.Request) {
	d := deviceData{Code: normCode(r.URL.Query().Get("code"))}
	if d.Code != "" {
		dev, err := s.d.Auth.LookupDevice(r.Context(), d.Code)
		switch {
		case err != nil:
			d.Error = "That code is unknown or has expired. Run `fromscratch login` again for a new one."
		default:
			d.Device = dev
		}
	}
	s.render(w, r, http.StatusOK, "device", s.newView(r, "Connect a device", d))
}

func (s *Server) devicePost(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r.Context())
	d := deviceData{Code: normCode(r.PostFormValue("code"))}
	dev, err := s.d.Auth.LookupDevice(r.Context(), d.Code)
	if err != nil {
		d.Error = "That code is unknown or has expired. Run `fromscratch login` again for a new one."
		s.render(w, r, http.StatusBadRequest, "device", s.newView(r, "Connect a device", d))
		return
	}
	d.Device = dev
	switch r.PostFormValue("action") {
	case "approve":
		err = s.d.Auth.ApproveDevice(r.Context(), d.Code, u)
		d.Result = "approved"
	case "deny":
		err = s.d.Auth.DenyDevice(r.Context(), d.Code)
		d.Result = "denied"
	default:
		s.badRequest(w, r, "Choose approve or deny.")
		return
	}
	if err != nil {
		s.log.Warn("device decision", "err", err)
		d.Result = ""
		d.Error = "Could not record that. The code may have expired; run `fromscratch login` again."
		s.render(w, r, http.StatusBadRequest, "device", s.newView(r, "Connect a device", d))
		return
	}
	s.render(w, r, http.StatusOK, "device", s.newView(r, "Connect a device", d))
}
