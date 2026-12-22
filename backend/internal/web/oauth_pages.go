package web

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/oauth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// consentData feeds oauth_consent.html. Exactly one of these is the case:
// Error is set, Return is set (the learner decided), or Req waits for a yes
// or no.
type consentData struct {
	Req    *oauth.AuthRequest
	Email  string // the signed-in account
	Return string // where the browser goes next
	Denied bool
	Error  string
}

// consentHeaders repeats the two headers the consent page cannot do without,
// so it stays unframeable even if the site-wide ones are ever loosened.
func consentHeaders(w http.ResponseWriter) {
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Add("Content-Security-Policy", "frame-ancestors 'none'")
	w.Header().Set("Cache-Control", "no-store")
}

// checkConsent validates the request. ok is false when a page was written.
func (s *Server) checkConsent(w http.ResponseWriter, r *http.Request, q url.Values) (*oauth.AuthRequest, bool) {
	if s.d.OAuth == nil {
		s.notFound(w, r)
		return nil, false
	}
	consentHeaders(w)
	req, err := s.d.OAuth.CheckRequest(r.Context(), q)
	var bad *oauth.RequestError
	switch {
	case errors.As(err, &bad):
		s.render(w, r, http.StatusBadRequest, "oauth_consent", s.newView(r, "Could not connect", consentData{Error: bad.Msg}))
		return nil, false
	case err != nil:
		s.fail(w, r, err)
		return nil, false
	}
	if auth.UserFrom(r.Context()) == nil {
		// Sign in (or sign up) first, then come back to this same page.
		seeOther(w, r, "/login?next="+url.QueryEscape(oauth.PathAuthorize+"?"+req.Form().Encode()))
		return nil, false
	}
	if _, ok := s.cookieSession(r); !ok {
		s.forbidden(w, r, "Sign in with your browser to connect an app.")
		return nil, false
	}
	return req, true
}

func (s *Server) oauthConsentPage(w http.ResponseWriter, r *http.Request) {
	req, ok := s.checkConsent(w, r, r.URL.Query())
	if !ok {
		return
	}
	s.render(w, r, http.StatusOK, "oauth_consent", s.newView(r, "Connect an app", consentData{Req: req, Email: auth.UserFrom(r.Context()).Email}))
}

// oauthConsentPost records the decision and sends the browser back to the app.
//
// The site's CSP says form-action 'self', and browsers apply it to every
// redirect that follows a form post, so a plain 303 to the app is blocked.
// Allowing the app's origin would weaken the page and still break when the app
// redirects once more. Instead the answer is a normal page that moves on by
// itself with a Refresh header (not part of the form post, so form-action does
// not apply) and has a link for browsers that ignore it.
func (s *Server) oauthConsentPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		s.badRequest(w, r, "Could not read the form.")
		return
	}
	req, ok := s.checkConsent(w, r, r.PostForm)
	if !ok {
		return
	}
	u := auth.UserFrom(r.Context())
	d := consentData{Req: req, Email: u.Email}
	switch r.PostFormValue("action") {
	case "allow":
		to, err := s.d.OAuth.Approve(r.Context(), req, u.ID)
		if errors.Is(err, oauth.ErrTooMany) {
			w.Header().Set("Retry-After", "3600")
			s.render(w, r, http.StatusTooManyRequests, "oauth_consent", s.newView(r, "Could not connect",
				consentData{Error: "You connected many apps in the last hour. Wait an hour, then try again."}))
			return
		}
		if err != nil {
			s.fail(w, r, err)
			return
		}
		d.Return = to
	case "deny":
		d.Return, d.Denied = s.d.OAuth.Deny(req), true
	default:
		s.badRequest(w, r, "Choose allow or deny.")
		return
	}
	w.Header().Set("Refresh", "0;url="+d.Return)
	s.render(w, r, http.StatusOK, "oauth_consent", s.newView(r, "Going back to the app", d))
}

// connectedApps lists the apps connected to the signed-in learner, for any
// settings page.
func (s *Server) connectedApps(r *http.Request) ([]oauth.App, error) {
	if s.d.OAuth == nil {
		return nil, nil
	}
	return s.d.OAuth.Apps(r.Context(), auth.UserFrom(r.Context()).ID)
}

// appDisconnect ends one connection: POST /settings/apps/{id}/disconnect.
func (s *Server) appDisconnect(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || s.d.OAuth == nil {
		s.notFound(w, r)
		return
	}
	err = s.d.OAuth.Disconnect(r.Context(), auth.UserFrom(r.Context()).ID, id)
	if errors.Is(err, store.ErrNotFound) {
		s.notFound(w, r)
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	seeOther(w, r, "/settings/tokens")
}
