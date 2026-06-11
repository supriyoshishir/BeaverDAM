package handler

import (
	"errors"
	"net/http"
	"os"

	"github.com/google/uuid"

	"github.com/beaverdam/beaverdam/internal/repository"
	"github.com/beaverdam/beaverdam/internal/service"
)

const refreshCookieName = "refresh_token"

// AuthHandler handles all /api/v1/auth/* endpoints.
type AuthHandler struct {
	auth   *service.AuthService
	secure bool // false in dev (no TLS), true in production
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth, secure: os.Getenv("ENV") == "production"}
}

// ── Request / Response types ──────────────────────────────────────────────────

type registerRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
	TenantName  string `json:"tenant_name"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type switchTenantRequest struct {
	TenantID uuid.UUID `json:"tenant_id"`
}

type forgotPasswordRequest struct {
	Email string `json:"email"`
}

type resetPasswordRequest struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

type authResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"` // 900 = 15 min
	TokenType   string `json:"token_type"`
}

// ── Handlers ──────────────────────────────────────────────────────────────────

// POST /api/v1/auth/register
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if !Decode(w, r, &req) {
		return
	}
	if req.Email == "" || req.Password == "" || req.DisplayName == "" || req.TenantName == "" {
		WriteError(w, http.StatusBadRequest, "email, password, display_name, and tenant_name are required")
		return
	}
	if len(req.Password) < 8 {
		WriteError(w, http.StatusBadRequest, "password must be at least 8 characters")
		return
	}

	tokens, err := h.auth.Register(r.Context(), req.Email, req.Password, req.DisplayName, req.TenantName)
	if err != nil {
		h.handleAuthError(w, err)
		return
	}

	h.setRefreshCookie(w, tokens.RefreshToken)
	WriteJSON(w, http.StatusCreated, authResponse{
		AccessToken: tokens.AccessToken,
		ExpiresIn:   900,
		TokenType:   "Bearer",
	})
}

// POST /api/v1/auth/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !Decode(w, r, &req) {
		return
	}

	tokens, err := h.auth.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		h.handleAuthError(w, err)
		return
	}

	h.setRefreshCookie(w, tokens.RefreshToken)
	WriteJSON(w, http.StatusOK, authResponse{
		AccessToken: tokens.AccessToken,
		ExpiresIn:   900,
		TokenType:   "Bearer",
	})
}

// POST /api/v1/auth/refresh
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(refreshCookieName)
	if err != nil {
		WriteError(w, http.StatusUnauthorized, "refresh token cookie missing")
		return
	}

	tokens, err := h.auth.Refresh(r.Context(), cookie.Value)
	if err != nil {
		h.clearRefreshCookie(w)
		h.handleAuthError(w, err)
		return
	}

	h.setRefreshCookie(w, tokens.RefreshToken)
	WriteJSON(w, http.StatusOK, authResponse{
		AccessToken: tokens.AccessToken,
		ExpiresIn:   900,
		TokenType:   "Bearer",
	})
}

// POST /api/v1/auth/logout
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(refreshCookieName); err == nil {
		_ = h.auth.Logout(r.Context(), cookie.Value)
	}
	h.clearRefreshCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// POST /api/v1/auth/switch-tenant  — requires Auth + TenantContext middleware.
// UserID is read from the context key set by TenantContext middleware.
func (h *AuthHandler) SwitchTenant(w http.ResponseWriter, r *http.Request) {
	var req switchTenantRequest
	if !Decode(w, r, &req) {
		return
	}

	// TenantContext middleware stores UserID via repository.WithUserID.
	userID, ok := repository.UserIDFrom(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "no auth context")
		return
	}

	tokens, err := h.auth.SwitchTenant(r.Context(), userID, req.TenantID)
	if err != nil {
		h.handleAuthError(w, err)
		return
	}

	h.setRefreshCookie(w, tokens.RefreshToken)
	WriteJSON(w, http.StatusOK, authResponse{
		AccessToken: tokens.AccessToken,
		ExpiresIn:   900,
		TokenType:   "Bearer",
	})
}

// POST /api/v1/auth/forgot-password — always returns 202 to avoid leaking which
// addresses are registered.
func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req forgotPasswordRequest
	if !Decode(w, r, &req) {
		return
	}
	if req.Email == "" {
		WriteError(w, http.StatusBadRequest, "email is required")
		return
	}
	if err := h.auth.RequestPasswordReset(r.Context(), req.Email); err != nil {
		WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

// POST /api/v1/auth/reset-password — consumes a reset/invite token and sets a
// new password.
func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req resetPasswordRequest
	if !Decode(w, r, &req) {
		return
	}
	if req.Token == "" || req.Password == "" {
		WriteError(w, http.StatusBadRequest, "token and password are required")
		return
	}
	if len(req.Password) < 8 {
		WriteError(w, http.StatusBadRequest, "password must be at least 8 characters")
		return
	}
	if err := h.auth.ResetPassword(r.Context(), req.Token, req.Password); err != nil {
		h.handleAuthError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ── Private helpers ───────────────────────────────────────────────────────────

func (h *AuthHandler) handleAuthError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrEmailTaken):
		WriteError(w, http.StatusConflict, err.Error())
	case errors.Is(err, service.ErrInvalidCreds),
		errors.Is(err, service.ErrTokenNotFound),
		errors.Is(err, service.ErrTokenRevoked),
		errors.Is(err, service.ErrTokenExpired):
		WriteError(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, service.ErrResetTokenInvalid),
		errors.Is(err, service.ErrResetTokenExpired):
		WriteError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrUserInactive),
		errors.Is(err, service.ErrTenantAccess),
		errors.Is(err, service.ErrNoMemberships):
		WriteError(w, http.StatusForbidden, err.Error())
	default:
		WriteError(w, http.StatusInternalServerError, "internal error")
	}
}

func (h *AuthHandler) setRefreshCookie(w http.ResponseWriter, token string) {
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

func (h *AuthHandler) clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Path:     "/api/v1/auth",
		HttpOnly: true,
		MaxAge:   -1,
	})
}
