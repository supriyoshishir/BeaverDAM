package handler

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"os"

	authpkg "github.com/beaverdam/beaverdam/internal/auth"
	"github.com/beaverdam/beaverdam/internal/service"
)

// SSOHandler implements the public OIDC sign-in endpoints. On success it sets the
// HttpOnly refresh cookie (exactly like password login) and redirects to the web
// app, whose bootstrap() then mints an access token from that cookie — so no
// token ever travels in a URL.
type SSOHandler struct {
	oidc       authpkg.OIDCService
	auth       *service.AuthService
	webBaseURL string
	secure     bool
}

func NewSSOHandler(oidc authpkg.OIDCService, auth *service.AuthService, webBaseURL string) *SSOHandler {
	return &SSOHandler{
		oidc:       oidc,
		auth:       auth,
		webBaseURL: webBaseURL,
		secure:     os.Getenv("ENV") == "production",
	}
}

const ssoStateCookie = "sso_state"

// GET /api/v1/auth/sso/{provider}
func (h *SSOHandler) Authorize(w http.ResponseWriter, r *http.Request) {
	provider := r.PathValue("provider")

	state, err := randomState()
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	url, err := h.oidc.GetAuthorizationURL(provider, state)
	if err != nil {
		// Provider not configured → send the user back to login.
		http.Redirect(w, r, h.webBaseURL+"/login?sso_error=unavailable", http.StatusFound)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     ssoStateCookie,
		Value:    state,
		Path:     "/api/v1/auth/sso",
		HttpOnly: true,
		Secure:   h.secure,
		SameSite: http.SameSiteLaxMode, // Lax so it survives the IdP redirect back
		MaxAge:   600,
	})
	http.Redirect(w, r, url, http.StatusFound)
}

// GET /api/v1/auth/sso/{provider}/callback
func (h *SSOHandler) Callback(w http.ResponseWriter, r *http.Request) {
	provider := r.PathValue("provider")
	q := r.URL.Query()

	// CSRF: the returned state must match the cookie we set.
	cookie, err := r.Cookie(ssoStateCookie)
	if err != nil || cookie.Value == "" || cookie.Value != q.Get("state") {
		http.Redirect(w, r, h.webBaseURL+"/login?sso_error=state", http.StatusFound)
		return
	}
	h.clearStateCookie(w)

	code := q.Get("code")
	if code == "" {
		http.Redirect(w, r, h.webBaseURL+"/login?sso_error=code", http.StatusFound)
		return
	}

	info, err := h.oidc.ExchangeCode(r.Context(), provider, code)
	if err != nil {
		http.Redirect(w, r, h.webBaseURL+"/login?sso_error=exchange", http.StatusFound)
		return
	}

	res, err := h.auth.LoginViaOIDC(r.Context(), provider, *info)
	if err != nil {
		http.Redirect(w, r, h.webBaseURL+"/login?sso_error=login", http.StatusFound)
		return
	}
	if res.NeedsAccess {
		// Authenticated at the IdP but no membership yet.
		http.Redirect(w, r, h.webBaseURL+"/request-access", http.StatusFound)
		return
	}

	h.setRefreshCookie(w, res.Tokens.RefreshToken)
	http.Redirect(w, r, h.webBaseURL+"/dashboard", http.StatusFound)
}

func (h *SSOHandler) setRefreshCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    token,
		Path:     "/api/v1/auth",
		HttpOnly: true,
		Secure:   h.secure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   7 * 24 * 60 * 60,
	})
}

func (h *SSOHandler) clearStateCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     ssoStateCookie,
		Path:     "/api/v1/auth/sso",
		HttpOnly: true,
		MaxAge:   -1,
	})
}

func randomState() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
