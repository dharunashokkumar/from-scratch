package oauth

import (
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"slices"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
	"github.com/dharunashokkumar/from-scratch/backend/protocol"
)

// Routes registers the machine endpoints. The consent page belongs to package
// web.
func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET "+PathResourceMeta, s.resourceMeta)
	mux.HandleFunc("GET "+PathResourceMeta+protocol.PathMCP, s.resourceMeta)
	mux.HandleFunc("GET "+PathServerMeta, s.serverMeta)
	mux.HandleFunc("POST "+PathRegister, s.register)
	mux.HandleFunc("POST "+PathToken, s.token)
	mux.HandleFunc("POST "+PathRevoke, s.revoke)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	h := w.Header()
	h.Set("Content-Type", "application/json")
	if h.Get("Cache-Control") == "" {
		h.Set("Cache-Control", "no-store")
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, desc string) {
	writeJSON(w, status, map[string]string{"error": code, "error_description": desc})
}

func (s *Service) serverError(w http.ResponseWriter, r *http.Request, err error) {
	s.opt.Log.Error("oauth", "path", r.URL.Path, "err", err)
	writeError(w, http.StatusInternalServerError, "server_error", "internal error")
}

// resourceMeta is RFC 9728. Both addresses describe the same resource: the
// exact URL a learner pastes.
func (s *Service) resourceMeta(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=300")
	writeJSON(w, http.StatusOK, map[string]any{
		"resource":                 s.resource,
		"resource_name":            "from-scratch",
		"authorization_servers":    []string{s.opt.BaseURL},
		"scopes_supported":         []string{Scope},
		"bearer_methods_supported": []string{"header"},
	})
}

// serverMeta is RFC 8414.
func (s *Service) serverMeta(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=300")
	none := []string{"none"}
	writeJSON(w, http.StatusOK, map[string]any{
		"issuer":                                         s.opt.BaseURL,
		"authorization_endpoint":                         s.opt.BaseURL + PathAuthorize,
		"token_endpoint":                                 s.opt.BaseURL + PathToken,
		"registration_endpoint":                          s.opt.BaseURL + PathRegister,
		"revocation_endpoint":                            s.opt.BaseURL + PathRevoke,
		"response_types_supported":                       []string{"code"},
		"response_modes_supported":                       []string{"query"},
		"grant_types_supported":                          []string{"authorization_code", "refresh_token"},
		"token_endpoint_auth_methods_supported":          none,
		"revocation_endpoint_auth_methods_supported":     none,
		"code_challenge_methods_supported":               []string{"S256"},
		"scopes_supported":                               []string{Scope},
		"authorization_response_iss_parameter_supported": true,
	})
}

type registration struct {
	RedirectURIs  []string `json:"redirect_uris"`
	ClientName    string   `json:"client_name"`
	GrantTypes    []string `json:"grant_types"`
	ResponseTypes []string `json:"response_types"`
}

// register is RFC 7591. Every client becomes a public one (PKCE, no secret),
// whatever it asked for; the response says so, as the RFC allows.
func (s *Service) register(w http.ResponseWriter, r *http.Request) {
	if ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); ct != "application/json" {
		writeError(w, http.StatusBadRequest, "invalid_client_metadata", "send application/json")
		return
	}
	if !s.limReg.Take(auth.IPKey(s.opt.ClientIP(r))) {
		w.Header().Set("Retry-After", "600")
		writeError(w, http.StatusTooManyRequests, "temporarily_unavailable", "too many registrations from this address, try again in 10 minutes")
		return
	}
	var in registration
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_client_metadata", "the body must be a JSON object of at most 16 KiB")
		return
	}
	if n := len(in.RedirectURIs); n == 0 || n > maxRedirectURIs {
		writeError(w, http.StatusBadRequest, "invalid_redirect_uri", "send 1 to 5 redirect_uris")
		return
	}
	for _, u := range in.RedirectURIs {
		if err := checkRedirectURI(u); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_redirect_uri", "redirect_uri "+err.Error())
			return
		}
	}
	if len(in.GrantTypes) > 0 && !slices.Contains(in.GrantTypes, "authorization_code") {
		writeError(w, http.StatusBadRequest, "invalid_client_metadata", "only the authorization_code grant (with refresh_token) is supported")
		return
	}
	if len(in.ResponseTypes) > 0 && !slices.Contains(in.ResponseTypes, "code") {
		writeError(w, http.StatusBadRequest, "invalid_client_metadata", "only response_type code is supported")
		return
	}
	c := &store.OAuthClient{ID: clientPrefix + auth.RandToken(), Name: cleanClientName(in.ClientName), RedirectURIs: in.RedirectURIs, CreatedAt: s.opt.Now()}
	if err := s.st.CreateOAuthClient(r.Context(), c); err != nil {
		s.serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"client_id":                  c.ID,
		"client_id_issued_at":        c.CreatedAt.Unix(),
		"client_name":                c.Name,
		"redirect_uris":              c.RedirectURIs,
		"grant_types":                []string{"authorization_code", "refresh_token"},
		"response_types":             []string{"code"},
		"token_endpoint_auth_method": "none",
		"scope":                      Scope,
	})
}

// grantError is a refusal with an RFC 6749 (or RFC 8707) error code.
type grantError struct{ code, desc string }

func (e *grantError) Error() string { return e.code + ": " + e.desc }

// form reads an urlencoded body in which no parameter appears twice.
func form(w http.ResponseWriter, r *http.Request) bool {
	if ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); ct != "application/x-www-form-urlencoded" {
		writeError(w, http.StatusBadRequest, "invalid_request", "send application/x-www-form-urlencoded")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	if err := r.ParseForm(); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "could not read the form")
		return false
	}
	for k, v := range r.PostForm {
		// RFC 8707 allows several resources; we serve one, so one is enough.
		if len(v) > 1 {
			writeError(w, http.StatusBadRequest, "invalid_request", k+" was sent twice")
			return false
		}
	}
	return true
}

func (s *Service) token(w http.ResponseWriter, r *http.Request) {
	if !form(w, r) {
		return
	}
	f := r.PostForm
	ctx, now := r.Context(), s.opt.Now()
	clientID := f.Get("client_id")
	if _, err := s.st.OAuthClient(ctx, clientID); errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusUnauthorized, "invalid_client", "unknown client_id")
		return
	} else if err != nil {
		s.serverError(w, r, err)
		return
	}
	resourceErr := func(want string) error {
		if !s.resourceOK(f.Get("resource")) || want != s.resource {
			return &grantError{"invalid_target", "the resource must be " + s.resource}
		}
		return nil
	}

	access, refresh, pair := newPair(now)
	var g *store.OAuthGrant
	var err error
	switch f.Get("grant_type") {
	case "authorization_code":
		g, err = s.st.RedeemOAuthCode(ctx, auth.HashToken(f.Get("code")), now, func(c *store.OAuthCode) error {
			switch {
			case !c.ExpiresAt.After(now):
				return &grantError{"invalid_grant", "the code has expired"}
			case c.ClientID != clientID:
				return &grantError{"invalid_grant", "the code belongs to another client"}
			case c.RedirectURI != f.Get("redirect_uri"):
				return &grantError{"invalid_grant", "redirect_uri does not match"}
			case !verifierOK(c.CodeChallenge, f.Get("code_verifier")):
				return &grantError{"invalid_grant", "code_verifier does not match"}
			}
			return resourceErr(c.Resource)
		}, pair)
	case "refresh_token":
		g, err = s.st.RotateOAuthRefresh(ctx, auth.HashToken(f.Get("refresh_token")), now, func(g *store.OAuthGrant) error {
			if g.ClientID != clientID {
				return &grantError{"invalid_grant", "the refresh token belongs to another client"}
			}
			return resourceErr(g.Resource)
		}, pair)
	default:
		writeError(w, http.StatusBadRequest, "unsupported_grant_type", "use authorization_code or refresh_token")
		return
	}

	var ge *grantError
	switch {
	case errors.As(err, &ge):
		writeError(w, http.StatusBadRequest, ge.code, ge.desc)
	case errors.Is(err, store.ErrOAuthReused):
		s.opt.Log.Warn("oauth: a used code or refresh token came back; its connection is now ended", "client", clientID)
		writeError(w, http.StatusBadRequest, "invalid_grant", "this was already used, so the connection was ended; connect again")
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusBadRequest, "invalid_grant", "unknown, expired or disconnected")
	case err != nil:
		s.serverError(w, r, err)
	default:
		writeJSON(w, http.StatusOK, map[string]any{
			"access_token":  access,
			"token_type":    "Bearer",
			"expires_in":    int(AccessTTL.Seconds()),
			"refresh_token": refresh,
			"scope":         g.Scope,
		})
	}
}

// revoke is RFC 7009: the app disconnects itself. The answer is 200 also for
// a token that does not exist, so it tells a guesser nothing.
func (s *Service) revoke(w http.ResponseWriter, r *http.Request) {
	if !form(w, r) {
		return
	}
	err := s.st.RevokeOAuthToken(r.Context(), auth.HashToken(r.PostForm.Get("token")), r.PostForm.Get("client_id"), s.opt.Now())
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		s.serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{})
}
